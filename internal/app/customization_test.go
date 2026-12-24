package app

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

func TestCustomAccentAndFontApplyValidateAndPersist(t *testing.T) {
	a := previewApp(t)
	a.SetAccentColor("#2DB7A3")
	if a.Settings.AccentColor != "#2db7a3" || a.AccentDraft != "#2db7a3" {
		t.Fatalf("accent normalize failed: %+v draft=%q", a.Settings, a.AccentDraft)
	}
	a.SetFontFamily("Microsoft YaHei UI")
	if a.Settings.FontFamily != "Microsoft YaHei UI" || a.FontDraft != "Microsoft YaHei UI" {
		t.Fatalf("font not stored: %q", a.Settings.FontFamily)
	}
	v, err := a.Store.Load()
	if err != nil || v.AccentColor != "#2db7a3" || v.FontFamily != "Microsoft YaHei UI" {
		t.Fatalf("custom appearance not persisted: %+v %v", v, err)
	}
	var accent s.Color
	var font string
	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		a.configureDesign()
		accent = design().Accent
		font = c.Theme().Font
	}, 100, 60, ui.TesterOptions{})
	tt.Frame()
	if accent != s.Hex("#2db7a3") {
		t.Fatalf("custom accent not resolved into design tokens: %+v", accent)
	}
	if !strings.HasPrefix(font, "Microsoft YaHei UI, ") || !strings.Contains(font, "Segoe UI") {
		t.Fatalf("custom font stack invalid: %q", font)
	}
	// Invalid input must be rejected without corrupting the applied value.
	a.SetAccentColor("bad")
	if a.SettingsErr == "" || a.Settings.AccentColor != "#2db7a3" {
		t.Fatalf("invalid accent accepted: err=%q accent=%q", a.SettingsErr, a.Settings.AccentColor)
	}
	a.SetFontFamily("Bad,Font")
	if a.SettingsErr == "" || a.Settings.FontFamily != "Microsoft YaHei UI" {
		t.Fatalf("invalid font accepted: err=%q font=%q", a.SettingsErr, a.Settings.FontFamily)
	}
	a.SetAccentColor("")
	a.SetFontFamily("")
	if a.Settings.AccentColor != "" || a.Settings.FontFamily != "" || a.currentUIFont() != uiFont {
		t.Fatalf("reset failed: accent=%q font=%q", a.Settings.AccentColor, a.Settings.FontFamily)
	}
}

