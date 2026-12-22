package app

import (
	"math"
	"sync"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

// designTokens 定义 Arc 风格语义令牌：
// 外层壳层（Shell/Sidebar）、圆角内容工作区（WorkspaceBg/Canvas）、卡片（Surface/Panel）与
// 4 级发丝线（Line1–Line4）、4 级文本及克制语义色均由内置/经典主题派生并保障对比度。
type designTokens struct {
	Dark, Opaque                                                         bool
	Shell, WorkspaceBg, CardBorder, SidebarActive                        s.Color
	Canvas, Sidebar, Panel, Surface, Inset                               s.Color
	SubtleFill, WellBg, TrackBg, ControlBg, FieldBg                      s.Color
	NavSelected, RowSelected, RowSelectedBorder                          s.Color
	Hover, HoverCanvas, HoverSidebar, HoverSurface                       s.Color
	Pressed, PressedSurface                                              s.Color
	Text, Text2, Text3, Text4, Muted                                     s.Color
	Hairline, Line1, Line2, Line3, Line4                                 s.Color
	BorderSubtle, Border, BorderStrong                                   s.Color
	Accent, AccentFill, AccentSoft, AccentHover, AccentPressed, OnAccent s.Color
	Selection                                                            s.Color
	Success, SuccessSoft, Warning, WarningSoft                           s.Color
	Danger, DangerSoft, DangerHover, DangerPressed, OnDanger             s.Color
	CardShadow, ModalBackdrop                                            s.Color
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

	// 圆角与尺寸规范（Arc 风格分层圆角：芯片 6px、控件 8px、内层 10px、卡片 14px、工作区 16px、弹窗 18px）。
	chipRadius      float32 = 6
	controlRadius   float32 = 8
	rowRadius       float32 = 10
	cardRadius      float32 = 14
	workspaceRadius float32 = 16
	dialogRadius    float32 = 18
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

// designState 保存窗口令牌及应用引用；键为 Context，允许测试并行渲染不同窗口。
type designState struct {
	tokens designTokens
	app    *App
}

var designStore sync.Map

func design() designTokens {
	if v, ok := designStore.Load(ui.Current()); ok {
		state := v.(designState)
		if state.app != nil {
			t := state.app.currentTheme()
			return tokensFor(t, t.Appearance == "dark")
		}
		return state.tokens
	}
	return tokensFor(theme.Light, false)
}

func currentApp() *App {
	if v, ok := designStore.Load(ui.Current()); ok {
		return v.(designState).app
	}
	return nil
}

// bindStringModel 把保留引擎的指针字段桥接到原生输入控件的 Signal。
// revision 负责把外部业务写入同步到输入，输入本身不因每次按键而重建。
func bindStringModel(value *string) *ui.Signal[string] {
	model := ui.NewSignal(*value)
	if app := currentApp(); app != nil {
		ui.Watch(func() uint64 { return app.revisionSignal().Get() }, func(uint64, uint64) {
			if v := *value; v != model.Peek() {
				model.Set(v)
			}
		})
	}
	return model
}

func bindBoolModel(value *bool) *ui.Signal[bool] {
	model := ui.NewSignal(*value)
	if app := currentApp(); app != nil {
		ui.Watch(func() uint64 { return app.revisionSignal().Get() }, func(uint64, uint64) {
			if v := *value; v != model.Peek() {
				model.Set(v)
			}
		})
	}
	return model
}

func bindIntModel(value *int) *ui.Signal[int] {
	model := ui.NewSignal(*value)
	if app := currentApp(); app != nil {
		ui.Watch(func() uint64 { return app.revisionSignal().Get() }, func(uint64, uint64) {
			if v := *value; v != model.Peek() {
				model.Set(v)
			}
		})
	}
	return model
}

func modelChanged() {
	if app := currentApp(); app != nil {
		app.invalidate()
	}
}

func tokensFor(t theme.Theme, dark bool) designTokens {
	if theme.Builtin(t.ID) {
		dark = t.ID == "dark" || (t.ID == "system" && dark) || t.ID == ""
	}
	page, sidebar := s.Hex(t.Page), s.Hex(t.Sidebar)
	rawSurface, raise := s.Hex(t.Surface), s.Hex(t.Raise)
	text, accent := s.Hex(t.Text), s.Hex(t.Accent)

	// 保证卡片与详情面板在所有主题下都略亮于 Canvas，形成清晰的表面层级。
	surface := rawSurface
	if dark && luminance(surface) <= luminance(page)+0.002 {
		surface = mix(page, raise, 0.45)
		if luminance(surface) <= luminance(page)+0.001 {
			surface = mix(page, s.RGB(255, 255, 255), 0.04)
		}
	}
	panelSurface := surface

	// 4 级发丝线（对齐 Tern --l1..--l4：6%/9%/14%/22% 浅色、7%/10%/15%/24% 深色）。
	var line1, line2, line3, line4 s.Color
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
		rawBorder := s.Hex(t.Border)
		line1 = mix(surface, rawBorder, 0.42)
		line2 = mix(page, rawBorder, 0.56)
		line3 = mix(page, rawBorder, 0.85)
		line4 = mix(rawBorder, text, 0.20)
	}

	selection := s.Hex(t.Selection)
	// 浅色强调色对比度微调，保障纯白文字 >= 4.5:1。
	if !dark && contrast(s.RGB(255, 255, 255), accent) < 4.6 && contrast(s.RGB(255, 255, 255), accent) >= 3.2 {
		for i := 0; i < 6 && contrast(s.RGB(255, 255, 255), accent) < 4.6; i++ {
			accent = mix(accent, s.RGB(0, 0, 0), 0.04)
		}
	}
	accentFill := accent
	if !dark {
		accentFill = mix(accent, s.RGB(0, 0, 0), 0.08)
	} else {
		// 深色强调色作为背景时需要白色文字达到 4.5:1，逐级加深而不是扩大色相差异。
		for i := 0; i < 8 && contrast(s.RGB(255, 255, 255), accentFill) < 4.5; i++ {
			accentFill = mix(accentFill, s.RGB(0, 0, 0), 0.06)
		}
	}
	accentLift := mix(accentFill, s.RGB(0, 0, 0), 0.10)
	accentDeep := mix(accentFill, s.RGB(0, 0, 0), 0.18)
	if dark {
		accentLift = mix(accentFill, s.RGB(255, 255, 255), 0.12)
		accentDeep = mix(accentFill, s.RGB(0, 0, 0), 0.20)
	}
	accentSoftT := float32(0.11)
	if dark {
		accentSoftT = 0.15
	}

	bg := page
	if contrast(text, surface) < contrast(text, bg) {
		bg = surface
	}
	// 侧栏、顶栏与页脚直接画在强调色壳层（sidebarSurface / Opaque 主题的 Shell）上，
	// 次文字需在壳层底色上同样达到 4.5:1，而不只是页面与卡片底色。
	shellBase := shellBaseFor(sidebar, accent, dark, t.Opaque)
	muted := ensureContrast(s.Hex(t.Muted), bg, dark)
	text2 := mix(text, muted, 0.55)
	if contrast(text2, shellBase) < 4.5 {
		text2 = ensureContrast(text2, shellBase, dark)
	}
	text3 := muted
	if contrast(text3, shellBase) < 4.5 {
		text3 = ensureContrast(text3, shellBase, dark)
	}
	text4 := mix(muted, page, 0.35)
	success := ensureContrast(s.Hex(t.Success), bg, dark)
	warning := ensureContrast(s.Hex(t.Warning), bg, dark)
	danger := ensureContrast(s.Hex(t.Danger), bg, dark)

	dangerHover := mix(danger, s.RGB(0, 0, 0), 0.12)
	dangerPressed := mix(danger, s.RGB(0, 0, 0), 0.22)
	if dark {
		dangerHover = mix(danger, s.RGB(255, 255, 255), 0.12)
		dangerPressed = mix(danger, s.RGB(0, 0, 0), 0.18)
	}

	hoverCanvas := mix(page, text, 0.06)
	hoverSidebar := mix(sidebar, text, 0.07)
	hoverSurface := mix(surface, text, 0.07)
	pressedCanvas := mix(page, text, 0.12)
	pressedSurface := mix(surface, text, 0.13)

	var navSelected, rowSelected, rowSelectedBorder, subtleFill, wellBg, trackBg, controlBg, fieldBg, cardShadow, modalBackdrop s.Color
	if dark {
		navSelected = mix(sidebar, text, 0.11)
		rowSelected = mix(surface, accent, 0.11)
		rowSelectedBorder = mix(line2, accent, 0.32)
		subtleFill = mix(surface, page, 0.45)
		wellBg = mix(page, text, 0.03)
		trackBg = mix(page, sidebar, 0.55)
		controlBg = mix(page, surface, 0.50)
		fieldBg = mix(page, s.RGB(0, 0, 0), 0.22)
		cardShadow = s.RGBA(0, 0, 0, 0.24)
		modalBackdrop = s.RGBA(0, 0, 0, 0.48)
	} else {
		navSelected = mix(sidebar, text, 0.08)
		rowSelected = mix(surface, accent, 0.08)
		rowSelectedBorder = mix(line2, accent, 0.32)
		subtleFill = mix(surface, page, 0.58)
		wellBg = mix(page, s.RGB(0, 0, 0), 0.025)
		trackBg = mix(page, text, 0.05)
		controlBg = surface
		fieldBg = mix(surface, s.RGB(0, 0, 0), 0.04)
		cardShadow = s.RGBA(0, 0, 0, 0.06)
		modalBackdrop = s.RGBA(24, 26, 44, 0.28)
	}

	// Arc 壳层与圆角工作区卡片：经典主题若 Page 与 Sidebar 同色，微调工作区底色以保持层级。
	shell := sidebar
	workspaceBg := page
	var cardBorder, sidebarActive s.Color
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
		Opaque:            t.Opaque,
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

// usageColor 按占用比例返回核心/负载条的颜色：低占用用主题中性色，
// 50% 过渡到警告黄，100% 到危险红；全部取自已校验对比度的主题令牌。
func usageColor(d designTokens, ratio float32) s.Color {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	neutral := mix(d.WellBg, d.Text, 0.30)
	if ratio <= 0.5 {
		return mix(neutral, d.Warning, ratio/0.5)
	}
	return mix(d.Warning, d.Danger, (ratio-0.5)/0.5)
}

// mix 在 sRGB 空间按 t 混合 b 到 a。
func mix(a, b s.Color, t float32) s.Color {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	ch := func(x, y uint8) uint8 { return uint8(float32(x)*(1-t) + float32(y)*t + 0.5) }
	return s.RGB(ch(a.R, b.R), ch(a.G, b.G), ch(a.B, b.B))
}

func linear(v uint8) float64 {
	x := float64(v) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}

func luminance(c s.Color) float64 {
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

func contrast(a, b s.Color) float64 {
	x, y := luminance(a), luminance(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// ensureContrast 把前景色向主文字方向混合，直到与背景达到 4.5:1。
func ensureContrast(fg, bg s.Color, dark bool) s.Color {
	target := s.RGB(0, 0, 0)
	if dark {
		target = s.RGB(255, 255, 255)
	}
	for i := 1; i <= 12 && contrast(fg, bg) < 4.5; i++ {
		fg = mix(fg, target, 0.05)
	}
	return fg
}

// readableOn 按对比度自动选择文字色；纯白已达 4.5:1 时优先纯白。
func readableOn(bg s.Color) s.Color {
	black, white := s.RGB(0, 0, 0), s.RGB(255, 255, 255)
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

// sidebarBase 在主题壳层色上轻微混入强调色：透明玻璃是主体，主题色只作低饱和染色点缀，
// 强调色主要用于按钮、高亮、焦点与状态等前景元素。
func sidebarBase(shell, accent s.Color, dark bool) s.Color {
	amount := float32(0.08)
	if !dark {
		amount = 0.05
	}
	return mix(shell, accent, amount)
}

// shellBaseFor 返回无材质时壳层文字的底色：Opaque 主题实际画在 Shell 上，
// 其余主题画在强调色混合壳层上（与 shellChrome 的不透明分支一致）。
func shellBaseFor(shell, accent s.Color, dark, opaque bool) s.Color {
	if opaque {
		return shell
	}
	return sidebarBase(shell, accent, dark)
}

// sidebarSurface 返回侧栏的强调色基底：与 tokensFor 计算壳层文字对比度时使用同一公式。
func sidebarSurface(d designTokens) s.Color {
	return sidebarBase(d.Shell, d.Accent, d.Dark)
}

// shellChrome 返回外层壳层底色：系统材质可用时以低不透明度中性玻璃透出材质（主题色仅轻微染色），
// 否则回退到不透明的主题壳层。Opaque Glass 等特殊主题保持完全不透明。
func shellChrome(d designTokens) s.Color {
	c := ui.Current()
	if d.Opaque {
		return d.Shell
	}
	base := sidebarSurface(d)
	if c.Vibrancy().Peek() {
		if d.Dark {
			return s.RGBA(base.R, base.G, base.B, 0.22)
		}
		return s.RGBA(base.R, base.G, base.B, 0.36)
	}
	return base
}

// workspacePaneBg 返回主工作区圆角视口底色：系统材质可用时以中性半透明玻璃叠在壳层上
// （Dark 0.58 / Light 0.74，与壳层合成后约 0.67/0.83），仅混入极少量强调色点缀，
// 让玻璃透出材质同时保证页面文字可读。无材质环境或特殊 Opaque 主题使用不透明 WorkspaceBg。
func workspacePaneBg(d designTokens) s.Color {
	c := ui.Current()
	if d.Opaque {
		return d.WorkspaceBg
	}
	if c.Vibrancy().Peek() {
		amount := float32(0.03)
		if !d.Dark {
			amount = 0.02
		}
		base := mix(d.WorkspaceBg, d.Accent, amount)
		if d.Dark {
			return s.RGBA(base.R, base.G, base.B, 0.58)
		}
		return s.RGBA(base.R, base.G, base.B, 0.74)
	}
	return d.WorkspaceBg
}

// tintedSurface 为页面内整块区域提供带透明度的主题色；系统材质可用且非 Opaque 主题时
// 只叠加半透明底色，让下层玻璃透出来，无材质环境或特殊主题保持原色不透明。
func tintedSurface(d designTokens, col s.Color, darkAlpha, lightAlpha float32) s.Color {
	c := ui.Current()
	if !c.Vibrancy().Peek() || d.Opaque {
		return col
	}
	alpha := darkAlpha
	if !d.Dark {
		alpha = lightAlpha
	}
	return s.RGBA(col.R, col.G, col.B, alpha)
}

// settingsGlassBg 是设置页与设置模态专用的玻璃底色：设置内容层级多、容易与下层页面叠层，
// 因此比普通工作区更实（Dark 0.80 / Light 0.88），保留透明玻璃但不直接穿透。
func settingsGlassBg(d designTokens) s.Color {
	if d.Opaque {
		return d.WorkspaceBg
	}
	base := d.WorkspaceBg
	if !d.Dark {
		base = d.Panel
	}
	base = mix(base, d.Accent, 0.02)
	if d.Dark {
		return s.RGBA(base.R, base.G, base.B, 0.80)
	}
	return s.RGBA(base.R, base.G, base.B, 0.88)
}

// modalGlassBg 返回居中悬浮弹窗的半透明磨砂底色，与 glass.Blur 叠加呈现 Arc 质感。
// 弹窗盖在页面上属于叠层，因此使用较高不透明度避免下层页面文字透上来；Opaque 主题保持完全不透明。
func modalGlassBg(d designTokens) s.Color {
	if d.Opaque {
		return d.Surface
	}
	if d.Dark {
		return s.RGBA(d.WorkspaceBg.R, d.WorkspaceBg.G, d.WorkspaceBg.B, 0.86)
	}
	return s.RGBA(d.Panel.R, d.Panel.G, d.Panel.B, 0.90)
}

// modalSidebarBg 返回弹窗左侧栏与悬停滑出侧边栏的半透明底色；Opaque 主题保持不透明。
func modalSidebarBg(d designTokens) s.Color {
	if d.Opaque {
		return d.Shell
	}
	if d.Dark {
		return s.RGBA(d.Shell.R, d.Shell.G, d.Shell.B, 0.86)
	}
	return s.RGBA(d.Shell.R, d.Shell.G, d.Shell.B, 0.91)
}

// applyWorkspaceCard 为右侧 Arc 圆角内容工作区提供统一边框与轻阴影。
func applyWorkspaceCard(e ui.Element, d designTokens, bg s.Color) ui.Element {
	attrs := []s.Attr{s.Radius(workspaceRadius), s.Overflow(s.Clip), s.Background(bg), s.BorderWidth(1), s.BorderColor(d.CardBorder)}
	if d.Dark {
		attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 24, Spread: -6, Color: s.RGBA(0, 0, 0, 0.42)},
			s.BoxShadow{Y: 1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true}))
	} else {
		attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: -4, Color: s.RGBA(15, 23, 42, 0.10)}))
	}
	return e.Style(attrs...)
}

