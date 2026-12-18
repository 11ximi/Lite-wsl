package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

type fakeUpdates struct {
	available                              bool
	checked, downloaded, installed, opened int
	automatic                              bool
	page                                   string
	onInstall                              func()
}

func (f *fakeUpdates) Interfaces() (string, string, bool) { return Version, "amd64", f.automatic }
func (f *fakeUpdates) SetAutomatic(v bool) error {
	if v != f.automatic {
		f.automatic = v
	}
	return nil
}
func (f *fakeUpdates) Check() {
	f.checked++
	if f.available {
		aPlaceholder := 0
		_ = aPlaceholder
	}
}
func (f *fakeUpdates) Download() { f.downloaded++ }
func (f *fakeUpdates) Install() {
	f.installed++
	if f.onInstall != nil {
		f.onInstall()
	}
}
func (f *fakeUpdates) OpenPage(p string) { f.opened++; f.page = p }

func TestCommandPaletteStartsOnSelectionAndPointerDoesNotSnapBack(t *testing.T) {
	a := previewApp(t)
	a.Select("Debian")
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	items := a.buildPaletteItems()
	if len(items) < 2 || items[a.CommandIndex].label != "Debian" {
		t.Fatalf("打开时高亮未跟随当前发行版: idx=%d items=%+v", a.CommandIndex, items)
	}
	access, ok := tt.Access("Ubuntu")
	if !ok {
		t.Fatal("找不到 Ubuntu 命令项")
	}
	tt.Move(access.Bounds.X+access.Bounds.W/2, access.Bounds.Y+access.Bounds.H/2)
	tt.Frame()
	if items[a.CommandIndex].label != "Ubuntu" {
		t.Fatalf("悬停未更新高亮: %s", items[a.CommandIndex].label)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.Selected != "Ubuntu" {
		t.Fatalf("执行了错误条目: %s", a.Selected)
	}
}

func TestCommandPaletteArrowRevealsSelection(t *testing.T) {
	a := previewApp(t)
	for i := 0; i < 40; i++ {
		a.Distros = append(a.Distros, wsl.Distro{Name: fmt.Sprintf("extra-%02d", i)})
	}
	a.Select("extra-39")
	tt := ui.NewTesterWith(a.View, 960, 640, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	items := a.buildPaletteItems()
	if a.CommandIndex < 0 || a.CommandIndex >= len(items) {
		t.Fatal(a.CommandIndex)
	}
}

func TestBackupChooseIndependentDistroAndStyledTabs(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped}, {Name: "Debian", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Select("Ubuntu")
	a.Page = "backup"
	a.SidebarCollapsed = true
	a.BackupTab = 1
	a.ExportPath = `D:\Backups\out.tar`
	tt := ui.NewTesterWith(a.View, 1100, 760, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	popup, ok := tt.AccessByRole(ui.RolePopUpButton, "目标发行版")
	if !ok {
		t.Fatal("找不到目标发行版选择器")
	}
	tt.ClickAt(popup.Bounds.X+popup.Bounds.W/2, popup.Bounds.Y+popup.Bounds.H/2)
	tt.Frame()
	if a.BackupTab != 1 {
		t.Fatal(a.BackupTab)
	}
	click(t, tt, "Debian")
	tt.Frame()
	if a.BackupTarget == "" {
		t.Fatal("未记录页面选择的目标")
	}
	click(t, tt, "导出 tar")
	waitTask(t, a, tasks.Succeeded)
	calls := fb.callsOf("export")
	if len(calls) != 1 || calls[0].target != "Debian" {
		t.Fatalf("导出对象错误: %+v", calls)
	}
	// Sidebar changes must not redirect an explicit backup target.
	a.Select("Ubuntu")
	if d, ok := a.backupDistro(); !ok || d.Name != "Debian" {
		t.Fatalf("页面目标被侧栏覆盖: %+v", d)
	}
	// A missing target disables export rather than falling back to another distro.
	fb.distros = fb.distros[:1]
	a.Distros = a.Distros[:1]
	if a.backupTargetAvailable() {
		t.Fatal("失效目标不应回退")
	}
}

func TestUpdateSettingsTogglePersistsOnlyOnSaveAndActions(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, store := newTestApp(t, fb)
	updates := &fakeUpdates{automatic: true}
	a.Updates = updates
	a.OpenSettings()
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	click(t, tt, "检查更新")
	if updates.checked != 1 {
		t.Fatal("manual check not called")
	}
	if sw, ok := tt.AccessByRole(ui.RoleSwitch, "自动检查更新"); ok {
		tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	} else {
		t.Fatal("找不到自动检查开关")
	}
	tt.Frame()
	if updates.automatic || !a.settingsDirty() {
		t.Fatal("automatic toggle did not make settings dirty")
	}
	if v, _ := store.Load(); !v.AutoCheckUpdates {
		t.Fatal("toggle persisted without Save")
	}
	a.SaveSettings()
	a.SettingsBaselineAutomatic = a.autoUpdateEnabled()
	v, _ := store.Load()
	if v.AutoCheckUpdates || a.settingsDirty() {
		t.Fatal("Save did not persist automatic toggle")
	}
	a.Update = UpdateInfo{Available: true, Version: "0.2.3", PageURL: "https://github.com/11ximi/Lite-wsl/releases/tag/v0.2.3"}
	a.invalidate()
	tt.Frame()
	click(t, tt, "打开发行页")
	if updates.opened != 1 {
		t.Fatal("release page not opened")
	}
	a.Update.Kind = "ready"
	tt.Frame()
	click(t, tt, "退出并安装")
	if updates.installed != 1 {
		t.Fatal("install not requested")
	}
	if settings.Defaults().AutoCheckUpdates != true {
		t.Fatal("default changed")
	}
}

func TestUpdateAndBackupPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set LITE_WSL_PREVIEW_DIR to export previews")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	render := func(name string, a *App, dark bool) {
		tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: dark})
		tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
		tt.Frame()
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for _, dark := range []bool{false, true} {
		a := previewApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		a.Page = "backup"
		a.SidebarCollapsed = true
		a.BackupTab = 1
		a.BackupTarget = identity(a.Distros[1])
		render(fmt.Sprintf("backup-export-%s", map[bool]string{false: "light", true: "dark"}[dark]), a, dark)
		a = previewApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		if dark {
			a.SetLanguage(1)
		}
		a.Updates = &fakeUpdates{automatic: true}
		a.Update = UpdateInfo{Available: true, Version: "0.2.3", Notes: "- 新增自动更新\n- 修复搜索高亮与发行版选择", PageURL: "https://github.com/11ximi/Lite-wsl/releases/tag/v0.2.3"}
		a.SettingsQuery = "更新"
		a.OpenSettings()
		render(fmt.Sprintf("settings-update-%s", map[bool]string{false: "light", true: "dark"}[dark]), a, dark)
	}
}

