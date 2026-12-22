package app

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

func previewApp(t *testing.T) *App {
	t.Helper()
	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "Ubuntu", State: wsl.Running, Version: 2, Default: true},
		{Name: "Debian", State: wsl.Stopped, Version: 2},
		{Name: "Ubuntu-Work", State: wsl.Running, Version: 2},
	}}
	a, _ := newTestApp(t, fb)
	// 预览只注入测试夹具，应用正式运行不生成这些数据。
	a.Resources = map[string]wsl.Resources{
		"Ubuntu":      {Memory: "MemTotal:  8388608 kB\nMemAvailable:  6291456 kB", Disk: "Filesystem Size Used Avail Use% Mounted on\n/dev/sdc 256G 18G 238G 8% /", Load: "0.12 0.08 0.04 1/120 2048"},
		"Ubuntu-Work": {Memory: "MemTotal:  8388608 kB\nMemAvailable:  6291456 kB", Disk: "Filesystem Size Used Avail Use% Mounted on\n/dev/sdd 128G 12G 116G 10% /", Load: "0.04 0.06 0.02 1/96 1024"},
	}
	a.RebuildResourceLabels()
	return a
}

// TestExportPreviews 使用应用同一个 View 渲染，只有显式指定目录才写预览产物。
func TestExportPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("设置 LITE_WSL_PREVIEW_DIR 可导出真实 View PNG")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, scene := range []struct {
		name, page, themeID string
		width, height       float32
	}{
		{"distros-one-dark-pro", "distros", "one-dark-pro", 1440, 1000},
		{"distros-catppuccin-mocha", "distros", "catppuccin-mocha", 1440, 1000},
		{"distros-nord", "distros", "nord", 1440, 1000},
		{"distros-gruvbox-dark", "distros", "gruvbox-dark", 1440, 1000},
		{"distros-tokyo-night", "distros", "tokyo-night", 1440, 1000},
		{"distros-dracula", "distros", "dracula", 1440, 1000},
		{"distros-light", "distros", "light", 1440, 1000},
		{"settings-one-dark-pro", "settings", "one-dark-pro", 1440, 1180},
		{"settings-global", "settings", "one-dark-pro", 1440, 1180},
		{"settings-light", "settings", "light", 1440, 1180},
		{"distros-narrow", "distros", "one-dark-pro", 1000, 900},
		{"backup-light", "backup", "light", 1440, 1000},
		{"install-dark", "install", "one-dark-pro", 1440, 1000},
		{"actions-light", "actions", "light", 1440, 1000},
		{"confirm-dark", "distros", "one-dark-pro", 1440, 1000},
	} {
		t.Run(scene.name, func(t *testing.T) {
			a := previewApp(t)
			a.SetThemeID(scene.themeID)
			a.Page = scene.page
			if scene.page == "distros" && scene.name != "confirm-dark" {
				a.Select("Ubuntu")
				a.DetailOpen = true
			}
			if scene.name == "settings-global" {
				doc, e := config.Parse([]byte("[wsl2]\nmemory=8GB\nprocessors=4\nswap=2GB\nnetworkingMode=nat\n"))
				if e != nil {
					t.Fatal(e)
				}
				a.WSLConfig = doc
				a.WSLConfigText = string(doc.Bytes())
				a.SettingsTab = 1
			}
			if scene.name == "install-dark" {
				a.Online = []wsl.Online{{Name: "Ubuntu-24.04", Description: "Ubuntu 24.04 LTS"}, {Name: "Debian", Description: "Debian GNU/Linux"}}
			}
			if scene.name == "confirm-dark" {
				a.AskLifecycle("unregister", a.Distros[1])
			}
			tt := ui.NewTesterWith(a.View, float32(scene.width), float32(scene.height), ui.TesterOptions{Dark: theme.IsDark(scene.themeID, false)})
			tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
			if !tt.HasText("Lite WSL") {
				t.Fatal("应用未渲染")
			}
			f, err := os.Create(filepath.Join(dir, scene.name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err = png.Encode(f, tt.Image()); err != nil {
				f.Close()
				t.Fatal(err)
			}
			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestResourceNoteVisible(t *testing.T) {
	a := previewApp(t)
	a.ResourceNote = "资源采样超时"
	tt := ui.NewTester(a.View, 1280, 1000)
	if !tt.HasText("资源采样超时") {
		t.Fatal("资源查询失败原因未显示")
	}
}

func TestFilterEmptyAndDetailsAreSeparate(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 1280, 1000)
	if tt.HasText("读取 wsl.conf") {
		t.Fatal("配置编辑器不应出现在默认卡片中")
	}
	click(t, tt, "已停止")
	if tt.HasText("Ubuntu") || !tt.HasText("Debian") {
		t.Fatal("停止筛选失效")
	}
	click(t, tt, "搜索发行版")
	tt.Type("不存在的名称")
	if !tt.HasText("没有匹配的发行版") {
		t.Fatal("缺少搜索空态")
	}
	click(t, tt, "清除筛选")
	if !tt.HasText("Ubuntu") {
		t.Fatal("清除筛选失效")
	}
	click(t, tt, "Debian")
	click(t, tt, "配置")
	if !tt.HasText("直接编辑文件") {
		t.Fatal("工作区配置页缺少 .wslconfig 入口")
	}
	click(t, tt, "发行版配置 (wsl.conf)")
	if !tt.HasText("读取 wsl.conf") {
		t.Fatal("工作区配置页缺少 wsl.conf 入口")
	}
	click(t, tt, "资源监视")
	if tt.HasText("读取 wsl.conf") {
		t.Fatal("切回资源监视后不应显示配置编辑器")
	}
}

func TestConfirmationBlocksBackgroundAndRestoresFocus(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 1280, 1000)
	click(t, tt, "关闭 WSL")
	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); !ok {
		t.Fatal("确认应为原生无障碍对话框")
	}
	// 确认期间不允许从背景直接触发新操作。
	if err := tt.Click("停止 Ubuntu"); err == nil {
		t.Fatal("确认框未阻隔背景")
	}
	click(t, tt, "取消")
	if a.Confirm != nil {
		t.Fatal("确认未取消")
	}
	if !tt.Focused("关闭 WSL") {
		t.Fatal("取消后焦点未回到触发控件")
	}
}

func TestPrimaryActionsAndThemeSwitch(t *testing.T) {
	a := previewApp(t)
	fb := a.Backend.(*fakeBackend)
	tt := ui.NewTester(a.View, 1280, 1000)
	click(t, tt, "终端 Ubuntu")
	if got := fb.callsOf("launch:terminal"); len(got) != 1 || got[0].target != "Ubuntu" {
		t.Fatalf("终端目标错误: %+v", got)
	}
	click(t, tt, "设置")
	click(t, tt, "外观")
	before := tt.Image().RGBAAt(0, 0)
	click(t, tt, "浅色")
	if a.Settings.Theme != "light" {
		t.Fatal("浅色主题选项未生效")
	}
	if lightPx := tt.Image().RGBAAt(0, 0); lightPx == before {
		t.Fatal("实际渲染未切换浅色")
	}
	click(t, tt, "深色")
	if a.Settings.Theme != "dark" {
		t.Fatal("深色主题选项未生效")
	}
	click(t, tt, "常规")
	click(t, tt, "English")
	if !tt.HasText("General") || !tt.HasText("Appearance") {
		t.Fatal("设置页面没有即时切换英文")
	}
	// 悬浮设置弹窗打开期间应阻隔背景；关闭后返回发行版页。
	click(t, tt, "Close")
	if a.SettingsOpen {
		t.Fatal("设置弹窗未关闭")
	}
	click(t, tt, "Distributions")
	click(t, tt, "Import / Export")
	if a.Page != "backup" || a.BackupTab != 0 {
		t.Fatal("侧栏导入入口未接线")
	}
	click(t, tt, "Distributions")
	click(t, tt, "Online install")
	if a.Page != "install" {
		t.Fatal("侧栏安装入口未接线")
	}
}

func TestNarrowWindowKeepsPrimaryActionsReachable(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 800, 900)
	click(t, tt, "Ubuntu")
	click(t, tt, "终端 Ubuntu")
	click(t, tt, "配置")
	click(t, tt, "发行版配置 (wsl.conf)")
	if !a.ConfLoaded || !tt.HasText("重新读取") {
		t.Fatal("窄窗详情未自动读取配置")
	}
	click(t, tt, "返回发行版")
}

func TestFilterKeepsSelectionValid(t *testing.T) {
	a := previewApp(t)
	a.Select("Ubuntu")
	a.DetailOpen = true
	a.FilterIdx = 2 // 仅已停止
	indices := a.filteredDistros()
	if len(indices) == 0 {
		t.Fatal("测试夹具无停止态")
	}
	// 模拟筛选前选中行在筛选后已越界：旧实现会保留 Selected，详情仍显示 Ubuntu。
	a.ListIndex = len(indices) + 2
	selected := a.Distros[indices[0]].Name
	tt := ui.NewTester(a.View, 1200, 840)
	tt.Frame()
	if a.Selected != selected {
		t.Fatalf("筛选后选择仍为 %q，但第一行是 %q", a.Selected, selected)
	}
	if !a.DetailOpen {
		t.Fatal("宽窗筛选后应保留详情面板")
	}
	if a.Selected == "Ubuntu" {
		t.Fatal("详情不应继续展示已被筛选隐藏的发行版")
	}
}

func TestEmptyFilterClosesStaleDetail(t *testing.T) {
	a := previewApp(t)
	a.Select("Ubuntu")
	a.DetailOpen = true
	a.Query = "不存在的名称"
	tt := ui.NewTester(a.View, 1200, 840)
	tt.Frame()
	if a.Selected != "" || a.DetailOpen || a.ListIndex != -1 {
		t.Fatalf("空筛选后仍保留选择: selected=%q detail=%v index=%d", a.Selected, a.DetailOpen, a.ListIndex)
	}
}

func TestNarrowWindowDefaultsToListAndHasBackButton(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 800, 600)
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	if a.DetailOpen {
		t.Fatal("窄窗 <1100 启动不应自动打开详情")
	}
	if !tt.HasText("Ubuntu") || !tt.HasText("Debian") {
		t.Fatal("窄窗启动应直接显示发行版目录")
	}
	// 窄窗默认目录，品牌入口和工作区返回入口清晰可达。
	nav, ok := tt.AccessByRole(ui.RoleButton, "发行版")
	if !ok {
		t.Fatal("未找到控制顶栏发行版入口")
	}
	if nav.Bounds.X < 0 || nav.Bounds.X+nav.Bounds.W > 800 {
		t.Fatalf("控制顶栏品牌入口越界: %+v", nav.Bounds)
	}
	click(t, tt, "Ubuntu")
	if !a.DetailOpen {
		t.Fatal("点击详情未打开")
	}
	closeBtn, ok := tt.AccessNamed("返回发行版")
	if !ok {
		t.Fatal("工作区缺少返回目录入口")
	}
	if closeBtn.Bounds.X+closeBtn.Bounds.W > 800 || closeBtn.Bounds.Y < 0 {
		t.Fatalf("详情关闭按钮越界: %+v", closeBtn.Bounds)
	}
	click(t, tt, "返回发行版")
	if a.DetailOpen {
		t.Fatal("点击关闭未关闭详情")
	}
	if !tt.HasText("Debian") {
		t.Fatal("返回后未恢复发行版目录")
	}
}

