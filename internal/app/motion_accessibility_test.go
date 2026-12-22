package app

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPressScaleHonorsReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal", true: "reduced"}[reduced], func(t *testing.T) {
			tt := ui.NewTesterWith(func() {
				button := ui.ButtonBase().Label("Press").Style(s.Width(100), s.Height(40), s.Background(s.RGB(120, 120, 120)))
				button.OnClick(func() {})
				applyPressScale(button)
			}, 200, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			before := pixel(t, tt, 0, 20)
			tt.Press(ui.Point{X: 50, Y: 20}, 0)
			pressed := pixel(t, tt, 0, 20)
			if reduced && (pressed != before || tt.Animating()) {
				t.Fatalf("reduced motion must disable press scaling: pixel=%+v want=%+v animating=%v", pressed, before, tt.Animating())
			}
			if !reduced && (pressed == before || !tt.Animating()) {
				t.Fatalf("normal press should animate the 0.97 scale pose: pixel=%+v before=%+v", pressed, before)
			}
			tt.Advance(150 * time.Millisecond)
			tt.Release(ui.Point{X: 50, Y: 20})
			tt.Advance(350 * time.Millisecond)
			if got := pixel(t, tt, 0, 20); got != before {
				t.Fatalf("release did not restore button bounds: pixel=%+v want=%+v", got, before)
			}
			if tt.Animating() || tt.FrameRequested() {
				t.Fatal("press scale did not settle after release")
			}
		})
	}
}

func TestHoverEntersImmediatelyAndLeavesWithFade(t *testing.T) {
	base, hover := s.RGB(20, 20, 20), s.RGB(100, 100, 100)
	tt := ui.NewTester(func() {
		e := ui.ButtonBase().Label("Hover").Style(s.Width(100), s.Height(40))
		applyHoverStyle(e, base, base, hover, hover)
	}, 200, 100)
	tt.MoveTo(ui.Point{X: 50, Y: 20})
	if got := pixel(t, tt, 5, 8); got != hover {
		t.Fatalf("hover-in must apply immediately: %+v", got)
	}
	tt.MoveTo(ui.Point{X: 150, Y: 80})
	mid := pixel(t, tt, 5, 8)
	if mid == base || mid == hover {
		t.Fatalf("hover-out should fade, not jump: %+v", mid)
	}
	tt.Advance(200 * time.Millisecond)
	if got := pixel(t, tt, 5, 8); got != base {
		t.Fatalf("hover-out did not settle after 150ms: %+v", got)
	}
}

func TestMeterReducedMotionJumpsToMeasuredValue(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		a := previewApp(t)
		ratio := ui.NewSignal(float32(0.1))
		view := func() {
			a.configureDesign()
			ui.Column().Style(s.Width(200)).Children(func() { ternMeterOf("meter", ratio.Get, design().Accent) })
		}
		tt := ui.NewTesterWith(view, 220, 20, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
		before := pixel(t, tt, 150, 2)
		ratio.Set(0.9)
		tt.Frame()
		immediate := pixel(t, tt, 150, 2)
		if reduced && immediate == before {
			t.Fatal("reduced motion meter must update without a moving animation")
		}
		if !reduced && immediate != before {
			t.Fatal("normal meter should interpolate instead of jumping")
		}
		tt.Advance(time.Second)
		if pixel(t, tt, 150, 2) == before {
			t.Fatal("meter did not reach the measured ratio")
		}
	}
}
