package app

import (
	"math"
	"sync"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

// designTokens 定义 Arc 风格语义令牌：
// 外层壳层（Shell/Sidebar）、圆角内容工作区（WorkspaceBg/Canvas）、卡片（Surface/Panel）与
// 4 级发丝线（Line1–Line4）、4 级文本及克制语义色均由内置/经典主题派生并保障对比度。
type designTokens struct {
	Dark                                                                 bool
	Shell, WorkspaceBg, CardBorder, SidebarActive                        ui.Color
	Canvas, Sidebar, Panel, Surface, Inset                               ui.Color
	SubtleFill, WellBg, TrackBg, ControlBg, FieldBg                      ui.Color
	NavSelected, RowSelected, RowSelectedBorder                          ui.Color
	Hover, HoverCanvas, HoverSidebar, HoverSurface                       ui.Color
	Pressed, PressedSurface                                              ui.Color
	Text, Text2, Text3, Text4, Muted                                     ui.Color
	Hairline, Line1, Line2, Line3, Line4                                 ui.Color
	BorderSubtle, Border, BorderStrong                                   ui.Color
	Accent, AccentFill, AccentSoft, AccentHover, AccentPressed, OnAccent ui.Color
	Selection                                                            ui.Color
	Success, SuccessSoft, Warning, WarningSoft                           ui.Color
	Danger, DangerSoft, DangerHover, DangerPressed, OnDanger             ui.Color
	CardShadow, ModalBackdrop                                            ui.Color
}

const (
	// 现代几何无衬线 UI 字体栈：优先匹配 MiSans / HarmonyOS / 苹方 / Noto Sans SC / 思源黑体，
	// 中英文基线与字重统一，彻底告别旧版微软雅黑的生硬锯齿。
	uiFont = "MiSans, HarmonyOS Sans SC, PingFang SC, Noto Sans SC, Source Han Sans CN, Segoe UI Variable Text, Segoe UI, Microsoft YaHei UI, Noto Sans CJK SC, sans-serif"

	// 现代开发者等宽字体栈：优先 0xProto Nerd Font Mono / JetBrains Mono / Maple Mono / Cascadia Mono，
	// 统一用于 Fastfetch、路径、版本号与三栏仪表数字，告别古老 Consolas。
	monoFont = "0xProto Nerd Font Mono, JetBrains Mono, Maple Mono, Cascadia Mono, Fira Code, Noto Sans Mono CJK SC, Consolas, monospace"

	// 严格照搬 Tern theme.css / prefs.css 真实像素规范：
	// --fs-chrome: 13px, --fs-meta: 12px, --fs-copy: 14px, --ctl-h: 28px, .nav-row: 30px。
	captionSize   float32 = 12
	metaSize      float32 = 12
	bodySize      float32 = 13
	copySize      float32 = 14
	cardTitleSize float32 = 14
	sectionSize   float32 = 15
	heroTitleSize float32 = 24
	statValueSize float32 = 18

	// Windows 中文 DirectWrite 不压负字间距，保持清晰可读。
	chromeTrack float32 = 0
	titleTrack  float32 = 0

	// 图标字号阶梯（对齐 Tern .ico 14–16px）。
	iconXs    float32 = 12
	iconSm    float32 = 14
	iconMd    float32 = 15
	iconLg    float32 = 16
	iconHero  float32 = 18
	iconEmpty float32 = 28

	// 圆角与尺寸规范（Arc 风格柔和圆角：控件 8px、卡片 12px、工作区 12px、弹窗 14px）。
	chipRadius      float32 = 6
	controlRadius   float32 = 8
	rowRadius       float32 = 8
	cardRadius      float32 = 12
	workspaceRadius float32 = 12
	dialogRadius    float32 = 14
	pillRadius      float32 = 999

	titleBarHeight       float32 = 36
	navItemHeight        float32 = 30
	controlHeight        float32 = 28
	compactControlHeight float32 = 26
	largeControl         float32 = 32
	statusBarHeight      float32 = 26

	pagePadding       float32 = 22
	narrowPagePadding float32 = 16
	sidebarWidth      float32 = 228
	railWidth         float32 = 52
)

// designStore 保存当前帧的令牌；键是 View 的上下文，测试可并行渲染多个窗口。
var designStore sync.Map

func design(c *ui.Context) designTokens {
	if v, ok := designStore.Load(c); ok {
		return v.(designTokens)
	}
	return tokensFor(theme.Light, false)
}

func tokensFor(t theme.Theme, dark bool) designTokens {
	if theme.Builtin(t.ID) {
		dark = t.ID == "dark" || (t.ID == "system" && dark) || t.ID == ""
	}
	page, sidebar := ui.Hex(t.Page), ui.Hex(t.Sidebar)
	rawSurface, raise := ui.Hex(t.Surface), ui.Hex(t.Raise)
	text, accent := ui.Hex(t.Text), ui.Hex(t.Accent)

	// 保证卡片与详情面板在所有主题下都略亮于 Canvas，形成清晰的表面层级。
	surface := rawSurface
	if dark && luminance(surface) <= luminance(page)+0.002 {
		surface = mix(page, raise, 0.45)
		if luminance(surface) <= luminance(page)+0.001 {
			surface = mix(page, ui.RGB(255, 255, 255), 0.04)
		}
	}
	panelSurface := surface

	// 4 级发丝线（对齐 Tern --l1..--l4：6%/9%/14%/22% 浅色、7%/10%/15%/24% 深色）。
	var line1, line2, line3, line4 ui.Color
	if t.Border == "" {
		if dark {
			line1 = mix(surface, text, 0.07)
			line2 = mix(page, text, 0.10)
			line3 = mix(page, text, 0.15)
			line4 = mix(page, text, 0.24)
		} else {
			line1 = mix(surface, text, 0.06)
			line2 = mix(page, text, 0.09)
			line3 = mix(page, text, 0.14)
			line4 = mix(page, text, 0.22)
		}
	} else {
		rawBorder := ui.Hex(t.Border)
		line1 = mix(surface, rawBorder, 0.42)
		line2 = mix(page, rawBorder, 0.56)
		line3 = mix(page, rawBorder, 0.85)
		line4 = mix(rawBorder, text, 0.20)
	}

	selection := ui.Hex(t.Selection)
	// 浅色强调色对比度微调，保障纯白文字 >= 4.5:1。
	if !dark && contrast(ui.RGB(255, 255, 255), accent) < 4.6 && contrast(ui.RGB(255, 255, 255), accent) >= 3.2 {
		for i := 0; i < 6 && contrast(ui.RGB(255, 255, 255), accent) < 4.6; i++ {
			accent = mix(accent, ui.RGB(0, 0, 0), 0.04)
		}
	}
	accentFill := accent
	if !dark {
		accentFill = mix(accent, ui.RGB(0, 0, 0), 0.08)
	} else {
		// 深色强调色作为背景时需要白色文字达到 4.5:1，逐级加深而不是扩大色相差异。
		for i := 0; i < 8 && contrast(ui.RGB(255, 255, 255), accentFill) < 4.5; i++ {
			accentFill = mix(accentFill, ui.RGB(0, 0, 0), 0.06)
		}
	}
	accentLift := mix(accentFill, ui.RGB(0, 0, 0), 0.10)
	accentDeep := mix(accentFill, ui.RGB(0, 0, 0), 0.18)
	if dark {
		accentLift = mix(accentFill, ui.RGB(255, 255, 255), 0.12)
		accentDeep = mix(accentFill, ui.RGB(0, 0, 0), 0.20)
	}
	accentSoftT := float32(0.11)
	if dark {
		accentSoftT = 0.15
	}

	bg := page
	if contrast(text, surface) < contrast(text, bg) {
		bg = surface
	}
	muted := ensureContrast(ui.Hex(t.Muted), bg, dark)
	text2 := mix(text, muted, 0.55)
	text3 := muted
	text4 := mix(muted, page, 0.35)
	success := ensureContrast(ui.Hex(t.Success), bg, dark)
	warning := ensureContrast(ui.Hex(t.Warning), bg, dark)
	danger := ensureContrast(ui.Hex(t.Danger), bg, dark)

	dangerHover := mix(danger, ui.RGB(0, 0, 0), 0.12)
	dangerPressed := mix(danger, ui.RGB(0, 0, 0), 0.22)
	if dark {
		dangerHover = mix(danger, ui.RGB(255, 255, 255), 0.12)
		dangerPressed = mix(danger, ui.RGB(0, 0, 0), 0.18)
	}

	hoverCanvas := mix(page, text, 0.06)
	hoverSidebar := mix(sidebar, text, 0.07)
	hoverSurface := mix(surface, text, 0.07)
	pressedCanvas := mix(page, text, 0.12)
	pressedSurface := mix(surface, text, 0.13)

	var navSelected, rowSelected, rowSelectedBorder, subtleFill, wellBg, trackBg, controlBg, fieldBg, cardShadow, modalBackdrop ui.Color
	if dark {
		navSelected = mix(sidebar, text, 0.11)
		rowSelected = mix(surface, accent, 0.11)
		rowSelectedBorder = mix(line2, accent, 0.32)
		subtleFill = mix(surface, page, 0.45)
		wellBg = mix(page, text, 0.03)
		trackBg = mix(page, sidebar, 0.55)
		controlBg = mix(page, surface, 0.50)
		fieldBg = mix(page, ui.RGB(0, 0, 0), 0.22)
		cardShadow = ui.RGBA(0, 0, 0, 0.24)
		modalBackdrop = ui.RGBA(0, 0, 0, 0.48)
	} else {
		navSelected = mix(sidebar, text, 0.08)
		rowSelected = mix(surface, accent, 0.08)
		rowSelectedBorder = mix(line2, accent, 0.32)
		subtleFill = mix(surface, page, 0.58)
		wellBg = mix(page, ui.RGB(0, 0, 0), 0.025)
		trackBg = mix(page, text, 0.05)
		controlBg = surface
		fieldBg = mix(surface, ui.RGB(0, 0, 0), 0.04)
		cardShadow = ui.RGBA(0, 0, 0, 0.06)
		modalBackdrop = ui.RGBA(24, 26, 44, 0.28)
	}

	// Arc 壳层与圆角工作区卡片：经典主题若 Page 与 Sidebar 同色，微调工作区底色以保持层级。
	shell := sidebar
	workspaceBg := page
	var cardBorder, sidebarActive ui.Color
	if dark {
		if math.Abs(luminance(workspaceBg)-luminance(shell)) < 0.004 {
			workspaceBg = mix(page, surface, 0.45)
		}
		cardBorder = mix(workspaceBg, text, 0.09)
		sidebarActive = mix(sidebar, text, 0.12)
	} else {
		if math.Abs(luminance(workspaceBg)-luminance(shell)) < 0.01 {
			workspaceBg = surface
		}
		cardBorder = mix(shell, text, 0.09)
		sidebarActive = surface
	}

	return designTokens{
		Dark:              dark,
		Shell:             shell,
		WorkspaceBg:       workspaceBg,
		CardBorder:        cardBorder,
		SidebarActive:     sidebarActive,
		Canvas:            page,
		Sidebar:           sidebar,
		Panel:             panelSurface,
		Surface:           surface,
		Inset:             raise,
		SubtleFill:        subtleFill,
		WellBg:            wellBg,
		TrackBg:           trackBg,
		ControlBg:         controlBg,
		FieldBg:           fieldBg,
		NavSelected:       navSelected,
		RowSelected:       rowSelected,
		RowSelectedBorder: rowSelectedBorder,
		Hover:             hoverCanvas,
		HoverCanvas:       hoverCanvas,
		HoverSidebar:      hoverSidebar,
		HoverSurface:      hoverSurface,
		Pressed:           pressedCanvas,
		PressedSurface:    pressedSurface,
		Text:              text,
		Text2:             text2,
		Text3:             text3,
		Text4:             text4,
		Muted:             muted,
		Hairline:          line1,
		Line1:             line1,
		Line2:             line2,
		Line3:             line3,
		Line4:             line4,
		BorderSubtle:      line1,
		Border:            line2,
		BorderStrong:      line3,
		Accent:            accent,
		AccentFill:        accentFill,
		AccentSoft:        mix(page, accent, accentSoftT),
		AccentHover:       accentLift,
		AccentPressed:     accentDeep,
		OnAccent:          readableOn(accentFill),
		Selection:         selection,
		Success:           success,
		SuccessSoft:       mix(page, success, 0.14),
		Warning:           warning,
		WarningSoft:       mix(page, warning, 0.14),
		Danger:            danger,
		DangerSoft:        mix(page, danger, 0.13),
		DangerHover:       dangerHover,
		DangerPressed:     dangerPressed,
		OnDanger:          readableOn(danger),
		CardShadow:        cardShadow,
		ModalBackdrop:     modalBackdrop,
	}
}

// mix 在 sRGB 空间按 t 混合 b 到 a。
func mix(a, b ui.Color, t float32) ui.Color {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	ch := func(x, y uint8) uint8 { return uint8(float32(x)*(1-t) + float32(y)*t + 0.5) }
	return ui.RGB(ch(a.R, b.R), ch(a.G, b.G), ch(a.B, b.B))
}

func linear(v uint8) float64 {
	x := float64(v) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}

func luminance(c ui.Color) float64 {
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

func contrast(a, b ui.Color) float64 {
	x, y := luminance(a), luminance(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// ensureContrast 把前景色向主文字方向混合，直到与背景达到 4.5:1。
func ensureContrast(fg, bg ui.Color, dark bool) ui.Color {
	target := ui.RGB(0, 0, 0)
	if dark {
		target = ui.RGB(255, 255, 255)
	}
	for i := 1; i <= 12 && contrast(fg, bg) < 4.5; i++ {
		fg = mix(fg, target, 0.05)
	}
	return fg
}

// readableOn 按对比度自动选择文字色；纯白已达 4.5:1 时优先纯白。
func readableOn(bg ui.Color) ui.Color {
	black, white := ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)
	if contrast(white, bg) >= 4.5 {
		return white
	}
	if contrast(black, bg) >= contrast(white, bg) {
		return black
	}
	return white
}

func pagePadFor(width float32) float32 {
	if width < 1000 {
		return narrowPagePadding
	}
	return pagePadding
}

// shellChrome 返回外层壳层底色：Windows 11 Vibrancy 可用时半透明透出，否则使用主题 Shell（Sidebar）色。
func shellChrome(c *ui.Context, d designTokens) ui.Color {
	if c.Vibrancy() {
		if d.Dark {
			return ui.RGBA(d.Shell.R, d.Shell.G, d.Shell.B, 0.46)
		}
		return ui.RGBA(d.Shell.R, d.Shell.G, d.Shell.B, 0.68)
	}
	return d.Shell
}

// workspacePaneBg 返回主工作区圆角视口底色：在 Vibrancy 模式下保留微透质感，非 Vibrancy 使用 WorkspaceBg。
func workspacePaneBg(c *ui.Context, d designTokens) ui.Color {
	if c.Vibrancy() {
		if d.Dark {
			return ui.RGBA(d.WorkspaceBg.R, d.WorkspaceBg.G, d.WorkspaceBg.B, 0.88)
		}
		return ui.RGBA(d.WorkspaceBg.R, d.WorkspaceBg.G, d.WorkspaceBg.B, 0.94)
	}
	return d.WorkspaceBg
}

// modalGlassBg 返回居中悬浮弹窗的半透明磨砂底色，与 glass.Blur 叠加呈现 Arc 质感。
func modalGlassBg(d designTokens) ui.Color {
	if d.Dark {
		return ui.RGBA(d.WorkspaceBg.R, d.WorkspaceBg.G, d.WorkspaceBg.B, 0.90)
	}
	return ui.RGBA(d.Panel.R, d.Panel.G, d.Panel.B, 0.94)
}

// modalSidebarBg 返回弹窗左侧栏与悬停滑出侧边栏的半透明底色。
func modalSidebarBg(d designTokens) ui.Color {
	if d.Dark {
		return ui.RGBA(d.Shell.R, d.Shell.G, d.Shell.B, 0.92)
	}
	return ui.RGBA(d.Shell.R, d.Shell.G, d.Shell.B, 0.95)
}

// applyWorkspaceCard 为右侧 Arc 圆角内容工作区提供统一边框与轻阴影。
func applyWorkspaceCard(e ui.Element, c *ui.Context, d designTokens) ui.Element {
	e.Radius(workspaceRadius).Clip().Background(workspacePaneBg(c, d)).Border(1, d.CardBorder)
	if d.Dark {
		e.Shadow(0, 4, 20, -4, ui.RGBA(0, 0, 0, 0.36)).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.04))
	} else {
		e.Shadow(0, 2, 12, -2, ui.RGBA(15, 23, 42, 0.08))
	}
	return e
}

// applyCardChrome 为分组面板与卡片提供 Tern 极细 1px 发丝线与克制立体感。
func applyCardChrome(e ui.Element, d designTokens) ui.Element {
	e.Radius(cardRadius).Background(d.Surface).Border(1, d.Line1)
	if !d.Dark {
		e.Shadow(0, 1, 2, 0, d.CardShadow)
	}
	return e
}

// pageHeader Tern 紧凑页头：15px 标题 + 12px 说明 + 右侧 28px 动作区，不浪费垂直空间。
func pageHeader(c *ui.Context, title, subtitle string, actions func()) {
	d := design(c)
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Wrap().Children(func() {
		ui.Column(c).Grow(1).MinWidth(160).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(sectionSize).FontWeight(600).SingleLine()
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.35)
			}
		})
		if actions != nil {
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(actions)
		}
	})
}

