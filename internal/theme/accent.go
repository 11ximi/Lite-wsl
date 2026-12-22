package theme

import "strings"

// AccentPresets 是设置页提供的强调色预设。
var AccentPresets = []string{"#5E8BFF", "#8B7CFF", "#2DB7A3", "#F59E0B", "#FF6B81", "#38B26F", "#E05D5D", "#C084FC"}

func ValidAccent(s string) bool {
	if s == "" {
		return true
	}
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for _, ch := range s[1:] {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' || ch >= 'A' && ch <= 'F') {
			return false
		}
	}
	return true
}

func NormalizeAccent(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || !ValidAccent(s) {
		return ""
	}
	return strings.ToUpper(s)
}