// applyCardChrome 为分组面板与卡片提供 1 DIP 发丝线与克制立体感。
func applyCardChrome(e ui.Element, d designTokens) ui.Element {
	attrs := []s.Attr{s.Radius(cardRadius), s.Background(d.Surface), s.BorderWidth(1), s.BorderColor(d.Line1)}
	if !d.Dark {
		attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Color: d.CardShadow}))
	}
	return e.Style(attrs...)
}

func pageHeader(title, subtitle string, actions func()) {
	d := design()
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(sectionSize), s.FontWeight(600), s.SingleLine(true))
			if subtitle != "" {
				ui.Text(subtitle).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		if actions != nil {
			ui.Row().Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(actions)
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

// actionButton 保留 28 DIP 紧凑按钮尺寸，用原生 Hover/Pressed 状态属性表达反馈。
func actionButton(label, icon string, kind buttonKind) ui.Element {
	d := design()
	e := ui.ButtonBase().Label(label).Style(s.Gap(6), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.FontSize(bodySize))
	bg, fg := d.Line1, d.Text2
	hoverBg, hoverFg := d.Line2, d.Text
	pressedBg, pressedFg := d.Line3, d.Text
	switch kind {
	case primary:
		bg, fg, hoverBg, hoverFg, pressedBg, pressedFg = d.AccentFill, d.OnAccent, d.AccentHover, d.OnAccent, d.AccentPressed, d.OnAccent
	case ghost:
		bg, fg, hoverBg, hoverFg, pressedBg, pressedFg = s.Transparent, d.Text3, d.Line1, d.Text, d.Line2, d.Text
	case destructive:
		bg, fg, hoverBg, pressedBg = d.DangerSoft, d.Danger, mix(d.Canvas, d.Danger, 0.20), mix(d.Canvas, d.Danger, 0.26)
	case dangerSolid:
		bg, fg, hoverBg, pressedBg = d.Danger, d.OnDanger, d.DangerHover, d.DangerPressed
	}
	e.Style(s.Background(bg), s.TextColor(fg),
		s.Hover(s.Background(hoverBg), s.TextColor(hoverFg)),
		s.Pressed(s.Background(pressedBg), s.TextColor(pressedFg)),
		ui.Animate(&ui.Transition{Animation: animColorOut, Colors: true}))
	applyPressScale(e)
	e.Children(func() {
		if icon != "" {
			ui.Icon(icons[icon]).Style(s.FontSize(iconSm))
		}
		weight := s.FontWeight(500)
		if kind == primary || kind == dangerSolid {
			weight = s.FontWeight(600)
		}
		ui.Text(label).Style(s.SingleLine(true), s.LetterSpacing(chromeTrack), weight)
	})
	return e
}

func iconButton(label, icon string) ui.Element {
	d := design()
	e := ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(compactControlHeight), s.Height(compactControlHeight), s.Align(s.Center), s.Justify(s.Center), s.Radius(controlRadius))
	e.Style(s.Background(s.Transparent), s.TextColor(d.Text3),
		s.Hover(s.Background(d.HoverSurface), s.TextColor(d.Text)),
		s.Pressed(s.Background(d.PressedSurface), s.TextColor(d.Text)),
		ui.Animate(&ui.Transition{Animation: animHoverOut, Colors: true}))
	applyPressScale(e)
	e.Children(func() { ui.Icon(icons[icon]).Style(s.FontSize(iconMd)) })
	return e
}

func dangerIconButton(label, icon string) ui.Element {
	d := design()
	e := ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(controlHeight), s.Height(controlHeight), s.Align(s.Center), s.Justify(s.Center), s.Radius(controlRadius))
	e.Style(s.Background(s.Transparent), s.TextColor(d.Text3),
		s.Hover(s.Background(d.DangerSoft), s.TextColor(d.Danger)),
		s.Pressed(s.Background(mix(d.Canvas, d.Danger, 0.22)), s.TextColor(d.Danger)),
		ui.Animate(&ui.Transition{Animation: animHoverOut, Colors: true}))
	applyPressScale(e)
	e.Children(func() { ui.Icon(icons[icon]).Style(s.FontSize(iconMd)) })
	return e
}

