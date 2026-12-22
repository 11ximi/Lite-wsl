package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/theme"
)

func pixel(t *testing.T, tt *ui.Tester, x, y int) style.Color {
	t.Helper()
	r, g, b, _ := tt.Image().RGBAAt(x, y).RGBA()
	return style.RGB(uint8(r>>8), uint8(g>>8), uint8(b>>8))
}

func TestArcDarkDefaultAndSystemFollowsAppearance(t *testing.T) {
	a := previewApp(t)
	if a.Settings.Theme != theme.Default || theme.Default != "dark" {
		t.Fatalf("首次启动默认主题错误: %q", a.Settings.Theme)
	}
	darkShell := sidebarSurface(tokensFor(theme.Dark, true))
	lightShell := sidebarSurface(tokensFor(theme.Light, false))
	// 固定主题不受系统浅色影响。
	light := ui.NewTester(a.View, 1200, 840)
	if got := pixel(t, light, 5, 5); got != darkShell {
		t.Fatalf("Arc Dark 侧栏颜色错误: %#v want=%#v", got, darkShell)
	}
	// system 跟随 tester 的深浅外观。
	a.Settings.Theme = "system"
	a.ThemeIdx = themeIndex("system")
	lightSys := ui.NewTester(a.View, 1200, 840)
	if got := pixel(t, lightSys, 5, 5); got != lightShell {
		t.Fatalf("system 浅色侧栏错误: %#v want=%#v", got, lightShell)
	}
	darkSys := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	if got := pixel(t, darkSys, 5, 5); got != darkShell {
		t.Fatalf("system 深色侧栏错误: %#v want=%#v", got, darkShell)
	}
	// 固定浅色即使系统为深色也保持 Arc Light。
	a.Settings.Theme = "light"
	a.ThemeIdx = themeIndex("light")
	fixedLight := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	if got := pixel(t, fixedLight, 5, 5); got != lightShell {
		t.Fatalf("Arc Light 侧栏颜色错误: %#v want=%#v", got, lightShell)
	}
}

func TestThemeSwitchPersistsAndReloads(t *testing.T) {
	a := previewApp(t)
	a.SetThemeID("light")
	if a.Settings.Theme != "light" || a.ThemeIdx != themeIndex("light") {
		t.Fatalf("切换未生效: %+v", a.ThemeIdx)
	}
	b, err := os.ReadFile(a.Store.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(string(b), `"theme": "light"`) {
		t.Fatalf("设置文件未持久化主题: %s", b)
	}
	got, err := settings.NewStore(filepathDir(a.Store.Path)).Load()
	if err != nil || got.Theme != "light" {
		t.Fatalf("重新读取主题失败: %+v %v", got, err)
	}
}

func TestInvalidThemeFallsBackToDefault(t *testing.T) {
	a := previewApp(t)
	if err := os.WriteFile(a.Store.Path, []byte(`{"language":"zh","theme":"sunset-84","pollSeconds":5}`), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := settings.NewStore(filepathDir(a.Store.Path)).Load()
	if err != nil {
		t.Fatalf("未知主题不应让整份设置失效: %v", err)
	}
	if v.Theme != theme.Default {
		t.Fatalf("非法主题应回退默认: %q", v.Theme)
	}
	a.SetThemeID("not-a-theme")
	if a.Settings.Theme != theme.Default || a.ThemeIdx != themeIndex(theme.Default) {
		t.Fatalf("运行期非法主题未回退: %q idx=%d", a.Settings.Theme, a.ThemeIdx)
	}
	// 旧版本的第三方主题 ID 同样回退 Arc Dark，而不是让设置失效。
	for _, old := range []string{"one-dark-pro", "nord", "dracula", "opaque-glass"} {
		a.SetThemeID(old)
		if a.Settings.Theme != theme.Default {
			t.Fatalf("旧主题 %q 未回退默认: %q", old, a.Settings.Theme)
		}
	}
}

func TestCoreUsageColorFollowsPercentage(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light, theme.Dark} {
		d := tokensFor(th, th.Appearance == "dark")
		steps := []float32{0, 0.25, 0.5, 0.75, 1}
		colors := make([]style.Color, len(steps))
		for i, ratio := range steps {
			colors[i] = usageColor(d, ratio)
			if i > 0 && colors[i] == colors[i-1] {
				t.Fatalf("%s 占用 %.2f 的颜色未随百分比变化: %+v", th.ID, ratio, colors)
			}
		}
		if colors[2] != d.Warning {
			t.Fatalf("%s 50%% 应为警告黄: got=%+v want=%+v", th.ID, colors[2], d.Warning)
		}
		if colors[4] != d.Danger {
			t.Fatalf("%s 100%% 应为危险红: got=%+v want=%+v", th.ID, colors[4], d.Danger)
		}
	}
}

func TestThemeContrast(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light, theme.Dark} {
		d := tokensFor(th, th.Appearance == "dark")
		for name, pair := range map[string][2]style.Color{
			"text/page": {d.Text, d.Canvas}, "muted/page": {d.Muted, d.Canvas},
			"muted/surface": {d.Muted, d.Surface}, "success/page": {d.Success, d.Canvas},
			"warning/page": {d.Warning, d.Canvas}, "danger/page": {d.Danger, d.Canvas},
			"text/surface": {d.Text, d.Surface},
			// 侧栏、顶栏与页脚文字画在混合壳层上，同样需满足 4.5:1。
			"text3/sidebar": {d.Text3, shellBaseFor(d.Shell, d.Accent, d.Dark)},
			"text2/sidebar": {d.Text2, shellBaseFor(d.Shell, d.Accent, d.Dark)},
		} {
			if r := contrast(pair[0], pair[1]); r < 4.5 {
				t.Fatalf("%s %s 对比度 %.2f < 4.5", th.ID, name, r)
			}
		}
		if r := contrast(d.OnAccent, d.AccentFill); r < 4.5 {
			t.Fatalf("%s 主按钮文字对比度 %.2f < 4.5", th.ID, r)
		}
		if r := contrast(d.OnDanger, d.Danger); r < 4.5 {
			t.Fatalf("%s 危险按钮文字对比度 %.2f < 4.5", th.ID, r)
		}
		if d.Dark && luminance(d.HoverSurface) <= luminance(d.Surface) {
			t.Fatalf("%s 深色 Surface 悬停不应变暗: surface=%+v hover=%+v", th.ID, d.Surface, d.HoverSurface)
		}
		if d.Dark && luminance(d.Panel) <= luminance(d.Canvas) {
			t.Fatalf("%s 详情面板应略亮于画布: canvas=%+v panel=%+v", th.ID, d.Canvas, d.Panel)
		}
		if d.DangerHover == d.Accent || d.DangerHover == d.AccentPressed || d.DangerHover == d.Danger {
			t.Fatalf("%s 危险按钮悬停色错误: %+v", th.ID, d.DangerHover)
		}
	}
}

