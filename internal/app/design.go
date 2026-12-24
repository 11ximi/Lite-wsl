package app

import (
	"runtime"
	"sync"
	"unicode/utf8"

	litecomponents "github.com/11ximi/lite-ui/components"
	litetokens "github.com/11ximi/lite-ui/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

// windowMaterialAvailable 标记平台是否支持窗口材质调节（Windows/macOS）；测试可替换。
var windowMaterialAvailable = runtime.GOOS != "linux"

// glassFallback 标记 Windows 10 / 低版本 Windows 11 无系统材质时启用着色器玻璃兜底；测试可替换。
var glassFallback = runtime.GOOS == "windows"

// designTokens 直接复用 github.com/11ximi/lite-ui/tokens.Tokens 语义令牌体系。
type designTokens = litetokens.Tokens

const (
	uiFont   = litetokens.DefaultUIFont
	monoFont = litetokens.DefaultMonoFont

	// Arc 桌面字号与密度基线（复用自 lite-ui/tokens）。
	captionSize   float32 = litetokens.CaptionSize
	metaSize      float32 = litetokens.MetaSize
	bodySize      float32 = litetokens.BodySize
	copySize      float32 = litetokens.CopySize
	cardTitleSize float32 = litetokens.CardTitleSize
	sectionSize   float32 = litetokens.SectionSize
	heroTitleSize float32 = 24
	statValueSize float32 = litetokens.StatValueSize

	chromeTrack float32 = litetokens.ChromeTrack
	titleTrack  float32 = litetokens.TitleTrack

	// 图标字号阶梯。
	iconXs    float32 = litetokens.IconXs
	iconSm    float32 = litetokens.IconSm
	iconMd    float32 = litetokens.IconMd
	iconLg    float32 = litetokens.IconLg
	iconHero  float32 = litetokens.IconHero
	iconEmpty float32 = litetokens.IconEmpty

	// 圆角与尺寸规范。
	chipRadius      float32 = litetokens.ChipRadius
	controlRadius   float32 = litetokens.ControlRadius
	rowRadius       float32 = litetokens.RowRadius
	cardRadius      float32 = litetokens.CardRadius
	workspaceRadius float32 = litetokens.WorkspaceRadius
	dialogRadius    float32 = litetokens.DialogRadius
	pillRadius      float32 = litetokens.PillRadius

	titleBarHeight       float32 = litetokens.TitleBarHeight
	navItemHeight        float32 = litetokens.NavItemHeight
	controlHeight        float32 = litetokens.ControlHeight
	compactControlHeight float32 = litetokens.CompactControlHeight
	largeControl         float32 = litetokens.LargeControlHeight
	statusBarHeight      float32 = litetokens.StatusBarHeight

	pagePadding       float32 = litetokens.PagePadding
	narrowPagePadding float32 = litetokens.NarrowPagePadding
	sidebarWidth      float32 = 228
	railWidth         float32 = 52
)

// designState 保存窗口令牌及应用引用；键为 Context，允许测试并行渲染不同窗口。
type designState struct {
	theme  theme.Theme
	tokens designTokens
	app    *App
}

var designStore sync.Map

func design() designTokens {
	if v, ok := designStore.Load(ui.Current()); ok {
		state := v.(designState)
		if state.app != nil {
			t := state.app.currentTheme()
			if t == state.theme {
				return state.tokens
			}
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

func tokensFor(t theme.Theme, dark bool) designTokens { return litetokens.For(t, dark) }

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

func mix(a, b s.Color, t float32) s.Color { return litetokens.Mix(a, b, t) }
func luminance(c s.Color) float64         { return litetokens.Luminance(c) }
func contrast(a, b s.Color) float64       { return litetokens.Contrast(a, b) }
func ensureContrast(fg, bg s.Color, dark bool) s.Color {
	return litetokens.EnsureContrast(fg, bg, dark)
}
func readableOn(bg s.Color) s.Color { return litetokens.ReadableOn(bg) }

func pagePadFor(width float32) float32 {
	if width < 1000 {
		return narrowPagePadding
	}
	return pagePadding
}

func sidebarBase(shell, accent s.Color, dark bool) s.Color {
	return litetokens.SidebarBase(shell, accent, dark)
}
func neutralGlass(c s.Color, amount float32) s.Color { return litetokens.NeutralGlass(c, amount) }
func shellBaseFor(shell, accent s.Color, dark bool) s.Color {
	return litetokens.SidebarBase(shell, accent, dark)
}
func sidebarSurface(d designTokens) s.Color { return litetokens.SidebarBase(d.Shell, d.Accent, d.Dark) }
func activeMaterialParams(c *ui.Context) (mode string, opacity float64, vibrancy, fallbackGlass, allowTransparent bool) {
	mode = litetokens.MaterialGlass
	opacity = litetokens.MaterialDefaultOpacity
	if a := currentApp(); a != nil {
		mode = a.windowMaterialMode()
		opacity = a.materialOpacityValue()
	}
	if c == nil {
		return mode, opacity, false, false, false
	}
	prefs := ui.Untrack(func() ui.Preferences { return c.Preferences() })
	if prefs.ReduceTransparency || prefs.HighContrast {
		return litetokens.MaterialOpaque, opacity, false, false, false
	}
	vibrancy = c.Vibrancy().Peek()
	fallbackGlass = glassFallback && !vibrancy
	allowTransparent = windowMaterialAvailable
	return mode, opacity, vibrancy, fallbackGlass, allowTransparent
}

func shellChrome(d designTokens) s.Color {
	mode, op, vib, _, allowTrans := activeMaterialParams(ui.Current())
	return litetokens.ShellChromeWith(d, mode, op, vib, allowTrans)
}

func glassActive(c *ui.Context) bool {
	mode, _, vib, fallback, _ := activeMaterialParams(c)
	return mode == litetokens.MaterialGlass && (vib || fallback)
}

func shellGlassActive(c *ui.Context) bool {
	mode, _, vib, fallback, allowTrans := activeMaterialParams(c)
	return (mode == litetokens.MaterialGlass && (vib || fallback)) || (mode == litetokens.MaterialTransparent && allowTrans)
}

func glassLine(d designTokens, fallback s.Color) s.Color {
	if !shellGlassActive(ui.Current()) {
		return fallback
	}
	if d.Dark {
		return d.Text.Alpha(0.10)
	}
	return s.RGBA(15, 23, 42, 0.10)
}

func workspacePaneBg(d designTokens) s.Color {
	if !glassActive(ui.Current()) {
		return d.WorkspaceBg
	}
	base := neutralGlass(d.WorkspaceBg, 0.85)
	if d.Dark {
		// lite-wsl 工作区内包含资源卡片与图表，采用更通透的 0.42 暗色玻璃纸面
		// （叠加 0.27 外壳后约 0.58），避免右侧整体发黑发闷同时保持 >10:1 文字对比度。
		return s.RGBA(base.R, base.G, base.B, 0.42)
	}
	return s.RGBA(base.R, base.G, base.B, 0.70)
}

func cardGlassBg(d designTokens) s.Color {
	if !glassActive(ui.Current()) {
		return d.Surface
	}
	if d.Dark {
		// 深色玻璃下采用轻盈白雾提亮，让卡片自然浮出通透工作区，不再叠加发暗。
		return d.Text.Alpha(0.045)
	}
	return s.RGBA(255, 255, 255, 0.44)
}

// shellActiveBg / shellHoverBg / shellFieldBg 与 lite-music 保持同一套白雾半透明公式，
// 避免在磨砂侧栏与顶栏上贴出深色或实心色块。
func shellActiveBg(d designTokens) s.Color {
	if !shellGlassActive(ui.Current()) {
		return d.SidebarActive
	}
	if d.Dark {
		return d.Text.Alpha(0.13)
	}
	return s.RGBA(255, 255, 255, 0.78)
}

func shellFieldBg(d designTokens) s.Color {
	if !shellGlassActive(ui.Current()) {
		return d.FieldBg
	}
	if d.Dark {
		return d.Text.Alpha(0.07)
	}
	return s.RGBA(255, 255, 255, 0.55)
}

func shellHoverBg(d designTokens) s.Color {
	if !shellGlassActive(ui.Current()) {
		return d.HoverSidebar
	}
	if d.Dark {
		return d.Text.Alpha(0.075)
	}
	return s.RGBA(255, 255, 255, 0.42)
}

func shellPressedBg(d designTokens) s.Color {
	if !shellGlassActive(ui.Current()) {
		return d.PressedSurface
	}
	if d.Dark {
		return d.Text.Alpha(0.15)
	}
	return s.RGBA(255, 255, 255, 0.84)
}

func cardGlassHoverBg(d designTokens) s.Color {
	if !glassActive(ui.Current()) {
		return d.HoverSurface
	}
	if d.Dark {
		return d.Text.Alpha(0.08)
	}
	return s.RGBA(255, 255, 255, 0.62)
}

func cardGlassPressedBg(d designTokens) s.Color {
	if !glassActive(ui.Current()) {
		return d.PressedSurface
	}
	if d.Dark {
		return d.Text.Alpha(0.11)
	}
	return s.RGBA(255, 255, 255, 0.76)
}

func glassWellBg(d designTokens) s.Color {
	if !glassActive(ui.Current()) {
		return d.WellBg
	}
	if d.Dark {
		return s.RGBA(0, 0, 0, 0.14)
	}
	return s.RGBA(15, 23, 42, 0.035)
}

func glassFieldBg(d designTokens) s.Color {
	if !glassActive(ui.Current()) {
		return d.FieldBg
	}
	if d.Dark {
		return s.RGBA(0, 0, 0, 0.22)
	}
	return s.RGBA(255, 255, 255, 0.64)
}

func panelGlassMaterial(d designTokens) ui.Material {
	c := ui.Current()
	mode := litetokens.MaterialGlass
	if a := currentApp(); a != nil {
		mode = a.windowMaterialMode()
	}
	var reduceTrans, highContrast bool
	if c != nil {
		prefs := ui.Untrack(func() ui.Preferences { return c.Preferences() })
		reduceTrans, highContrast = prefs.ReduceTransparency, prefs.HighContrast
	}
	return litetokens.PanelGlassMaterial(d, mode, reduceTrans, highContrast)
}

func fallbackShellMaterial(d designTokens) ui.Material {
	mode, op, vib, fallback, _ := activeMaterialParams(ui.Current())
	if vib || !fallback {
		return nil
	}
	return litetokens.FallbackShellMaterial(d, mode, op)
}

func windowRootTransparent(c *ui.Context) bool {
	mode, _, vib, _, allowTrans := activeMaterialParams(c)
	switch mode {
	case litetokens.MaterialGlass:
		return vib
	case litetokens.MaterialTransparent:
		return allowTrans
	default:
		return false
	}
}

// tintedSurface 为页面内整块区域提供带透明度的主题色；玻璃材质生效时只叠加半透明底色，
// 让下层玻璃透出来，不透明/纯透明/无障碍降级环境保持原色不透明。
func tintedSurface(d designTokens, col s.Color, darkAlpha, lightAlpha float32) s.Color {
	mode, _, vib, fallback, _ := activeMaterialParams(ui.Current())
	if mode != litetokens.MaterialGlass || (!vib && !fallback) {
		return col
	}
	alpha := darkAlpha
	if !d.Dark {
		alpha = lightAlpha
	}
	return s.RGBA(col.R, col.G, col.B, alpha)
}

func settingsGlassBg(d designTokens) s.Color { return litetokens.SettingsGlassBg(d) }
func modalGlassBg(d designTokens) s.Color    { return litetokens.ModalGlassBg(d) }
func modalSidebarBg(d designTokens) s.Color  { return litetokens.ModalSidebarBg(d) }

// applyWorkspaceCard 为右侧 Arc 圆角内容工作区提供统一边框与轻阴影。
func applyWorkspaceCard(e ui.Element, d designTokens, bg s.Color) ui.Element {
	attrs := []s.Attr{s.Radius(workspaceRadius), s.Overflow(s.Clip), s.Background(bg), s.BorderWidth(1), s.BorderColor(glassLine(d, d.CardBorder))}
	if d.Dark {
		attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 24, Spread: -6, Color: s.RGBA(0, 0, 0, 0.42)},
			s.BoxShadow{Y: 1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, 0.08), Inset: true}))
	} else {
		attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: -4, Color: s.RGBA(15, 23, 42, 0.10)}))
	}
	return e.Style(attrs...)
}

