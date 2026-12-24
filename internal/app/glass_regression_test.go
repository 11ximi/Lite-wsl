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