func TestArcThemesLayerGlassAndDistinctShells(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		a := previewApp(t)
		a.SetThemeID(name)
		var d designTokens
		var shell, pane s.Color
		tt := ui.NewTesterWith(func() {
			a.configureDesign()
			vibrancy := ui.Current().Vibrancy()
			ui.Effect(func() {
				_ = vibrancy.Get()
				d = design()
				shell = shellChrome(d)
				pane = workspacePaneBg(d)
			})
		}, 100, 60, ui.TesterOptions{Dark: dark})
		tt.Frame()
		// 没有系统材质时壳层与工作区都必须保持不透明，避免不可读；壳层为强调色混合。
		if shell != sidebarSurface(d) || pane != d.WorkspaceBg || shell.A != 255 || pane.A != 255 {
			t.Fatalf("%s 无材质回退错误: shell=%+v pane=%+v", name, shell, pane)
		}
		if shell == d.Shell {
			t.Fatalf("%s 侧栏壳层应混合主题强调色: shell=%+v accent=%+v", name, shell, d.Accent)
		}
		if math.Abs(luminance(d.Shell)-luminance(d.WorkspaceBg)) < 0.004 {
			t.Fatalf("%s 侧栏与工作区色差不足: shell=%+v workspace=%+v", name, d.Shell, d.WorkspaceBg)
		}
		tt.SetVibrancy(true)
		tt.Frame()
		if shell.A == 255 || pane.A == 255 || shell.A >= pane.A {
			t.Fatalf("%s 玻璃层级透明度错误: shell=%+v pane=%+v", name, shell, pane)
		}
		if !dark && shell.A < 150 {
			t.Fatalf("浅色壳层玻璃过透，叠在偏暗桌面上会显灰: shell=%+v", shell)
		}
		if shell.R == pane.R && shell.G == pane.G && shell.B == pane.B {
			t.Fatalf("%s 玻璃下侧栏与工作区颜色应不同: shell=%+v pane=%+v", name, shell, pane)
		}
		if modalGlassBg(d).A == 255 || modalSidebarBg(d).A == 255 {
			t.Fatalf("%s 模态玻璃底色不应完全不透明: modal=%+v side=%+v", name, modalGlassBg(d), modalSidebarBg(d))
		}
		// 主区域是中性半透明玻璃：沿用参考设计的中性表面，不把强调色染进大面积底色。
		if diff := int(pane.R) - int(pane.G); diff < -6 || diff > 6 {
			t.Fatalf("%s 主区域玻璃不应带明显色偏: pane=%+v", name, pane)
		}
		if diff := int(pane.G) - int(pane.B); diff < -6 || diff > 6 {
			t.Fatalf("%s 主区域玻璃不应带明显色偏: pane=%+v", name, pane)
		}
		// 工作区叠加在全窗壳层玻璃（Dark ~0.27 / Light ~0.66）之上：
		// 单层底色 >= 0.40 且与壳层合成后总不透明度 >= 0.55，既通透不发闷又不会穿底。
		paneA := float32(pane.A) / 255
		shellA := float32(shell.A) / 255
		effectiveA := 1 - (1-paneA)*(1-shellA)
		if paneA < 0.40 || effectiveA < 0.55 {
			t.Fatalf("%s 主工作区接近完全透明穿底: pane=%+v shell=%+v effective=%.2f", name, pane, shell, effectiveA)
		}
		sg := settingsGlassBg(d)
		if sg.A >= 255 || sg.A <= pane.A {
			t.Fatalf("%s 设置页作为叠层应比普通工作区更实且仍非完全透明: settings=%+v pane=%+v", name, sg, pane)
		}
		if float32(modalGlassBg(d).A)/255 < 0.82 || float32(modalSidebarBg(d).A)/255 < 0.82 {
			t.Fatalf("%s 模态盖在页面上时过透，下层页面文字会透上来: modal=%+v side=%+v", name, modalGlassBg(d), modalSidebarBg(d))
		}
	}
}

// 系统材质开启时，真正的窗口根元素必须透明，否则主题底色会把 Acrylic 整层盖住。
func TestArcGlassRendersTransparentRootWithVibrancy(t *testing.T) {
	alphaAt := func(img *image.RGBA, x, y int) uint32 {
		_, _, _, a := img.At(x, y).RGBA()
		return a >> 8
	}
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if got := alphaAt(tt.Image(), 8, 500); got != 255 {
		t.Fatalf("无材质时窗口应不透明，alpha=%d", got)
	}
	tt.SetVibrancy(true)
	tt.Frame()
	if got := alphaAt(tt.Image(), 8, 500); got >= 255 {
		t.Fatalf("有材质时根元素仍被不透明底色覆盖，壳层 alpha=%d", got)
	}
}

