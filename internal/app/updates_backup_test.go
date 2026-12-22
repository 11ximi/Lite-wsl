package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

type fakeUpdates struct {
	available                              bool
	checked, downloaded, installed, opened int
	automatic, autoInstall                 bool
	installAutomatic                       bool
	page                                   string
	onInstall                              func()
}

func (f *fakeUpdates) Interfaces() (string, string, bool, bool) {
	return Version, "amd64", f.automatic, f.autoInstall
}
func (f *fakeUpdates) SetAutomatic(v bool) error {
	f.automatic = v
	return nil
}
func (f *fakeUpdates) SetAutoInstall(v bool) error {
	f.autoInstall = v
	return nil
}
func (f *fakeUpdates) Check()            { f.checked++ }
func (f *fakeUpdates) Download()         { f.downloaded++ }
func (f *fakeUpdates) OpenPage(p string) { f.opened++; f.page = p }
func (f *fakeUpdates) ResumeAuto()       {}
func (f *fakeUpdates) Install(automatic bool) {
	f.installed++
	f.installAutomatic = automatic
	if f.onInstall != nil {
		f.onInstall()
	}
}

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
	access, ok := tt.AccessNamed("Ubuntu")
	if !ok {
		t.Fatal("找不到 Ubuntu 命令项")
	}
	tt.MoveTo(ui.Point{X: access.Bounds.X + access.Bounds.W/2, Y: access.Bounds.Y + access.Bounds.H/2})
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
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped}, {Name: "Debian", State: wsl.Running}}, exportFile: true}
	a, _ := newTestApp(t, fb)
	a.Select("Ubuntu")
	a.Page = "backup"
	a.SidebarCollapsed = true
	a.BackupTab = 1
	a.ExportPath = filepath.Join(t.TempDir(), "out.tar")
	tt := ui.NewTesterWith(a.View, 1100, 760, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	popup, ok := tt.AccessByRole(ui.RolePopUpButton, "目标发行版")
	if !ok {
		t.Fatal("找不到目标发行版选择器")
	}
	tt.ClickAt(ui.Point{X: popup.Bounds.X + popup.Bounds.W/2, Y: popup.Bounds.Y + popup.Bounds.H/2})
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
	a.SettingsQuery = "更新"
	a.OpenSettings()
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	click(t, tt, "检查更新")
	if updates.checked != 1 {
		t.Fatal("manual check not called")
	}
	if sw, ok := tt.AccessByRole(ui.RoleSwitch, "自动检查更新"); ok {
		tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	} else {
		t.Fatal("找不到自动检查开关")
	}
	tt.Frame()
	if updates.automatic || !a.settingsDirty() {
		t.Fatal("automatic toggle did not make settings dirty")
	}
	if sw, ok := tt.AccessByRole(ui.RoleSwitch, "自动下载、安装并重启"); ok {
		tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	} else {
		t.Fatal("找不到自动安装开关")
	}
	tt.Frame()
	if !updates.autoInstall || !a.settingsDirty() {
		t.Fatal("automatic install toggle was not applied")
	}
	if v, _ := store.Load(); !v.AutoCheckUpdates || v.AutoInstallUpdates {
		t.Fatal("toggle persisted without Save")
	}
	a.SaveSettings()
	a.SettingsBaselineAutomatic = a.autoUpdateEnabled()
	a.SettingsBaselineAutoInstall = a.autoInstallEnabled()
	v, _ := store.Load()
	if v.AutoCheckUpdates || !v.AutoInstallUpdates || a.settingsDirty() {
		t.Fatal("Save did not persist automatic toggles")
	}
	a.Update = UpdateInfo{Available: true, Version: "0.2.3", PageURL: "https://github.com/11ximi/Lite-wsl/releases/tag/v0.2.3"}
	a.invalidate()
	tt.Frame()
	click(t, tt, "打开发行页")
	if updates.opened != 1 {
		t.Fatal("release page not opened")
	}
	a.Update.Kind = "ready"
	a.invalidate()
	tt.Frame()
	click(t, tt, "重启并更新")
	if updates.installed != 1 || updates.installAutomatic {
		t.Fatal("manual install request was wrong")
	}
	if settings.Defaults().AutoCheckUpdates != true || settings.Defaults().AutoInstallUpdates {
		t.Fatal("update defaults changed")
	}
}