func statusPill(state wsl.State, label string) {
	d := design()
	dot, fg, bg := d.Text3, d.Text3, d.SubtleFill
	switch state {
	case wsl.Running:
		dot, fg, bg = d.Success, d.Success, d.SuccessSoft
	case wsl.Transition:
		dot, fg, bg = d.Warning, d.Warning, d.WarningSoft
	}
	ui.Row().Style(s.Gap(5), s.Padding(2, 8), s.Radius(pillRadius), s.Background(bg), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot), s.NoShrink(true))
		ui.Text(label).Style(s.FontSize(captionSize), s.FontWeight(500), s.TextColor(fg), s.SingleLine(true))
	})
}

func panel() ui.Element {
	d := design()
	return applyCardChrome(ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(16, 18)), d)
}

func settingGroup() ui.Element {
	d := design()
	return applyCardChrome(ui.Column().Style(s.Width(s.Fill), s.Gap(0)), d)
}

func settingGroupLabel(label string) {
	d := design()
	ui.Text(label).Style(s.FontSize(captionSize), s.FontWeight(600), s.TextColor(d.Text3), s.Padding(0, 4))
}

func settingRow(title, description string, control func()) {
	d := design()
	ui.Row().Style(s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(bodySize), s.FontWeight(500))
			if description != "" {
				ui.Text(description).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(control)
	})
}