func TestFontPickerListsInstalledFontsAndApplies(t *testing.T) {
	a, _ := newTestApp(t, &fakeBackend{})
	a.ListFonts = func() []string {
		return []string{"Segoe UI", "Microsoft YaHei UI", "Consolas", "Bad,Font", "consolas"}
	}
	a.Page = "settings"
	a.SettingsTab = 2
	tt := ui.NewTesterWith(a.View, 1400, 1200, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	got := a.fontChoices()
	want := []string{"Consolas", "Microsoft YaHei UI", "Segoe UI"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("installed font choices=%v want=%v", got, want)
	}
	combo, ok := tt.AccessByRole(ui.RoleComboBox, a.t("Interface font"))
	if !ok {
		t.Fatal("找不到字体下拉选择框")
	}
	tt.ClickAt(ui.Point{X: combo.Bounds.X + combo.Bounds.W/2, Y: combo.Bounds.Y + combo.Bounds.H/2})
	tt.Frame()
	if !tt.HasText("Microsoft YaHei UI") {
		t.Fatalf("字体下拉未列出本机字体: %v", tt.Texts())
	}
	opt, ok := tt.AccessByRole(ui.RoleListItem, "Microsoft YaHei UI")
	if !ok {
		t.Fatal("找不到 Microsoft YaHei UI 选项")
	}
	tt.ClickAt(ui.Point{X: opt.Bounds.X + opt.Bounds.W/2, Y: opt.Bounds.Y + opt.Bounds.H/2})
	tt.Frame()
	if a.FontDraft != "Microsoft YaHei UI" {
		t.Fatalf("选择字体未更新草稿: %q", a.FontDraft)
	}
	click(t, tt, a.t("Apply")+" "+a.t("Interface font"))
	tt.Frame()
	if a.Settings.FontFamily != "Microsoft YaHei UI" {
		t.Fatalf("应用字体失败: %q err=%q", a.Settings.FontFamily, a.SettingsErr)
	}
}

func TestSidebarStatusFooterStaysInLowerLeft(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	node, ok := tt.AccessByRole(ui.RoleButton, a.t("Activity"))
	if !ok {
		t.Fatal("找不到任务活动页脚按钮")
	}
	if node.Bounds.X < 0 || node.Bounds.X+node.Bounds.W > sidebarWidth {
		t.Fatalf("任务活动应位于左下侧栏内: %+v", node.Bounds)
	}
	if node.Bounds.Y+node.Bounds.H > 840 || node.Bounds.Y < 760 {
		t.Fatalf("任务活动应贴近窗口左下角: %+v", node.Bounds)
	}
}

func TestAppearanceUIHasAccentAndFont(t *testing.T) {
	a := previewApp(t)
	a.Page = "settings"
	a.SettingsTab = 2
	tt := ui.NewTester(a.View, 1400, 1200)
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	for _, want := range []string{"强调色", "界面字体"} {
		if !tt.HasText(want) {
			t.Fatalf("appearance UI missing %q", want)
		}
	}
	btn, ok := tt.AccessByRole(ui.RoleButton, a.t("Accent %s", "#2db7a3"))
	if !ok {
		t.Fatal("accent preset button missing")
	}
	tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Frame()
	if a.Settings.AccentColor != "#2db7a3" || a.AccentDraft != "#2db7a3" {
		t.Fatalf("accent preset did not apply: %q draft=%q", a.Settings.AccentColor, a.AccentDraft)
	}
}

func TestWSLUpdateActionSubmitsLongTask(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Page = "settings"
	a.SettingsQuery = "升级"
	tt := ui.NewTester(a.View, 1220, 900)
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	click(t, tt, a.t("Check & upgrade"))
	waitTask(t, a, tasks.Succeeded)
	calls := fb.callsOf("updatewsl")
	if len(calls) != 1 {
		t.Fatalf("WSL update backend call count=%d calls=%+v", len(calls), calls)
	}
}

func TestCustomizationPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set LITE_WSL_PREVIEW_DIR to export previews")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	render := func(name string, a *App, w, h int, dark bool) {
		tt := ui.NewTesterWith(a.View, float32(w), float32(h), ui.TesterOptions{Dark: dark})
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
		suffix := map[bool]string{false: "light", true: "dark"}[dark]
		a := previewApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "dark"}[dark])
		a.SetAccentColor("#2DB7A3")
		a.OpenSettings()
		a.SettingsTab = 2
		render("appearance-v03-"+suffix, a, 1220, 900, dark)

		a = previewApp(t)
		a.SetThemeID("dark")
		a.OpenSettings()
		a.SettingsTab = 0
		a.SettingsQuery = "升级"
		render("wsl-update-v03-"+suffix, a, 1220, 800, true)
	}
}
