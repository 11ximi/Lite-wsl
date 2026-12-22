package app

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

func applyResourceFailure(a *App, fb *fakeBackend, note string, timeout bool) bool {
	return a.ApplySnapshot(Snapshot{
		Distros:         append([]wsl.Distro(nil), fb.distros...),
		Resources:       map[string]wsl.Resources{},
		Note:            note,
		SamplingTimeout: timeout,
	})
}

func TestResourceNoticeClassifiesErrorsWithoutRawExit(t *testing.T) {
	a := &App{Lang: "zh"}
	a.ResourceNote = "Ubuntu1: 资源采样失败: 命令失败 (exit=4294967295): exit status 0xffffffff"
	zh := a.resourceNotice()
	if !strings.Contains(zh, "Ubuntu1") || !strings.Contains(zh, "WSL 运行异常或没有响应") || !strings.Contains(zh, "重启 WSL") {
		t.Fatalf("中文原因不清晰: %q", zh)
	}
	for _, raw := range []string{"exit=", "4294967295", "0xffffffff", "命令失败"} {
		if strings.Contains(zh, raw) {
			t.Fatalf("中文提示暴露原始错误 %q: %q", raw, zh)
		}
	}

	a.Lang = "en"
	en := a.resourceNotice()
	if !strings.Contains(en, "WSL is failing or not responding") || !strings.Contains(en, "restarting WSL") || strings.Contains(en, "0xffffffff") {
		t.Fatalf("英文原因不清晰: %q", en)
	}

	a.Lang = "zh"
	a.ResourceNote = "Ubuntu1: 资源采样失败: 命令失败 (exit=4294967295): exit status 0xffffffff; Debian: 资源采样失败: 资源输出格式无效; Alpine: 资源采样失败: 命令失败 (exit=2): exit status 2"
	got := a.resourceNotice()
	for _, want := range []string{"Ubuntu1", "Debian", "Alpine", "WSL 运行异常", "采样数据无法解析", "资源采样命令执行失败"} {
		if !strings.Contains(got, want) {
			t.Fatalf("多发行版提示缺少 %q: %q", want, got)
		}
	}
	if strings.Contains(got, "exit=") || strings.Contains(got, "0xffffffff") {
		t.Fatalf("多发行版提示暴露原始错误: %q", got)
	}

	a.ResourceNote = "Ubuntu1: 资源采样失败: 命令失败 (exit=4294967295): x; Debian: 资源采样失败: 命令失败 (exit=4294967295): y"
	grouped := a.resourceNotice()
	if !strings.Contains(grouped, "2 个发行版") || strings.Contains(grouped, "Ubuntu1") {
		t.Fatalf("同类错误未合并: %q", grouped)
	}

	a.ResourceNote = "已有可读提示"
	if a.resourceNotice() != "已有可读提示" {
		t.Fatalf("未知可读提示应保留: %q", a.resourceNotice())
	}
}

func TestResourceNoticeNonRestartableErrorsDoNotOfferRestart(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu1", State: wsl.Running, Version: 2}}}
	for _, raw := range []string{
		"Ubuntu1: 资源采样失败: 资源输出格式无效",
		"Ubuntu1: 资源采样失败: 权限不足 (exit=5): 0x80070005",
		"Ubuntu1: 资源采样失败: 发行版未运行",
	} {
		a, _ := newTestApp(t, fb)
		applyResourceFailure(a, fb, raw, false)
		applyResourceFailure(a, fb, raw, false)
		if a.Confirm != nil {
			t.Fatalf("不可由重启解决的类型不应弹窗: %q", raw)
		}
		if !strings.Contains(a.resourceNotice(), "无需") && !strings.Contains(a.resourceNotice(), "启动") && !strings.Contains(a.resourceNotice(), "不会修改") && !strings.Contains(a.resourceNotice(), "通常无法解决") {
			t.Fatalf("提示缺少针对性建议: %q", a.resourceNotice())
		}
	}
}

