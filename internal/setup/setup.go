package setup

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	AppName      = "Lite WSL"
	AppExe       = "LiteWsl.exe"
	AppIcon      = "LiteWsl.ico"
	FileListName = ".mygo-files"
	RegistryKey  = `Software\LiteWSL`
	UninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\LiteWSL`
	Publisher    = "Lite WSL contributors"
)

// LegacyFiles lists stale executables/icons from previous versions that must be
// removed during upgrades and uninstalls so old and new artifacts never coexist.
var LegacyFiles = []string{
	"lite-wsl.exe",
	"lite-wsl.ico",
	"Uninstall.exe",
	"LiteWslUninstall.exe",
}

// DefaultAppFiles is the fallback manifest when .mygo-files is missing.
var DefaultAppFiles = []string{
	AppExe,
	AppIcon,
	"LICENSE",
	"NOTICE",
	"THIRD_PARTY_NOTICES.txt",
	"README.md",
	FileListName,
}

// ErrAppRunning indicates Lite WSL (or its legacy binary) is currently running.
type ErrAppRunning struct {
	Process string
}

func (e *ErrAppRunning) Error() string {
	return fmt.Sprintf("%s is currently running", e.Process)
}

// ProcessEntry identifies a running OS process.
type ProcessEntry struct {
	PID  int
	Name string
}

// System abstracts Windows OS integration (processes, registry, shortcuts,
// self-cleanup) so all install/uninstall logic can be unit-tested on Linux.
type System interface {
	CurrentPID() int
	ExecutablePath() (string, error)
	RunningProcesses() ([]ProcessEntry, error)
	DefaultInstallDir() string
	ReadInstalledDir() string
	WriteRegistry(targetDir, version string, estimatedKB uint32) error
	DeleteRegistry() error
	CreateShortcuts(targetDir string, desktop, startMenu bool) error
	RemoveShortcuts() error
	LaunchDetached(exe string, args ...string) error
	ScheduleSelfDelete(path string) error
	TempDir() string
}

// ProgressFunc receives a localized stage key and completion fraction [0, 1].
type ProgressFunc func(stage string, fraction float32)

// InstallOptions controls an install or in-place upgrade.
type InstallOptions struct {
	SourceDir       string
	TargetDir       string
	Version         string
	DesktopShortcut bool
	StartMenu       bool
}

// UninstallOptions controls an uninstall operation.
type UninstallOptions struct {
	TargetDir      string
	RemoveUserData bool
	UserDataDir    string
}

// ValidateTargetDir rejects empty, relative, or drive-root paths to avoid
// accidental writes or deletions at filesystem roots.
func ValidateTargetDir(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", errors.New("安装目录不能为空")
	}
	if strings.ContainsRune(dir, '\x00') {
		return "", errors.New("安装目录包含非法字符")
	}
	if !isAbsPath(dir) {
		return "", errors.New("安装目录必须是绝对路径")
	}
	cleaned := cleanPath(dir)
	if isRootPath(cleaned) {
		return "", errors.New("不能直接使用磁盘根目录作为安装路径")
	}
	return cleaned, nil
}

func isAbsPath(p string) bool {
	if filepath.IsAbs(p) {
		return true
	}
	if len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
		c := p[0]
		return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
	}
	return strings.HasPrefix(p, `\\`)
}

func cleanPath(p string) string {
	// Preserve Windows drive paths cleanly even when tested on Linux.
	if len(p) >= 2 && p[1] == ':' {
		norm := strings.ReplaceAll(p, "/", `\`)
		for strings.Contains(norm, `\\`) {
			norm = strings.ReplaceAll(norm, `\\`, `\`)
		}
		if len(norm) > 3 {
			norm = strings.TrimRight(norm, `\`)
		}
		return norm
	}
	return filepath.Clean(p)
}

func isRootPath(p string) bool {
	if p == "/" || p == `\` {
		return true
	}
	if len(p) == 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
		return true
	}
	if len(p) == 2 && p[1] == ':' {
		return true
	}
	return false
}

// CheckNotRunning verifies neither LiteWsl.exe nor legacy lite-wsl.exe is
// running in another process (excluding selfPID so setup/uninstall never blocks itself).
func CheckNotRunning(sys System) error {
	procs, err := sys.RunningProcesses()
	if err != nil {
		return fmt.Errorf("无法检查正在运行的进程: %w", err)
	}
	self := sys.CurrentPID()
	for _, p := range procs {
		if p.PID == self {
			continue
		}
		if strings.EqualFold(p.Name, AppExe) {
			return &ErrAppRunning{Process: AppExe}
		}
		if strings.EqualFold(p.Name, "lite-wsl.exe") {
			return &ErrAppRunning{Process: "lite-wsl.exe"}
		}
	}
	return nil
}

// IsUpgrade reports whether TargetDir already has an installed Lite WSL binary.
func IsUpgrade(targetDir string) bool {
	if targetDir == "" {
		return false
	}
	for _, name := range []string{AppExe, "lite-wsl.exe"} {
		if st, err := os.Stat(filepath.Join(targetDir, name)); err == nil && !st.IsDir() {
			return true
		}
	}
	return false
}

// ReadManifestFiles reads .mygo-files from dir, falling back to DefaultAppFiles.
func ReadManifestFiles(dir string) []string {
	f, err := os.Open(filepath.Join(dir, FileListName))
	if err != nil {
		return append([]string(nil), DefaultAppFiles...)
	}
	defer f.Close()
	seen := map[string]bool{}
	var out []string
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
			return
		}
		key := strings.ToLower(name)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, name)
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		add(sc.Text())
	}
	add(FileListName)
	if len(out) == 0 {
		return append([]string(nil), DefaultAppFiles...)
	}
	return out
}

// Install copies packaged application files atomically into TargetDir, cleans
// legacy files, registers the Windows uninstall entry, and creates shortcuts.
func Install(ctx context.Context, sys System, opts InstallOptions, progress ProgressFunc) error {
	report := func(stage string, frac float32) {
		if progress != nil {
			progress(stage, frac)
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	targetDir, err := ValidateTargetDir(opts.TargetDir)
	if err != nil {
		return err
	}
	sourceDir := strings.TrimSpace(opts.SourceDir)
	if sourceDir == "" {
		return errors.New("安装源目录不能为空")
	}

	report("setup.stageCheck", 0.10)
	if err := CheckNotRunning(sys); err != nil {
		return err
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return fmt.Errorf("无法创建安装目录: %w", err)
	}

	files := ReadManifestFiles(sourceDir)
	// Always copy non-executable resources first, then LiteWsl.exe last so a
	// partial failure never leaves a broken half-installed executable.
	ordered := make([]string, 0, len(files))
	hasExe := false
	for _, name := range files {
		if strings.EqualFold(name, AppExe) {
			hasExe = true
			continue
		}
		ordered = append(ordered, name)
	}
	if hasExe {
		ordered = append(ordered, AppExe)
	}

	var totalBytes int64
	report("setup.stageCopy", 0.25)
	for i, name := range ordered {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		src := filepath.Join(sourceDir, name)
		st, err := os.Stat(src)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) && name != AppExe {
				continue
			}
			return fmt.Errorf("缺少安装文件 %s: %w", name, err)
		}
		if st.IsDir() {
			continue
		}
		dst := filepath.Join(targetDir, name)
		if !sameFilePath(src, dst) {
			if err := copyFileAtomic(src, dst, st.Mode()); err != nil {
				return fmt.Errorf("写入 %s 失败: %w", name, err)
			}
		}
		totalBytes += st.Size()
		frac := 0.25 + 0.50*float32(i+1)/float32(max(1, len(ordered)))
		report("setup.stageCopy", frac)
	}

	for _, stale := range LegacyFiles {
		_ = os.Remove(filepath.Join(targetDir, stale))
	}

	report("setup.stageRegister", 0.82)
	estKB := uint32((totalBytes + 1023) / 1024)
	if err := sys.WriteRegistry(targetDir, opts.Version, estKB); err != nil {
		return fmt.Errorf("写入系统注册表失败: %w", err)
	}

	report("setup.stageShortcuts", 0.92)
	if err := sys.CreateShortcuts(targetDir, opts.DesktopShortcut, opts.StartMenu); err != nil {
		return fmt.Errorf("创建快捷方式失败: %w", err)
	}

	report("setup.stageDone", 1.0)
	return nil
}

// Uninstall removes all installed application files (including .mygo-files and
// README.md), legacy artifacts, shortcuts, registry keys, and optionally user data.
func Uninstall(ctx context.Context, sys System, opts UninstallOptions, progress ProgressFunc) error {
	report := func(stage string, frac float32) {
		if progress != nil {
			progress(stage, frac)
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	targetDir, err := ValidateTargetDir(opts.TargetDir)
	if err != nil {
		return err
	}

	report("setup.stageCheck", 0.10)
	if err := CheckNotRunning(sys); err != nil {
		return err
	}

	report("setup.stageRemoveFiles", 0.30)
	seen := map[string]bool{}
	var toDelete []string
	add := func(name string) {
		key := strings.ToLower(name)
		if !seen[key] {
			seen[key] = true
			toDelete = append(toDelete, name)
		}
	}
	for _, f := range ReadManifestFiles(targetDir) {
		add(f)
	}
	for _, f := range DefaultAppFiles {
		add(f)
	}
	for _, f := range LegacyFiles {
		add(f)
	}

	var deleteErr error
	for _, name := range toDelete {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		p := filepath.Join(targetDir, name)
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			if deleteErr == nil {
				deleteErr = fmt.Errorf("无法删除 %s: %w", name, err)
			}
		}
	}
	if deleteErr != nil {
		return deleteErr
	}

	report("setup.stageRemoveShortcuts", 0.65)
	_ = sys.RemoveShortcuts()

	report("setup.stageRemoveRegistry", 0.80)
	_ = sys.DeleteRegistry()

	if opts.RemoveUserData && strings.TrimSpace(opts.UserDataDir) != "" {
		if cleanData, err := ValidateTargetDir(opts.UserDataDir); err == nil {
			_ = os.RemoveAll(cleanData)
		}
	}

	// Only removes targetDir if empty so unrelated user files are never lost.
	_ = os.Remove(targetDir)

	report("setup.stageDone", 1.0)
	return nil
}

// SpawnUninstallWorker copies the current executable into TempDir and starts it
// with --uninstall-worker so TargetDir\LiteWsl.exe is no longer locked on Windows.
func SpawnUninstallWorker(sys System, targetDir string, silent, removeData bool) (string, error) {
	exe, err := sys.ExecutablePath()
	if err != nil {
		return "", err
	}
	var suffix [6]byte
	_, _ = rand.Read(suffix[:])
	workerPath := filepath.Join(sys.TempDir(), "lite-wsl-uninst-"+hex.EncodeToString(suffix[:])+".exe")
	st, err := os.Stat(exe)
	if err != nil {
		return "", err
	}
	if err := copyFileAtomic(exe, workerPath, st.Mode()); err != nil {
		return "", err
	}
	args := []string{"--uninstall-worker", "--dir", targetDir}
	if silent {
		args = append(args, "--silent")
	}
	if removeData {
		args = append(args, "--remove-data")
	}
	if err := sys.LaunchDetached(workerPath, args...); err != nil {
		_ = os.Remove(workerPath)
		return "", err
	}
	return workerPath, nil
}

func sameFilePath(a, b string) bool {
	ca, cb := cleanPath(a), cleanPath(b)
	return strings.EqualFold(ca, cb)
}

func copyFileAtomic(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".lite-wsl-setup-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, in); err != nil {
		return err
	}
	if err := tmp.Chmod(mode); err != nil && !errors.Is(err, os.ErrPermission) {
		// Chmod on Windows is limited; ignore benign errors.
		_ = err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		// On Windows os.Rename may fail if dst exists; remove and retry once.
		_ = os.Remove(dst)
		if err2 := os.Rename(tmpPath, dst); err2 != nil {
			return err2
		}
	}
	cleanup = false
	return nil
}
