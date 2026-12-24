package app

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

// minAlphaIn 返回区域内最小 alpha（0–255）：只要页面某处透出玻璃，最小值就会小于 255。
func minAlphaIn(img *image.RGBA, x0, y0, x1, y1 int) uint32 {
	b := img.Bounds()
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	minA := uint32(255)
	for y := y0; y < y1; y += 3 {
		for x := x0; x < x1; x += 3 {
			_, _, _, a := img.At(x, y).RGBA()
			if v := a >> 8; v < minA {
				minA = v
			}
		}
	}
	return minA
}

// 所有页面与主题在系统材质开启时都不能铺满不透明底色把玻璃盖住；
// 关闭材质时必须完整回退不透明，避免 Linux/Win10 变得不可读。
func TestAllPagesKeepGlassWithVibrancy(t *testing.T) {
	pages := []string{"distros", "settings", "install", "backup", "actions", "activity"}
	themes := []string{"dark", "light"}
	for _, th := range themes {
		for _, page := range pages {
			t.Run(th+"/"+page, func(t *testing.T) {
				fb := &fakeBackend{distros: []wsl.Distro{
					{Name: "archlinux", State: wsl.Running, Version: 2, Default: true},
					{Name: "Ubuntu", State: wsl.Stopped, Version: 2},
				}}
				a, _ := newTestApp(t, fb)
				a.SetThemeID(th)
				a.Page = page
				dark := th == "dark"
				tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: dark})
				tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
				tt.Frame()
				if got := minAlphaIn(tt.Image(), 250, 60, 1190, 780); got != 255 {
					t.Fatalf("无材质时应完全不透明，最小 alpha=%d", got)
				}
				tt.SetVibrancy(true)
				tt.Frame()
				got := minAlphaIn(tt.Image(), 250, 60, 1190, 780)
				if got >= 255 {
					t.Fatalf("页面 %s 主题 %s 没有玻璃效果: 最小 alpha=%d", page, th, got)
				}
				// 中性玻璃调薄后工作区与页内玻璃最薄处约 0.39；仍须明显遮盖，不能接近穿底。
				if got < 96 {
					t.Fatalf("页面 %s 主题 %s 玻璃接近完全透明穿底: 最小 alpha=%d", page, th, got)
				}
			})
		}
	}
}

// 标题栏、侧栏与工作区之间的间隙必须由壳层强调色玻璃填充，不能露出完全透明的材质“缝”。
func TestNoRawTransparentSeamsAroundWorkspace(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "archlinux", State: wsl.Running, Version: 2, Default: true}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.SetVibrancy(true)
	tt.Frame()
	img := tt.Image()
	for _, p := range [][2]int{{232, 400}, {600, 38}, {600, 797}} {
		_, _, _, al := img.At(p[0], p[1]).RGBA()
		alpha := al >> 8
		if alpha == 0 {
			t.Fatalf("位置 %v 是完全透明的原生缝隙，直接露出了材质层", p)
		}
		if alpha >= 255 {
			t.Fatalf("位置 %v 应为半透明强调色玻璃，alpha=%d", p, alpha)
		}
	}
}

// 所有居中悬浮模态都必须使用统一玻璃材质（panelGlassMaterial -> glass.Glass）与半透明底色，
// 防止以后新增模态时又退回不透明纯色面板。
func TestEveryDialogUsesGlassMaterial(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		src := string(data)
		for offset := 0; ; {
			idx := strings.Index(src[offset:], "ui.DialogBase(")
			if idx < 0 {
				break
			}
			start := offset + idx
			count++
			end := min(len(src), start+1400)
			block := src[start:end]
			hasGlass := strings.Contains(block, "Material(panelGlassMaterial(")
			hasTint := strings.Contains(block, "modalGlassBg(") || strings.Contains(block, "settingsGlassBg(")
			if !hasGlass || !hasTint {
				t.Errorf("%s: DialogBase 回调必须同时使用 panelGlassMaterial 与半透明玻璃底色", name)
			}
			offset = start + len("ui.DialogBase(")
		}
	}
	if count < 7 {
		t.Fatalf("DialogBase 数量异常: %d", count)
	}
}