type buttonKind int

const (
	secondary buttonKind = iota
	primary
	ghost
	destructive
	dangerSolid
)

// actionButton 严格对齐 Tern --ctl-h: 28px / --fs-chrome: 13px 无边框平底按钮。
func actionButton(c *ui.Context, label, icon string, kind buttonKind) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Gap(6).Height(controlHeight).Padding(0, 10).Radius(controlRadius).
		FontSize(bodySize)
	bg, fg := d.Line1, d.Text2
	switch kind {
	case primary:
		bg, fg = d.AccentFill, d.OnAccent
	case ghost:
		bg, fg = ui.Transparent, d.Text3
	case destructive:
		bg, fg = d.DangerSoft, d.Danger
	case dangerSolid:
		bg, fg = d.Danger, d.OnDanger
	}
	hovered := e.Hovered()
	pressed := e.Pressed()
	if hovered {
		switch kind {
		case primary:
			bg = d.AccentHover
		case ghost:
			bg, fg = d.Line1, d.Text
		case destructive:
			bg = mix(d.Canvas, d.Danger, 0.20)
		case dangerSolid:
			bg = d.DangerHover
		default:
			bg, fg = d.Line2, d.Text
		}
	}
	if pressed {
		switch kind {
		case primary:
			bg = d.AccentPressed
		case ghost:
			bg, fg = d.Line2, d.Text
		case destructive:
			bg = mix(d.Canvas, d.Danger, 0.26)
		case dangerSolid:
			bg = d.DangerPressed
		default:
			bg, fg = d.Line3, d.Text
		}
	}
	instant := hovered || pressed
	e.Background(hoverColor(e, "btn-bg", bg, instant)).
		TextColor(hoverColor(e, "btn-fg", fg, instant))
	applyPressScale(c, e)
	e.Children(func() {
		if icon != "" {
			ui.Icon(c, icons[icon]).FontSize(iconSm)
		}
		txt := ui.Text(c, label).SingleLine().LetterSpacing(chromeTrack)
		if kind == primary || kind == dangerSolid {
			txt.FontWeight(600)
		} else {
			txt.FontWeight(500)
		}
	})
	return e
}