func TestAvailableUpdateIsDiscoverableFromTitleBarAndPalette(t *testing.T) {
	a := previewApp(t)
	a.Updates = &fakeUpdates{automatic: true}
	a.Update = UpdateInfo{Available: true, Version: "0.2.3"}
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "发现新版本 0.2.3"); !ok {
		t.Fatal("可用更新未显示在标题栏")
	}
	click(t, tt, "发现新版本 0.2.3")
	tt.Frame()
	if !a.SettingsOpen || a.SettingsQuery == "" || !tt.HasText("发现新版本 0.2.3") {
		t.Fatalf("更新入口未打开更新设置: %+v", a.Update)
	}
	click(t, tt, "关闭")
	a.SettingsOpen = false
	a.OpenCommandPalette()
	tt.Frame()
	found := false
	for _, item := range a.buildPaletteItems() {
		if item.id == "act:update" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("命令栏缺少更新入口")
	}
}

func TestUpdateEntryFitsTitleBarAtMinimumWidth(t *testing.T) {
	for _, width := range []int{800, 960, 1220} {
		a := previewApp(t)
		a.Lang = "en"
		a.Updates = &fakeUpdates{automatic: true}
		a.Update = UpdateInfo{Available: true, Version: "0.2.3"}
		tt := ui.NewTesterWith(a.View, width, 720, ui.TesterOptions{Dark: true})
		tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
		tt.Frame()
		nativeLeft := float32(width) - 138
		var buttons []ui.AccessInfo
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleButton && node.Bounds.Y < applicationTitleBarHeight {
				if node.Bounds.X+node.Bounds.W > nativeLeft+0.5 {
					t.Fatalf("width=%d: %s enters native buttons %+v", width, node.Name, node.Bounds)
				}
				buttons = append(buttons, node)
			}
		}
		for i := 1; i < len(buttons); i++ {
			if buttons[i].Bounds.X < buttons[i-1].Bounds.X+buttons[i-1].Bounds.W-0.5 {
				t.Fatalf("width=%d: titlebar controls overlap: %+v / %+v", width, buttons[i-1], buttons[i])
			}
		}
	}
}
