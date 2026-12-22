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

func TestOneDarkProIsDefaultAndSystemFollowsAppearance(t *testing.T) {
	a := previewApp(t)
	if a.Settings.Theme != theme.Default || theme.Default != "dark" {
		t.Fatalf("首次启动默认主题错误: %q", a.Settings.Theme)
	}
	darkShell := sidebarSurface(tokensFor(theme.Dark, true))
	lightShell := sidebarSurface(tokensFor(theme.Light, false))
	// 固定主题不受系统浅色影响。
	light := ui.NewTester(a.View, 1200, 840)
	if got := pixel(t, light, 5, 5); got != darkShell {
		t.Fatalf("Tern Dark 侧栏颜色错误: %#v want=%#v", got, darkShell)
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
	// 切回固定主题后仍按主题，而不是按 tester 的深色标记。
	a.Settings.Theme = "nord"
	a.ThemeIdx = themeIndex("nord")
	nordTh, _ := theme.Lookup("nord")
	nordShell := sidebarSurface(tokensFor(nordTh, true))
	nord := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	if got := pixel(t, nord, 5, 5); got != nordShell {
		t.Fatalf("nord 侧栏错误: %#v want=%#v", got, nordShell)
	}
}

func TestThemeSwitchPersistsAndReloads(t *testing.T) {
	a := previewApp(t)
	a.SetThemeID("dracula")
	if a.Settings.Theme != "dracula" || a.ThemeIdx != themeIndex("dracula") {
		t.Fatalf("切换未生效: %+v", a.ThemeIdx)
	}
	b, err := os.ReadFile(a.Store.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(string(b), `"theme": "dracula"`) {
		t.Fatalf("设置文件未持久化主题: %s", b)
	}
	got, err := settings.NewStore(filepathDir(a.Store.Path)).Load()
	if err != nil || got.Theme != "dracula" {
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
}

func TestCoreUsageColorFollowsPercentage(t *testing.T) {
	for _, th := range append(append(append([]theme.Theme{}, theme.Light, theme.Dark), theme.Themes...), theme.Extra...) {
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

func TestClassicThemeContrast(t *testing.T) {
	for _, th := range append(append(append([]theme.Theme{}, theme.Light, theme.Dark), theme.Themes...), theme.Extra...) {
		d := tokensFor(th, th.Appearance == "dark")
		for name, pair := range map[string][2]style.Color{
			"text/page": {d.Text, d.Canvas}, "muted/page": {d.Muted, d.Canvas},
			"muted/surface": {d.Muted, d.Surface}, "success/page": {d.Success, d.Canvas},
			"warning/page": {d.Warning, d.Canvas}, "danger/page": {d.Danger, d.Canvas},
			"text/surface": {d.Text, d.Surface},
			// 侧栏、顶栏与页脚文字画在强调色壳层上，同样需满足 4.5:1。
			"text3/sidebar": {d.Text3, shellBaseFor(d.Shell, d.Accent, d.Dark, d.Opaque)},
			"text2/sidebar": {d.Text2, shellBaseFor(d.Shell, d.Accent, d.Dark, d.Opaque)},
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

func TestThemePickerShowsSixCardsAndSwitches(t *testing.T) {
	a := previewApp(t)
	a.Page = "settings"
	a.SettingsTab = 2
	tt := ui.NewTester(a.View, 1440, 1280)
	tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
	for _, th := range theme.Themes {
		if !tt.HasText(th.Name) {
			t.Fatalf("设置页缺少主题卡片 %q", th.Name)
		}
	}
	// 外观分段条仅出现一次“深色”按钮，6 张经典主题卡片不应重复“深色”徽标。
	darkBadges := 0
	for _, node := range tt.AccessAll() {
		if node.Name == "深色" && node.Role != ui.RoleButton {
			darkBadges++
		}
	}
	if darkBadges > 1 {
		t.Fatalf("“深色”文本节点出现 %d 次，主题卡不应重复深色标签", darkBadges)
	}
	if tt.HasText("dark-catppuccin") || tt.HasText("Tokyo Night Storm") {
		t.Fatal("不应保留已作废的 84 套主题")
	}
	before := pixel(t, tt, 5, 5)
	click(t, tt, "Nord")
	tt.Frame()
	if a.Settings.Theme != "nord" {
		t.Fatalf("点击 Nord 未切换: %q", a.Settings.Theme)
	}
	after := pixel(t, tt, 5, 5)
	if after == before {
		t.Fatalf("切换主题后实际渲染未变化 before=%+v after=%+v", before, after)
	}
	if b, _ := os.ReadFile(a.Store.Path); !contains(string(b), `"theme": "nord"`) {
		t.Fatal("切换后未立即持久化")
	}
}

func TestThemePickerFitsNarrowWindow(t *testing.T) {
	a := previewApp(t)
	a.Page = "settings"
	a.SettingsTab = 2
	tt := ui.NewTester(a.View, 800, 600)
	tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
	for _, th := range theme.Themes {
		n, ok := tt.AccessNamed(th.Name)
		if !ok {
			t.Fatalf("窄窗缺少主题卡片 %q", th.Name)
		}
		if n.Bounds.X < 0 || n.Bounds.X+n.Bounds.W > 800 {
			t.Fatalf("窄窗主题卡片横向溢出: %s %+v", th.Name, n.Bounds)
		}
	}
	click(t, tt, "Catppuccin Mocha")
	if a.Settings.Theme != "catppuccin-mocha" {
		t.Fatalf("窄窗点击未切换: %q", a.Settings.Theme)
	}
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }
func filepathDir(p string) string { return filepath.Dir(p) }