func sectionHeading(title, description, _ string) {
	d := design()
	ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
		ui.Text(title).Style(s.FontSize(cardTitleSize), s.FontWeight(600))
		if description != "" {
			ui.Text(description).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
		}
	})
}

func bindTextInput(input ui.Element, value *string, model *ui.Signal[string]) ui.Element {
	// 键入由原生控件持有焦点，只写回业务字段；revision 仅在外部操作时刷新显示。
	return input.OnChange(func() { *value = model.Peek() })
}

func bindTextArea(input ui.Element, value *string, model *ui.Signal[string]) ui.Element {
	return input.OnChange(func() { *value = model.Peek() })
}

func field(key, label, hint string, value *string) ui.Element {
	var result ui.Element
	d := design()
	model := bindStringModel(value)
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Text(label).Style(s.FontSize(metaSize), s.FontWeight(500), s.TextColor(d.Text2))
		input := ui.TextInput(model).Key(key).Label(label).Style(s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.Focused(s.BorderColor(d.Accent)), s.FontSize(bodySize))
		input = bindTextInput(input, value, model)
		result = input
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
		}
	})
	return result
}

func compactInput(key, label string, value *string, width float32) ui.Element {
	d := design()
	model := bindStringModel(value)
	input := ui.TextInput(model).Key(key).Label(label).Style(s.Width(width), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.Focused(s.BorderColor(d.Accent)), s.FontSize(bodySize))
	return bindTextInput(input, value, model)
}

