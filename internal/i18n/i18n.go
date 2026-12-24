// Package i18n 以英文原文为键提供中英双语翻译，底层复用 github.com/11ximi/lite-kit/i18n。
package i18n

import (
	"fmt"
	"time"

	kiti18n "github.com/11ximi/lite-kit/i18n"
)

const (
	System  = kiti18n.System
	English = kiti18n.English
	Chinese = kiti18n.Chinese
)

var Languages = kiti18n.Languages

var catalog = kiti18n.New(zhCN)

func Resolve(setting string, preferred []string) string {
	return kiti18n.Resolve(setting, preferred)
}

func SetLanguage(code string)              { catalog.SetLanguage(code) }
func Language() string                     { return catalog.Language() }
func T(text string) string                 { return catalog.T(text) }
func TC(text, context string) string       { return catalog.TC(text, context) }
func Tf(format string, args ...any) string { return catalog.Tf(format, args...) }
func N(text string) string                 { return catalog.N(text) }
func Ago(t, now time.Time) string          { return catalog.Ago(t, now) }
func Date(t time.Time) string              { return catalog.Date(t) }
func Today(t time.Time) string             { return catalog.Today(t) }
func Has(key string) bool                  { return catalog.Has(key) }

// TFor 按显式语言代码（"zh" / "zh-CN" / "en"）翻译英文原文并按需格式化，
// 供每个 App / SetupUI 实例独立持有语言状态（支持并行无头测试）。
func TFor(lang, text string, args ...any) string {
	s := catalog.Translate(lang, text)
	if len(args) == 0 {
		return s
	}
	return fmt.Sprintf(s, args...)
}

// TCFor 按显式语言代码与上下文（"text|context"）翻译英文原文并按需格式化。
func TCFor(lang, text, context string, args ...any) string {
	s := catalog.TranslateContext(lang, text, context)
	if len(args) == 0 {
		return s
	}
	return fmt.Sprintf(s, args...)
}

// CatalogMap returns the English -> zh-CN translation map for static test checks.
func CatalogMap() map[string]string { return zhCN }
