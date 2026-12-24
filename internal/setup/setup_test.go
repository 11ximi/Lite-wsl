package setup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type fakeSystem struct {
	pid              int
	exe              string
	tempDir          string
	procs            []ProcessEntry
	installedDir     string
	regDir           string
	regVersion       string
	regEstKB         uint32
	regDeleted       bool
	desktopShortcut  bool
	startShortcut    bool
	shortcutsRemoved bool
	launchedExe      string
	launchedArgs     []string
	selfDeleted      string
	startupEnabled   bool
	startupSilent    bool
	startupDir       string
}

func (f *fakeSystem) CurrentPID() int                           { return f.pid }
func (f *fakeSystem) ExecutablePath() (string, error)           { return f.exe, nil }
func (f *fakeSystem) RunningProcesses() ([]ProcessEntry, error) { return f.procs, nil }
func (f *fakeSystem) DefaultInstallDir() string                 { return f.installedDir }
func (f *fakeSystem) ReadInstalledDir() string                  { return f.installedDir }
func (f *fakeSystem) WriteRegistry(targetDir, version string, estKB uint32) error {
	f.regDir, f.regVersion, f.regEstKB = targetDir, version, estKB
	return nil
}
func (f *fakeSystem) DeleteRegistry() error { f.regDeleted = true; return nil }
func (f *fakeSystem) CreateShortcuts(targetDir string, desktop, startMenu bool) error {
	f.desktopShortcut, f.startShortcut = desktop, startMenu
	return os.MkdirAll(targetDir, 0o755)
}
func (f *fakeSystem) RemoveShortcuts() error { f.shortcutsRemoved = true; return nil }
func (f *fakeSystem) ReadAutostart() (bool, bool) {
	return f.startupEnabled, f.startupSilent
}
func (f *fakeSystem) SetAutostart(targetDir string, enabled, silent bool) error {
	f.startupEnabled, f.startupSilent, f.startupDir = enabled, silent, targetDir
	return nil
}
func (f *fakeSystem) LaunchDetached(exe string, args ...string) error {
	f.launchedExe, f.launchedArgs = exe, append([]string(nil), args...)
	return nil
}
func (f *fakeSystem) ScheduleSelfDelete(path string) error { f.selfDeleted = path; return nil }
func (f *fakeSystem) TempDir() string                      { return f.tempDir }

func writeStage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		AppExe:                    "fake-exe-payload",
		AppIcon:                   "fake-ico",
		"LICENSE":                 "gpl",
		"NOTICE":                  "notice",
		"THIRD_PARTY_NOTICES.txt": "notices",
		"README.md":               "readme",
		FileListName:              "LICENSE\nLiteWsl.exe\nLiteWsl.ico\nNOTICE\nREADME.md\nTHIRD_PARTY_NOTICES.txt\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestInstallUpgradeAndCleanUninstall(t *testing.T) {
	src := writeStage(t)
	target := filepath.Join(t.TempDir(), "LiteWsl")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	// Seed legacy artifacts from an older release.
	for _, stale := range LegacyFiles {
		if err := os.WriteFile(filepath.Join(target, stale), []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !IsUpgrade(target) {
		t.Fatal("expected IsUpgrade=true when legacy exe exists")
	}

	sys := &fakeSystem{
		pid: 100,
		// Include self process as LiteWsl.exe to verify self-PID is never blocked.
		procs: []ProcessEntry{{PID: 100, Name: AppExe}, {PID: 200, Name: "explorer.exe"}},
	}
	var stages []string
	err := Install(context.Background(), sys, InstallOptions{
		SourceDir:       src,
		TargetDir:       target,
		Version:         "0.4.12",
		DesktopShortcut: true,
		StartMenu:       true,
		LaunchAtStartup: true,
		StartMinimized:  true,
	}, func(stage string, _ float32) { stages = append(stages, stage) })
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	if len(stages) == 0 || stages[len(stages)-1] != "Done" {
		t.Fatalf("unexpected stages: %v", stages)
	}
	for _, want := range DefaultAppFiles {
		if _, err := os.Stat(filepath.Join(target, want)); err != nil {
			t.Fatalf("missing installed file %s: %v", want, err)
		}
	}
	for _, stale := range LegacyFiles {
		if _, err := os.Stat(filepath.Join(target, stale)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("legacy file %s was not cleaned", stale)
		}
	}
	if sys.regDir != target || sys.regVersion != "0.4.12" || !sys.desktopShortcut || !sys.startShortcut {
		t.Fatalf("unexpected registry/shortcut state: %+v", sys)
	}
	if !sys.startupEnabled || !sys.startupSilent || sys.startupDir != target {
		t.Fatalf("autostart was not written during install: %+v", sys)
	}
	if _, err := os.Stat(filepath.Join(target, UninstallExe)); err != nil {
		t.Fatalf("Uninstall.exe missing from install dir: %v", err)
	}

	// Uninstall must remove EVERY installed file (including .mygo-files and README.md) and the empty target dir.
	dataDir := filepath.Join(t.TempDir(), "Lite WSL")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "settings.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	err = Uninstall(context.Background(), sys, UninstallOptions{
		TargetDir:      target,
		RemoveUserData: false,
		UserDataDir:    dataDir,
	}, nil)
	if err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("target dir should be cleanly removed after uninstall, stat err=%v", err)
	}
	if !sys.regDeleted || !sys.shortcutsRemoved {
		t.Fatalf("registry/shortcuts not removed: %+v", sys)
	}
	if sys.startupEnabled {
		t.Fatalf("autostart was not removed during uninstall: %+v", sys)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "settings.json")); err != nil {
		t.Fatalf("user data must be preserved when RemoveUserData=false: %v", err)
	}
}

