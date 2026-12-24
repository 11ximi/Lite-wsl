package theme

import "testing"

func TestBuiltinModesAndFallbacks(t *testing.T) {
	if Default != "dark" || !Valid("system") || !Valid("dark") || !Valid("light") {
		t.Fatal("内置模式校验失败")
	}
	for _, old := range []string{"", "nord", "dracula", "one-dark-pro", "opaque-glass", "SYSTEM"} {
		if Valid(old) || Normalize(old) != Default {
			t.Fatalf("旧/未知主题 %q 应回退默认主题: valid=%v normalize=%q", old, Valid(old), Normalize(old))
		}
	}
	if Normalize("light") != "light" || Normalize("system") != "system" {
		t.Fatal("合法主题被改写")
	}
	if !IsDark("system", true) || IsDark("system", false) || !IsDark("dark", false) || IsDark("light", true) || !IsDark("nord", false) {
		t.Fatal("system/light/dark/未知主题外观解析错误")
	}
	if th := Resolve("light", true); th.ID != "light" {
		t.Fatalf("light 应固定为浅色: %+v", th)
	}
	if th := Resolve("dark", false); th.ID != "dark" {
		t.Fatalf("dark 应固定为深色: %+v", th)
	}
	if th := Resolve("system", false); th.ID != "light" {
		t.Fatalf("system 浅色应解析为 Arc Light: %+v", th)
	}
	if th := Resolve("nord", false); th.ID != "dark" {
		t.Fatalf("未知主题应回退 Arc Dark: %+v", th)
	}
	if Light.Name != "Arc Light" || Light.Appearance != "light" || Dark.Name != "Arc Dark" || Dark.Appearance != "dark" {
		t.Fatalf("Arc 主题元数据错误: light=%+v dark=%+v", Light, Dark)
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
	if got := NormalizeAccent("#ABCDEF"); got != "#abcdef" {
		t.Fatalf("normalize=%q", got)
	}
	if got := NormalizeAccent("invalid"); got != "" {
		t.Fatalf("invalid normalize=%q", got)
	}
	if len(AccentPresets) == 0 {
		t.Fatal("缺少强调色预设")
	}
	for _, hex := range AccentPresets {
		if !ValidAccent(hex) {
			t.Fatalf("预设强调色非法: %q", hex)
		}
	}
}
