package app

import (
	"testing"

	"github.com/11ximi/lite-kit/i18n/i18ncheck"
	"lite-wsl/internal/i18n"
)

// 静态 AST 扫描 internal/app 中的字面量词条，确保所有英文源文均有简体中文译文且占位符一致。
func TestViewI18nKeysExist(t *testing.T) {
	i18ncheck.CheckCatalog(t, i18ncheck.Options{
		Dirs:             []string{"."},
		Translations:     i18n.CatalogMap(),
		MinKeys:          100,
		AllowMethodNames: []string{"t", "tc"},
	})
}