func TestInstallRejectsRunningOtherInstance(t *testing.T) {
	src := writeStage(t)
	target := filepath.Join(t.TempDir(), "LiteWsl")
	sys := &fakeSystem{
		pid:   100,
		procs: []ProcessEntry{{PID: 999, Name: AppExe}},
	}
	err := Install(context.Background(), sys, InstallOptions{
		SourceDir: src,
		TargetDir: target,
		Version:   "0.4.12",
	}, nil)
	var running *ErrAppRunning
	if !errors.As(err, &running) || running.Process != AppExe {
		t.Fatalf("expected ErrAppRunning(%s), got %v", AppExe, err)
	}
}

func TestValidateTargetDirRejectsRoots(t *testing.T) {
	for _, bad := range []string{"", "   ", "relative/path", "/", `C:\`, `D:`, "foo\x00bar"} {
		if _, err := ValidateTargetDir(bad); err == nil {
			t.Errorf("ValidateTargetDir(%q) should fail", bad)
		}
	}
	if got, err := ValidateTargetDir(`D:\LiteWsl\`); err != nil || got != `D:\LiteWsl` {
		t.Fatalf("ValidateTargetDir(D:\\LiteWsl\\) = %q, %v", got, err)
	}
}

func TestUninstallOptionallyRemovesUserData(t *testing.T) {
	target := filepath.Join(t.TempDir(), "LiteWsl")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, AppExe), []byte("exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	dataDir := filepath.Join(t.TempDir(), "Lite WSL")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	sys := &fakeSystem{pid: 1}
	if err := Uninstall(context.Background(), sys, UninstallOptions{
		TargetDir:      target,
		RemoveUserData: true,
		UserDataDir:    dataDir,
	}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dataDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected user data dir removed when RemoveUserData=true")
	}
}

// lite-kit 交接后的静默卸载进程必须实际完成清理并安排自删。
func TestRunWorkerUninstallsAndSchedulesSelfDelete(t *testing.T) {
	src := writeStage(t)
	target := filepath.Join(t.TempDir(), "LiteWsl")
	sys := &fakeSystem{pid: 100, tempDir: t.TempDir()}
	if err := Install(context.Background(), sys, InstallOptions{
		SourceDir: src,
		TargetDir: target,
		Version:   "0.5.1",
	}, nil); err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	if err := RunWorker(context.Background(), sys, UninstallOptions{TargetDir: target}, 4321, nil); err != nil {
		t.Fatalf("RunWorker failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, AppExe)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("worker did not remove installed binary: %v", err)
	}
	if sys.selfDeleted == "" {
		t.Fatal("worker did not schedule deletion of its own copy")
	}
}

func TestSpawnUninstallWorker(t *testing.T) {
	tmp := t.TempDir()
	exe := filepath.Join(tmp, AppExe)
	if err := os.WriteFile(exe, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	workerTmp := t.TempDir()
	sys := &fakeSystem{pid: 1, exe: exe, tempDir: workerTmp}
	worker, err := SpawnUninstallWorker(sys, tmp, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(worker); err != nil {
		t.Fatalf("worker binary missing: %v", err)
	}
	if sys.launchedExe != worker {
		t.Fatalf("launched %q, want %q", sys.launchedExe, worker)
	}
}
