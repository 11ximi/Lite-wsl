package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func (a *App) resourceHistoryWindowSeconds() int {
	poll := a.Settings.PollSeconds
	if poll < 2 {
		poll = 2
	}
	return resourceHistoryLimit * poll
}

func (a *App) formatUptime(seconds uint64) string {
	if seconds == 0 {
		return ""
	}
	days := seconds / 86400
	hours := (seconds % 86400) / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60
	var span string
	switch {
	case days > 0:
		span = a.t("mon.durationDays", days, hours)
	case hours > 0:
		span = a.t("mon.durationHours", hours, minutes)
	case minutes > 0:
		span = a.t("mon.durationMinutes", minutes, secs)
	default:
		span = a.t("mon.durationSeconds", secs)
	}
	return a.t("mon.uptime", span)
}

func resourceInitial(name string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) == 0 {
		return "?"
	}
	return strings.ToUpper(string(runes[0]))
}

func resourceProcessRow(proc resourceProcessSample, right string, accent s.Color) {
	d := design()
	label := fmt.Sprintf("PID %d · %s", proc.PID, proc.Name)
	ui.Row().Style(s.Width(s.Fill), s.Height(34), s.Gap(10), s.Align(s.Center)).Tooltip(label).Children(func() {
		ui.Box().Style(s.Width(24), s.Height(22), s.Radius(chipRadius), s.Background(mix(d.Surface, accent, 0.12)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
			ui.Text(resourceInitial(proc.Name)).Style(s.Font(monoFont), s.FontSize(captionSize), s.FontWeight(600), s.TextColor(accent))
		})
		ui.Text(proc.Name).Style(s.FontSize(bodySize), s.TextColor(d.Text), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).Tooltip(label)
		ui.Text(right).Style(s.Font(monoFont), s.FontSize(metaSize), s.FontFeatures("tnum"), s.TextColor(d.Text2), s.NoShrink(true))
	})
}

func (a *App) resourceCoresSection(sample resourceSample) {
	d := design()
	cores := sample.CPUCores
	if len(sample.CorePct) > cores {
		cores = len(sample.CorePct)
	}
	if cores <= 0 {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(a.t("mon.coreSummary", cores)).Style(s.FontSize(metaSize), s.FontWeight(600), s.TextColor(d.Text2))
		cols := min(cores, 12)
		if cols < 1 {
			cols = 1
		}
		ui.Box().Key("resource-core-grid").Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.Gap(6)).Children(func() {
			for i := 0; i < cores; i++ {
				pct := float32(0)
				if i < len(sample.CorePct) {
					pct = sample.CorePct[i]
				}
				ratio := pct / 100
				if ratio < 0 {
					ratio = 0
				}
				if ratio > 1 {
					ratio = 1
				}
				fillH := float32(3)
				if ratio > 0 {
					fillH = max(3, 28*ratio)
				}
				color := usageColor(d, ratio)
				label := fmt.Sprintf(a.t("mon.coreLabel"), i, pct)
				ui.Column().Key(fmt.Sprintf("core-%d", i)).Style(s.Width(s.Fill), s.Height(28), s.Radius(4), s.Background(d.WellBg), s.BorderWidth(1), s.BorderColor(d.Line1), s.Overflow(s.Clip), s.Justify(s.End)).Label(label).Tooltip(label).
					Children(func() {
						h := ui.AnimateTo(func() float32 { return fillH }, springSmooth)
						ui.Box().Style(s.Width(s.Fill), s.Height(func() float32 { return h.Get() }), s.Radius(3), s.Background(color))
					})
			}
		})
	})
}

func (a *App) resourceProcessesSection(title, header string, procs []resourceProcessSample, accent s.Color, memory bool) {
	d := design()
	if len(procs) == 0 {
		procs = nil
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(0, 0, 4, 0)).Children(func() {
			ui.Text(title).Style(s.FontSize(metaSize), s.FontWeight(600), s.TextColor(d.Text2), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Text(header).Style(s.FontSize(captionSize), s.TextColor(d.Text4), s.NoShrink(true), s.SingleLine(true))
		})
		if len(procs) == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Padding(18, 0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(a.t("mon.noProcesses")).Style(s.FontSize(metaSize), s.TextColor(d.Text4))
			})
			return
		}
		for _, proc := range procs {
			right := fmt.Sprintf("%.1f%%", proc.CPUPct)
			if memory {
				right = fmt.Sprintf("%s · %.1f%%", formatBytesIEC(proc.RSSBytes), proc.MemPct)
			}
			resourceProcessRow(proc, right, accent)
		}
	})
}

