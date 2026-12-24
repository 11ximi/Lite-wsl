package app

import (
	"math"
	"strings"

	"github.com/11ximi/lite-ui/appearanceui"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
)

// themeOption 是设置页的一个主题条目：跟随系统、浅色或深色。
type themeOption struct{ ID, Name string }

// themeOptions 固定顺序：跟随系统、浅色、深色（Arc 主题；配色通过强调色与字体定制）。
func themeOptions() []themeOption {
	return []themeOption{{"system", "跟随系统"}, {"light", "浅色"}, {"dark", "深色"}}
}

func themeIndex(id string) int {
	for i, o := range themeOptions() {
		if o.ID == id {
			return i
		}
	}
	return 0
}

// systemDark 返回系统外观；真实应用注入 mygo 的读数，测试沿用 tester 的 Dark。
func (a *App) systemDark() bool {
	c := ui.Current()
	if a.SystemDark != nil {
		return a.SystemDark()
	}
	return c.Theme().Dark
}

// currentTheme 解析当前主题；system 跟随系统，light/dark 固定外观。
func (a *App) currentTheme() theme.Theme {
	t := theme.Resolve(a.Settings.Theme, a.systemDark())
	if accent := theme.NormalizeAccent(a.Settings.AccentColor); accent != "" {
		t.Accent = accent
	}
	return t
}

// currentUIFont 返回界面字体栈；自定义字体作为首选，并始终保留内置回退栈。
func (a *App) currentUIFont() string {
	custom := strings.TrimSpace(a.Settings.FontFamily)
	if custom == "" {
		return uiFont
	}
	return custom + ", " + uiFont
}

// ApplyTheme 通过注入的函数应用主题，避免测试环境触碰桌面 API。
func (a *App) ApplyTheme() {
	if a.ThemeApply == nil {
		return
	}
	a.ThemeApply(theme.Normalize(a.Settings.Theme))
}

// SetTheme 选择设置页第 idx 个条目，立即生效并持久化。
func (a *App) SetTheme(idx int) {
	opts := themeOptions()
	if idx < 0 || idx >= len(opts) {
		idx = 0
	}
	a.ThemeIdx = idx
	a.Settings.Theme = opts[idx].ID
	a.ThemeSetting = a.Settings.Theme
	a.ApplyTheme()
	a.persistTheme()
	a.invalidate()
}

// SetThemeID 按 ID 选择主题；未知 ID 回退默认主题。
func (a *App) SetThemeID(id string) {
	id = theme.Normalize(id)
	a.Settings.Theme = id
	a.ThemeSetting = id
	a.ThemeIdx = themeIndex(id)
	a.ApplyTheme()
	a.persistTheme()
	a.invalidate()
}

// persistTheme 在切换后立即写入设置；失败时保留内存选择并提示。
// SetAccentColor 校验并立即应用自定义强调色；空字符串恢复主题默认强调色。
func (a *App) SetAccentColor(value string) {
	value = strings.TrimSpace(value)
	if value != "" {
		if !theme.ValidAccent(value) {
			a.SettingsErr = a.t("Accent color must be #RRGGBB")
			return
		}
		value = theme.NormalizeAccent(value)
	}
	a.Settings.AccentColor = value
	a.AccentDraft = value
	a.persistTheme()
	if a.SettingsErr == "" {
		a.ApplyTheme()
	}
	a.invalidate()
}

// fontChoices 缓存并返回本机已安装字体列表（以及当前设置值），供设置页直接选择。
func (a *App) fontChoices() []string {
	if a.FontChoicesLoaded {
		return a.FontChoices
	}
	a.FontChoices = appearanceui.InstalledFonts(a.Settings.FontFamily, a.ListFonts)
	a.FontChoicesLoaded = true
	return a.FontChoices
}

// SetFontFamily 校验并立即应用自定义界面字体；空字符串恢复内置字体栈。
func (a *App) SetFontFamily(value string) {
	value = strings.TrimSpace(value)
	if !theme.ValidFontFamily(value) {
		a.SettingsErr = a.t("Invalid font family: up to 64 characters, no control characters, quotes, commas or semicolons.")
		return
	}
	a.Settings.FontFamily = value
	a.FontDraft = value
	a.persistTheme()
	if a.SettingsErr == "" {
		a.ApplyTheme()
	}
	a.invalidate()
}

// windowMaterialMode 返回规范化的窗口材质设置（glass / transparent / opaque）。
func (a *App) windowMaterialMode() string {
	switch strings.ToLower(strings.TrimSpace(a.Settings.WindowMaterial)) {
	case "transparent":
		return "transparent"
	case "opaque":
		return "opaque"
	default:
		return "glass"
	}
}

