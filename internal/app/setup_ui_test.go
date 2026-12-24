package app

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/setup"
)

type fakeSetupSys struct {
	pid        int
	procs      []setup.ProcessEntry
	installed  string
	regDir     string
	regDeleted bool
	launched   string
	// 自启状态模拟：安装/卸载通过 SetAutostart 写入，安装界面打开时用 ReadAutostart 初始化。
	startupEnabled bool
	startupSilent  bool
	startupDir     string
}

func (f *fakeSetupSys) CurrentPID() int { return f.pid }
func (f *fakeSetupSys) ExecutablePath() (string, error) {
	return filepath.Join(f.installed, setup.AppExe), nil
}
func (f *fakeSetupSys) RunningProcesses() ([]setup.ProcessEntry, error) { return f.procs, nil }
func (f *fakeSetupSys) DefaultInstallDir() string                       { return f.installed }
func (f *fakeSetupSys) ReadInstalledDir() string                        { return f.installed }
func (f *fakeSetupSys) WriteRegistry(targetDir, version string, estKB uint32) error {
	f.regDir = targetDir
	return nil
}
func (f *fakeSetupSys) DeleteRegistry() error                                           { f.regDeleted = true; return nil }
func (f *fakeSetupSys) CreateShortcuts(targetDir string, desktop, startMenu bool) error { return nil }
func (f *fakeSetupSys) RemoveShortcuts() error                                          { return nil }
func (f *fakeSetupSys) ReadAutostart() (bool, bool)                                     { return f.startupEnabled, f.startupSilent }
func (f *fakeSetupSys) SetAutostart(targetDir string, enabled, silent bool) error {
	f.startupEnabled, f.startupSilent, f.startupDir = enabled, silent, targetDir
	return nil
}
func (f *fakeSetupSys) LaunchDetached(exe string, args ...string) error { f.launched = exe; return nil }
func (f *fakeSetupSys) ScheduleSelfDelete(path string) error            { return nil }
func (f *fakeSetupSys) TempDir() string                                 { return os.TempDir() }

func makeSetupStage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		setup.AppExe:              "exe",
		setup.AppIcon:             "ico",
		"LICENSE":                 "gpl",
		"NOTICE":                  "notice",
		"THIRD_PARTY_NOTICES.txt": "notices",
		"README.md":               "readme",
		setup.FileListName:        "LiteWsl.exe\nLiteWsl.ico\nLICENSE\nNOTICE\nTHIRD_PARTY_NOTICES.txt\nREADME.md\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSetupUIInstallFlowAndRunningRetry(t *testing.T) {
	src := makeSetupStage(t)
	target := filepath.Join(t.TempDir(), "LiteWsl")
	sys := &fakeSetupSys{
		pid:       10,
		installed: target,
		procs:     []setup.ProcessEntry{{PID: 99, Name: setup.AppExe}},
	}
	closed := false
	u := NewSetupUI(SetupModeInstall, sys, Version, src, target, "")
	u.Sync = true
	u.OnClose = func() { closed = true }

	tt := ui.NewTesterWith(u.View, 600, 520, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.SetVibrancy(true)
	tt.Frame()

	// Verify translucent Arc glass is active when vibrancy is enabled.
	if got := minAlphaIn(tt.Image(), 40, 60, 560, 460); got >= 255 {
		t.Fatalf("setup window should keep translucent glass with vibrancy, min alpha=%d", got)
	}

	// Clicking Install while LiteWsl.exe is running must surface a friendly error.
	if err := tt.Click(u.tc("Install", "setup")); err != nil {
		t.Fatalf("click install failed: %v", err)
	}
	tt.Frame()
	if u.Stage() != "ready" || !strings.Contains(u.ErrorText(), setup.AppExe) {
		t.Fatalf("expected running-app error, stage=%q err=%q", u.Stage(), u.ErrorText())
	}

	// Once user exits the running app, Retry installs cleanly and Finish launches it.
	sys.procs = nil
	if err := tt.Click(u.t("Retry")); err != nil {
		t.Fatalf("click retry failed: %v", err)
	}
	tt.Frame()
	if u.Stage() != "done" || sys.regDir != target {
		t.Fatalf("expected install done, stage=%q regDir=%q err=%q", u.Stage(), sys.regDir, u.ErrorText())
	}
	if err := tt.Click(u.t("Finish")); err != nil {
		t.Fatalf("click finish failed: %v", err)
	}
	if !closed || sys.launched != filepath.Join(target, setup.AppExe) {
		t.Fatalf("expected close and launch, closed=%v launched=%q", closed, sys.launched)
	}
}

func TestSetupUIUninstallFlow(t *testing.T) {
	target := makeSetupStage(t)
	dataDir := filepath.Join(t.TempDir(), "Lite WSL")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	sys := &fakeSetupSys{pid: 10, installed: target}
	u := NewSetupUI(SetupModeUninstall, sys, Version, "", target, dataDir)
	u.Sync = true

	tt := ui.NewTesterWith(u.View, 600, 520, ui.TesterOptions{Dark: false})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()

	if err := tt.Click("卸载"); err != nil {
		t.Fatalf("click uninstall failed: %v", err)
	}
	tt.Frame()
	if u.Stage() != "done" || !sys.regDeleted {
		t.Fatalf("expected uninstall done, stage=%q regDeleted=%v err=%q", u.Stage(), sys.regDeleted, u.ErrorText())
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("expected target dir removed, err=%v", err)
	}
	if _, err := os.Stat(dataDir); err != nil {
		t.Fatalf("expected user data preserved by default, err=%v", err)
	}
}

func TestExportSetupPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set LITE_WSL_PREVIEW_DIR to export setup UI previews")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	save := func(name string, tt *ui.Tester) {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name string
		mode SetupMode
		dark bool
		lang string
	}{
		{"setup-install-dark-zh.png", SetupModeInstall, true, "zh"},
		{"setup-install-light-zh.png", SetupModeInstall, false, "zh"},
		{"setup-uninstall-dark-zh.png", SetupModeUninstall, true, "zh"},
		{"setup-install-dark-en.png", SetupModeInstall, true, "en"},
	} {
		sys := &fakeSetupSys{pid: 1, installed: `D:\LiteWsl`}
		u := NewSetupUI(tc.mode, sys, Version, t.TempDir(), `D:\LiteWsl`, `C:\Users\Administrator\AppData\Roaming\Lite WSL`)
		u.Lang = tc.lang
		u.ChooseDir = func(string, func(string, error)) {}
		w, h := u.PreferredWindowSize()
		tt := ui.NewTesterWith(u.View, float32(w), float32(h), ui.TesterOptions{Dark: tc.dark})
		tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
		tt.Frame()
		save(tc.name, tt)
	}
}