func (a *App) resourceChartFooter(average, peak float32) {
	d := design()
	stats := fmt.Sprintf(a.t("mon.avgPeak"), average, peak)
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(a.t("mon.recentWindow", a.resourceHistoryWindowSeconds())).Style(s.FontSize(captionSize), s.TextColor(d.Text4), s.Grow(1), s.SingleLine(true))
		ui.Text(stats).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.NoShrink(true), s.SingleLine(true))
	})
}

func (a *App) resourceModalFooter(x wsl.Distro) {
	d := design()
	ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Padding(11, 22), s.Gap(10), s.Align(s.Center), s.BorderColor(d.Line1), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		uptime := ""
		if h := a.ResourceHistory[x.Name]; h != nil {
			uptime = a.formatUptime(h.Last.UptimeSeconds)
		}
		if uptime != "" {
			ui.Text(uptime).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		} else {
			ui.Spacer()
		}
		actionButton(a.t("mon.taskManager"), "load", secondary).OnClick(func() {
			a.Launch("taskmgr", x, "")
			a.invalidate()
		})
	})
}

func resourceModalKey(a *App, x wsl.Distro) string {
	raw := a.Resources[x.Name]
	hist := a.ResourceHistory[x.Name]
	var at int64
	var lens [3]int
	if hist != nil {
		at = hist.Last.At
		lens = [3]int{len(hist.CPU), len(hist.Mem), len(hist.Net)}
	}
	return fmt.Sprintf("%s|%s|%d|%d|%d|%d|%d|%d|%d", a.ResourceModal, x.State, raw.SampledAt, at, lens[0], lens[1], lens[2], len(raw.Processes), raw.DistroRSSBytes)
}

func (a *App) viewResourceModal() {
	c := ui.Current()
	size := c.Size()
	rev := a.revisionSignal()
	open := ui.NewSignal(a.ResourceModal != "")
	ui.Watch(func() bool {
		rev.Get()
		return a.ResourceModal != ""
	}, func(v, _ bool) {
		if open.Peek() != v {
			open.Set(v)
		}
	})
	ui.Watch(open.Get, func(v, _ bool) {
		if !v && a.ResourceModal != "" {
			a.ResourceModal = ""
			a.invalidate()
		}
	})
	ui.DialogBase(open, func(backdrop, p ui.Element) {
		d := design()
		backdrop.Style(s.Background(d.ModalBackdrop), backdropTransition())
		p.Key("resource-detail-modal").Style(s.Width(640), s.MaxWidth(s.Percent(92)),
			s.Height(func() s.Length {
				height := size.Get().Height
				return s.Px(min(float32(650), max(float32(420), height-64)))
			}), s.MaxHeight(s.Percent(90)), s.Radius(dialogRadius), s.Overflow(s.Clip),
			s.Background(modalGlassBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 52, Spread: -8, Color: s.RGBA(0, 0, 0, 0.48)}), modalTransition()).
			Material(glass.Blur{Radius: 24})
		if d.Dark {
			p.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true}))
		}
		ui.DynamicOn(func() string {
			rev.Get()
			cur, ok := a.SelectedDistro()
			if !ok || a.ResourceModal == "" {
				return ""
			}
			return resourceModalKey(a, cur)
		}, func(key string) {
			x, ok := a.SelectedDistro()
			if key == "" || !ok || a.ResourceModal == "" {
				return
			}
			a.viewResourceModalBody(x)
		})
	})
}

func (a *App) viewResourceModalBody(x wsl.Distro) {
	d := design()
	title, iconName, accent := a.t("mon.cpuDetail"), "memory", d.Accent
	if a.ResourceModal == "memory" {
		title, iconName, accent = a.t("mon.memoryDetail"), "load", d.Success
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Padding(14, 22), s.Gap(10), s.Align(s.Center), s.BorderColor(d.Line1), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Box().Style(s.Width(28), s.Height(28), s.Radius(controlRadius), s.Background(mix(d.Surface, accent, 0.14)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
				ui.Icon(iconSVG(iconName)).Style(s.FontSize(iconMd), s.TextColor(accent))
			})
			ui.Text(title).Style(s.FontSize(sectionSize), s.FontWeight(600), s.TextColor(d.Text), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Text(x.Name).Style(s.Font(monoFont), s.FontSize(metaSize), s.TextColor(d.Text3), s.NoShrink(true), s.SingleLine(true))
			iconButton(a.t("common.close"), "close").OnClick(func() {
				a.ResourceModal = ""
				a.invalidate()
			})
		})
		if x.State != wsl.Running {
			ui.ScrollView().Key("resource-modal-scroll").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(18, 22), s.Gap(14)).Children(func() {
					a.resourceStoppedBanner(x)
				})
			})
			return
		}
		raw := a.Resources[x.Name]
		hist := a.ResourceHistory[x.Name]
		ui.ScrollView().Key("resource-modal-scroll").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(18, 22), s.Gap(16)).Children(func() {
				if a.ResourceModal == "memory" {
					a.viewMemoryDetail(x, raw, hist, accent)
				} else {
					a.viewCPUDetail(x, raw, hist, accent)
				}
			})
		})
		a.resourceModalFooter(x)
	})
}

