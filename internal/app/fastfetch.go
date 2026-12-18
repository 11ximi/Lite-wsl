package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// distroEmblem 返回发行版卡片用的极简首字母徽记与柔和品牌强调色。
func distroEmblem(name string, d designTokens) (string, ui.Color) {
	trimmed := strings.TrimSpace(name)
	letter := "L"
	if trimmed != "" {
		letter = strings.ToUpper(string([]rune(trimmed)[0]))
	}
	return letter, distroBrandColor(name, d)
}

func distroBrandColor(name string, d designTokens) ui.Color {
	key := strings.ToLower(name)
	switch {
	case strings.Contains(key, "arch"), strings.Contains(key, "kali"):
		return ui.Hex("#36C1DD")
	case strings.Contains(key, "ubuntu"):
		return ui.Hex("#E97343")
	case strings.Contains(key, "debian"):
		return ui.Hex("#E05A6D")
	case strings.Contains(key, "alpine"):
		return ui.Hex("#58A6FF")
	case strings.Contains(key, "fedora"):
		return ui.Hex("#5A8CFF")
	case strings.Contains(key, "suse"):
		return ui.Hex("#5CCB89")
	case strings.Contains(key, "nix"):
		return ui.Hex("#B58EED")
	default:
		return d.Accent
	}
}

// parseWSLVersionSummary 从多行 wsl --version 中提炼干净的 WSL 版本与内核版本，避免原始多行倾倒。
func parseWSLVersionSummary(raw string) (wslVer, kernelVer, winVer string) {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var k, v string
		if idx := strings.IndexAny(line, ":："); idx >= 0 {
			k = strings.ToLower(strings.TrimSpace(line[:idx]))
			v = strings.TrimSpace(line[idx+1:])
		}
		if v == "" {
			continue
		}
		switch {
		case strings.Contains(k, "wsl") && !strings.Contains(k, "wslg") && wslVer == "":
			wslVer = v
		case (strings.Contains(k, "kernel") || strings.Contains(k, "内核")) && kernelVer == "":
			kernelVer = v
		case strings.Contains(k, "windows") && winVer == "":
			winVer = v
		}
	}
	return
}