// applyCardChrome 为分组面板与卡片提供 1 DIP 发丝线与半透明磨砂玻璃底（无材质时自动回退实底）。
func applyCardChrome(e ui.Element, d designTokens) ui.Element {
	attrs := []s.Attr{s.Radius(cardRadius), s.Background(cardGlassBg(d)), s.BorderWidth(1), s.BorderColor(glassLine(d, d.Line1))}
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

type buttonKind = litecomponents.ButtonKind

const (
	secondary   = litecomponents.ButtonSecondary
	primary     = litecomponents.ButtonPrimary
	ghost       = litecomponents.ButtonGhost
	destructive = litecomponents.ButtonDestructive
	dangerSolid = litecomponents.ButtonDangerSolid
)

func actionButton(label, icon string, kind buttonKind) ui.Element {
	d := design()
	e := litecomponents.ActionButton(d, kind, "", label, icon)
	if !shellGlassActive(ui.Current()) {
		return e
	}
	switch kind {
	case secondary:
		e.Style(
			s.Background(shellFieldBg(d)),
			s.BorderWidth(1), s.BorderColor(glassLine(d, d.Line1)),
			s.Hover(s.Background(shellActiveBg(d)), s.TextColor(d.Text)),
			s.Pressed(s.Background(shellPressedBg(d)), s.TextColor(d.Text)),
		)
	case ghost:
		e.Style(
			s.Hover(s.Background(shellHoverBg(d)), s.TextColor(d.Text)),
			s.Pressed(s.Background(shellActiveBg(d)), s.TextColor(d.Text)),
		)
	}
	return e
}

func iconButton(label, icon string) ui.Element {
	d := design()
	e := litecomponents.IconButton(d, label, icon)
	if shellGlassActive(ui.Current()) {
		e.Style(
			s.Hover(s.Background(shellHoverBg(d)), s.TextColor(d.Text)),
			s.Pressed(s.Background(shellActiveBg(d)), s.TextColor(d.Text)),
		)
	}
	return e
}

func dangerIconButton(label, icon string) ui.Element {
	return litecomponents.DangerIconButton(design(), label, icon)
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
	return input.OnChange(func() { *value = model.Peek() })
}

func field(key, label, hint string, value *string) ui.Element {
	var result ui.Element
	d := design()
	model := bindStringModel(value)
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Text(label).Style(s.FontSize(metaSize), s.FontWeight(500), s.TextColor(d.Text2))
		input := ui.TextInput(model).Key(key).Label(label).Style(s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.Background(glassFieldBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2), s.Focused(s.BorderColor(d.Accent)), s.FontSize(bodySize))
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
	input := ui.TextInput(model).Key(key).Label(label).Style(s.Width(width), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.Background(glassFieldBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2), s.Focused(s.BorderColor(d.Accent)), s.FontSize(bodySize))
	return bindTextInput(input, value, model)
}

// editor 渲染等宽多行编辑框。height <= 0 时由外层 Grow(1) 撑满。
func editor(key, label string, value *string, height float32, resetTop ...bool) ui.Element {
	d := design()
	model := bindStringModel(value)
	attrs := []s.Attr{s.Font(monoFont), s.FontSize(metaSize), s.Padding(12), s.Radius(rowRadius), s.Background(glassFieldBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2), s.TextColor(d.Text), s.Focused(s.BorderColor(d.Accent))}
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
	litecomponents.InsetDivider(design())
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
	litecomponents.Notice(design(), truncateNotice(text), failure)
}

func badge(text string, fg, bg s.Color) {
	litecomponents.Badge(text, fg, bg)
}

func tabs(key string, index *int, labels ...string) {
	tabsChanged(key, index, nil, labels...)
}

func tabsChanged(key string, index *int, changed func(int), labels ...string) {
	d := design()
	model := bindIntModel(index)
	ui.Row().Key(key).Style(s.Height(controlHeight), s.Gap(2), s.Padding(2), s.Radius(controlRadius), s.Background(tintedSurface(d, d.TrackBg, 0.30, 0.42)), s.BorderWidth(1), s.BorderColor(d.Line2), s.AlignSelf(s.Start)).Children(func() {
		for i, label := range labels {
			n := i
			e := ui.ButtonBase().Key(n).Label(label).Style(s.Height(controlHeight-6), s.Padding(0, 9), s.Radius(4), s.FontSize(metaSize),
				s.Dynamic(func() s.Attr {
					selected := model.Get() == n
					bg, fg := s.Transparent, d.Text3
					if selected {
						bg, fg = cardGlassBg(d), d.Text
					}
					return s.Of(s.Background(bg), s.TextColor(fg), s.Hover(s.Background(cardGlassHoverBg(d)), s.TextColor(d.Text)))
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