func (a *App) viewCPUDetail(x wsl.Distro, raw wsl.Resources, hist *distroResourceHistory, accent s.Color) {
	d := design()
	primary := "—"
	load := "—"
	if hist != nil && hist.Last.HasCPU {
		primary = fmt.Sprintf("%.1f%%", hist.Last.CPUPct)
	}
	if f := strings.Fields(raw.Load); len(f) >= 3 {
		load = strings.Join(f[:3], " ")
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(primary).Style(s.Font(monoFont), s.FontSize(34), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(d.Text), s.SingleLine(true))
			ui.Text(a.t("mon.currentUsage")).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.SingleLine(true))
		})
		ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(2)).Children(func() {
			ui.Text(a.t("mon.loadValue", load)).Style(s.Font(monoFont), s.FontSize(metaSize), s.FontFeatures("tnum"), s.TextColor(d.Text2), s.SingleLine(true))
			ui.Text(a.t("mon.loadHint")).Style(s.FontSize(captionSize), s.TextColor(d.Text4), s.SingleLine(true))
		})
	})
	var cpuPts []float32
	var sample resourceSample
	if hist != nil {
		cpuPts, sample = hist.CPU, hist.Last
	}
	sparklineChart("resource-modal-cpu-chart", cpuPts, 100, accent, a.t("mon.sampling"), 96)
	avg, peak := seriesAveragePeak(cpuPts)
	a.resourceChartFooter(avg, peak)
	a.resourceCoresSection(sample)
	var procs []resourceProcessSample
	if hist != nil {
		procs = topCPUProcesses(hist.Last.Processes, 8)
	}
	a.resourceProcessesSection(a.t("mon.topProcesses"), a.t("mon.cpuUsage"), procs, accent, false)
}

func (a *App) viewMemoryDetail(x wsl.Distro, raw wsl.Resources, hist *distroResourceHistory, accent s.Color) {
	d := design()
	primary, totalLine := "—", a.t("mon.sampling")
	var sample resourceSample
	var memPts []float32
	if hist != nil {
		sample = hist.Last
		memPts = hist.Mem
	}
	isolated := true
	if sample.HasMem {
		primary = formatBytesIEC(sample.MemUsedBytes)
		isolated = sample.MemIsolated
		if sample.MemTotalBytes > 0 {
			totalLine = a.t("mon.memoryTotalSummary", formatBytesIEC(sample.MemTotalBytes), sample.MemRatio*100)
		}
	} else if raw.DistroRSSBytes > 0 {
		primary = formatBytesIEC(raw.DistroRSSBytes)
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(primary).Style(s.Font(monoFont), s.FontSize(34), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(d.Text), s.SingleLine(true))
			ui.Text(a.t("mon.currentUsage")).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.SingleLine(true))
		})
		ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(2)).Children(func() {
			ui.Text(totalLine).Style(s.Font(monoFont), s.FontSize(metaSize), s.FontFeatures("tnum"), s.TextColor(d.Text2), s.SingleLine(true))
			scope := a.t("mon.rssScope")
			if !isolated {
				scope = a.t("mon.vmScope")
			}
			ui.Text(scope).Style(s.FontSize(captionSize), s.TextColor(d.Text4), s.SingleLine(true))
		})
	})
	sparklineChart("resource-modal-mem-chart", memPts, 100, accent, a.t("mon.sampling"), 96)
	avg, peak := seriesAveragePeak(memPts)
	a.resourceChartFooter(avg, peak)
	var procs []resourceProcessSample
	if hist != nil {
		procs = topMemoryProcesses(hist.Last.Processes, 10)
	}
	a.resourceProcessesSection(a.t("mon.topMemory"), a.t("mon.memoryUsage"), procs, accent, true)
}
