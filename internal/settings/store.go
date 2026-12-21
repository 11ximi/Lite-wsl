package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"lite-wsl/internal/theme"
)

type Settings struct {
	Language           string `json:"language"`
	Theme              string `json:"theme"`
	CloseToTray        bool   `json:"closeToTray"`
	TerminalCommand    string `json:"terminalCommand"`
	IDEPath            string `json:"idePath"`
	PollSeconds        int    `json:"pollSeconds"`
	AutoCheckUpdates   bool   `json:"autoCheckUpdates"`
	AutoInstallUpdates bool   `json:"autoInstallUpdates"`
	Notifications      bool   `json:"notifications"`
	AccentColor        string `json:"accentColor"`
	FontFamily         string `json:"fontFamily"`
}

func Defaults() Settings {
	return Settings{Language: "zh", Theme: theme.Default, CloseToTray: true, TerminalCommand: "auto", PollSeconds: 2, AutoCheckUpdates: true, AutoInstallUpdates: false, Notifications: true}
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
	return nil
}

func ValidFontFamily(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	if utf8.RuneCountInString(s) > 64 {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || strings.ContainsRune(",;\"'{}", r) {
			return false
		}
	}
	return true
}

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
		backup := fmt.Sprintf("%s.corrupt-%d", s.Path, time.Now().Unix())
		if re := os.Rename(s.Path, backup); re != nil {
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
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	if e := os.MkdirAll(filepath.Dir(s.Path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(s.Path), ".settings-*.tmp")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if e = f.Chmod(0600); e != nil {
		f.Close()
		return e
	}
	if _, e = f.Write(append(b, '\n')); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(tmp, s.Path)
}