func TestDangerConfirmButtonStaysDangerOnHover(t *testing.T) {
	a := previewApp(t)
	a.SetThemeID("one-dark-pro")
	a.AskLifecycle("unregister", a.Distros[1])
	tt := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
	btn, ok := tt.AccessNamed("确认注销")
	if !ok {
		t.Fatal("未找到危险确认按钮")
	}
	tObj, _ := theme.Lookup("one-dark-pro")
	tok := tokensFor(tObj, true)
	sampleX := int(btn.Bounds.X + 4)
	sampleY := int(btn.Bounds.Y + btn.Bounds.H/2)
	normal := pixel(t, tt, sampleX, sampleY)
	if normal != tok.Danger {
		t.Fatalf("危险确认按钮默认颜色错误: got=%+v want=%+v", normal, tok.Danger)
	}
	tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Frame()
	hovered := pixel(t, tt, sampleX, sampleY)
	if hovered != tok.DangerHover {
		t.Fatalf("危险确认按钮悬停颜色错误: got=%+v want=%+v (accent=%+v)", hovered, tok.DangerHover, tok.Accent)
	}
	if hovered == tok.Accent || hovered == tok.AccentPressed {
		t.Fatalf("危险确认按钮悬停不应变蓝: %+v", hovered)
	}
}

