package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Arc 设计体系动效常量：轻盈跟手、离场比进场更快，尊重系统「减弱动效」。
var (
	easeStandard = ui.CubicBezier(0.2, 0.7, 0.2, 1)
	easeOut      = ui.CubicBezier(0.16, 1, 0.3, 1)

	springSmooth = ui.Smooth
	springSnappy = ui.Snappy
	springSwitch = ui.Animation{Spring: ui.SpringOptions{Duration: 350 * time.Millisecond, Bounce: 0.15}}

	animHoverIn  = ui.Animation{Duration: 0, NonMotion: true}
	animHoverOut = ui.Animation{Duration: 150 * time.Millisecond, Ease: easeStandard, NonMotion: true}
	animColorOut = ui.Animation{Duration: 250 * time.Millisecond, Ease: easeOut, NonMotion: true, Oklab: true}
	animPressIn  = ui.Animation{Duration: 100 * time.Millisecond, Ease: easeOut}
	animPressOut = ui.Animation{Duration: 300 * time.Millisecond, Ease: easeOut}
	animKnobHold = ui.Animation{Duration: 200 * time.Millisecond, Ease: easeOut}

	// 包级复用不可变 Transition 与组合属性，避免每个按钮/弹窗挂载都重复堆分配。
	pressScaleAttrNormal  = s.Of(s.Pressed(s.Scale(0.97)), ui.Animate(&ui.Transition{Animation: animPressIn, Pose: true}))
	pressScaleAttrReduced = ui.Animate(&ui.Transition{Animation: animPressIn, Pose: true})

	modalTransitionAttr = s.Of(transitionAttrs(
		ui.Animation{Duration: 260 * time.Millisecond, Ease: easeOut}, 130*time.Millisecond,
		[]s.Attr{s.Y(10), s.Scale(0.98), s.Opacity(0)},
		[]s.Attr{s.Opacity(0), s.Blur(2)},
	)...)
	paletteTransitionAttr = s.Of(transitionAttrs(
		ui.Animation{Duration: 200 * time.Millisecond, Ease: easeOut}, 110*time.Millisecond,
		[]s.Attr{s.Y(-8), s.Scale(0.98), s.Opacity(0)},
		[]s.Attr{s.Y(-4), s.Opacity(0)},
	)...)
	drawerTransitionAttr = s.Of(transitionAttrs(
		ui.Animation{Duration: 260 * time.Millisecond, Ease: easeOut}, 140*time.Millisecond,
		[]s.Attr{s.Y(18), s.Scale(0.985), s.Opacity(0)},
		[]s.Attr{s.Y(10), s.Opacity(0)},
	)...)
	sidebarHoverTransitionAttr = s.Of(transitionAttrs(
		ui.Animation{Duration: 200 * time.Millisecond, Ease: easeOut}, 130*time.Millisecond,
		[]s.Attr{s.X(-16), s.Opacity(0)},
		[]s.Attr{s.X(-10), s.Opacity(0)},
	)...)
	backdropTransitionAttr = s.Of(transitionAttrs(
		ui.Animation{Duration: 180 * time.Millisecond, Ease: easeStandard}, 140*time.Millisecond,
		[]s.Attr{s.Opacity(0)}, []s.Attr{s.Opacity(0)},
	)...)
	errorBannerTransitionAttr = s.Of(transitionAttrs(
		ui.Animation{Duration: 300 * time.Millisecond, Ease: easeOut}, 120*time.Millisecond,
		[]s.Attr{s.Y(-4), s.Opacity(0)}, []s.Attr{s.Opacity(0)},
	)...)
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

// applyPressScale 为可点击控件提供 0.97 微缩按压反馈（100ms 压下、300ms 弹回）。
// 减弱动效时保留颜色反馈但不改变尺寸。
func applyPressScale(e ui.Element) {
	if ui.Untrack(func() bool { return ui.Current().Preferences().ReduceMotion }) {
		e.Style(pressScaleAttrReduced)
		return
	}
	e.Style(pressScaleAttrNormal)
}

func transitionAttrs(a ui.Animation, exit time.Duration, enter, exitStyle []s.Attr) []s.Attr {
	tr := &ui.Transition{
		Animation: a, ExitDuration: exit, ExitEase: easeStandard,
		Colors: true, Shadow: true, Radius: true, Opacity: true, Pose: true,
		Position: true, Size: true,
	}
	attrs := []s.Attr{ui.Animate(tr)}
	if len(enter) > 0 {
		attrs = append(attrs, s.Enter(enter...))
	}
	if len(exitStyle) > 0 {
		attrs = append(attrs, s.Exit(exitStyle...))
	}
	return attrs
}

// modalTransition 返回居中模态弹窗的进出场动画（260ms 上浮淡入，130ms 快离场加轻模糊）。
func modalTransition() s.Attr { return modalTransitionAttr }

// paletteTransition 返回命令栏（Ctrl+K）的轻快进退场动画。
func paletteTransition() s.Attr { return paletteTransitionAttr }

// drawerTransition 返回 .wslconfig 直接文件编辑面板的平滑进退场动画。
func drawerTransition() s.Attr { return drawerTransitionAttr }

// sidebarHoverTransition 返回折叠后悬停滑出侧边栏的过渡动画。
func sidebarHoverTransition() s.Attr { return sidebarHoverTransitionAttr }

// backdropTransition 返回模态遮罩的淡入淡出过渡（180ms 进，140ms 出）。
func backdropTransition() s.Attr { return backdropTransitionAttr }

// errorBannerTransition 返回错误横幅轻下滑入动画（300ms easeOut）。
func errorBannerTransition() s.Attr { return errorBannerTransitionAttr }

// ternSwitch 使用原生 Switch 的可访问行为并保留调用方将布尔值写回业务模型。
func ternSwitch(key, label string, on *bool, changed ...func(bool)) ui.Element {
	model := bindBoolModel(on)
	// 开关不渲染可见的重复标签：行标题已是同一文案，控件统一贴右对齐；
	// label 仍作为无障碍名称与测试查找名保留。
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

// ternMeter 以真实比例呈现进度条；旧值由 Transition 尺寸过渡平滑追到测量值。
func ternMeter(key string, ratio float32, barColor s.Color) {
	ternMeterOf(key, func() float32 { return ratio }, barColor)
}

// ternMeterOf 让调用方把进度绑定到 Signal，测量值变化时弹簧追至新比例。
func ternMeterOf(key string, ratio func() float32, barColor s.Color) {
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