// 验证 Windows 10 / 低版本 Windows 11 着色器玻璃兜底、透明模式、不透明模式与无障碍降级。
func TestGlassWin10FallbackAndMaterialModes(t *testing.T) {
	oldAvail, oldFallback := windowMaterialAvailable, glassFallback
	t.Cleanup(func() {
		windowMaterialAvailable, glassFallback = oldAvail, oldFallback
	})
	windowMaterialAvailable, glassFallback = true, true

	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "Ubuntu", State: wsl.Running, Version: 2, Default: true},
	}}

	// 1. Win10 / Win11 21H2（vibrancy=false）下，Glass 模式应走着色器玻璃兜底，与 Opaque 明显不同。
	aGlass, _ := newTestApp(t, fb)
	aGlass.Settings.WindowMaterial = "glass"
	tg := ui.NewTesterWith(aGlass.View, 1220, 800, ui.TesterOptions{Dark: true})
	tg.Frame()
	glassShellPx := tg.Image().RGBAAt(120, 400)

	aOpaque, _ := newTestApp(t, fb)
	aOpaque.Settings.WindowMaterial = "opaque"
	to := ui.NewTesterWith(aOpaque.View, 1220, 800, ui.TesterOptions{Dark: true})
	to.Frame()
	opaqueShellPx := to.Image().RGBAAt(120, 400)
	if glassShellPx == opaqueShellPx {
		t.Fatalf("Win10 glass fallback shell matches opaque pixel: %v", glassShellPx)
	}
	if glassShellPx.A != 255 || opaqueShellPx.A != 255 {
		t.Fatalf("Win10 fallback should cover window completely: glass=%v opaque=%v", glassShellPx, opaqueShellPx)
	}

	// 2. Transparent 模式：外壳半透，工作区保持不透明（保证可读性）。
	aTrans, _ := newTestApp(t, fb)
	aTrans.Settings.WindowMaterial = "transparent"
	tr := ui.NewTesterWith(aTrans.View, 1220, 800, ui.TesterOptions{Dark: true})
	tr.Frame()
	if got := tr.Image().RGBAAt(120, 400).A; got >= 255 {
		t.Fatalf("transparent mode shell should be translucent, alpha=%d", got)
	}
	if got := minAlphaIn(tr.Image(), 300, 120, 1150, 740); got != 255 {
		t.Fatalf("transparent mode workspace should stay opaque for legibility, minAlpha=%d", got)
	}

	// 3. Opaque 模式与 ReduceTransparency 均完全回退不透明。
	aGlass.Settings.WindowMaterial = "glass"
	tr2 := ui.NewTesterWith(aGlass.View, 1220, 800, ui.TesterOptions{Dark: true})
	tr2.SetVibrancy(true)
	tr2.SetPreferences(ui.Preferences{ReduceTransparency: true})
	tr2.Frame()
	if got := minAlphaIn(tr2.Image(), 20, 40, 1180, 780); got != 255 {
		t.Fatalf("ReduceTransparency should force opaque surfaces, minAlpha=%d", got)
	}
}