// iconButton 24×24 轻量图标按钮（Tern sm 变体），带非对称悬停与 0.97 按压反馈。
func iconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(compactControlHeight, compactControlHeight).Center().Radius(controlRadius)
	bg, fg := ui.Transparent, d.Text3
	hovered, pressed := e.Hovered(), e.Pressed()
	if hovered {
		bg, fg = d.HoverSurface, d.Text
	}
	if pressed {
		bg, fg = d.PressedSurface, d.Text
	}
	e.Background(hoverColor(e, "ib-bg", bg, hovered || pressed)).
		TextColor(hoverColor(e, "ib-fg", fg, hovered || pressed))
	applyPressScale(c, e)
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(iconMd) })
	return e
}

// surfaceIconButton 28×28 柔和表面图标按钮，与 28px 常规控件齐平。
func surfaceIconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(controlHeight, controlHeight).Center().Radius(controlRadius)
	bg, fg, border := d.Line1, d.Text2, d.Line2
	if !d.Dark {
		bg = d.Surface
	}
	hovered, pressed := e.Hovered(), e.Pressed()
	if hovered {
		bg, fg, border = d.HoverSurface, d.Text, d.Line3
	}
	if pressed {
		bg, fg, border = d.PressedSurface, d.Text, d.Line3
	}
	instant := hovered || pressed
	e.Background(hoverColor(e, "sib-bg", bg, instant)).
		TextColor(hoverColor(e, "sib-fg", fg, instant)).
		Border(1, hoverColor(e, "sib-bd", border, instant))
	applyPressScale(c, e)
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(iconMd) })
	return e
}

func dangerIconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(controlHeight, controlHeight).Center().Radius(controlRadius)
	bg, fg := ui.Transparent, d.Text3
	hovered, pressed := e.Hovered(), e.Pressed()
	if hovered {
		bg, fg = d.DangerSoft, d.Danger
	}
	if pressed {
		bg, fg = mix(d.Canvas, d.Danger, 0.22), d.Danger
	}
	e.Background(hoverColor(e, "dib-bg", bg, hovered || pressed)).
		TextColor(hoverColor(e, "dib-fg", fg, hovered || pressed))
	applyPressScale(c, e)
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(iconMd) })
	return e
}

// statusPill 克制语义色 + 6px 圆点 + 11px 胶囊。
func statusPill(c *ui.Context, state wsl.State, label string) {
	d := design(c)
	dot, fg, bg := d.Text3, d.Text3, d.SubtleFill
	switch state {
	case wsl.Running:
		dot, fg, bg = d.Success, d.Success, d.SuccessSoft
	case wsl.Transition:
		dot, fg, bg = d.Warning, d.Warning, d.WarningSoft
	}
	ui.Row(c).Gap(5).Padding(2, 8).Radius(pillRadius).Background(bg).Shrink(0).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(dot).Shrink(0)
		ui.Text(c, label).FontSize(captionSize).FontWeight(500).TextColor(fg).SingleLine()
	})
}

