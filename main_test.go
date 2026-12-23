package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"

	"lite-wsl/internal/app"
)

func TestShouldHideOnClose(t *testing.T) {
	tests := []struct {
		name                        string
		closeToTray, tray, quitting bool
		want                        bool
	}{
		{"普通关窗隐藏到托盘", true, true, false, true},
		{"退出时必须放行窗口关闭", true, true, true, false},
		{"关闭到托盘未启用", false, true, false, false},
		{"托盘不可用", true, false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldHideOnClose(tt.closeToTray, tt.tray, tt.quitting); got != tt.want {
				t.Fatalf("shouldHideOnClose(%v, %v, %v) = %v, want %v", tt.closeToTray, tt.tray, tt.quitting, got, tt.want)
			}
		})
	}
}

func TestShouldPromptBusyOnClose(t *testing.T) {
	if !shouldPromptBusyOnClose(true, false) {
		t.Fatal("长任务进行中关窗应拦截")
	}
	if shouldPromptBusyOnClose(true, true) {
		t.Fatal("主动退出时不应拦截")
	}
	if shouldPromptBusyOnClose(false, false) {
		t.Fatal("无长任务时不应拦截")
	}
}

func TestThemeSourceIsPureBeforeAppReady(t *testing.T) {
	if got := themeSource("system"); got != mygo.ThemeSystem {
		t.Fatalf("system = %v", got)
	}
	if got := themeSource("one-dark-pro"); got != mygo.ThemeDark {
		t.Fatalf("one-dark-pro = %v", got)
	}
	if got := themeSource("light"); got != mygo.ThemeLight {
		t.Fatalf("light = %v", got)
	}
	if got := themeSource("nonsense"); got != mygo.ThemeDark {
		t.Fatalf("非法主题应回退 One Dark Pro: %v", got)
	}
}

func TestMainWindowKeepsNativeFrameWithHiddenTitleBar(t *testing.T) {
	opts := mainWindowOptions(&app.App{})
	if opts.Title != "Lite WSL" || opts.TitleBarStyle != mygo.TitleBarHidden || opts.TitleBarHeight != 36 {
		t.Fatalf("主窗口选项错误: %+v", opts)
	}
	if opts.MinWidth != 960 || opts.MinHeight != 640 {
		t.Fatalf("窄窗下限不应允许双栏布局被挤压到不可用: %dx%d", opts.MinWidth, opts.MinHeight)
	}
	if opts.Frameless || opts.HideWindowButtons || opts.DisableShadow {
		t.Fatal("不应移除原生边缘、阴影或窗口按钮")
	}
	if opts.Vibrancy != mygo.VibrancyAcrylic {
		t.Fatalf("主窗口应启用 Acrylic 原生玻璃材质: %q", opts.Vibrancy)
	}
}

func TestLegacyForwardTarget(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "lite-wsl.exe")
	renamed := filepath.Join(dir, "LiteWsl.exe")
	if got := legacyForwardTarget(legacy); got != "" {
		t.Fatalf("legacyForwardTarget without LiteWsl.exe = %q, want empty", got)
	}
	if err := os.WriteFile(renamed, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := legacyForwardTarget(legacy); got != renamed {
		t.Fatalf("legacyForwardTarget = %q, want %q", got, renamed)
	}
	if got := legacyForwardTarget(renamed); got != "" {
		t.Fatalf("legacyForwardTarget(%q) = %q, want empty", renamed, got)
	}
	if err := os.Mkdir(filepath.Join(dir, "other.exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := legacyForwardTarget(filepath.Join(dir, "LITE-WSL.EXE")); got != renamed {
		t.Fatalf("legacyForwardTarget uppercase = %q, want %q", got, renamed)
	}
}
