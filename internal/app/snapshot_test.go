package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

// batchTestBackend 在 fakeBackend 上补出批量采样接口，并允许注入 List 失败与采样行为。
type batchTestBackend struct {
	*fakeBackend
	listErr    error
	batchCalls int
	batch      func(context.Context, []wsl.Distro) (map[string]wsl.Resources, string)
}

func (b *batchTestBackend) List(context.Context) ([]wsl.Distro, error) {
	if b.listErr != nil {
		return nil, b.listErr
	}
	return b.fakeBackend.List(context.Background())
}

func (b *batchTestBackend) BatchResources(ctx context.Context, ds []wsl.Distro) (map[string]wsl.Resources, string) {
	b.batchCalls++
	if b.batch != nil {
		return b.batch(ctx, ds)
	}
	return map[string]wsl.Resources{}, ""
}

// 采样阶段耗尽时间预算时保留已取得的列表与部分资源，只降级为提示，不丢弃整轮结果。
func TestFetchSnapshotSamplingTimeoutKeepsPartialSnapshot(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatalf("测试前提错误: %v", ctx.Err())
	}
	partial := map[string]wsl.Resources{"Ubuntu": {Memory: "MemTotal: 1024 kB", SampledAt: 1}}
	fb := &batchTestBackend{
		fakeBackend: &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}, {Name: "Debian", State: wsl.Running}}},
		batch: func(context.Context, []wsl.Distro) (map[string]wsl.Resources, string) {
			return partial, ""
		},
	}
	snap, err := FetchSnapshot(ctx, fb, true)
	if err != nil {
		t.Fatalf("采样超时不应返回列表错误: %v", err)
	}
	if len(snap.Distros) != 2 {
		t.Fatalf("超时丢弃了发行版列表: %+v", snap.Distros)
	}
	if snap.Resources["Ubuntu"].Memory != "MemTotal: 1024 kB" {
		t.Fatalf("超时丢弃了已取得的资源: %+v", snap.Resources)
	}
	if !snap.SamplingTimeout {
		t.Fatalf("缺少采样超时标记: %+v", snap)
	}
	if strings.Contains(snap.Note, "context") || strings.Contains(snap.Note, "canceled") {
		t.Fatalf("取消/超时原文不应泄漏进提示: %q", snap.Note)
	}
}

// 采样超时文案按当前语言渲染，并与结构化后的原因合并且不暴露退出码。
func TestResourceNoticeLocalizesTimeout(t *testing.T) {
	a := &App{Lang: "zh", ResourceNote: "Ubuntu: 资源采样失败: exit=2", ResourceTimeout: true}
	zh := a.resourceNotice()
	if !strings.Contains(zh, "Ubuntu") || !strings.Contains(zh, "发行版内的资源采样命令执行失败") || !strings.Contains(zh, "采样超时，系统可能繁忙或无响应") || strings.Contains(zh, "exit=") {
		t.Fatalf("中文提示=%q", zh)
	}
	a.Lang = "en"
	en := a.resourceNotice()
	if !strings.Contains(en, "Ubuntu") || !strings.Contains(en, "The resource sampling command failed") || !strings.Contains(en, "Sampling timed out") || strings.Contains(en, "exit=") {
		t.Fatalf("英文提示=%q", en)
	}
	a.ResourceTimeout = false
	if got := a.resourceNotice(); strings.Contains(got, "Sampling timed out") || strings.Contains(got, "exit=") {
		t.Fatalf("无超时时不应追加文案=%q", got)
	}
}

// 列表失败仍然是错误，与采样失败分开报告，不混用采样超时提示。
func TestFetchSnapshotListFailureStaysError(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	fb := &batchTestBackend{
		fakeBackend: &fakeBackend{},
		listErr:     errors.New("未安装 WSL (exit=1)"),
	}
	snap, err := FetchSnapshot(ctx, fb, true)
	if err == nil || !strings.Contains(err.Error(), "未安装 WSL") {
		t.Fatalf("列表失败应原样返回错误: %v", err)
	}
	if snap.Note != "" || fb.batchCalls != 0 {
		t.Fatalf("列表失败后不应继续采样或写入采样提示: note=%q calls=%d", snap.Note, fb.batchCalls)
	}
}

// 非超时的单发行版采样失败同样保留列表与其它发行版结果，只写入资源提示。
func TestFetchSnapshotSamplingFailureKeepsSnapshot(t *testing.T) {
	partial := map[string]wsl.Resources{"Debian": {Memory: "MemTotal: 2048 kB"}}
	fb := &batchTestBackend{
		fakeBackend: &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}, {Name: "Debian", State: wsl.Running}}},
		batch: func(context.Context, []wsl.Distro) (map[string]wsl.Resources, string) {
			return partial, "Ubuntu: 资源采样失败: exit=2"
		},
	}
	snap, err := FetchSnapshot(context.Background(), fb, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Distros) != 2 || len(snap.Resources) != 1 {
		t.Fatalf("采样失败不应丢弃列表或其它发行版结果: %+v", snap)
	}
	if snap.Note != "Ubuntu: 资源采样失败: exit=2" {
		t.Fatalf("note=%q", snap.Note)
	}
	if snap.SamplingTimeout {
		t.Fatalf("普通采样失败不应误标为超时: %+v", snap)
	}
}

// 不需要资源详情的页面只刷新列表，不启动任何按发行版的采样命令。
func TestFetchSnapshotSkipsSamplingWhenNotNeeded(t *testing.T) {
	fb := &batchTestBackend{
		fakeBackend: &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}},
	}
	snap, err := FetchSnapshot(context.Background(), fb, false)
	if err != nil {
		t.Fatal(err)
	}
	if fb.batchCalls != 0 {
		t.Fatalf("列表-only 模式仍发起了采样: %d 次", fb.batchCalls)
	}
	if len(snap.Distros) != 1 || snap.Resources != nil || snap.Note != "" {
		t.Fatalf("列表-only 快照错误: %+v", snap)
	}
}

// 只有资源页/资源详情可见时才采样；从其他页面切回资源页立即请求刷新一次。
func TestResourceSamplingScopeFollowsVisiblePage(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	if !a.NeedsResourceSample() {
		t.Fatal("默认资源页应启用资源采样")
	}
	refreshes := 0
	a.RequestRefresh = func() { refreshes++ }
	tt := ui.NewTester(a.View, 1280, 900)
	tt.Frame()
	if refreshes != 0 {
		t.Fatalf("初始状态已启用采样，不应额外刷新: %d", refreshes)
	}

	a.Page = "settings"
	a.invalidate()
	tt.Frame()
	if a.NeedsResourceSample() {
		t.Fatal("设置页不应采样资源详情")
	}
	if refreshes != 0 {
		t.Fatalf("离开资源页不应触发立即刷新: %d", refreshes)
	}

	a.Page = "distros"
	a.invalidate()
	tt.Frame()
	if !a.NeedsResourceSample() || refreshes != 1 {
		t.Fatalf("回到资源页应立即刷新一次: enabled=%v refreshes=%d", a.NeedsResourceSample(), refreshes)
	}

	a.DetailTab = 1
	a.invalidate()
	tt.Frame()
	if a.NeedsResourceSample() {
		t.Fatal("配置页不应采样资源详情")
	}
	a.DetailTab = 0
	a.invalidate()
	tt.Frame()
	if !a.NeedsResourceSample() || refreshes != 2 {
		t.Fatalf("回到资源监视标签应再次立即刷新: enabled=%v refreshes=%d", a.NeedsResourceSample(), refreshes)
	}
}