// editor 渲染等宽多行编辑框。height <= 0 时由外层 Grow(1) 撑满。
func editor(key, label string, value *string, height float32, resetTop ...bool) ui.Element {
	d := design()
	model := bindStringModel(value)
	attrs := []s.Attr{s.Font(monoFont), s.FontSize(metaSize), s.Padding(12), s.Radius(rowRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.TextColor(d.Text), s.Focused(s.BorderColor(d.Accent))}
	if height > 0 {
		attrs = append(attrs, s.Height(height))
	} else {
		attrs = append(attrs, s.Grow(1), s.MinHeight(0))
	}
	raw := ui.TextArea(model)
	raw.OnChange(func() { *value = model.Peek() })
	if len(resetTop) > 0 && resetTop[0] {
		raw.SetTextSelection(0, 0)
	}
	return raw.Key(key).Label(label).Style(attrs...)
}

func separator() {
	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(design().Line1))
}

func insetSeparator() {
	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Padding(0, 14)).Children(func() {
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(design().Line1))
	})
}

const noticeDisplayLimit = 8 << 10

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

func notice(text string, failure bool) {
	if text == "" {
		return
	}
	d := design()
	bg, fg, icon, border := d.AccentSoft, d.Accent, "info", mix(d.AccentSoft, d.Accent, 0.22)
	if failure {
		bg, fg, icon, border = d.DangerSoft, d.Danger, "alert", mix(d.DangerSoft, d.Danger, 0.22)
	}
	ui.Row().Style(s.Gap(8), s.Padding(8, 12), s.Radius(rowRadius), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Align(s.Start), errorBannerTransition()).Children(func() {
		ui.Icon(icons[icon]).Style(s.FontSize(iconSm), s.TextColor(fg), s.NoShrink(true))
		ui.Text(truncateNotice(text)).Style(s.Grow(1), s.FontSize(metaSize), s.TextColor(fg), s.LineHeight(1.4))
	})
}