func panel(c *ui.Context) ui.Element {
	d := design(c)
	return applyCardChrome(ui.Column(c).FillWidth().Gap(14).Padding(16, 18), d)
}

func settingGroup(c *ui.Context) ui.Element {
	d := design(c)
	return applyCardChrome(ui.Column(c).FillWidth().Gap(0), d)
}

func settingGroupLabel(c *ui.Context, label string) {
	d := design(c)
	ui.Text(c, label).FontSize(captionSize).FontWeight(600).TextColor(d.Text3).Padding(0, 4)
}

func settingRow(c *ui.Context, title, description string, control func()) {
	d := design(c)
	ui.Row(c).FillWidth().Padding(11, 14).Gap(16).AlignItems(ui.Center).Wrap().Children(func() {
		ui.Column(c).Grow(1).MinWidth(160).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(bodySize).FontWeight(500)
			if description != "" {
				ui.Text(c, description).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.35)
			}
		})
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
	})
}

// sectionHeading 紧凑分组标题与辅助说明。
func sectionHeading(c *ui.Context, title, description, _ string) {
	d := design(c)
	ui.Column(c).Grow(1).Gap(2).Children(func() {
		ui.Text(c, title).FontSize(cardTitleSize).FontWeight(600)
		if description != "" {
			ui.Text(c, description).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.35)
		}
	})
}

