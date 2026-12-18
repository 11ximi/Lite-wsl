package app

import (
	"context"
	"fmt"
	"lite-wsl/internal/wsl"
	"strings"
	"sync"
	"time"
)

const (
	defaultPollEvery = 2 * time.Second
	// 后台（隐藏/失焦）最少 30 秒，避免后台频繁启动 wsl.exe。
	hiddenMinEvery = 30 * time.Second
)

// FetchResources 在没有批量采样的后端上逐个发行版取资源；只为运行中的发行版执行命令。
func FetchResources(ctx context.Context, b Backend, ds []wsl.Distro) (map[string]wsl.Resources, string) {
	res := map[string]wsl.Resources{}
	var errs []string
	for _, d := range ds {
		if ctx.Err() != nil {
			break
		}
		if d.State != wsl.Running {
			continue
		}
		r, e := b.Resources(ctx, d)
		if e != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", d.Name, e))
			continue
		}
		res[d.Name] = r
	}
	return res, strings.Join(errs, "; ")
}

// Poller 在单个 goroutine 上串行抓取资源快照并按间隔重复。
//
// 生命周期约定：
//   - Stop 只取消上下文并让代际失效，绝不等待 Fetch 或 Apply 返回，因此不会阻塞 UI 事件循环。
//   - 已取消代际的 Fetch 结果不会提交；但已经通过有效性检查的 Apply 仍可能跑完一次，
//     所以 UI 层必须在回调里再次检查窗口存活标志与 Active()。
//   - Fetch/Apply/Timer 必须在 Start 前设置；运行期只改 Configure/Refresh。
//   - 窗口隐藏/失焦只降频（Configure(fg=false)），不清空状态；回到前台立即抓取一次。
type Poller struct {
	// Timer 仅供测试注入假时钟；必须在 Start 前设置。
	Timer func(time.Duration) (<-chan time.Time, func())

	mu                                 sync.Mutex
	busy, stopped, started, foreground bool
	generation                         uint64
	cancel                             context.CancelFunc
	done                               chan struct{}
	wake, retune                       chan struct{}
	Every                              time.Duration
	Fetch                              func(context.Context) (map[string]wsl.Resources, string)
	Apply                              func(map[string]wsl.Resources, string)
}

func NewPoller(every time.Duration, fetch func(context.Context) (map[string]wsl.Resources, string), apply func(map[string]wsl.Resources, string)) *Poller {
	return &Poller{
		Every:      clampInterval(every),
		Fetch:      fetch,
		Apply:      apply,
		stopped:    true,
		foreground: true,
		wake:       make(chan struct{}, 1),
		retune:     make(chan struct{}, 1),
	}
}

// clampInterval 防止 0 或负间隔被 time.Timer 立即触发，变成连续启动 wsl.exe 的忙循环。
func clampInterval(every time.Duration) time.Duration {
	if every <= 0 {
		return defaultPollEvery
	}
	return every
}

// FetchOnce 串行执行一次抓取；已有抓取在跑时直接拒绝，保证并发上限为 1。
func (p *Poller) FetchOnce(ctx context.Context) bool {
	p.mu.Lock()
	if p.busy || p.Fetch == nil || ctx.Err() != nil {
		p.mu.Unlock()
		return false
	}
	p.busy = true
	gen, managed := p.generation, p.started
	fetch, apply := p.Fetch, p.Apply
	p.mu.Unlock()
	// busy 覆盖整个 Fetch+Apply 区间，避免 Apply 期间被外部再次触发。
	defer func() {
		p.mu.Lock()
		p.busy = false
		p.mu.Unlock()
	}()
	res, note := fetch(ctx)
	p.mu.Lock()
	valid := ctx.Err() == nil && (!managed || (!p.stopped && gen == p.generation))
	p.mu.Unlock()
	if valid && apply != nil {
		apply(res, note)
	}
	return true
}

