package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/setup"
	"lite-wsl/internal/wsl"
)

// 安装向导的开机自启与静默启动开关必须传入安装引擎，并在升级时沿用现有状态。
func TestSetupUIAutostartOptionsReachInstall(t *testing.T) {
	toggle := func(tt *ui.Tester, u *SetupUI, label string) {
		t.Helper()
		sw, ok := tt.AccessByRole(ui.RoleSwitch, label)
		if !ok {
			t.Fatalf("缺少开关 %q: %s", label, texts(tt))
		}
		tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
		tt.Frame()
	}
	run := func(t *testing.T, existing, existingSilent bool, want, wantSilent bool) {
		t.Helper()
		src := makeSetupStage(t)
		target := filepath.Join(t.TempDir(), "LiteWsl")
		sys := &fakeSetupSys{pid: 10, installed: target, startupEnabled: existing, startupSilent: existingSilent}
		u := NewSetupUI(SetupModeInstall, sys, Version, src, target, "")
		u.Sync = true
		tt := ui.NewTesterWith(u.View, 600, 520, ui.TesterOptions{Dark: true})
		tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
		tt.SetVibrancy(true)
		tt.Frame()
		if u.LaunchAtStartup != existing || u.StartMinimized != existingSilent {
			t.Fatalf("升级初始自启状态错误: got %v/%v want %v/%v", u.LaunchAtStartup, u.StartMinimized, existing, existingSilent)
		}
		if existing != want {
			toggle(tt, u, u.t("Launch at startup"))
		}
		if existingSilent != wantSilent {
			toggle(tt, u, u.t("Start minimized"))
		}
		if err := tt.Click(u.tc("Install", "setup")); err != nil {
			t.Fatalf("click install failed: %v", err)
		}
		tt.Frame()
		if u.Stage() != "done" {
			t.Fatalf("install not done: stage=%q err=%q", u.Stage(), u.ErrorText())
		}
		if sys.startupEnabled != want || sys.startupSilent != wantSilent || sys.startupDir != target {
			t.Fatalf("autostart not passed through: enabled=%v silent=%v dir=%q", sys.startupEnabled, sys.startupSilent, sys.startupDir)
		}
	}
	t.Run("fresh-opt-in", func(t *testing.T) { run(t, false, false, true, true) })
	t.Run("upgrade-preserves", func(t *testing.T) { run(t, true, true, true, true) })
}

// 设置页的开机自启与静默启动走保存流程：持久化到 settings.json 并写入系统。
func TestSettingsAutostartPersistsAndApplies(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, store := newTestApp(t, fb)
	var appliedEnabled, appliedSilent bool
	calls := 0
	a.StartupApply = func(enabled, silent bool) error {
		calls++
		appliedEnabled, appliedSilent = enabled, silent
		return nil
	}
	a.OpenSettings()
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	// 未开启开机自启时，「静默启动」开关应处于禁用状态且点击无效。
	if sw, ok := tt.AccessByRole(ui.RoleSwitch, a.t("Start minimized")); !ok || !sw.Disabled {
		t.Fatalf("未开启开机自启时静默启动应禁用: ok=%v sw=%+v", ok, sw)
	}
	for _, name := range []string{a.t("Launch at startup"), a.t("Start minimized")} {
		sw, ok := tt.AccessByRole(ui.RoleSwitch, name)
		if !ok {
			t.Fatalf("缺少开关 %q: %s", name, texts(tt))
		}
		if sw.Disabled {
			t.Fatalf("开关 %q 不应被禁用: %+v", name, sw)
		}
		tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
		tt.Frame()
	}
	if !a.Settings.LaunchAtStartup || !a.Settings.StartMinimized || !a.settingsDirty() {
		t.Fatalf("开关未写入草稿或未标记未保存: %+v", a.Settings)
	}
	if v, _ := store.Load(); v.LaunchAtStartup || v.StartMinimized {
		t.Fatal("未保存前不应写入 settings.json")
	}
	if err := tt.Click(a.t("Save settings")); err != nil {
		t.Fatalf("click save failed: %v", err)
	}
	tt.Frame()
	if calls != 1 || !appliedEnabled || !appliedSilent {
		t.Fatalf("保存时未应用系统自启: calls=%d enabled=%v silent=%v err=%q", calls, appliedEnabled, appliedSilent, a.SettingsErr)
	}
	v, _ := store.Load()
	if !v.LaunchAtStartup || !v.StartMinimized {
		t.Fatalf("保存未持久化自启设置: %+v", v)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(store.Path), "settings.json")); err != nil {
		t.Fatal(err)
	}
	// 关闭并重新保存应再次同步为关闭状态。
	a.Settings.LaunchAtStartup = false
	a.SaveSettings()
	if calls != 2 || appliedEnabled {
		t.Fatalf("关闭自启未同步系统: calls=%d enabled=%v", calls, appliedEnabled)
	}
}

var _ = setup.AppName