func field(c *ui.Context, key, label, hint string, value *string) ui.Element {
	var result ui.Element
	d := design(c)
	ui.Column(c).Gap(5).Children(func() {
		ui.Text(c, label).FontSize(metaSize).FontWeight(500).TextColor(d.Text2)
		input := ui.TextInput(c.Key(key), value).Label(label).Height(controlHeight).Padding(0, 10).Radius(controlRadius).
			Background(d.FieldBg).Border(1, d.Line2).FontSize(bodySize)
		result = input
		if input.Focused() {
			input.Border(1, d.Accent)
		}
		if hint != "" {
			ui.Text(c, hint).FontSize(captionSize).TextColor(d.Text3)
		}
	})
	return result
}

func compactInput(c *ui.Context, key, label string, value *string, width float32) ui.Element {
	d := design(c)
	input := ui.TextInput(c.Key(key), value).Label(label).Width(width).Height(controlHeight).Padding(0, 10).Radius(controlRadius).
		Background(d.FieldBg).Border(1, d.Line2).FontSize(bodySize)
	if input.Focused() {
		input.Border(1, d.Accent)
	}
	return input
}

// editor 渲染等宽多行编辑框。height <= 0 时由外层 Grow(1) 撑满。
// resetTop 只在调用方确认需要回到首行时传 true。
func editor(c *ui.Context, key, label string, value *string, height float32, resetTop ...bool) ui.Element {
	d := design(c)
	ed := ui.TextArea(c.Key(key), value).Label(label).Font(monoFont).FontSize(metaSize).
		Padding(12).Radius(rowRadius).Background(d.FieldBg).Border(1, d.Line2).
		TextColor(d.Text)
	if height > 0 {
		ed.Height(height)
	} else {
		ed.Grow(1).MinHeight(0)
	}
	if len(resetTop) > 0 && resetTop[0] {
		ed.SetTextSelection(0, 0)
	}
	if ed.Focused() {
		ed.Border(1, d.Accent)
	}
	return ed
}

