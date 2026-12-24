// Package theme 复用 github.com/11ximi/lite-kit/theme 的 Arc Light / Arc Dark 配色与强调色工具。
package theme

import kittheme "github.com/11ximi/lite-kit/theme"

type Theme = kittheme.Theme

const (
	Default              = kittheme.Default
	DefaultUIFontStack   = kittheme.DefaultUIFontStack
	DefaultMonoFontStack = kittheme.DefaultMonoFontStack
)

var (
	Light         = kittheme.Light
	Dark          = kittheme.Dark
	AccentPresets = kittheme.AccentPresets
)

func Builtin(id string) bool             { return kittheme.Builtin(id) }
func Valid(id string) bool               { return kittheme.Valid(id) }
func Normalize(id string) string         { return kittheme.Normalize(id) }
func IsDark(id string, dark bool) bool   { return kittheme.IsDark(id, dark) }
func Resolve(id string, dark bool) Theme { return kittheme.Resolve(id, dark) }
func ValidAccent(s string) bool          { return kittheme.ValidAccent(s) }
func NormalizeAccent(s string) string    { return kittheme.NormalizeAccent(s) }
func ValidFontFamily(name string) bool   { return kittheme.ValidFontFamily(name) }