func badge(text string, fg, bg s.Color) {
	ui.Text(text).Style(s.SingleLine(true), s.FontSize(captionSize), s.FontWeight(500), s.Padding(2, 7), s.Radius(pillRadius), s.TextColor(fg), s.Background(bg), s.NoShrink(true))
}

func tabs(key string, index *int, labels ...string) {
	tabsChanged(key, index, nil, labels...)
}

func tabsChanged(key string, index *int, changed func(int), labels ...string) {
	d := design()
	model := bindIntModel(index)
	ui.Row().Key(key).Style(s.Height(controlHeight), s.Gap(2), s.Padding(2), s.Radius(controlRadius), s.Background(d.TrackBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.AlignSelf(s.Start)).Children(func() {
		for i, label := range labels {
			n := i
			e := ui.ButtonBase().Key(n).Label(label).Style(s.Height(controlHeight-6), s.Padding(0, 9), s.Radius(4), s.FontSize(metaSize),
				s.Dynamic(func() s.Attr {
					selected := model.Get() == n
					bg, fg := s.Transparent, d.Text3
					if selected {
						bg, fg = d.Surface, d.Text
						if d.Dark {
							bg = d.Inset
						}
					}
					return s.Of(s.Background(bg), s.TextColor(fg), s.Hover(s.Background(d.HoverSurface), s.TextColor(d.Text)))
				}))
			e.OnClick(func() {
				model.Set(n)
				*index = n
				modelChanged()
				if changed != nil {
					changed(n)
				}
			})
			e.Children(func() {
				ui.Text(label).Style(s.SingleLine(true), s.FontWeight(func() s.Weight {
					if model.Get() == n {
						return 600
					}
					return 500
				}))
			})
		}
	})
}