// 外观页只保留跟随系统/浅色/深色与强调色、界面字体；不再展示第三方终端配色主题。
func TestAppearanceModesWithoutClassicThemePicker(t *testing.T) {
	a := previewApp(t)
	a.Page = "settings"
	a.SettingsTab = 2
	tt := ui.NewTester(a.View, 1440, 1280)
	tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
	tt.Frame()
	for _, want := range []string{a.t("theme.system"), a.t("theme.light"), a.t("theme.dark"), a.t("settings.accent"), a.t("settings.font")} {
		if !tt.HasText(want) {
			t.Fatalf("外观页缺少 %q", want)
		}
	}
	for _, gone := range []string{"Arc Dark", "One Dark Pro", "Nord", "Opaque Glass", "Catppuccin", "经典主题"} {
		if tt.HasText(gone) {
			t.Fatalf("外观页不应再展示第三方主题/经典主题区: %q", gone)
		}
	}
	before := pixel(t, tt, 5, 5)
	click(t, tt, a.t("theme.light"))
	tt.Frame()
	if a.Settings.Theme != "light" {
		t.Fatalf("点击浅色未切换: %q", a.Settings.Theme)
	}
	after := pixel(t, tt, 5, 5)
	if after == before {
		t.Fatalf("切换模式后实际渲染未变化 before=%+v after=%+v", before, after)
	}
	if b, _ := os.ReadFile(a.Store.Path); !contains(string(b), `"theme": "light"`) {
		t.Fatal("切换后未立即持久化")
	}
}

func TestAppearanceModeFitsNarrowWindow(t *testing.T) {
	a := previewApp(t)
	a.Page = "settings"
	a.SettingsTab = 2
	tt := ui.NewTester(a.View, 800, 600)
	tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
	tt.Frame()
	for _, name := range []string{"system", "light", "dark"} {
		node, ok := tt.AccessByRole(ui.RoleButton, a.t("theme."+name))
		if !ok {
			t.Fatalf("窄窗缺少模式按钮 %q", name)
		}
		if node.Bounds.X < 0 || node.Bounds.X+node.Bounds.W > 800 {
			t.Fatalf("窄窗模式按钮横向溢出: %s %+v", name, node.Bounds)
		}
	}
	click(t, tt, a.t("theme.light"))
	if a.Settings.Theme != "light" {
		t.Fatalf("窄窗点击未切换: %q", a.Settings.Theme)
	}
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }
func filepathDir(p string) string { return filepath.Dir(p) }
