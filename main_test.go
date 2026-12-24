package main

import (
	"flag"
	"testing"

	"github.com/egoist/mygo"
	"lite-wsl/internal/app"
)

// lite-kit 卸载交接启动的静默清理进程参数必须能被标准 flag 解析，否则会直接退出。
func TestSetupFlagsAcceptLiteKitWorkerArgs(t *testing.T) {
	var f setupFlags
	fs := flag.NewFlagSet("lite-wsl", flag.ContinueOnError)
	addSetupFlags(fs, &f)
	args := []string{"--uninstall-worker", "--dir", `D:\LiteWsl`, "--wait-pid", "4321", "--silent", "--remove-user-data"}
	if err := fs.Parse(args); err != nil {
		t.Fatalf("flag parse failed: %v", err)
	}
	if !f.worker || !f.silent || !f.removeData || f.waitPID != 4321 || f.dir != `D:\LiteWsl` {
		t.Fatalf("unexpected parsed flags: %+v", f)
	}
	var g setupFlags
	gs := flag.NewFlagSet("lite-wsl", flag.ContinueOnError)
	addSetupFlags(gs, &g)
	if err := gs.Parse([]string{"--uninstall", "--silent", "--remove-data", "--dir", `D:\LiteWsl`}); err != nil {
		t.Fatalf("flag parse failed: %v", err)
	}
	if !g.uninstall || !g.silent || !g.removeData {
		t.Fatalf("unexpected parsed flags: %+v", g)
	}
}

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
	if got := windowVibrancyFor("glass", true); got != mygo.VibrancyGlass {
		t.Fatalf("支持系统材质时 glass 模式应启用 VibrancyGlass: %q", got)
	}
	if got := windowVibrancyFor("opaque", true); got != mygo.VibrancyNone {
		t.Fatalf("opaque 模式不应启用系统材质: %q", got)
	}
	if got := windowVibrancyFor("glass", false); got != mygo.VibrancyNone {
		t.Fatalf("Win10/无系统材质时不应请求 DWM Vibrancy: %q", got)
	}
	if got := windowBackgroundFor("transparent", true, false); got != "#00000000" {
		t.Fatalf("Windows 透明模式应设透明背景: %q", got)
	}
}
