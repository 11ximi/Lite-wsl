package app

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestHairlinesSurviveFractionalScaling guards the Windows 125%/150% case where a
// 1 DIP border lands on a fractional device pixel and can vanish when rounded down.
func TestHairlinesSurviveFractionalScaling(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		a := previewApp(t)
		a.SetThemeID("dark")
		tt := ui.NewTester(func() {
			a.configureDesign()
			ui.Column().Style(s.Padding(0)).Children(func() { panel().Style(s.Height(60), s.Width(s.Fill)) })
		}, 200, 80)
		tt.SetScale(scale)
		tt.Frame()
		// The panel's top border sits on the first device row of the 1 DIP edge.
		var found bool
		for y := 0; y < int(4*scale); y++ {
			for x := 10; x < 190; x++ {
				if c := pixel(t, tt, x, y); c.R > 20 || c.G > 20 || c.B > 20 {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("scale %g: panel border disappeared", scale)
		}
	}
}

// TestMinWindowKeepsPrimaryActionReachable verifies the 960x640 floor still shows the
// install page's primary action alongside the docked sidebar without overflow.
func TestMinWindowKeepsPrimaryActionReachable(t *testing.T) {
	a := previewApp(t)
	a.Page = "install"
	tt := ui.NewTester(a.View, 960, 640)
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	if err := tt.Click("获取在线列表"); err != nil {
		t.Fatalf("primary install action is unreachable at the minimum window size: %v", err)
	}
	tt.Frame()
	if !tt.HasText("WSL 在线目录") {
		t.Fatal("catalog heading is missing at the minimum window size")
	}
}
