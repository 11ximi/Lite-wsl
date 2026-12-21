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
	themes := []string{"dark", "light", "one-dark-pro", "github-light"}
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
				dark := th != "light" && th != "opaque-glass-light"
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
				if got < 170 {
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

// Opaque Glass 是特殊主题：即使系统材质可用，整窗也保持完全不透明。
func TestOpaqueGlassThemesStayOpaqueOnAllPages(t *testing.T) {
	for _, th := range []string{"opaque-glass", "opaque-glass-light"} {
		fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2, Default: true}}}
		a, _ := newTestApp(t, fb)
		a.SetThemeID(th)
		tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: strings.HasSuffix(th, "light") == false})
		tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
		tt.SetVibrancy(true)
		tt.Frame()
		if got := minAlphaIn(tt.Image(), 0, 0, 1220, 800); got != 255 {
			t.Fatalf("主题 %s 不应透出材质，最小 alpha=%d", th, got)
		}
	}
}

// 所有居中悬浮模态都必须使用窗口内玻璃（glass.Blur）与半透明底色，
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
			hasGlass := strings.Contains(block, "Material(glass.Blur")
			hasTint := strings.Contains(block, "modalGlassBg(") || strings.Contains(block, "settingsGlassBg(")
			if !hasGlass || !hasTint {
				t.Errorf("%s: DialogBase 回调必须同时使用 glass.Blur 与半透明玻璃底色", name)
			}
			offset = start + len("ui.DialogBase(")
		}
	}
	if count < 7 {
		t.Fatalf("DialogBase 数量异常: %d", count)
	}
}
