package app

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/theme"
)

// themeOption 是设置页的一个主题条目：内置模式或经典主题。
type themeOption struct{ ID, Name string }

// themeOptions 固定顺序：跟随系统、浅色、深色、6 套经典主题和额外主题。
func themeOptions() []themeOption {
	opts := []themeOption{{"system", "跟随系统"}, {"light", "浅色"}, {"dark", "深色"}}
	for _, id := range theme.Classic {
		if t, ok := theme.Lookup(id); ok {
			opts = append(opts, themeOption{ID: t.ID, Name: t.Name})
		}
	}
	for _, t := range theme.Extra {
		opts = append(opts, themeOption{ID: t.ID, Name: t.Name})
	}
	return opts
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

// currentTheme 解析当前主题；system 跟随系统，经典主题固定外观。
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
			a.SettingsErr = a.t("settings.accentInvalid")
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
	var raw []string
	if a.ListFonts != nil {
		raw = a.ListFonts()
	} else {
		for _, f := range ui.FontFamilies() {
			raw = append(raw, f.Name)
		}
	}
	seen := map[string]bool{}
	choices := make([]string, 0, len(raw)+1)
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || !settings.ValidFontFamily(name) {
			return
		}
		key := strings.ToLower(name)
		if seen[key] {
			return
		}
		seen[key] = true
		choices = append(choices, name)
	}
	if current := strings.TrimSpace(a.Settings.FontFamily); current != "" {
		add(current)
	}
	for _, name := range raw {
		add(name)
	}
	sort.SliceStable(choices, func(i, j int) bool {
		li, lj := strings.ToLower(choices[i]), strings.ToLower(choices[j])
		if li == lj {
			return choices[i] < choices[j]
		}
		return li < lj
	})
	a.FontChoices = choices
	a.FontChoicesLoaded = true
	return choices
}

// SetFontFamily 校验并立即应用自定义界面字体；空字符串恢复内置字体栈。
func (a *App) SetFontFamily(value string) {
	value = strings.TrimSpace(value)
	if !settings.ValidFontFamily(value) {
		a.SettingsErr = a.t("settings.fontInvalid")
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
	tokens designTokens
	font   string
}

func (a *App) designKey() designKey {
	c := ui.Current()
	t := a.currentTheme()
	_ = c.Theme().Dark // 跟随系统外观变化；主题变更由 revision 触发。
	return designKey{tokens: tokensFor(t, t.Appearance == "dark"), font: a.currentUIFont()}
}

func (a *App) configureDesign(_ ...*ui.Context) {
	c := ui.Current()
	applied := a.designKey()
	applyDesign(c, a, applied)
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
	designStore.Store(c, designState{tokens: d, app: a})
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
