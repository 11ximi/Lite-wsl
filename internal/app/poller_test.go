package app

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lite-wsl/internal/wsl"
)

// fakeTimer 是确定性假时钟的单次计时器：只有测试显式 fire 才会到期。
type fakeTimer struct {
	every   time.Duration
	ch      chan time.Time
	stopped atomic.Bool
}

func (t *fakeTimer) fire() { t.ch <- time.Now() }

type fakeClock struct{ requests chan *fakeTimer }

func newFakeClock() *fakeClock { return &fakeClock{requests: make(chan *fakeTimer, 32)} }

func (c *fakeClock) factory(d time.Duration) (<-chan time.Time, func()) {
	t := &fakeTimer{every: d, ch: make(chan time.Time, 1)}
	c.requests <- t
	return t.ch, func() { t.stopped.Store(true) }
}

// next 等到轮询循环注册下一个计时器；断言失败即表示循环没有按预期等待。
func (c *fakeClock) next(t *testing.T) *fakeTimer {
	t.Helper()
	select {
	case tm := <-c.requests:
		return tm
	case <-time.After(2 * time.Second):
		t.Fatal("轮询器没有注册计时器")
		return nil
	}
}

func waitFetch(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("等待抓取超时")
	}
}

// newCountingPoller 返回一个抓取次数可观测、可被假时钟驱动的轮询器。
func newCountingPoller(t *testing.T, every time.Duration) (*Poller, *fakeClock, <-chan struct{}) {
	t.Helper()
	fetched := make(chan struct{}, 32)
	p := NewPoller(every, func(context.Context) (map[string]wsl.Resources, string) {
		fetched <- struct{}{}
		return nil, ""
	}, nil)
	clock := newFakeClock()
	p.Timer = clock.factory
	t.Cleanup(func() {
		p.Stop()
		select {
		case <-p.Done():
		case <-time.After(2 * time.Second):
			t.Error("轮询循环没有退出")
		}
	})
	return p, clock, fetched
}

func TestFetchResourcesSkipsStoppedDistros(t *testing.T) {
	fb := &fakeBackend{resources: map[string]wsl.Resources{"Ubuntu": {Memory: "1 GB"}}}
	ds := []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}, {Name: "Debian", State: wsl.Stopped}}
	res, note := FetchResources(context.Background(), fb, ds)
	if note != "" {
		t.Fatal(note)
	}
	if _, ok := res["Ubuntu"]; !ok {
		t.Fatal("缺少运行中资源")
	}
	if got := fb.callsOf("resources"); len(got) != 1 || got[0].target != "Ubuntu" {
		t.Fatalf("为已停止发行版发起了查询: %+v", got)
	}
}

func TestFetchResourcesStopsWhenCanceled(t *testing.T) {
	fb := &fakeBackend{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ds := []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}
	if _, _ = FetchResources(ctx, fb, ds); len(fb.callsOf("resources")) != 0 {
		t.Fatal("上下文已取消仍发起查询")
	}
}

// 首次立刻抓取一次，之后严格按配置间隔抓取，不重复启动 wsl.exe。
func TestPollerStartsImmediatelyThenWaitsInterval(t *testing.T) {
	p, clock, fetched := newCountingPoller(t, 3*time.Second)
	p.Start(context.Background())
	waitFetch(t, fetched)
	tm := clock.next(t)
	if tm.every != 3*time.Second {
		t.Fatalf("interval=%v", tm.every)
	}
	tm.fire()
	waitFetch(t, fetched)
	if tm2 := clock.next(t); tm2.every != 3*time.Second {
		t.Fatalf("第二次 interval=%v", tm2.every)
	}
}

// 隐藏/失焦只降频并重新计时，不额外查询 WSL；回到前台立即刷新一次。
func TestPollerHiddenSlowsDownWithoutFetchResumeRefreshes(t *testing.T) {
	p, clock, fetched := newCountingPoller(t, 3*time.Second)
	p.Start(context.Background())
	waitFetch(t, fetched)
	clock.next(t)

	p.Configure(3*time.Second, false)
	slow := clock.next(t)
	if slow.every != 30*time.Second {
		t.Fatalf("后台间隔=%v，期望 30s", slow.every)
	}
	select {
	case <-fetched:
		t.Fatal("降频不应立即抓取")
	default:
	}

	p.Configure(3*time.Second, true)
	waitFetch(t, fetched)
	if resumed := clock.next(t); resumed.every != 3*time.Second {
		t.Fatalf("恢复前台间隔=%v", resumed.every)
	}
}

// 间隔为 0/负数时不能被 time.Timer 立即触发成忙循环。
func TestPollerConfigureClampsZeroInterval(t *testing.T) {
	p, clock, fetched := newCountingPoller(t, time.Hour)
	p.Start(context.Background())
	waitFetch(t, fetched)
	clock.next(t)

	p.Configure(0, true)
	tm := clock.next(t)
	if tm.every != 2*time.Second {
		t.Fatalf("interval=%v，期望 %v", tm.every, 2*time.Second)
	}
}

// 后台间隔下界：即使配置只有 2 秒，隐藏时也至少 30 秒。
func TestPollerHiddenIntervalFloor(t *testing.T) {
	p, clock, fetched := newCountingPoller(t, 2*time.Second)
	p.Start(context.Background())
	waitFetch(t, fetched)
	clock.next(t)
	p.Configure(2*time.Second, false)
	if tm := clock.next(t); tm.every != 30*time.Second {
		t.Fatalf("interval=%v", tm.every)
	}
}

