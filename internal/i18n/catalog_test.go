package i18n

import (
	"path/filepath"
	"testing"

	"github.com/11ximi/lite-kit/i18n/i18ncheck"
)

func TestCatalogComplete(t *testing.T) {
	i18ncheck.CheckCatalog(t, i18ncheck.Options{
		Dirs:             []string{filepath.Join("..", "..", "internal")},
		Translations:     zhCN,
		MinKeys:          100,
		AllowMethodNames: []string{"t", "tc"},
	})
	if TFor("zh", "Distributions") != "发行版" || TFor("en", "Distributions") != "Distributions" {
		t.Fatal("lookup failed")
	}
	if got := TFor("en", "Version %d", 2); got != "Version 2" {
		t.Fatalf("unexpected formatted string: %q", got)
	}
	if got := TCFor("zh", "Install", "setup"); got != "立即安装" {
		t.Fatalf("context lookup failed: %q", got)
	}
	if got := TFor("zh", "Install"); got != "安装" {
		t.Fatalf("default Install lookup failed: %q", got)
	}
}