// 拖动设置模态中的「材质不透明度」滑杆不得触发 viewRoot 或外观区重建，
// 确保滑杆可连续拖动且设置模态不闪退、主窗壳层透明度实时跟随变化。
func TestMaterialOpacitySliderDragKeepsSettingsModalMounted(t *testing.T) {
	oldAvail := windowMaterialAvailable
	t.Cleanup(func() { windowMaterialAvailable = oldAvail })
	windowMaterialAvailable = true

	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "archlinux", State: wsl.Running, Version: 2, Default: true},
	}}
	a, _ := newTestApp(t, fb)
	a.Settings.WindowMaterial = "glass"
	a.Settings.MaterialOpacity = 0.72
	a.OpenSettings()
	a.SettingsTab = 2

	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetVibrancy(true)
	tt.Frame()

	slider, ok := tt.AccessByRole(ui.RoleSlider, "调整材质不透明度")
	if !ok {
		t.Fatalf("material opacity slider missing: %v", tt.Texts())
	}
	beforeAlpha := tt.Image().RGBAAt(120, 400).A
	start := ui.Point{X: slider.Bounds.X + slider.Bounds.W*0.5, Y: slider.Bounds.Center().Y}
	end := ui.Point{X: slider.Bounds.X + slider.Bounds.W*0.92, Y: slider.Bounds.Center().Y}
	tt.Drag(start, end)
	tt.Frame()

	if !a.SettingsOpen {
		t.Fatal("dragging opacity slider closed settings modal")
	}
	if a.Settings.MaterialOpacity <= 0.80 {
		t.Fatalf("dragging opacity slider right did not increase opacity: %.2f", a.Settings.MaterialOpacity)
	}
	if _, ok := tt.AccessByRole(ui.RoleSlider, "调整材质不透明度"); !ok {
		t.Fatal("opacity slider disappeared after drag")
	}
	afterAlpha := tt.Image().RGBAAt(120, 400).A
	if afterAlpha <= beforeAlpha {
		t.Fatalf("shell alpha did not increase with opacity drag: before=%d after=%d", beforeAlpha, afterAlpha)
	}
}

func avgAlphaIn(img *image.RGBA, x0, y0, x1, y1 int) float64 {
	b := img.Bounds()
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	var sum float64
	var n int
	for y := y0; y < y1; y += 3 {
		for x := x0; x < x1; x += 3 {
			sum += float64(img.RGBAAt(x, y).A) / 255.0
			n++
		}
	}
	if n == 0 {
		return 1
	}
	return sum / float64(n)
}

