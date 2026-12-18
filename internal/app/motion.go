package app

import (
	"time"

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
)

// hoverColor 实现 Tern 核心的非对称悬停手感：移入 0ms 零延迟，移出 150ms 柔和渐隐。
func hoverColor(e ui.Element, key any, target ui.Color, instant bool) ui.Color {
	// Jump anchors the displayed color in the same frame. A near-zero AnimateColor
	// can retain its old displayed value when the pointer leaves before another frame.
	// Premultiplied channels keep fades to transparency from darkening the color.
	alpha := float32(target.A) / 255
	values := [4]float32{float32(target.R) * alpha, float32(target.G) * alpha, float32(target.B) * alpha, alpha}
	for i, value := range values {
		channel := struct {
			Key     any
			Channel int
		}{key, i}
		if instant {
			values[i] = e.Jump(channel, value)
		} else {
			values[i] = e.AnimateTo(channel, value, animHoverOut)
		}
	}
	if values[3] <= 0 {
		return ui.Transparent
	}
	component := func(value float32) uint8 { return uint8(min(max(value/values[3], 0), 255) + 0.5) }
	return ui.RGBA(component(values[0]), component(values[1]), component(values[2]), min(max(values[3], 0), 1))
}

// applyPressScale 为可点击控件提供 Tern 同款 0.97 微缩按压反馈（100ms 压下、300ms 弹回）。
func applyPressScale(c *ui.Context, e ui.Element) {
	if c.Preferences().ReduceMotion {
		e.Scale(1, 1)
		return
	}
	target := float32(1)
	anim := animPressOut
	if e.Pressed() {
		target = 0.97
		anim = animPressIn
	}
	s := e.AnimateTo("press-scale", target, anim)
	if s > 0 && s != 1 {
		e.Scale(s, s)
	}
}

// modalTransition 返回居中模态弹窗的进出场动画（260ms 上浮淡入，130ms 快离场加轻模糊）。
func modalTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     260 * time.Millisecond,
		Ease:         easeOut,
		ExitDuration: 130 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{Y: 10, Scale: 0.98, Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0, Blur: 2},
	}
}

// paletteTransition 返回命令栏（Ctrl+K）的轻快进退场动画。
func paletteTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     200 * time.Millisecond,
		Ease:         easeOut,
		ExitDuration: 110 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{Y: -8, Scale: 0.98, Opacity: 0},
		Exit:         &ui.Motion{Y: -4, Opacity: 0},
	}
}

// drawerTransition 返回 .wslconfig 直接文件编辑面板的平滑进退场动画。
func drawerTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     260 * time.Millisecond,
		Ease:         easeOut,
		ExitDuration: 140 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{Y: 18, Scale: 0.985, Opacity: 0},
		Exit:         &ui.Motion{Y: 10, Opacity: 0},
	}
}

// sidebarHoverTransition 返回折叠后悬停滑出侧边栏的过渡动画。
func sidebarHoverTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     200 * time.Millisecond,
		Ease:         easeOut,
		ExitDuration: 130 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{X: -16, Opacity: 0},
		Exit:         &ui.Motion{X: -10, Opacity: 0},
	}
}

// backdropTransition 返回模态遮罩的淡入淡出过渡（180ms 进，140ms 出）。
func backdropTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     180 * time.Millisecond,
		Ease:         easeStandard,
		ExitDuration: 140 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}
}

// errorBannerTransition 返回错误横幅轻下滑入动画（300ms easeOut）。
func errorBannerTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     300 * time.Millisecond,
		Ease:         easeOut,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{Y: -4, Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}
}

// ternSwitch 复刻 Tern 物理阻尼胶囊开关（36×22 轨道、18px 滑块、按住拉伸至 22px、350ms 弹簧滑动）。
func ternSwitch(c *ui.Context, key, label string, on *bool, changed ...func(bool)) ui.Element {
	d := design(c)
	const (
		trackW   float32 = 36
		trackH   float32 = 22
		knobBase float32 = 18
		knobHeld float32 = 22
		inset    float32 = 2
	)
	btn := ui.ButtonBase(c.Key(key)).Role(ui.RoleSwitch).Label(label).Checked(*on).
		Size(trackW, trackH).Radius(pillRadius).Shrink(0).Justify(ui.Start).AlignItems(ui.Center)

	// 关闭态需要可见的凹槽：深色用微亮填充，浅色用对比更清晰的 Line2，
	// 否则白滑块会消失在浅色底板上。
	trackTarget := ui.RGBA(255, 255, 255, 0.13)
	borderTarget := d.Line1
	if !d.Dark {
		trackTarget = d.Line2
		borderTarget = d.Line3
	}
	if *on {
		trackTarget = d.AccentFill
		borderTarget = ui.RGBA(0, 0, 0, 0.04)
	} else if btn.Hovered() {
		borderTarget = d.Line3
	}
	trackBg := btn.AnimateColor("sw-track", trackTarget, animColorOut)
	borderColor := hoverColor(btn, "sw-border", borderTarget, btn.Hovered())
	btn.Background(trackBg).Border(1, borderColor)

	knobWTarget := knobBase
	if btn.Pressed() && !c.Preferences().ReduceMotion {
		knobWTarget = knobHeld
	}
	knobW := btn.AnimateTo("sw-w", knobWTarget, animKnobHold)
	if knobW < knobBase {
		knobW = knobBase
	}
	leftTarget := inset
	if *on {
		leftTarget = trackW - knobW - inset
	}
	left := btn.AnimateTo("sw-x", leftTarget, springSwitch)

	btn.Children(func() {
		ui.Box(c).Size(knobW, knobBase).Radius(pillRadius).Background(ui.RGB(255, 255, 255)).
			Translate(left, 0).Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.25))
	}).OnClick(func() {
		*on = !*on
		for _, change := range changed {
			change(*on)
		}
	})
	return btn
}

// ternMeter 复刻 Tern 4px 圆角微进度条，填充变化采用 500ms 无过冲弹簧过渡。
func ternMeter(c *ui.Context, key string, ratio float32, barColor ui.Color) {
	d := design(c)
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	pct := ratio * 100
	if pct > 0 && pct < 4 {
		pct = 4
	}
	track := ui.Box(c.Key(key)).FillWidth().Height(4).Radius(pillRadius).Background(d.Line2).Clip()
	fillPct := track.AnimateTo("meter-pct", pct, springSmooth)
	track.Children(func() {
		ui.Box(c).Height(4).WidthPercent(fillPct).Radius(pillRadius).Background(barColor)
	})
}