func separator(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Background(design(c).Line1)
}

func insetSeparator(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Padding(0, 14).Children(func() {
		ui.Box(c).Height(1).FillWidth().Background(design(c).Line1)
	})
}

const noticeDisplayLimit = 8 << 10

// truncateNotice 只限制界面展示长度；完整输出仍保留在状态中，避免超长文本拖垮布局。
func truncateNotice(text string) string {
	if len(text) <= noticeDisplayLimit {
		return text
	}
	cut := noticeDisplayLimit
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n…（内容过长，仅显示前 8 KiB）"
}

func notice(c *ui.Context, text string, failure bool) {
	if text == "" {
		return
	}
	d := design(c)
	bg, fg, icon, border := d.AccentSoft, d.Accent, "info", mix(d.AccentSoft, d.Accent, 0.22)
	if failure {
		bg, fg, icon, border = d.DangerSoft, d.Danger, "alert", mix(d.DangerSoft, d.Danger, 0.22)
	}
	ui.Row(c).Gap(8).Padding(8, 12).Radius(rowRadius).Background(bg).Border(1, border).AlignItems(ui.Start).
		Transition(errorBannerTransition()).Children(func() {
		ui.Icon(c, icons[icon]).FontSize(iconSm).TextColor(fg).Shrink(0)
		ui.Text(c, truncateNotice(text)).Grow(1).FontSize(metaSize).TextColor(fg).LineHeight(1.4)
	})
}

