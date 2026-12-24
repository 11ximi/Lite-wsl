package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

// TestDirectoryRowStateAndDefaultRefresh 守护侧栏行的状态与默认标记刷新：
// List 会对相同 key 且相等的行保留旧元素，状态/默认标记必须进入 directoryRow，
// 否则行会一直显示构建时的旧状态点和旧工具提示。
func TestDirectoryRowStateAndDefaultRefresh(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "archlinux", State: wsl.Running, Version: 2, Default: true},
		{Name: "Ubuntu", State: wsl.Running, Version: 2},
	}}
	a, _ := newTestApp(t, fb)
	a.SetThemeID("dark")
	tt := ui.NewTesterWith(a.View, 1000, 640, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	hoverTip := func(name string) {
		t.Helper()
		tt.MoveTo(ui.Point{X: 700, Y: 500})
		tt.Advance(100 * time.Millisecond)
		if err := tt.Hover(name); err != nil {
			t.Fatalf("悬停 %s 失败: %v", name, err)
		}
		tt.Advance(800 * time.Millisecond)
	}
	hoverTip("archlinux")
	if !tt.HasText("archlinux · 运行中") {
		t.Fatal("初始工具提示应显示运行中")
	}

	// 发行版状态与默认标记变化（后端刷新），目录行应重建并刷新状态与星标。
	fb.mu.Lock()
	fb.distros[0].State = wsl.Stopped
	fb.distros[0].Default = false
	fb.distros[1].Default = true
	fb.mu.Unlock()
	a.Refresh()
	// 真实应用的 async 分支会 Dispatch(invalidate)；headless 同步分支需显式刷新。
	a.invalidate()
	tt.Frame()
	hoverTip("archlinux")
	if tt.HasText("archlinux · 运行中") || !tt.HasText("archlinux · 已停止") {
		t.Fatalf("行工具提示未跟随状态刷新: %s", texts(tt))
	}
	tok := tokensFor(theme.Resolve("dark", false), true)
	img := tt.Image()
	hasStar := func(name string) bool {
		row, ok := tt.AccessNamed(name)
		if !ok {
			t.Fatalf("缺少行: %s", name)
		}
		for y := int(row.Bounds.Y); y < int(row.Bounds.Y+row.Bounds.H); y++ {
			for x := int(row.Bounds.X+row.Bounds.W) - 24; x < int(row.Bounds.X+row.Bounds.W); x++ {
				r, g, b, _ := img.RGBAAt(x, y).RGBA()
				if style.RGB(uint8(r>>8), uint8(g>>8), uint8(b>>8)) == tok.Accent {
					return true
				}
			}
		}
		return false
	}
	if !hasStar("Ubuntu") || hasStar("archlinux") {
		t.Fatal("默认星标应随默认标记移动到新默认发行版行")
	}
}

// TestDetailGlobalConfigStickyBarAndTemplateRefresh 守护详情工作区的全局 .wslconfig 区块：
// 它位于 workspaceBodyKey 驱动的 DynamicOn 内，key 必须覆盖错误/提示/脏状态/模板预览变化，
// 且底部保存条要自行跟随 revision。
func TestDetailGlobalConfigStickyBarAndTemplateRefresh(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2, Default: true}}}
	a, _ := newTestApp(t, fb)
	doc, e := config.Parse([]byte("[wsl2]\nmemory = 4GB\n"))
	if e != nil {
		t.Fatal(e)
	}
	a.WSLConfig = doc
	a.WSLConfigText = string(doc.Bytes())
	a.WSLConfigOriginal = a.WSLConfigText
	a.Select("Ubuntu")
	a.Page = "distros"
	a.DetailTab = 1
	a.ConfigSubTab = 0
	tt := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if tt.HasText(a.t("Unsaved changes")) {
		t.Fatal("未修改时不应显示未保存提示")
	}
	a.WSLConfigText = "[wsl2]\nmemory = 8GB\n"
	a.invalidate()
	tt.Frame()
	if !tt.HasText(a.t("Unsaved changes")) {
		t.Fatal("修改后底部保存条未刷新未保存状态")
	}
	click(t, tt, a.t("Everyday development"))
	tt.Frame()
	if !tt.HasText(a.t("Changes apply to the draft only and are not written yet.")) {
		t.Fatal("模板预览未在详情工作区刷新")
	}
}

