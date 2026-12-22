package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
)

func TestWorkbenchActionsAndLayout(t *testing.T) {
	for _, themeID := range append([]string{"dark", "light"}, theme.Classic...) {
		for _, lang := range []string{"zh", "en"} {
			for _, width := range []int{800, 1200} {
				t.Run(fmt.Sprintf("%s-%s-%d", themeID, lang, width), func(t *testing.T) {
					a := previewApp(t)
					a.SetThemeID(themeID)
					a.Lang = lang
					tt := ui.NewTesterWith(a.View, float32(width), 600, ui.TesterOptions{Dark: theme.IsDark(themeID, false)})
					tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
					click(t, tt, "Ubuntu")
					if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
						t.Fatal("发行版工作区不应打开模态框")
					}
					for _, label := range []string{a.t("distro.terminal") + " Ubuntu", a.t("distro.stop") + " Ubuntu", a.t("distro.explorer"), a.t("detail.configuration"), a.t("detail.management")} {
						node, ok := tt.AccessNamed(label)
						if !ok || node.Bounds.W <= 0 || node.Bounds.X < 0 || node.Bounds.Y < 0 || node.Bounds.X+node.Bounds.W > float32(width) || node.Bounds.Y+node.Bounds.H > 600 {
							t.Fatalf("工作区操作不可达: %s %+v", label, node.Bounds)
						}
					}
					if _, ok := tt.AccessNamed(a.t("distro.unregister") + " Ubuntu"); ok {
						t.Fatal("注销入口不应与高频操作并列")
					}
					terminal, _ := tt.AccessNamed(a.t("distro.terminal") + " Ubuntu")
					tok := tokensFor(theme.Resolve(themeID, false), theme.IsDark(themeID, false))
					bg := pixel(t, tt, int(terminal.Bounds.X+4), int(terminal.Bounds.Y+terminal.Bounds.H/2))
					if bg != tok.AccentFill || contrast(tok.OnAccent, bg) < 4.5 {
						t.Fatalf("终端主操作颜色或对比度错误: bg=%+v", bg)
					}
					click(t, tt, a.t("detail.configuration"))
					if !tt.HasText(a.t("wslconf.editFile")) {
						t.Fatalf("工作区配置页未展示全局 .wslconfig 入口")
					}
					click(t, tt, a.t("conf.tabDistro"))
					if !a.ConfLoaded {
						t.Fatal("运行中发行版配置应自动读取")
					}
					save, ok := tt.AccessNamed(a.t("settings.saveConf"))
					if !ok || save.Disabled || save.Bounds.Y+save.Bounds.H > 600 {
						t.Fatalf("自动读取后保存应可用且留在视口: %+v", save)
					}
				})
			}
		}
	}
}

func TestSettingsCategoriesAreSeparate(t *testing.T) {
	a := previewApp(t)
	a.Page = "settings"
	tt := ui.NewTester(a.View, 1200, 840)
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	for _, scene := range []struct {
		label, want, absent string
	}{
		{"常规", "语言", "经典主题"},
		{"外观", "经典主题", "语言"},
		{"外部工具", "终端启动方式", "经典主题"},
	} {
		click(t, tt, scene.label)
		if !tt.HasText(scene.want) || tt.HasText(scene.absent) {
			t.Fatalf("%s 分类未隔离: 缺少 %q 或残留 %q", scene.label, scene.want, scene.absent)
		}
	}
	names := map[string]int{}
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && (node.Name == "外部工具" || node.Name == "工具") {
			names[node.Name]++
		}
	}
	if len(names) > 1 {
		t.Fatalf("同一分类出现多个名称: %v", names)
	}
	click(t, tt, "常规")
	a.OpenSettings()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !tt.Focused("搜索设置…") {
		t.Fatal("设置中 Ctrl+K 未聚焦搜索")
	}
	tt.Type("主题")
	tt.Frame()
	if !tt.HasText("经典主题") {
		t.Fatal("设置搜索未跨分类命中外观")
	}
}

