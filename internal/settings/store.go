package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/11ximi/lite-kit/atomicfile"
	"lite-wsl/internal/theme"
)

const (
	DefaultWindowMaterial  = "glass"
	DefaultMaterialOpacity = 0.72
	MinMaterialOpacity     = 0.50
	MaxMaterialOpacity     = 0.95
)

type Settings struct {
	Language    string `json:"language"`
	Theme       string `json:"theme"`
	CloseToTray bool   `json:"closeToTray"`
	// LaunchAtStartup 控制当前用户的开机自启注册表 Run 项；StartMinimized 让开机启动只驻留托盘。
	LaunchAtStartup    bool    `json:"launchAtStartup"`
	StartMinimized     bool    `json:"startMinimized"`
	TerminalCommand    string  `json:"terminalCommand"`
	IDEPath            string  `json:"idePath"`
	PollSeconds        int     `json:"pollSeconds"`
	AutoCheckUpdates   bool    `json:"autoCheckUpdates"`
	AutoInstallUpdates bool    `json:"autoInstallUpdates"`
	Notifications      bool    `json:"notifications"`
	AccentColor        string  `json:"accentColor"`
	FontFamily         string  `json:"fontFamily"`
	WindowMaterial     string  `json:"windowMaterial,omitempty"`
	MaterialOpacity    float64 `json:"materialOpacity,omitempty"`
}

func Defaults() Settings {
	return Settings{
		Language:           "zh",
		Theme:              theme.Default,
		CloseToTray:        true,
		TerminalCommand:    "auto",
		PollSeconds:        2,
		AutoCheckUpdates:   true,
		AutoInstallUpdates: false,
		Notifications:      true,
		WindowMaterial:     DefaultWindowMaterial,
		MaterialOpacity:    DefaultMaterialOpacity,
	}
}

func NormalizeWindowMaterial(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "transparent":
		return "transparent"
	case "opaque":
		return "opaque"
	default:
		return DefaultWindowMaterial
	}
}

func ClampMaterialOpacity(v float64) float64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return DefaultMaterialOpacity
	}
	v = min(max(v, MinMaterialOpacity), MaxMaterialOpacity)
	return math.Round(v*100) / 100
}

type Store struct{ Path string }

func NewStore(dir string) *Store { return &Store{Path: filepath.Join(dir, "settings.json")} }

func (s Settings) Validate() error {
	if s.Language != "zh" && s.Language != "en" {
		return errors.New("语言只能是 zh 或 en")
	}
	if !theme.Valid(s.Theme) {
		return errors.New("主题必须是 system、light、dark 或内置主题之一")
	}
	if s.PollSeconds < 2 || s.PollSeconds > 120 {
		return errors.New("轮询间隔需在 2-120 秒")
	}
	if !theme.ValidAccent(s.AccentColor) {
		return errors.New("强调色必须是 #RRGGBB")
	}
	if !ValidFontFamily(s.FontFamily) {
		return errors.New("字体名称不能包含控制字符、引号、逗号或分号，且不能超过 64 个字符")
	}
	if s.WindowMaterial != "" && s.WindowMaterial != "glass" && s.WindowMaterial != "transparent" && s.WindowMaterial != "opaque" {
		return errors.New("窗口材质必须是 glass、transparent 或 opaque")
	}
	if s.MaterialOpacity != 0 && (math.IsNaN(s.MaterialOpacity) || math.IsInf(s.MaterialOpacity, 0) || s.MaterialOpacity < MinMaterialOpacity || s.MaterialOpacity > MaxMaterialOpacity) {
		return errors.New("材质不透明度需在 0.50-0.95 之间")
	}
	return nil
}

func ValidFontFamily(s string) bool { return theme.ValidFontFamily(s) }

// Load 返回默认值并报告错误；损坏文件会被改名保留，绝不覆盖。
func (s *Store) Load() (Settings, error) {
	def := Defaults()
	b, e := os.ReadFile(s.Path)
	if errors.Is(e, os.ErrNotExist) {
		return def, nil
	}
	if e != nil {
		return def, fmt.Errorf("读取设置失败: %w", e)
	}
	v := def
	if e := json.Unmarshal(b, &v); e != nil {
		backup, re := atomicfile.BackupCorrupt(s.Path)
		if re != nil {
			return def, fmt.Errorf("设置文件损坏且备份失败: %v; %w", re, e)
		}
		return def, fmt.Errorf("设置文件损坏，已备份到 %s: %w", backup, e)
	}
	if v.Language == "" {
		v.Language = def.Language
	}
	// 旧版本或手写的未知主题回退默认，而不是让整份设置失效。
	if v.Theme == "" {
		v.Theme = def.Theme
	}
	v.Theme = theme.Normalize(v.Theme)
	v.AccentColor = theme.NormalizeAccent(v.AccentColor)
	v.FontFamily = strings.TrimSpace(v.FontFamily)
	if !ValidFontFamily(v.FontFamily) {
		v.FontFamily = ""
	}
	v.WindowMaterial = NormalizeWindowMaterial(v.WindowMaterial)
	v.MaterialOpacity = ClampMaterialOpacity(v.MaterialOpacity)
	if v.PollSeconds == 0 {
		v.PollSeconds = def.PollSeconds
	}
	if v.TerminalCommand == "" {
		v.TerminalCommand = def.TerminalCommand
	}
	if e := v.Validate(); e != nil {
		return def, e
	}
	return v, nil
}

func (s *Store) Save(v Settings) error {
	if e := v.Validate(); e != nil {
		return e
	}
	return atomicfile.WriteJSON(s.Path, v, 0o600)
}
