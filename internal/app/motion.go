package app

import (
	"time"

	litemotion "github.com/11ximi/lite-ui/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Arc 设计体系动效常量复用自 github.com/11ximi/lite-ui/motion。
var (
	easeStandard = litemotion.EaseStandard
	easeOut      = litemotion.EaseOut

	springSmooth = litemotion.SpringSmooth
	springSnappy = litemotion.SpringSnappy
	springSwitch = litemotion.SpringSwitch

	animHoverIn  = litemotion.AnimHoverIn
	animHoverOut = litemotion.AnimHoverOut
	animColorOut = litemotion.AnimColorOut
	animPressIn  = litemotion.AnimPressIn
	animPressOut = litemotion.AnimPressOut
	animKnobHold = ui.Animation{Duration: 200 * time.Millisecond, Ease: easeOut}
)

// applyHoverStyle 为按钮声明主题色的悬停与按压状态；外观由 MyGo 原生状态样式合成，
// 不在 view 体内轮询或重写字段。150ms 离场仍保留 NonMotion 的颜色渐隐。
func applyHoverStyle(e ui.Element, bg, fg, hoverBg, hoverFg s.Color) ui.Element {
	bgAnim := ui.NewAnimatedColor(bg, animHoverOut)
	fgAnim := ui.NewAnimatedColor(fg, animHoverOut)
	e.OnHover(func(in bool) {
		if in {
			bgAnim.Jump(hoverBg)
			fgAnim.Jump(hoverFg)
		} else {
			bgAnim.Animate(bg, animHoverOut)
			fgAnim.Animate(fg, animHoverOut)
		}
	})
	return e.Style(
		s.Background(func() s.Color { return bgAnim.Get() }),
		s.TextColor(func() s.Color { return fgAnim.Get() }),
	)
}

// applyPressScale 为可点击控件提供 0.97 微缩按压反馈（尊重系统「减弱动效」）。
func applyPressScale(e ui.Element) { litemotion.ApplyPressScale(e) }

func transitionAttrs(a ui.Animation, exit time.Duration, enter, exitStyle []s.Attr) []s.Attr {
	return litemotion.TransitionAttrs(a, exit, enter, exitStyle)
}

func modalTransition() s.Attr        { return litemotion.ModalTransition() }
func paletteTransition() s.Attr      { return litemotion.PaletteTransition() }
func drawerTransition() s.Attr       { return litemotion.DrawerTransition() }
func sidebarHoverTransition() s.Attr { return litemotion.SidebarHoverTransition() }
func backdropTransition() s.Attr     { return litemotion.BackdropTransition() }
func errorBannerTransition() s.Attr  { return litemotion.ErrorBannerTransition() }

// arcSwitch 使用原生 Switch 的可访问行为并保留调用方将布尔值写回业务模型。
func arcSwitch(key, label string, on *bool, changed ...func(bool)) ui.Element {
	model := bindBoolModel(on)
	btn := ui.Switch(model, "").Label(label).Key(key)
	btn.OnChange(func() {
		v := model.Peek()
		*on = v
		modelChanged()
		for _, change := range changed {
			change(v)
		}
	})
	return btn
}

// arcMeter 以真实比例呈现进度条；旧值由 Transition 尺寸过渡平滑追到测量值。
func arcMeter(key string, ratio float32, barColor s.Color) {
	arcMeterOf(key, func() float32 { return ratio }, barColor)
}

// arcMeterOf 让调用方把进度绑定到 Signal，测量值变化时弹簧追至新比例。
func arcMeterOf(key string, ratio func() float32, barColor s.Color) {
	d := design()
	normalized := func() float32 {
		r := ratio()
		if r < 0 {
			r = 0
		}
		if r > 1 {
			r = 1
		}
		pct := r * 100
		if pct > 0 && pct < 4 {
			pct = 4
		}
		return pct
	}
	track := ui.Box().Key(key).Style(s.Width(s.Fill), s.Height(4), s.Radius(pillRadius), s.Background(d.Line2), s.Overflow(s.Clip))
	fillPct := ui.AnimateTo(normalized, springSmooth)
	track.Children(func() {
		ui.Box().Style(
			s.Height(4), s.Width(func() s.Length { return s.Percent(fillPct.Get()) }),
			s.Radius(pillRadius), s.Background(barColor),
		)
	})
}