func TestSettingsSaveButtonOnlyWhenDirty(t *testing.T) {
	for _, size := range [][2]int{{800, 600}, {1200, 840}} {
		a := previewApp(t)
		a.Page = "settings"
		tt := ui.NewTesterWith(a.View, float32(size[0]), float32(size[1]), ui.TesterOptions{Dark: true})
		tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
		if tt.HasText("保存设置") {
			t.Fatalf("%dx%d 干净状态不应显示保存操作", size[0], size[1])
		}
		a.SettingsPoll = "12"
		a.invalidate()
		tt.Frame()
		save, ok := tt.AccessNamed("保存设置")
		if !ok || !tt.HasText("有未保存的修改") || !tt.HasText("还原") {
			t.Fatalf("%dx%d 修改后缺少保存或还原", size[0], size[1])
		}
		if save.Bounds.Y < 0 || save.Bounds.Y+save.Bounds.H > float32(size[1]) {
			t.Fatalf("%dx%d 保存按钮滚出视口: %+v", size[0], size[1], save.Bounds)
		}
		click(t, tt, "还原")
		if a.SettingsPoll == "12" || tt.HasText("保存设置") {
			t.Fatalf("%dx%d 还原未回到干净状态", size[0], size[1])
		}
	}
}

func TestSearchClearButtonResetsQuery(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 1200, 840)
	click(t, tt, "搜索发行版")
	tt.Type("Deb")
	tt.Frame()
	if tt.HasText("Ubuntu") || !tt.HasText("Debian") {
		t.Fatal("搜索过滤未生效")
	}
	click(t, tt, "清空搜索")
	if a.Query != "" || !tt.HasText("Ubuntu") {
		t.Fatal("清空搜索按钮未恢复完整列表")
	}
}

