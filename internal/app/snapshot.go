package app

import (
	"context"
	"errors"
	"slices"
	"time"

	"lite-wsl/internal/wsl"
)

// SnapshotTimeout 包住一整轮列表与资源采样；即使到期也不会丢弃已取得的数据。
const SnapshotTimeout = 25 * time.Second

type Snapshot struct {
	Distros   []wsl.Distro
	Resources map[string]wsl.Resources
	Note      string
	// SamplingTimeout 表示本轮采样耗尽了时间预算；文案在展示层按当前语言渲染，
	// 与后端原文 Note 分开，避免把中文提示写进英文界面。
	SamplingTimeout bool
}

// FetchSnapshot 一次抓取发行版列表与资源。
//
// sampleResources 为 false 时只抓取列表，跳过为每个运行中发行版启动 Linux 采样；
// 资源详情只在真正可见时才有必要采集。列表失败仍是错误，采样失败/超时只进入提示字段：
// 这样 CPU 满载等导致的慢采样不会连带丢弃列表与已经采到的部分资源。
func FetchSnapshot(ctx context.Context, b Backend, sampleResources bool) (Snapshot, error) {
	ds, e := b.List(ctx)
	if e != nil {
		return Snapshot{}, e
	}
	var resources map[string]wsl.Resources
	var note string
	timedOut := false
	if sampleResources {
		if batch, ok := b.(interface {
			BatchResources(context.Context, []wsl.Distro) (map[string]wsl.Resources, string)
		}); ok {
			resources, note = batch.BatchResources(ctx, ds)
		} else {
			resources, note = FetchResources(ctx, b, ds)
		}
		timedOut = errors.Is(ctx.Err(), context.DeadlineExceeded)
	}
	return Snapshot{Distros: ds, Resources: resources, Note: note, SamplingTimeout: timedOut}, nil
}

// NeedsResourceSample 报告当前界面是否需要为运行中发行版采集资源详情。
// 只在 UI 主线程写入 samplingResources，轮询 goroutine 通过原子读取，避免跨线程读界面字段。
func (a *App) NeedsResourceSample() bool { return a.samplingResources.Load() }

// SetWindowVisible 通知应用主窗口显隐状态：窗口隐藏到托盘期间暂停 Linux 资源采样，
// 避免后台频繁唤醒发行版与重建不可见的资源监控子树；回到前台后立即恢复采样。
func (a *App) SetWindowVisible(visible bool) {
	a.windowHidden.Store(!visible)
	a.syncResourceSampling()
}

// syncResourceSampling 根据当前可见内容切换采样范围：只有主窗口可见且处于发行版工作台
// 的资源页（或资源详情弹窗）时才采集详情，其他页面或隐藏到托盘时只保留列表刷新。
// 从不需要变为需要时立即请求一次刷新，避免回到资源页后还要等下一个轮询周期。
func (a *App) syncResourceSampling() {
	want := !a.windowHidden.Load() && a.Page == "distros" && (a.DetailTab == 0 || a.ResourceModal != "")
	if want == a.samplingResources.Load() {
		return
	}
	a.samplingResources.Store(want)
	if want && a.RequestRefresh != nil {
		a.RequestRefresh()
	}
}

// resourceNotice 及故障分类在 resource_errors.go；这里只负责合成快照状态。

func distrosEqual(a, b []wsl.Distro) bool {
	return slices.Equal(a, b)
}

func resourceEqual(a, b wsl.Resources) bool {
	return a.Memory == b.Memory &&
		a.Disk == b.Disk &&
		a.Load == b.Load &&
		a.SampledAt == b.SampledAt &&
		a.DistroCPUTicks == b.DistroCPUTicks &&
		a.VMCPUTicks == b.VMCPUTicks &&
		a.CPUCores == b.CPUCores &&
		a.DistroRSSBytes == b.DistroRSSBytes &&
		a.NetRxBytes == b.NetRxBytes &&
		a.NetTxBytes == b.NetTxBytes &&
		a.HasNet == b.HasNet &&
		a.UptimeSeconds == b.UptimeSeconds &&
		a.HasProcesses == b.HasProcesses &&
		slices.Equal(a.CPUCoreTicks, b.CPUCoreTicks) &&
		slices.Equal(a.Processes, b.Processes)
}

func resourcesEqual(a, b map[string]wsl.Resources) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || !resourceEqual(va, vb) {
			return false
		}
	}
	return true
}

// ApplySnapshot 同时更新发行版、默认项和资源，结果未变化时不要求重绘。
func (a *App) ApplySnapshot(s Snapshot) bool {
	changed := !(distrosEqual(a.Distros, s.Distros) && resourcesEqual(a.Resources, s.Resources) && a.ResourceNote == s.Note && a.ResourceTimeout == s.SamplingTimeout && a.ListErr == "")
	if changed {
		previous, _ := a.SelectedDistro()
		a.Loading = false
		a.Distros = s.Distros
		a.Resources = s.Resources
		a.recordResourceHistory()
		a.RebuildResourceLabels()
		a.ResourceNote = s.Note
		a.ResourceTimeout = s.SamplingTimeout
		a.ListErr = ""
		a.validateSelection()
		if current, ok := a.SelectedDistro(); ok && identity(previous) != identity(current) {
			a.LoadDetails()
		}
		if a.Page == "distros" && a.DetailTab == 1 && a.ConfigSubTab == 1 {
			if current, ok := a.SelectedDistro(); ok {
				a.EnsureDistroConfigLoaded(current)
			}
		}
	}
	// 相同故障提示不会改变资源状态，仍需累计连续失败次数，否则重复失败永远不弹恢复提示。
	a.trackResourceFailure(s.Note, s.SamplingTimeout)
	if a.maybeOfferWSLRestart() {
		changed = true
	}
	return changed
}
func (a *App) validateSelection() {
	if a.Selected == "" {
		return
	}
	d, ok := a.SelectedDistro()
	if !ok || a.ConfIdentity != "" && a.ConfIdentity != identity(d) {
		a.Selected = ""
		a.ResourceModal = ""
		a.ConfLoaded = false
		a.DetailOpen = false
	}
}
func identity(d wsl.Distro) string { return d.Name + "\x00" + d.ID + "\x00" + d.Path }