func TestRepeatedResourceFailureOffersRestartOnceAndResetsAfterRecovery(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu1", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	raw := "Ubuntu1: 资源采样失败: 命令失败 (exit=4294967295): exit status 0xffffffff"

	applyResourceFailure(a, fb, raw, false)
	if a.Confirm != nil {
		t.Fatal("第一次瞬时失败不应立即弹窗")
	}
	if !applyResourceFailure(a, fb, raw, false) {
		t.Fatal("第二次连续失败打开恢复弹窗时应要求重绘")
	}
	if a.Confirm == nil || a.Confirm.Kind != "restartwsl" {
		t.Fatalf("持续失败未提供 WSL 重启选项: %+v", a.Confirm)
	}
	if len(a.Confirm.Names) != 1 || a.Confirm.Names[0] != "Ubuntu1" {
		t.Fatalf("恢复弹窗未列出受影响发行版: %+v", a.Confirm.Names)
	}
	if got := fb.callsOf("lifecycle:"); len(got) != 0 {
		t.Fatalf("弹窗阶段不应自动重启 WSL: %+v", got)
	}

	tt := ui.NewTester(a.View, 1280, 1000)
	for _, want := range []string{"WSL 可能需要重启", "立即重启 WSL", "稍后手动重启", "不会自动重新启动", "Ubuntu1"} {
		if !tt.HasText(want) {
			t.Fatalf("恢复弹窗缺少 %q: %s", want, texts(tt))
		}
	}
	click(t, tt, "稍后手动重启")
	if a.Confirm != nil {
		t.Fatal("稍后手动重启未关闭弹窗")
	}
	if got := fb.callsOf("lifecycle:"); len(got) != 0 {
		t.Fatalf("选择稍后却执行了重启: %+v", got)
	}

	applyResourceFailure(a, fb, raw, false)
	if a.Confirm != nil {
		t.Fatal("同一故障已选择稍后，不应每个轮询周期重复弹窗")
	}

	// 恢复后再次连续失败，应开始新的一次提示周期。
	applyResourceFailure(a, fb, "", false)
	applyResourceFailure(a, fb, raw, false)
	if a.Confirm != nil {
		t.Fatal("新故障周期第一次失败不应立即弹窗")
	}
	applyResourceFailure(a, fb, raw, false)
	if a.Confirm == nil || a.Confirm.Kind != "restartwsl" {
		t.Fatalf("恢复后再次持续失败未重新提示: %+v", a.Confirm)
	}
}

func TestRepeatedSamplingTimeoutOffersRestart(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu1", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	applyResourceFailure(a, fb, "", true)
	if a.Confirm != nil {
		t.Fatal("单次超时不应立即弹窗")
	}
	applyResourceFailure(a, fb, "", true)
	if a.Confirm == nil || a.Confirm.Kind != "restartwsl" {
		t.Fatalf("连续采样超时未提供重启选项: %+v", a.Confirm)
	}
}