// TestExportPreviewsV3 导出 P0–P2 重构后的真实 ui.View 预览集到 LITE_WSL_PREVIEW_DIR。
func TestExportPreviewsV3(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("设置 LITE_WSL_PREVIEW_DIR 可导出 V3 真实 View PNG")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	save := func(t *testing.T, name string, a *App, w, h int, dark bool) {
		t.Helper()
		tt := ui.NewTesterWith(a.View, float32(w), float32(h), ui.TesterOptions{Dark: dark})
		tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	richApp := func(t *testing.T) *App {
		t.Helper()
		fb := &fakeBackend{distros: []wsl.Distro{
			{Name: "Ubuntu", ID: "{6a19b5e4-2c1b-4c6e-9e3d-11aa22bb33cc}", Path: `D:\WSL\Ubuntu`, State: wsl.Running, Version: 2, Default: true},
			{Name: "Debian", ID: "{9f02a4b1-71d2-4d30-a118-44cc55dd66ee}", Path: `D:\WSL\Debian`, State: wsl.Stopped, Version: 2},
			{Name: "Ubuntu-Work", ID: "{3c87e2d9-8b4f-4a12-b55c-77ee88ff9900}", Path: `D:\WSL\Ubuntu-Work`, State: wsl.Running, Version: 2},
			{Name: "ArchLinux", State: wsl.Stopped, Version: 2},
		}}
		a, _ := newTestApp(t, fb)
		a.Backend = advancedFake{fb}
		a.Resources = map[string]wsl.Resources{
			"Ubuntu":      {Memory: "MemTotal:  8388608 kB\nMemAvailable:  5242880 kB", Disk: "Filesystem Size Used Avail Use% Mounted on\n/dev/sdc 256G 64G 192G 25% /", Load: "0.24 0.18 0.12 1/120 2048"},
			"Ubuntu-Work": {Memory: "MemTotal:  8388608 kB\nMemAvailable:  6291456 kB", Disk: "Filesystem Size Used Avail Use% Mounted on\n/dev/sdd 128G 18G 110G 14% /", Load: "0.06 0.08 0.05 1/96 1024"},
		}
		a.RebuildResourceLabels()
		return a
	}

	// 1. 六套经典主题各一张主页（含详情）与设置页（含主题选择）
	for _, id := range theme.Classic {
		t.Run("home-"+id, func(t *testing.T) {
			a := richApp(t)
			a.SetThemeID(id)
			a.Select("Ubuntu")
			a.DetailOpen = true
			save(t, "theme-"+id+"-home-1200x840", a, 1200, 840, true)
		})
		t.Run("settings-"+id, func(t *testing.T) {
			a := richApp(t)
			a.SetThemeID(id)
			a.Page = "settings"
			save(t, "theme-"+id+"-settings-1200x840", a, 1200, 840, true)
		})
	}

	// 2. one-dark-pro 800x600 窄窗（默认列表 + 居中 rail）与窄窗详情（含返回按钮）
	t.Run("one-dark-pro-narrow-list", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("one-dark-pro")
		save(t, "one-dark-pro-narrow-800x600", a, 800, 600, true)
	})
	t.Run("one-dark-pro-narrow-detail", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("one-dark-pro")
		a.Select("Ubuntu")
		a.DetailOpen = true
		save(t, "one-dark-pro-narrow-detail-800x600", a, 800, 600, true)
	})

	// 3. 危险确认、空态、任务态、设置未保存窄窗与浅色参考
	t.Run("danger-confirm", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("one-dark-pro")
		a.AskLifecycle("unregister", a.Distros[1])
		save(t, "state-danger-confirm-1200x840", a, 1200, 840, true)
	})
	t.Run("empty-state", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("one-dark-pro")
		a.Distros = nil
		save(t, "state-empty-1200x840", a, 1200, 840, true)
	})
	t.Run("task-running", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("one-dark-pro")
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		_, _ = a.Tasks.Submit(ctx, "preview-v3", "import", "导入 Ubuntu-Dev", func(ctx context.Context, stage func(string)) error {
			stage("正在导入 rootfs.tar（模拟任务）")
			<-ctx.Done()
			return ctx.Err()
		})
		waitTask(t, a, tasks.Running)
		a.Page = "activity"
		save(t, "state-task-running-1200x840", a, 1200, 840, true)
	})
	t.Run("settings-dirty-narrow", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("one-dark-pro")
		a.Page = "settings"
		a.ensureSettingsBaseline()
		a.SettingsPoll = "15"
		save(t, "state-settings-dirty-800x600", a, 800, 600, true)
	})
	t.Run("light-home", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("light")
		a.Select("Ubuntu")
		a.DetailOpen = true
		save(t, "theme-light-home-1200x840", a, 1200, 840, false)
	})
	t.Run("detail-management", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("one-dark-pro")
		a.Select("Ubuntu")
		a.DetailOpen = true
		a.DetailTab = 2
		save(t, "state-detail-management-1200x840", a, 1200, 840, true)
	})
	t.Run("detail-config", func(t *testing.T) {
		a := richApp(t)
		a.SetThemeID("one-dark-pro")
		a.Select("Ubuntu")
		a.DetailOpen = true
		a.DetailTab = 1
		a.doReadConf(a.Distros[0])
		save(t, "state-detail-config-1200x840", a, 1200, 840, true)
	})
}
