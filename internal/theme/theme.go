// Package theme 提供 Arc Light / Arc Dark 两套内置界面配色与强调色工具。
package theme

// Theme 是一套界面配色。所有字段都是 #rrggbb 形式。
type Theme struct {
	ID, Name                       string
	Appearance                     string
	Page, Sidebar, Surface, Raise  string
	Text, Muted, Accent, Selection string
	Success, Warning, Danger       string
}

// Builtin 判断是否为三种内置模式；system 跟随系统，light/dark 使用 Arc 中性主题。
func Builtin(id string) bool { return id == "system" || id == "light" || id == "dark" }

// Valid 判断主题字符串是否可保存。
func Valid(id string) bool { return Builtin(id) }

// Default 是首次启动使用的主题（默认 Arc Dark：中性深色与蓝色强调）。
const Default = "dark"

// Normalize 把空值或未知主题（包括旧版本的第三方主题）回退为默认主题。
func Normalize(id string) string {
	if Valid(id) {
		return id
	}
	return Default
}

// IsDark 报告主题的固定外观；system 由调用方按系统外观决定，未知主题回退默认深色。
func IsDark(id string, systemDark bool) bool {
	switch id {
	case "light":
		return false
	case "dark", "":
		return true
	case "system":
		return systemDark
	}
	return true
}

// Resolve 返回用于绘制的配色。未知主题回退默认深色；空值与 system 按系统外观解析。
func Resolve(id string, systemDark bool) Theme {
	switch id {
	case "light":
		return Light
	case "dark":
		return Dark
	case "", "system":
		if systemDark {
			return Dark
		}
		return Light
	}
	return Dark
}