// 全面校验设置弹窗内所有即时生效控件（主题模式、强调色、窗口材质、材质不透明度滑杆含搜索态、语言切换）
// 均不会销毁重建 DialogBase、不会闪回主页，并验证底栏任务活动入口点击即切页。
func TestSettingsModalControlsNeverUnmountOrBounce(t *testing.T) {
	oldAvail := windowMaterialAvailable
	t.Cleanup(func() { windowMaterialAvailable = oldAvail })
	windowMaterialAvailable = true

	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "archlinux", State: wsl.Running, Version: 2, Default: true},
	}}
	a, _ := newTestApp(t, fb)
	a.Settings.WindowMaterial = "glass"
	a.Settings.MaterialOpacity = 0.72
	a.OpenSettings()
	a.SettingsTab = 2

	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.SetVibrancy(true)
	tt.Frame()

	assertModalAlive := func(step string) {
		t.Helper()
		if !a.SettingsOpen {
			t.Fatalf("%s: SettingsOpen became false", step)
		}
		if _, ok := tt.AccessNamed("关闭"); !ok {
			if _, okEn := tt.AccessNamed("Close"); !okEn {
				t.Fatalf("%s: settings modal unmounted or missing close button; texts=%v", step, tt.Texts())
			}
		}
		// 如果 DialogBase 被销毁重建，modalTransition 会让第 1 帧进入 opacity=0 动画，中心像素 alpha 会掉到低透明度。
		// 保持挂载时设置弹窗面板本身始终稳定可见（alpha >= 180）。
		if got := tt.Image().RGBAAt(610, 400).A; got < 180 {
			t.Fatalf("%s: settings modal flashed/remounted (center alpha=%d)", step, got)
		}
	}

	// 1. 切换浅色 / 深色主题
	lightBtn, ok := tt.AccessNamed("浅色")
	if !ok {
		t.Fatalf("light mode button missing: %v", tt.Texts())
	}
	tt.ClickAt(lightBtn.Bounds.Center())
	tt.Frame()
	if a.Settings.Theme != "light" {
		t.Fatalf("theme = %q, want light", a.Settings.Theme)
	}
	assertModalAlive("switch to light")

	darkBtn, ok := tt.AccessNamed("深色")
	if !ok {
		t.Fatalf("dark mode button missing: %v", tt.Texts())
	}
	tt.ClickAt(darkBtn.Bounds.Center())
	tt.Frame()
	if a.Settings.Theme != "dark" {
		t.Fatalf("theme = %q, want dark", a.Settings.Theme)
	}
	assertModalAlive("switch to dark")

	// 2. 切换窗口材质（透明 -> 不透明 -> 玻璃）
	for _, tc := range []struct {
		label string
		want  string
	}{
		{"透明", "transparent"},
		{"不透明", "opaque"},
		{"玻璃", "glass"},
	} {
		btn, ok := tt.AccessNamed(tc.label)
		if !ok {
			t.Fatalf("material button %q missing: %v", tc.label, tt.Texts())
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Frame()
		if a.Settings.WindowMaterial != tc.want {
			t.Fatalf("WindowMaterial = %q, want %q", a.Settings.WindowMaterial, tc.want)
		}
		assertModalAlive("material " + tc.want)
	}

	// 3. 搜索态拖动材质不透明度滑杆（回归检查：搜索过滤打开时也不得重建滑杆）
	a.SettingsQuery = "材质"
	a.invalidate()
	tt.Frame()
	slider, ok := tt.AccessByRole(ui.RoleSlider, "调整材质不透明度")
	if !ok {
		t.Fatalf("material opacity slider missing under search: %v", tt.Texts())
	}
	tt.Drag(
		ui.Point{X: slider.Bounds.X + slider.Bounds.W*0.5, Y: slider.Bounds.Center().Y},
		ui.Point{X: slider.Bounds.X + slider.Bounds.W*0.9, Y: slider.Bounds.Center().Y},
	)
	tt.Frame()
	if a.Settings.MaterialOpacity <= 0.80 {
		t.Fatalf("search-mode slider drag did not update opacity: %.2f", a.Settings.MaterialOpacity)
	}
	assertModalAlive("search-mode slider drag")
	a.SettingsQuery = ""
	a.invalidate()
	tt.Frame()

	// 4. 切换语言（中文 -> English -> 简体中文）
	genBtn, ok := tt.AccessNamed("常规")
	if !ok {
		t.Fatalf("general category missing: %v", tt.Texts())
	}
	tt.ClickAt(genBtn.Bounds.Center())
	tt.Frame()

	enBtn, ok := tt.AccessNamed("English")
	if !ok {
		t.Fatalf("English language button missing: %v", tt.Texts())
	}
	tt.ClickAt(enBtn.Bounds.Center())
	tt.Frame()
	if a.Lang != "en" {
		t.Fatalf("Lang = %q, want en", a.Lang)
	}
	assertModalAlive("switch to English")

	zhBtn, ok := tt.AccessNamed("中文")
	if !ok {
		t.Fatalf("Chinese language button missing: %v", tt.Texts())
	}
	tt.ClickAt(zhBtn.Bounds.Center())
	tt.Frame()
	if a.Lang != "zh" {
		t.Fatalf("Lang = %q, want zh", a.Lang)
	}
	assertModalAlive("switch back to zh-CN")

	// 5. 关闭弹窗并验证侧栏左下角「任务活动」点击即刻导航
	a.CloseSettings()
	a.invalidate()
	tt.Frame()
	actBtn, ok := tt.AccessNamed("任务活动")
	if !ok {
		t.Fatalf("activity button missing: %v", tt.Texts())
	}
	tt.ClickAt(actBtn.Bounds.Center())
	tt.Frame()
	if a.Page != "activity" {
		t.Fatalf("clicking Activity did not navigate immediately: Page=%q", a.Page)
	}
}