func (p *Poller) Start(parent context.Context) {
	p.mu.Lock()
	if !p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = false
	p.started = true
	p.generation++
	gen := p.generation
	p.Every = clampInterval(p.Every)
	ctx, cancel := context.WithCancel(parent)
	p.cancel = cancel
	p.done = make(chan struct{})
	done := p.done
	// Start 自己会立即抓取一次；丢弃上一轮遗留的合并信号，避免重启后重复启动 wsl.exe。
	drainSignal(p.wake)
	drainSignal(p.retune)
	p.mu.Unlock()
	go p.loop(ctx, cancel, gen, done)
}

func (p *Poller) loop(ctx context.Context, cancel context.CancelFunc, gen uint64, done chan struct{}) {
	defer close(done)
	defer p.exited(gen, cancel)
	p.FetchOnce(ctx)
	for {
		p.mu.Lock()
		every := p.intervalLocked()
		factory := p.Timer
		p.mu.Unlock()
		if factory == nil {
			factory = realTimer
		}
		ch, stop := factory(every)
		select {
		case <-ctx.Done():
			stop()
			return
		case <-p.retune:
			// 只是间隔/前后台变化：按新间隔重新计时，不额外查询 WSL。
			stop()
			continue
		case <-p.wake:
			// 显式刷新（任务完成等）：数据可能已过期，立即抓取。
			stop()
		case <-ch:
		}
		if ctx.Err() != nil {
			return
		}
		p.FetchOnce(ctx)
	}
}

// exited 在循环自然结束时收尾：父上下文取消也要把状态改回 not active，避免 Active() 撒谎。
func (p *Poller) exited(gen uint64, cancel context.CancelFunc) {
	p.mu.Lock()
	if p.generation == gen && !p.stopped {
		p.stopped = true
		p.generation++
		p.cancel = nil
	}
	p.mu.Unlock()
	cancel()
}

func realTimer(d time.Duration) (<-chan time.Time, func()) {
	t := time.NewTimer(d)
	return t.C, func() { t.Stop() }
}

func (p *Poller) intervalLocked() time.Duration {
	every := clampInterval(p.Every)
	if !p.foreground {
		every = max(hiddenMinEvery, every*6)
	}
	return every
}

func drainSignal(ch chan struct{}) {
	select {
	case <-ch:
	default:
	}
}

func signal(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

// Stop 只取消上下文并让代际失效；不等待 Fetch/Apply，因此可以在 UI 事件里调用。
func (p *Poller) Stop() {
	p.mu.Lock()
	p.stopped = true
	p.generation++
	cancel := p.cancel
	p.cancel = nil
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Done 在轮询循环退出后关闭。仅供测试和事件循环结束后的回收使用，不能在 UI 事件中等待。
func (p *Poller) Done() <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.done == nil {
		ch := make(chan struct{})
		close(ch)
		return ch
	}
	return p.done
}

// Configure 调整间隔与前后台状态。回到前台会立即刷新（隐藏期间数据可能过期）；
// 只降频或只改间隔时仅重新计时，不额外查询 WSL。
func (p *Poller) Configure(every time.Duration, foreground bool) {
	every = clampInterval(every)
	p.mu.Lock()
	if p.Every == every && p.foreground == foreground {
		p.mu.Unlock()
		return
	}
	resumed := foreground && !p.foreground
	p.Every, p.foreground = every, foreground
	active := p.started && !p.stopped
	p.mu.Unlock()
	if !active {
		return
	}
	if resumed {
		signal(p.wake)
		return
	}
	signal(p.retune)
}

// Refresh 请求尽快重新抓取；多次调用合并为一次。停止状态下不排队，
// 否则重启时会先立刻抓取一次再被陈旧信号触发第二次。
func (p *Poller) Refresh() {
	p.mu.Lock()
	active := p.started && !p.stopped
	p.mu.Unlock()
	if !active {
		return
	}
	signal(p.wake)
}

func (p *Poller) Active() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.started && !p.stopped
}