func TestWorkbenchTargetAndConfirmation(t *testing.T) {
	a := previewApp(t)
	fb := a.Backend.(*fakeBackend)
	tt := ui.NewTester(a.View, 1200, 840)
	click(t, tt, "Debian")
	click(t, tt, "终端 Debian")
	if got := fb.callsOf("launch:terminal"); len(got) != 1 || got[0].target != "Debian" {
		t.Fatalf("终端目标错误: %+v", got)
	}
	click(t, tt, "Ubuntu")
	click(t, tt, "停止 Ubuntu")
	if a.Confirm == nil || a.Confirm.Kind != "stop" || a.Confirm.Distro.Name != "Ubuntu" || len(fb.callsOf("lifecycle:stop")) != 0 {
		t.Fatal("停止入口必须先确认正确目标")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.Confirm != nil || !tt.Focused("停止 Ubuntu") {
		t.Fatal("Esc 取消后应恢复停止按钮焦点")
	}
	click(t, tt, "Debian")
	click(t, tt, "管理")
	click(t, tt, "注销")
	if a.Confirm == nil || a.Confirm.Kind != "unregister" || a.Confirm.Distro.Name != "Debian" {
		t.Fatal("更多菜单未打开目标发行版的注销确认")
	}
	click(t, tt, "确认注销")
	if len(fb.callsOf("lifecycle:unregister")) != 0 || a.Confirm == nil {
		t.Fatal("未输入发行版名称就执行了注销")
	}
	click(t, tt, "取消")
	if len(fb.callsOf("lifecycle:")) != 0 {
		t.Fatal("取消后不应执行生命周期操作")
	}
}

func TestWorkbenchNarrowReturnAndSearchShortcuts(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 800, 600)
	// Ctrl+K 打开全局命令栏，Esc 关闭。
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !a.CommandPaletteOpen || !tt.Focused("搜索发行版、页面或命令…") {
		t.Fatal("Ctrl+K 未打开命令栏或未聚焦搜索")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.CommandPaletteOpen {
		t.Fatal("Esc 未关闭命令栏")
	}
	// / 聚焦目录搜索。
	tt.Key(0, ui.KeySlash)
	tt.Frame()
	if !tt.Focused("搜索发行版") {
		t.Fatal("/ 未聚焦目录搜索")
	}
	tt.Type("Deb")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.Focused("搜索发行版") {
		t.Fatal("输入时方向键不应劫持焦点")
	}
	click(t, tt, "Debian")
	if !a.DetailOpen || a.Selected != "Debian" {
		t.Fatal("窄窗点击未进入正确工作区")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.DetailOpen || a.Query != "Deb" || a.Selected != "Debian" {
		t.Fatal("Esc 返回目录不应清空看不见的搜索条件")
	}
	click(t, tt, "Debian")
	click(t, tt, "返回发行版")
	if a.DetailOpen || a.Query != "Deb" || a.Selected != "Debian" || tt.HasText("Ubuntu") {
		t.Fatal("返回目录未保留筛选与选择")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.Query != "" || !tt.HasText("Ubuntu") {
		t.Fatal("Esc 未清空搜索")
	}
	click(t, tt, "Ubuntu")
	click(t, tt, "返回发行版")
	tt.Key(0, ui.KeySlash)
	tt.Frame()
	if !tt.Focused("搜索发行版") {
		t.Fatal("非输入态 / 未聚焦搜索")
	}
}

func TestWorkbenchKeyboardScrollAndFold(t *testing.T) {
	a := benchmarkApp(200)
	tt := ui.NewTester(a.View, 1200, 840)
	click(t, tt, "Ubuntu-Development-000")
	for i := 0; i < 35; i++ {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	if a.Selected != "Ubuntu-Development-035" {
		t.Fatalf("方向键选择错误: %s", a.Selected)
	}
	first, last := a.DistroList.Visible()
	if first == 0 || last-first > 35 {
		t.Fatalf("选择未滚入视口或失去虚拟化: %d..%d", first, last)
	}
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Frame()
	if !a.SidebarCollapsed {
		t.Fatal("Ctrl+B 未折叠目录")
	}
	// Ctrl+K 打开全局命令栏，Esc 关闭后 / 恢复目录并聚焦搜索。
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !a.CommandPaletteOpen {
		t.Fatal("Ctrl+K 未打开命令栏")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Key(0, ui.KeySlash)
	tt.Frame()
	if a.SidebarCollapsed || !tt.Focused("搜索发行版") {
		t.Fatal("搜索快捷键未恢复目录")
	}
}

// 导出同一个 App.View，所有数据均为隔离测试夹具。
func TestExportWorkbench(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("设置 LITE_WSL_PREVIEW_DIR 导出工作台预览")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, themeID := range append([]string{"dark", "light"}, theme.Classic...) {
		for _, lang := range []string{"zh", "en"} {
			for _, scene := range []struct {
				name          string
				width, height int
				tab           int
				workspace     bool
			}{
				{"home", 1200, 840, 0, false}, {"directory", 800, 600, 0, false},
				{"workspace", 800, 600, 0, true}, {"config", 800, 600, 1, true},
			} {
				t.Run(themeID+"-"+lang+"-"+scene.name, func(t *testing.T) {
					a := previewApp(t)
					a.Lang = lang
					a.SetThemeID(themeID)
					a.Distros[0].Path = `D:\WSL\Ubuntu`
					a.Distros[0].ID = "demo-ubuntu"
					a.Select("Ubuntu")
					a.DetailOpen = scene.workspace
					a.DetailTab = scene.tab
					tt := ui.NewTesterWith(a.View, float32(scene.width), float32(scene.height), ui.TesterOptions{Dark: theme.IsDark(themeID, false)})
					tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
					path := filepath.Join(dir, fmt.Sprintf("%s-%s-%s-%dx%d.png", scene.name, themeID, lang, scene.width, scene.height))
					f, err := os.Create(path)
					if err != nil {
						t.Fatal(err)
					}
					defer f.Close()
					if err := png.Encode(f, tt.Image()); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}
