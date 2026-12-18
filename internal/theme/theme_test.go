package theme

import (
	"encoding/json"
	"os"
	"testing"
)

// 生成表必须与 docs/classic-themes.json 完全一致，避免手改色值后漂移。
func TestGeneratedThemesMatchClassicJSON(t *testing.T) {
	b, err := os.ReadFile("../../docs/classic-themes.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Themes []struct {
			ID, Name, Appearance                                     string
			Page, Sidebar, Surface, Raise, Border                    string
			Text, Muted, Accent, Success, Warning, Danger, Selection string
		} `json:"themes"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Themes) != len(Themes) {
		t.Fatalf("主题数量不一致: json=%d go=%d", len(doc.Themes), len(Themes))
	}
	for i, want := range doc.Themes {
		got := Themes[i]
		if got.ID != want.ID || got.Name != want.Name || got.Appearance != want.Appearance ||
			got.Page != want.Page || got.Sidebar != want.Sidebar || got.Surface != want.Surface || got.Raise != want.Raise ||
			got.Border != want.Border || got.Text != want.Text || got.Muted != want.Muted || got.Accent != want.Accent ||
			got.Success != want.Success || got.Warning != want.Warning || got.Danger != want.Danger || got.Selection != want.Selection {
			t.Fatalf("第 %d 套主题与 JSON 不一致: %+v", i, got)
		}
	}
	if len(Classic) != 6 || len(Themes) != 6 {
		t.Fatalf("只允许 6 套经典主题: %d/%d", len(Classic), len(Themes))
	}
}

func TestOneDarkProUsesClassicBlueAccent(t *testing.T) {
	th, ok := Lookup("one-dark-pro")
	if !ok || th.Accent != "#61afef" {
		t.Fatalf("One Dark Pro 强调色应为经典蓝 #61afef: %+v", th)
	}
	if th.Appearance != "dark" || Default != "dark" {
		t.Fatalf("默认主题或外观错误: %+v default=%s", th, Default)
	}
}

func TestNormalizeFallsBackToDefault(t *testing.T) {
	for _, id := range []string{"", "dark-catppuccin", "light-nord", "nonsense", "SYSTEM"} {
		if got := Normalize(id); got != Default {
			t.Fatalf("Normalize(%q)=%q，应为 %q", id, got, Default)
		}
	}
	if Normalize("nord") != "nord" || !Valid("system") || !Valid("dark") {
		t.Fatal("合法主题被拒绝")
	}
}

func TestFixedThemesIgnoreSystemAppearance(t *testing.T) {
	for _, th := range Themes {
		if !IsDark(th.ID, false) || !IsDark(th.ID, true) {
			t.Fatalf("%s 应固定为深色", th.ID)
		}
	}
	if !IsDark("system", true) || IsDark("system", false) || !IsDark("dark", false) || IsDark("light", true) {
		t.Fatal("system/light/dark 外观解析错误")
	}
}

func TestExtraThemesAndOpaqueGlass(t *testing.T) {
	if len(Extra) < 10 {
		t.Fatalf("expected at least 10 extra themes, got %d", len(Extra))
	}
	seen := map[string]bool{}
	for _, th := range append(append([]Theme{}, Themes...), Extra...) {
		if seen[th.ID] {
			t.Fatalf("duplicate theme id %q", th.ID)
		}
		seen[th.ID] = true
		if got, ok := Lookup(th.ID); !ok || got.ID != th.ID {
			t.Fatalf("Lookup failed for %q", th.ID)
		}
		if !Valid(th.ID) || Normalize(th.ID) != th.ID {
			t.Fatalf("theme %q should be valid", th.ID)
		}
	}
	glass, ok := Lookup("opaque-glass")
	if !ok || !glass.Opaque || glass.Appearance != "dark" {
		t.Fatalf("opaque glass theme missing: %+v", glass)
	}
	light, ok := Lookup("opaque-glass-light")
	if !ok || !light.Opaque || light.Appearance != "light" {
		t.Fatalf("opaque glass light theme missing: %+v", light)
	}
	for _, id := range []string{"catppuccin-latte", "github-light", "solarized-light", "rose-pine-dawn", "everforest-dark", "kanagawa-wave", "rose-pine", "ayu-mirage", "opaque-glass", "opaque-glass-light"} {
		if _, ok := Lookup(id); !ok {
			t.Fatalf("missing extra theme %q", id)
		}
	}
}

func TestAccentValidationAndNormalization(t *testing.T) {
	for _, good := range []string{"", "#5E8BFF", "#abcdef", "#123456"} {
		if !ValidAccent(good) {
			t.Fatalf("valid accent rejected: %q", good)
		}
	}
	for _, bad := range []string{"5E8BFF", "#12345", "#GGGGGG", "#1234567", "red"} {
		if ValidAccent(bad) {
			t.Fatalf("invalid accent accepted: %q", bad)
		}
	}
	if got := NormalizeAccent("#abcdef"); got != "#ABCDEF" {
		t.Fatalf("normalize=%q", got)
	}
	if got := NormalizeAccent("invalid"); got != "" {
		t.Fatal("invalid accent not normalized to empty")
	}
	if len(AccentPresets) < 6 {
		t.Fatal("expected accent presets")
	}
}