func TestImmediateWSLRestartChecksBusyTasksAndShutsDown(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu1", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	raw := "Ubuntu1: 资源采样失败: 命令失败 (exit=4294967295): exit status 0xffffffff"
	applyResourceFailure(a, fb, raw, false)
	applyResourceFailure(a, fb, raw, false)
	if a.Confirm == nil {
		t.Fatal("缺少重启确认")
	}
	tt := ui.NewTester(a.View, 1280, 1000)

	started := make(chan struct{})
	release := make(chan struct{})
	if _, err := a.Tasks.Submit(context.Background(), "busy", "test", "模拟长任务", func(context.Context, func(string)) error {
		close(started)
		<-release
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	click(t, tt, "立即重启 WSL")
	tt.Frame()
	if a.Confirm == nil || a.Confirm.Err == "" {
		t.Fatalf("有任务运行时未阻止重启: %+v", a.Confirm)
	}
	if !tt.HasText("仍有任务正在运行") {
		t.Fatalf("未提示任务占用: %s", texts(tt))
	}
	if got := fb.callsOf("lifecycle:shutdown"); len(got) != 0 {
		t.Fatalf("任务运行时仍执行了 shutdown: %+v", got)
	}

	close(release)
	waitTask(t, a, tasks.Succeeded)
	click(t, tt, "立即重启 WSL")
	tt.Frame()
	if a.Confirm != nil {
		t.Fatalf("重启成功仍残留弹窗: %+v", a.Confirm)
	}
	if got := fb.callsOf("lifecycle:shutdown"); len(got) != 1 {
		t.Fatalf("立即重启未执行一次全局 shutdown: %+v", got)
	}
	if got := fb.callsOf("lifecycle:start"); len(got) != 0 {
		t.Fatalf("重启 WSL 不应自动启动发行版: %+v", got)
	}
	if a.Toast != "WSL 已重新启动。" {
		t.Fatalf("重启成功提示错误: %q", a.Toast)
	}
	if a.ResourceNote != "" || a.ResourceFailure != 0 || a.ResourcePrompted != "" {
		t.Fatalf("重启后故障状态未清理: note=%q streak=%d prompted=%q", a.ResourceNote, a.ResourceFailure, a.ResourcePrompted)
	}
}

func TestWSLRestartConfirmPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("设置 LITE_WSL_PREVIEW_DIR 可导出重启确认弹窗预览")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"zh", "en"} {
		for _, dark := range []bool{false, true} {
			themeID := map[bool]string{false: "light", true: "dark"}[dark]
			a := previewApp(t)
			a.SetThemeID(themeID)
			if lang == "en" {
				a.SetLanguage(1)
			}
			fb := a.Backend.(*fakeBackend)
			raw := "Ubuntu: 资源采样失败: 命令失败 (exit=4294967295): exit status 0xffffffff"
			applyResourceFailure(a, fb, raw, false)
			applyResourceFailure(a, fb, raw, false)
			if a.Confirm == nil || a.Confirm.Kind != "restartwsl" {
				t.Fatalf("%s 未打开重启确认: %+v", lang, a.Confirm)
			}
			// 用最小窗口尺寸验证中英文本与两个按钮不溢出。
			tt := ui.NewTesterWith(a.View, 960, 640, ui.TesterOptions{Dark: dark})
			tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
			tt.Frame()
			name := "wsl-restart-" + lang + "-" + map[bool]string{false: "light", true: "dark"}[dark] + ".png"
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, tt.Image()); err != nil {
				f.Close()
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// lifecycleFailingBackend 模拟重启失败且错误原文带 Windows 错误码。
type lifecycleFailingBackend struct {
	*fakeBackend
}

func (b *lifecycleFailingBackend) Lifecycle(ctx context.Context, op string, d wsl.Distro) error {
	b.record("lifecycle:"+op, d.Name, "")
	if op == "shutdown" {
		return &fakeStatusError{msg: "命令失败 (exit=5): 访问被拒绝 0x80070005"}
	}
	return nil
}

type fakeStatusError struct{ msg string }

func (e *fakeStatusError) Error() string { return e.msg }

func TestWSLRestartFailureDoesNotExposeRawError(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu1", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	a.Backend = &lifecycleFailingBackend{fakeBackend: fb}
	raw := "Ubuntu1: 资源采样失败: 命令失败 (exit=4294967295): exit status 0xffffffff"
	applyResourceFailure(a, fb, raw, false)
	applyResourceFailure(a, fb, raw, false)
	a.ConfirmRun()
	if !strings.Contains(a.Toast, "重启 WSL 失败") || !strings.Contains(a.Toast, "当前账户无权访问 WSL") {
		t.Fatalf("重启失败提示不可读: %q", a.Toast)
	}
	if strings.Contains(a.Toast, "0x80070005") || strings.Contains(a.Toast, "exit=") || strings.Contains(a.Toast, "命令失败") {
		t.Fatalf("重启失败提示暴露原始错误: %q", a.Toast)
	}
	if a.ResourceRestarting {
		t.Fatal("重启失败后停留于重启中状态")
	}
}