// TestWSLConfigEditorRefreshesOnTyping 守护 .wslconfig 直接编辑层：输入只改文本信号，
// 但未保存标记、清空按钮、统计与保存可用性都要随 revision 刷新。
func TestWSLConfigEditorRefreshesOnTyping(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	doc, e := config.Parse(nil)
	if e != nil {
		t.Fatal(e)
	}
	a.WSLConfig = doc
	a.WSLConfigText = ""
	a.WSLConfigOriginal = ""
	a.OpenWSLConfigEditor()
	tt := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if tt.HasText(a.t("Unsaved changes")) {
		t.Fatal("初始空文本不应显示未保存")
	}
	if _, ok := tt.AccessNamed(a.t("Clear file")); ok {
		t.Fatal("空文本不应出现清空按钮")
	}
	tt.Type("memory = 4GB")
	tt.Frame()
	if a.WSLConfigText != "memory = 4GB" {
		t.Fatalf("输入未进入草稿: %q", a.WSLConfigText)
	}
	if !tt.HasText(a.t("Unsaved changes")) {
		t.Fatal("输入后未保存标记未刷新")
	}
	if _, ok := tt.AccessNamed(a.t("Clear file")); !ok {
		t.Fatal("输入后清空按钮未出现")
	}
	if !tt.HasText(fmt.Sprintf(a.t("%d lines · %d bytes"), 1, len("memory = 4GB"))) {
		t.Fatalf("行数/字节统计未刷新: %s", texts(tt))
	}
}

// TestActionEditorShowsValidationError 守护动作编辑对话框的校验提示：
// 对话框内容只在打开时挂载，保存失败的错误文本需要绑定 revision。
func TestActionEditorShowsValidationError(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	a.Page = "actions"
	tt := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	click(t, tt, a.t("Add action"))
	click(t, tt, a.t("Save action"))
	tt.Frame()
	if a.ActionErr == "" || !a.ActionEditorOpen {
		t.Fatalf("空动作应校验失败并保持对话框打开: err=%q open=%v", a.ActionErr, a.ActionEditorOpen)
	}
	if !tt.HasText(a.ActionErr) {
		t.Fatalf("校验失败提示未显示: %s", texts(tt))
	}
}

// TestConfirmReplacedWhileOpenRefreshesDialog 守护确认对话框内容跟随 Confirm 目标：
// 停止确认打开期间任务忙碌并请求退出时，Confirm 被 quit 替换，界面必须重建为新确认，
// 否则会展示旧确认文案却由 ConfirmRun 执行新操作。
func TestConfirmReplacedWhileOpenRefreshesDialog(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTesterWith(a.View, 1200, 840, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	a.AskLifecycle("stop", a.Distros[0])
	a.invalidate()
	tt.Frame()
	if !tt.HasText(a.t("Stopping %s terminates all its processes; unsaved work is lost.", "Ubuntu")) {
		t.Fatal("停止确认未显示")
	}
	release := make(chan struct{})
	defer close(release)
	a.Tasks.Submit(context.Background(), "busy", "x", "长任务", func(context.Context, func(string)) error { <-release; return nil })
	a.RequestQuit()
	tt.Frame()
	if tt.HasText(a.t("Stopping %s terminates all its processes; unsaved work is lost.", "Ubuntu")) || !tt.HasText(a.t("Tasks are still running. Quitting releases this app's polling and background resources but does not stop WSL jobs. Quit anyway?")) {
		t.Fatalf("确认框未随确认目标刷新: %s", texts(tt))
	}
}
