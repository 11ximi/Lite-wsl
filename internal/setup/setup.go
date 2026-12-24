// Package setup adapts github.com/11ximi/lite-kit/setup for Lite WSL.
package setup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	kitplatform "github.com/11ximi/lite-kit/platform"
	kitsetup "github.com/11ximi/lite-kit/setup"
)

const (
	AppName        = "Lite WSL"
	AppExe         = "LiteWsl.exe"
	UninstallExe   = kitsetup.DefaultUninstallExeName
	AppIcon        = "LiteWsl.ico"
	Identifier     = "io.lite-wsl.desktop"
	FileListName   = kitsetup.ManifestName
	RegistryKey    = `Software\LiteWSL`
	UninstallKey   = `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + Identifier
	RunKey         = kitplatform.AutoStartRunKey
	MinStartupFlag = kitplatform.DefaultSilentFlag
	Publisher      = "Lite WSL contributors"
)

// LegacyFiles lists stale executables/icons/shortcuts from previous versions
// removed automatically during upgrades and uninstalls.
var LegacyFiles = []string{
	"lite-wsl.exe",
	"lite-wsl.ico",
	"LiteWslUninstall.exe",
	"卸载 Lite WSL.lnk",
}

// DefaultAppFiles is the fallback manifest when .mygo-files is missing.
var DefaultAppFiles = []string{
	AppExe,
	UninstallExe,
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
	return e.Process + " is currently running"
}

// ProcessEntry identifies a running OS process.
type ProcessEntry struct {
	PID  int
	Name string
}

// System abstracts Windows OS integration for unit tests on Linux.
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
	ReadAutostart() (enabled, silent bool)
	SetAutostart(targetDir string, enabled, silent bool) error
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
	LaunchAtStartup bool
	StartMinimized  bool
}

// UninstallOptions controls an uninstall operation.
type UninstallOptions struct {
	TargetDir      string
	RemoveUserData bool
	UserDataDir    string
}

// Config returns Lite WSL's canonical lite-kit/setup configuration.
func Config(version string) kitsetup.Config {
	return kitsetup.Config{
		AppExeName:          AppExe,
		UninstallExeName:    UninstallExe,
		DisplayName:         AppName,
		InstallDirName:      "LiteWsl",
		Identifier:          Identifier,
		Publisher:           Publisher,
		Version:             version,
		IconFileName:        AppIcon,
		LegacyExeNames:      []string{"lite-wsl.exe"},
		LegacyFiles:         LegacyFiles,
		LegacyUninstallIDs:  []string{"LiteWSL"},
		LegacyRegistryKeys:  []string{RegistryKey},
		StartMenuSubdir:     true,
		DefaultManifest:     []string{AppExe, AppIcon, "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.txt", "README.md"},
		AutoStartSilentFlag: MinStartupFlag,
	}
}

// IsUninstallerName reports whether executable name is Uninstall.exe.
func IsUninstallerName(name string) bool { return kitsetup.IsUninstallerName(name) }

// ValidateTargetDir rejects empty, relative, or drive-root paths.
func ValidateTargetDir(dir string) (string, error) { return kitsetup.ValidateInstallDir(dir) }

// IsUpgrade reports whether TargetDir already has an installed Lite WSL binary.
func IsUpgrade(targetDir string) bool {
	return kitsetup.New(Config(""), nil).IsInstalled(targetDir)
}

// ReadManifestFiles reads .mygo-files from dir, falling back to DefaultAppFiles.
func ReadManifestFiles(dir string) []string {
	entries, err := kitsetup.ReadManifest(dir)
	if err != nil || len(entries) == 0 {
		return append([]string(nil), DefaultAppFiles...)
	}
	return append(entries, FileListName)
}

// CheckNotRunning verifies neither LiteWsl.exe nor legacy lite-wsl.exe is running.
func CheckNotRunning(sys System) error {
	if sys == nil {
		sys = DefaultSystem()
	}
	procs, err := sys.RunningProcesses()
	if err != nil {
		return err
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

// DefaultSystem returns the OS-backed System adapter over lite-kit/setup.
func DefaultSystem() System {
	eng := kitsetup.New(Config(""), nil)
	return kitSystemAdapter{sys: eng.Sys}
}

type kitSystemAdapter struct {
	sys kitsetup.System
}

func (a kitSystemAdapter) CurrentPID() int                 { return os.Getpid() }
func (a kitSystemAdapter) ExecutablePath() (string, error) { return os.Executable() }
func (a kitSystemAdapter) TempDir() string                 { return os.TempDir() }
func (a kitSystemAdapter) DefaultInstallDir() string       { return a.sys.DefaultInstallDir() }
func (a kitSystemAdapter) ReadInstalledDir() string        { return a.sys.ExistingInstallDir() }
func (a kitSystemAdapter) RunningProcesses() ([]ProcessEntry, error) {
	dir := a.ReadInstalledDir()
	if dir == "" {
		dir = a.DefaultInstallDir()
	}
	procs, err := a.sys.RunningProcesses([]string{filepath.Join(dir, AppExe), filepath.Join(dir, "lite-wsl.exe")})
	if errors.Is(err, kitplatform.ErrUnsupportedPlatform) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]ProcessEntry, 0, len(procs))
	for _, p := range procs {
		out = append(out, ProcessEntry{PID: int(p.PID), Name: filepath.Base(p.Path)})
	}
	return out, nil
}
func (a kitSystemAdapter) WriteRegistry(targetDir, version string, estKB uint32) error {
	err := a.sys.InstallRegistry(kitsetup.RegistryInfo{
		Dir:     targetDir,
		Exe:     filepath.Join(targetDir, AppExe),
		Icon:    filepath.Join(targetDir, AppIcon),
		Version: version,
		SizeKB:  uint64(estKB),
	})
	if errors.Is(err, kitplatform.ErrUnsupportedPlatform) {
		return nil
	}
	return err
}
func (a kitSystemAdapter) DeleteRegistry() error {
	err := a.sys.RemoveRegistry()
	if errors.Is(err, kitplatform.ErrUnsupportedPlatform) {
		return nil
	}
	return err
}
func (a kitSystemAdapter) CreateShortcuts(targetDir string, desktop, startMenu bool) error {
	exe := filepath.Join(targetDir, AppExe)
	icon := filepath.Join(targetDir, AppIcon)
	if desktop {
		if lnk, err := a.sys.ShortcutPath(kitsetup.ShortcutDesktop); err == nil {
			if err := a.sys.CreateShortcut(lnk, exe, targetDir, icon, AppName); err != nil && !errors.Is(err, kitplatform.ErrUnsupportedPlatform) {
				return err
			}
		}
	}
	if startMenu {
		if lnk, err := a.sys.ShortcutPath(kitsetup.ShortcutStartMenu); err == nil {
			if err := a.sys.CreateShortcut(lnk, exe, targetDir, icon, AppName); err != nil && !errors.Is(err, kitplatform.ErrUnsupportedPlatform) {
				return err
			}
		}
	}
	return nil
}
func (a kitSystemAdapter) RemoveShortcuts() error {
	for _, kind := range []kitsetup.ShortcutKind{kitsetup.ShortcutDesktop, kitsetup.ShortcutStartMenu} {
		if lnk, err := a.sys.ShortcutPath(kind); err == nil {
			_ = os.Remove(lnk)
		}
	}
	for _, lnk := range a.sys.LegacyShortcutPaths() {
		_ = os.Remove(lnk)
		_ = os.Remove(filepath.Dir(lnk))
	}
	return nil
}
func (a kitSystemAdapter) ReadAutostart() (bool, bool) { return a.sys.ReadAutoStart() }
func (a kitSystemAdapter) SetAutostart(targetDir string, enabled, silent bool) error {
	err := a.sys.SetAutoStart(filepath.Join(targetDir, AppExe), enabled, silent)
	if errors.Is(err, kitplatform.ErrUnsupportedPlatform) {
		return nil
	}
	return err
}
func (a kitSystemAdapter) LaunchDetached(exe string, args ...string) error {
	err := a.sys.Launch(exe, filepath.Dir(exe), args...)
	if errors.Is(err, kitplatform.ErrUnsupportedPlatform) {
		return nil
	}
	return err
}
func (a kitSystemAdapter) ScheduleSelfDelete(path string) error {
	err := a.sys.ScheduleDelete(path)
	if errors.Is(err, kitplatform.ErrUnsupportedPlatform) {
		return nil
	}
	return err
}

// testSystemBridge bridges a custom System test double into lite-kit/setup.System.
type testSystemBridge struct {
	sys             System
	userDataDir     string
	wantDesktop     bool
	wantStartMenu   bool
	shortcutsCalled bool
}

func (b *testSystemBridge) DefaultInstallDir() string  { return b.sys.DefaultInstallDir() }
func (b *testSystemBridge) ExistingInstallDir() string { return b.sys.ReadInstalledDir() }
func (b *testSystemBridge) RunningProcesses(paths []string) ([]kitsetup.RunningProcess, error) {
	procs, err := b.sys.RunningProcesses()
	if err != nil {
		return nil, err
	}
	self := b.sys.CurrentPID()
	var out []kitsetup.RunningProcess
	for _, p := range procs {
		if p.PID == self {
			continue
		}
		if strings.EqualFold(p.Name, AppExe) || strings.EqualFold(p.Name, "lite-wsl.exe") {
			out = append(out, kitsetup.RunningProcess{PID: uint32(p.PID), Path: p.Name})
		}
	}
	return out, nil
}
func (b *testSystemBridge) InstallRegistry(info kitsetup.RegistryInfo) error {
	return b.sys.WriteRegistry(info.Dir, info.Version, uint32(info.SizeKB))
}
func (b *testSystemBridge) RemoveRegistry() error {
	_ = b.sys.RemoveShortcuts()
	return b.sys.DeleteRegistry()
}
func (b *testSystemBridge) ShortcutPath(kind kitsetup.ShortcutKind) (string, error) {
	return filepath.Join(os.TempDir(), "lite-wsl-stub.lnk"), nil
}
func (b *testSystemBridge) LegacyShortcutPaths() []string { return nil }
func (b *testSystemBridge) CreateShortcut(lnk, target, workDir, iconPath, desc string) error {
	if b.shortcutsCalled {
		return nil
	}
	b.shortcutsCalled = true
	return b.sys.CreateShortcuts(workDir, b.wantDesktop, b.wantStartMenu)
}
func (b *testSystemBridge) Launch(exe, dir string, args ...string) error {
	return b.sys.LaunchDetached(exe, args...)
}
func (b *testSystemBridge) CopySelfToTemp(tag string) (string, error) {
	return filepath.Join(b.sys.TempDir(), "lite-wsl-"+tag+".exe"), nil
}
func (b *testSystemBridge) StartWorker(exe string, args []string) error {
	return b.sys.LaunchDetached(exe, args...)
}
func (b *testSystemBridge) WaitProcessExit(int, time.Duration) {}
func (b *testSystemBridge) ScheduleDelete(path string) error   { return b.sys.ScheduleSelfDelete(path) }
func (b *testSystemBridge) UserDataDirs() []string {
	if strings.TrimSpace(b.userDataDir) != "" {
		return []string{b.userDataDir}
	}
	return kitsetup.DefaultUserDataDirs(AppName)
}
func (b *testSystemBridge) ReadAutoStart() (bool, bool) { return b.sys.ReadAutostart() }
func (b *testSystemBridge) SetAutoStart(exe string, enabled, silent bool) error {
	return b.sys.SetAutostart(filepath.Dir(exe), enabled, silent)
}

func wrapRunningErr(err error) error {
	var running *kitsetup.ErrProcessesRunning
	if errors.As(err, &running) && len(running.Processes) > 0 {
		return &ErrAppRunning{Process: filepath.Base(running.Processes[0].Path)}
	}
	return err
}

// Install copies packaged application files + Uninstall.exe atomically into TargetDir,
// cleans legacy files, writes registry metadata, shortcuts, and autostart.
func Install(ctx context.Context, sys System, opts InstallOptions, progress ProgressFunc) error {
	if sys == nil {
		sys = DefaultSystem()
	}
	report := func(stage string, frac float32) {
		if progress != nil {
			progress(stage, frac)
		}
	}
	var kitSys kitsetup.System
	if real, ok := sys.(kitSystemAdapter); ok {
		kitSys = real.sys
	} else {
		kitSys = &testSystemBridge{sys: sys, wantDesktop: opts.DesktopShortcut, wantStartMenu: opts.StartMenu}
	}
	eng := kitsetup.New(Config(opts.Version), kitSys)
	report("Checking running processes…", 0.10)
	err := eng.Install(ctx, kitsetup.Options{
		Mode:               kitsetup.ModeInstall,
		Source:             opts.SourceDir,
		Dir:                opts.TargetDir,
		Desktop:            opts.DesktopShortcut,
		DesktopSet:         true,
		StartMenu:          opts.StartMenu,
		StartMenuSet:       true,
		AutoStart:          opts.LaunchAtStartup,
		AutoStartSet:       true,
		AutoStartSilent:    opts.StartMinimized,
		AutoStartSilentSet: true,
	}, func(p kitsetup.Progress) {
		if p.Label == "done" {
			report("Done", 1.0)
			return
		}
		report("Writing application files…", float32(0.20+0.70*p.Fraction))
	})
	if err != nil {
		return wrapRunningErr(err)
	}
	if bridge, ok := kitSys.(*testSystemBridge); ok && !bridge.shortcutsCalled {
		if err := sys.CreateShortcuts(opts.TargetDir, opts.DesktopShortcut, opts.StartMenu); err != nil {
			return err
		}
	}
	return nil
}

// Uninstall removes installed files, Uninstall.exe, legacy files, shortcuts,
// registry keys, autostart, and optionally user data.
func Uninstall(ctx context.Context, sys System, opts UninstallOptions, progress ProgressFunc) error {
	if sys == nil {
		sys = DefaultSystem()
	}
	report := func(stage string, frac float32) {
		if progress != nil {
			progress(stage, frac)
		}
	}
	var kitSys kitsetup.System
	if real, ok := sys.(kitSystemAdapter); ok {
		kitSys = real.sys
	} else {
		kitSys = &testSystemBridge{sys: sys, userDataDir: opts.UserDataDir}
	}
	eng := kitsetup.New(Config(""), kitSys)
	report("Checking running processes…", 0.10)
	if err := CheckNotRunning(sys); err != nil {
		return err
	}
	err := eng.Uninstall(ctx, kitsetup.Options{
		Mode:           kitsetup.ModeUninstall,
		Dir:            opts.TargetDir,
		RemoveUserData: opts.RemoveUserData,
	}, func(p kitsetup.Progress) {
		if p.Label == "done" {
			report("Done", 1.0)
			return
		}
		report("Removing application files…", float32(0.25+0.65*p.Fraction))
	})
	return wrapRunningErr(err)
}

// HandOffUninstall releases Windows locks on a running executable inside targetDir
// using lite-kit's same-volume fast rename, falling back to a temp worker on cross-volume installs.
func HandOffUninstall(ctx context.Context, sys System, opts UninstallOptions, silent bool) error {
	if sys == nil {
		sys = DefaultSystem()
	}
	var kitSys kitsetup.System
	if real, ok := sys.(kitSystemAdapter); ok {
		kitSys = real.sys
	} else {
		kitSys = &testSystemBridge{sys: sys, userDataDir: opts.UserDataDir}
	}
	eng := kitsetup.New(Config(""), kitSys)
	err := eng.HandOffUninstall(ctx, kitsetup.Options{
		Mode:           kitsetup.ModeUninstall,
		Dir:            opts.TargetDir,
		Silent:         silent,
		RemoveUserData: opts.RemoveUserData,
	})
	return wrapRunningErr(err)
}

// RunWorker runs the background uninstall cleanup started by lite-kit's hand-off:
// it waits for the parent PID (when > 0), uninstalls, and schedules deletion of
// the temporary worker copy.
func RunWorker(ctx context.Context, sys System, opts UninstallOptions, waitPID int, progress ProgressFunc) error {
	if sys == nil {
		sys = DefaultSystem()
	}
	report := func(stage string, frac float32) {
		if progress != nil {
			progress(stage, frac)
		}
	}
	var kitSys kitsetup.System
	if real, ok := sys.(kitSystemAdapter); ok {
		kitSys = real.sys
	} else {
		kitSys = &testSystemBridge{sys: sys, userDataDir: opts.UserDataDir}
	}
	eng := kitsetup.New(Config(""), kitSys)
	report("Checking running processes…", 0.10)
	err := eng.RunWorker(ctx, kitsetup.Options{
		Mode:           kitsetup.ModeUninstallWorker,
		Dir:            opts.TargetDir,
		Silent:         true,
		RemoveUserData: opts.RemoveUserData,
		WaitPID:        waitPID,
	})
	return wrapRunningErr(err)
}

// SpawnUninstallWorker copies the current executable into a unique temp file and starts it
// with --uninstall-worker so TargetDir executables are no longer locked on Windows.
func SpawnUninstallWorker(sys System, targetDir string, silent, removeData bool) (string, error) {
	if sys == nil {
		sys = DefaultSystem()
	}
	exe, err := sys.ExecutablePath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(sys.TempDir(), "lite-wsl-uninst-*.exe")
	if err != nil {
		return "", err
	}
	workerPath := f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(workerPath)
		return "", err
	}
	if err := f.Chmod(0o755); err != nil && !errors.Is(err, os.ErrPermission) {
		_ = f.Close()
		_ = os.Remove(workerPath)
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(workerPath)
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