func TestUpdateCardKeepsActionsVisibleWithLongReleaseNotes(t *testing.T) {
	for _, size := range [][2]int{{960, 640}, {1220, 800}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
			a, _ := newTestApp(t, fb)
			updates := &fakeUpdates{automatic: true}
			a.Updates = updates
			a.SettingsQuery = a.t("update.title")
			a.OpenSettings()
			long := "# Lite WSL v0.2.4\n\n" + strings.Repeat("这是一段很长的发行说明，绝不应该撑满整个设置卡片。", 120) + "\n\n- 更多条目"
			a.Update = UpdateInfo{Available: true, Version: "0.2.4", Notes: long, PageURL: "https://github.com/11ximi/Lite-wsl/releases/tag/v0.2.4"}
			tt := ui.NewTesterWith(a.View, float32(size[0]), float32(size[1]), ui.TesterOptions{Dark: true})
			tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
			tt.Frame()
			if len(tt.Texts()) > 500 {
				t.Fatal("release notes were not compacted")
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, "下载并安装")
			if !ok {
				t.Fatal("下载并安装按钮不可见")
			}
			if btn.Bounds.Y < 0 || btn.Bounds.Y+btn.Bounds.H > float32(size[1]) || btn.Bounds.X+btn.Bounds.W > float32(size[0]) {
				t.Fatalf("下载按钮超出窗口: %+v", btn.Bounds)
			}
			tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			tt.Frame()
			if updates.downloaded != 1 {
				t.Fatalf("下载按钮点击未触发: %d", updates.downloaded)
			}
			if tt.HasText("这是一段很长的发行说明") || tt.HasText("Lite WSL v0.2.4") {
				t.Fatal("更新卡片不应显示发布详情")
			}
		})
	}
}

func TestWaitingAutomaticUpdateOffersImmediateSilentInstall(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	updates := &fakeUpdates{automatic: true, autoInstall: true}
	a.Updates = updates
	a.SettingsQuery = "更新"
	a.OpenSettings()
	a.Update = UpdateInfo{Available: true, Version: "0.2.4", Kind: "waiting", Auto: true, Stage: "当前有任务运行，完成后将自动安装并重启。"}
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	click(t, tt, "立即重启并更新")
	if updates.installed != 1 || !updates.installAutomatic {
		t.Fatalf("立即安装未请求自动静默安装: %+v", updates)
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
		a = previewApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		if dark {
			a.SetLanguage(1)
		}
		a.Updates = &fakeUpdates{automatic: true}
		a.Update = UpdateInfo{Available: true, Version: "0.4.2", Kind: "downloading",
			Stage: a.t("update.downloadingBytes", "3.0 MiB", "8.0 MiB"), Downloaded: 3 << 20, Total: 8 << 20}
		a.SettingsQuery = "更新"
		a.OpenSettings()
		render(fmt.Sprintf("settings-update-downloading-%s", map[bool]string{false: "light", true: "dark"}[dark]), a, dark)
		a = previewApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		if dark {
			a.SetLanguage(1)
		}
		a.Updates = &fakeUpdates{automatic: true}
		a.OpenSettings()
		render(fmt.Sprintf("settings-general-%s", map[bool]string{false: "light", true: "dark"}[dark]), a, dark)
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
		tt := ui.NewTesterWith(a.View, float32(width), 720, ui.TesterOptions{Dark: true})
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

func TestSettingsBottomFootersShareBaseline(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Updates = &fakeUpdates{automatic: true}
	a.OpenSettings()
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	left, ok := tt.AccessNamed(a.t("settings.versionTag"))
	if !ok {
		t.Fatal("找不到设置版本页脚")
	}
	right, ok := tt.AccessNamed(a.t("settings.savedStatus"))
	if !ok {
		t.Fatal("找不到设置保存状态")
	}
	lc := left.Bounds.Y + left.Bounds.H/2
	rc := right.Bounds.Y + right.Bounds.H/2
	if diff := lc - rc; diff < -1 || diff > 1 {
		t.Fatalf("设置底部左右页脚未对齐: left=%+v center=%.1f right=%+v center=%.1f", left.Bounds, lc, right.Bounds, rc)
	}
}

func TestUpdateSettingsShowsCheckingAndUpToDateStatus(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	updates := &fakeUpdates{automatic: true}
	a.Updates = updates
	a.OpenSettings()
	a.Update = UpdateInfo{Checking: true}
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if !tt.HasText("正在检查更新") {
		t.Fatal("missing checking status")
	}
	btn, ok := tt.AccessByRole(ui.RoleButton, "检查更新")
	if !ok || !btn.Disabled {
		t.Fatalf("check button should be disabled while checking: %+v", btn)
	}
	a.Update = UpdateInfo{Checked: true, UpToDate: true}
	a.invalidate()
	tt.Frame()
	statusText := fmt.Sprintf("已是最新版本（当前 %s）", Version)
	if !tt.HasText(statusText) {
		t.Fatalf("missing up-to-date status: %s", texts(tt))
	}
	// 「已是最新」小字内联在版本检查行中间，与「检查更新」按钮同排，无需向下滚动。
	status, ok := tt.AccessNamed(statusText)
	btn, btnOK := tt.AccessByRole(ui.RoleButton, "检查更新")
	if !ok || !btnOK {
		t.Fatalf("找不到内联状态或检查按钮: status=%v btn=%v", ok, btnOK)
	}
	if d := (status.Bounds.Y + status.Bounds.H/2) - (btn.Bounds.Y + btn.Bounds.H/2); d < -14 || d > 14 {
		t.Fatalf("已是最新状态未与检查按钮同排: status=%+v btn=%+v", status.Bounds, btn.Bounds)
	}
	if status.Bounds.X+status.Bounds.W > btn.Bounds.X+1 {
		t.Fatalf("已是最新状态越过了检查按钮: status=%+v btn=%+v", status.Bounds, btn.Bounds)
	}
}