// materialOpacityValue 返回限制在可读范围 [0.50, 0.95] 内的材质不透明度。
func (a *App) materialOpacityValue() float64 {
	if a.Settings.MaterialOpacity <= 0 {
		return 0.72
	}
	if a.Settings.MaterialOpacity < 0.50 {
		return 0.50
	}
	if a.Settings.MaterialOpacity > 0.95 {
		return 0.95
	}
	return a.Settings.MaterialOpacity
}

// ApplyMaterial 通过注入回调更新窗口底层材质与背景色。
func (a *App) ApplyMaterial() {
	if a.MaterialApply != nil {
		a.MaterialApply(a.windowMaterialMode(), a.materialOpacityValue())
	}
}

// SetWindowMaterial 即时切换窗口材质（glass / transparent / opaque）并持久化。
func (a *App) SetWindowMaterial(mode string) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "transparent":
		a.Settings.WindowMaterial = "transparent"
	case "opaque":
		a.Settings.WindowMaterial = "opaque"
	default:
		a.Settings.WindowMaterial = "glass"
	}
	a.persistTheme()
	a.ApplyMaterial()
	a.invalidate()
}

func (a *App) materialOpacitySignal() *ui.Signal[float64] {
	if a.materialOpacitySig == nil {
		a.materialOpacitySig = ui.NewSignal(a.materialOpacityValue())
	}
	return a.materialOpacitySig
}

// SetMaterialOpacity 即时更新材质不透明度（0.50–0.95）并持久化。
// 仅通过细粒度 materialOpacitySig 驱动壳层着色与滑杆重绘，不触发全局 revision 重建或 DWM Vibrancy 闪烁。
func (a *App) SetMaterialOpacity(opacity float64) {
	if opacity < 0.50 {
		opacity = 0.50
	}
	if opacity > 0.95 {
		opacity = 0.95
	}
	opacity = math.Round(opacity*100) / 100
	if opacity == a.Settings.MaterialOpacity {
		return
	}
	a.Settings.MaterialOpacity = opacity
	a.materialOpacitySignal().Set(opacity)
	a.persistTheme()
	if a.SettingsErr != "" {
		a.invalidate()
	}
}

func (a *App) persistTheme() {
	if a.Store == nil {
		return
	}
	v := a.Settings
	v.Theme = theme.Normalize(v.Theme)
	if e := a.Store.Save(v); e != nil {
		a.SettingsErr = e.Error()
		return
	}
	a.SettingsErr = ""
}

type designKey struct {
	theme  theme.Theme
	tokens designTokens
	font   string
}

func (a *App) designKey() designKey {
	c := ui.Current()
	t := a.currentTheme()
	_ = c.Theme().Dark // 跟随系统外观变化；主题变更由 revision 触发。
	return designKey{theme: t, tokens: tokensFor(t, t.Appearance == "dark"), font: a.currentUIFont()}
}

func (a *App) configureDesign(_ ...*ui.Context) {
	c := ui.Current()
	applied := a.designKey()
	applyDesign(c, a, applied)
	ui.OnCleanup(func() { designStore.Delete(c) })
	// Effect 监听 revision 与窗口主题，但仅在派生令牌变化时重设主题，避免自触发循环。
	ui.Effect(func() {
		a.revisionSignal().Get()
		next := a.designKey()
		if next == applied {
			return
		}
		applied = next
		applyDesign(c, a, next)
	})
}

func applyDesign(c *ui.Context, a *App, state designKey) {
	d := state.tokens
	designStore.Store(c, designState{theme: state.theme, tokens: d, app: a})
	base := ui.LightTheme()
	if d.Dark {
		base = ui.DarkTheme()
	}
	base.Dark = d.Dark
	base.Background, base.Surface = d.Canvas, d.Surface
	base.SurfaceHover, base.SurfacePressed = d.HoverSurface, d.PressedSurface
	base.Text, base.TextMuted, base.Border = d.Text, d.Muted, d.Border
	base.Accent, base.AccentHover = d.AccentFill, d.AccentHover
	base.AccentPressed, base.AccentText = d.AccentPressed, d.OnAccent
	base.Success, base.Danger, base.Warning, base.Focus = d.Success, d.Danger, d.Warning, d.Accent
	base.Selection = d.Selection
	base.FontSize, base.Radius, base.Spacing = bodySize, controlRadius, 4
	base.Font = state.font
	c.SetTheme(base)
}