// 多次 Refresh 合并成一次抓取；用会阻塞的计时器工厂证明循环确实在等待。
func TestPollerRefreshCoalesces(t *testing.T) {
	fetched := make(chan struct{}, 8)
	release := make(chan struct{})
	var gate sync.Once
	requests := make(chan *fakeTimer, 8)
	p := NewPoller(time.Hour, func(context.Context) (map[string]wsl.Resources, string) {
		fetched <- struct{}{}
		return nil, ""
	}, nil)
	p.Timer = func(d time.Duration) (<-chan time.Time, func()) {
		tm := &fakeTimer{every: d, ch: make(chan time.Time, 1)}
		requests <- tm
		<-release // 循环停在这里，测试可以确定地检查待处理信号
		return tm.ch, func() {}
	}
	t.Cleanup(func() {
		gate.Do(func() { close(release) })
		p.Stop()
		<-p.Done()
	})
	p.Start(context.Background())
	waitFetch(t, fetched)
	<-requests // 循环现在卡在计时器工厂里

	for i := 0; i < 3; i++ {
		p.Refresh()
	}
	if got := len(p.wake); got != 1 {
		t.Fatalf("合并后的唤醒数=%d，期望 1", got)
	}
	gate.Do(func() { close(release) })
	waitFetch(t, fetched)
	<-requests
	if got := len(p.wake); got != 0 {
		t.Fatalf("唤醒未被消费: %d", got)
	}
}

// 停止状态下 Refresh 不排队：否则重启后会先立即抓取、再被陈旧信号触发第二次。
func TestPollerRefreshWhileStoppedIsDropped(t *testing.T) {
	p := NewPoller(time.Hour, func(context.Context) (map[string]wsl.Resources, string) { return nil, "" }, nil)
	p.Refresh()
	if got := len(p.wake); got != 0 {
		t.Fatalf("停止状态排入了 %d 个唤醒", got)
	}
}

// Stop 不能在 UI 事件循环里等待 Fetch；结果也不得提交给已销毁窗口。
func TestPollerStopDoesNotWaitAndDropsLateResult(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var canceled atomic.Bool
	var applied atomic.Int32
	var alive atomic.Bool
	alive.Store(true)
	var p *Poller
	p = NewPoller(time.Hour, func(ctx context.Context) (map[string]wsl.Resources, string) {
		close(entered)
		<-release // 模拟不响应取消的 WSL 调用
		if ctx.Err() != nil {
			canceled.Store(true)
		}
		return map[string]wsl.Resources{"Ubuntu": {Memory: "late"}}, "late"
	}, func(map[string]wsl.Resources, string) {
		// 与 main.go 相同：回调里再次检查窗口存活与轮询状态。
		if alive.Load() && p.Active() {
			applied.Add(1)
		}
	})
	p.Start(context.Background())
	<-entered

	stopped := make(chan struct{})
	go func() {
		p.Stop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop 阻塞了 UI 事件循环")
	}
	alive.Store(false) // 窗口已销毁
	close(release)
	select {
	case <-p.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("轮询循环没有退出")
	}
	if !canceled.Load() {
		t.Fatal("Fetch 没有收到取消")
	}
	if n := applied.Load(); n != 0 {
		t.Fatalf("停止后仍提交了 %d 次结果", n)
	}
	if p.Active() {
		t.Fatal("停止后 Active 仍为 true")
	}
}

// 父上下文取消后循环退出，Active 不能继续撒谎（否则 UI 会以为仍有轮询在跑）。
func TestPollerInactiveAfterParentCancel(t *testing.T) {
	p, _, fetched := newCountingPoller(t, time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	waitFetch(t, fetched)
	cancel()
	select {
	case <-p.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("父上下文取消后循环没有退出")
	}
	if p.Active() {
		t.Fatal("循环已退出但 Active 仍为 true")
	}
	// 退出后可以重新 Start，且立刻抓取一次。
	p.Start(context.Background())
	waitFetch(t, fetched)
}

// 并发上限为 1：抓取进行中，外部 FetchOnce 必须被拒绝。
func TestPollerRejectsConcurrentFetch(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var inflight, peak atomic.Int32
	var calls atomic.Int32
	p := NewPoller(time.Hour, func(context.Context) (map[string]wsl.Resources, string) {
		n := inflight.Add(1)
		for {
			old := peak.Load()
			if n <= old || peak.CompareAndSwap(old, n) {
				break
			}
		}
		if calls.Add(1) == 2 {
			close(entered)
			<-release
		}
		inflight.Add(-1)
		return nil, ""
	}, nil)
	clock := newFakeClock()
	p.Timer = clock.factory
	t.Cleanup(func() {
		p.Stop()
		<-p.Done()
	})
	p.Start(context.Background())
	clock.next(t).fire()
	<-entered
	if p.FetchOnce(context.Background()) {
		t.Fatal("抓取进行中仍被重入")
	}
	close(release)
	if got := peak.Load(); got != 1 {
		t.Fatalf("并发峰值=%d", got)
	}
}

// 无变化的资源快照仍然交给 Apply；是否重绘由 ApplySnapshot 判定（见 safety_test）。
func TestPollerAppliesEverySuccessfulFetch(t *testing.T) {
	applied := make(chan struct{}, 4)
	res := map[string]wsl.Resources{"Ubuntu": {Memory: "x"}}
	p := NewPoller(time.Hour, func(context.Context) (map[string]wsl.Resources, string) { return res, "" },
		func(map[string]wsl.Resources, string) { applied <- struct{}{} })
	clock := newFakeClock()
	p.Timer = clock.factory
	t.Cleanup(func() { p.Stop(); <-p.Done() })
	p.Start(context.Background())
	waitFetch(t, applied)
	clock.next(t).fire()
	waitFetch(t, applied)
}