// 像素级通透度巡检：确保主页面资源监视卡片、卡片悬停态、顶栏搜索胶囊悬停态、
// 停止状态横幅与配置页底栏在玻璃模式下均保持半透明，不再退回实心遮挡块。
func TestAllPagesGlassAlphaAudit(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "archlinux", State: wsl.Running, Version: 2, Default: true},
		{Name: "Ubuntu", State: wsl.Stopped, Version: 2},
	}}
	a, _ := newTestApp(t, fb)
	a.SetThemeID("dark")
	a.Settings.WindowMaterial = "glass"
	a.Settings.MaterialOpacity = 0.72

	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.SetVibrancy(true)
	tt.Frame()

	img := tt.Image()
	if sideAvg := avgAlphaIn(img, 12, 48, 220, 740); sideAvg > 0.34 {
		t.Fatalf("dark glass sidebar too opaque: avgA=%.3f (want <= 0.34)", sideAvg)
	}
	if mainAvg := avgAlphaIn(img, 248, 56, 1196, 770); mainAvg > 0.68 {
		t.Fatalf("dark glass distros workspace/cards too opaque: avgA=%.3f (want <= 0.68)", mainAvg)
	}

	// 悬停在侧栏底部的「导入 / 导出」按钮上时，悬停态必须保持半透明白雾，不得盖出实心深色块。
	importBtn, ok := tt.AccessNamed("导入 / 导出")
	if !ok {
		t.Fatalf("sidebar Import / Export button missing: %v", tt.Texts())
	}
	tt.MoveTo(importBtn.Bounds.Center())
	tt.Frame()
	if alpha := tt.Image().RGBAAt(int(importBtn.Bounds.X+importBtn.Bounds.W-12), int(importBtn.Bounds.Center().Y)).A; alpha >= 255 {
		t.Fatalf("hovered sidebar Import / Export turned 100%% opaque (alpha=%d)", alpha)
	}

	// 悬停在 CPU 监控卡片上时，卡片底色仍须保持半透明玻璃，不得闪出 100% 实心悬停色。
	cpuCard, ok := tt.AccessNamed("CPU")
	if !ok {
		t.Fatalf("CPU monitor card missing: %v", tt.Texts())
	}
	tt.MoveTo(cpuCard.Bounds.Center())
	tt.Frame()
	hoverPt := cpuCard.Bounds
	if alpha := tt.Image().RGBAAt(int(hoverPt.X+hoverPt.W-18), int(hoverPt.Y+hoverPt.H-18)).A; alpha >= 255 {
		t.Fatalf("hovered CPU card turned 100%% opaque (alpha=%d)", alpha)
	}

	// 悬停在顶栏命令搜索胶囊上时，胶囊仍须保持半透明。
	cmdPill, ok := tt.AccessNamed("命令栏")
	if !ok {
		t.Fatalf("titlebar command pill missing: %v", tt.Texts())
	}
	tt.MoveTo(cmdPill.Bounds.Center())
	tt.Frame()
	if alpha := tt.Image().RGBAAt(int(cmdPill.Bounds.X+10), int(cmdPill.Bounds.Y+4)).A; alpha >= 255 {
		t.Fatalf("hovered titlebar command pill turned 100%% opaque (alpha=%d)", alpha)
	}

	// 切到已停止发行版，确认停止提示横幅半透明。
	a.Select("Ubuntu")
	a.invalidate()
	tt.Frame()
	if got := avgAlphaIn(tt.Image(), 260, 145, 1170, 210); got >= 0.98 {
		t.Fatalf("stopped distro banner turned opaque: avgA=%.3f", got)
	}

	// 切到配置子页，确认底部保存栏保持半透明。
	a.Select("archlinux")
	a.DetailTab = 1
	a.ConfigSubTab = 0
	a.invalidate()
	tt.Frame()
	if got := tt.Image().RGBAAt(300, 776).A; got >= 255 {
		t.Fatalf("config sticky bar turned 100%% opaque (alpha=%d)", got)
	}
}