func badge(c *ui.Context, text string, fg, bg ui.Color) {
	ui.Text(c, text).SingleLine().FontSize(captionSize).FontWeight(500).Padding(2, 7).Radius(pillRadius).TextColor(fg).Background(bg).Shrink(0)
}

func tabs(c *ui.Context, key string, index *int, labels ...string) {
	tabsChanged(c, key, index, nil, labels...)
}

// tabsChanged Tern 紧凑 28px 分段控件（发丝线边框 + 柔和激活底色 + 非对称悬停）。
func tabsChanged(c *ui.Context, key string, index *int, changed func(int), labels ...string) {
	d := design(c)
	ui.Row(c.Key(key)).Height(controlHeight).Gap(2).Padding(2).Radius(controlRadius).
		Background(d.TrackBg).Border(1, d.Line2).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			selected := *index == i
			e := ui.ButtonBase(c.Key(i)).Label(label).Height(controlHeight-6).Padding(0, 9).Radius(4).
				FontSize(metaSize).AccessSelected(selected)
			bg, fg := ui.Transparent, d.Text3
			if selected {
				bg = d.Surface
				if d.Dark {
					bg = d.Inset
				}
				fg = d.Text
			} else if e.Hovered() {
				bg, fg = d.HoverSurface, d.Text
			}
			e.Background(hoverColor(e, "tab-bg", bg, selected || e.Hovered())).
				TextColor(hoverColor(e, "tab-fg", fg, selected || e.Hovered()))
			e.Children(func() {
				t := ui.Text(c, label).SingleLine()
				if selected {
					t.FontWeight(600)
				} else {
					t.FontWeight(500)
				}
			}).OnClick(func() {
				*index = i
				if changed != nil {
					changed(i)
				}
			})
		}
	})
}

// segmentedTabsFull 宽撑满 28px 等分分段栏，用于详情检查器顶部的概览 / 配置 / 管理切换。
func segmentedTabsFull(c *ui.Context, key string, index *int, labels ...string) {
	d := design(c)
	ui.Row(c.Key(key)).FillWidth().Height(controlHeight).Gap(2).Padding(2).Radius(controlRadius).
		Background(d.TrackBg).Border(1, d.Line2).Children(func() {
		for i, label := range labels {
			selected := *index == i
			e := ui.ButtonBase(c.Key(i)).Label(label).Grow(1).MinWidth(0).Height(controlHeight-6).Justify(ui.Center).
				Padding(0, 8).Radius(4).FontSize(metaSize).AccessSelected(selected)
			bg, fg := ui.Transparent, d.Text3
			if selected {
				bg = d.Surface
				if d.Dark {
					bg = d.Inset
				}
				fg = d.Text
			} else if e.Hovered() {
				bg, fg = d.HoverSurface, d.Text
			}
			e.Background(hoverColor(e, "stab-bg", bg, selected || e.Hovered())).
				TextColor(hoverColor(e, "stab-fg", fg, selected || e.Hovered()))
			e.Children(func() {
				t := ui.Text(c, label).SingleLine()
				if selected {
					t.FontWeight(600)
				} else {
					t.FontWeight(500)
				}
			}).OnClick(func() {
				*index = i
			})
		}
	})
}
