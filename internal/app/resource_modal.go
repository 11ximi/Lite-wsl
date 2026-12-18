package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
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

func resourceProcessRow(c *ui.Context, proc resourceProcessSample, right string, accent ui.Color) {
	d := design(c)
	label := fmt.Sprintf("PID %d · %s", proc.PID, proc.Name)
	ui.Row(c).FillWidth().Height(34).Gap(10).AlignItems(ui.Center).Tooltip(label).Children(func() {
		ui.Box(c).Size(24, 22).Radius(chipRadius).Background(mix(d.Surface, accent, 0.12)).Center().Shrink(0).Children(func() {
			ui.Text(c, resourceInitial(proc.Name)).Font(monoFont).FontSize(captionSize).FontWeight(600).TextColor(accent)
		})
		ui.Text(c, proc.Name).FontSize(bodySize).TextColor(d.Text).Grow(1).MinWidth(0).SingleLine().Tooltip(label)
		ui.Text(c, right).Font(monoFont).FontSize(metaSize).FontFeatures("tnum").TextColor(d.Text2).Shrink(0)
	})
}

func (a *App) resourceCoresSection(c *ui.Context, sample resourceSample) {
	d := design(c)
	cores := sample.CPUCores
	if len(sample.CorePct) > cores {
		cores = len(sample.CorePct)
	}
	if cores <= 0 {
		return
	}
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c, a.t("mon.coreSummary", cores)).FontSize(metaSize).FontWeight(600).TextColor(d.Text2)
		cols := min(cores, 12)
		if cols < 1 {
			cols = 1
		}
		ui.Grid(c.Key("resource-core-grid")).Columns(cols).Gap(6).Children(func() {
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
				color := d.Accent
				if pct > 85 {
					color = d.Danger
				} else if pct > 65 {
					color = d.Warning
				}
				label := fmt.Sprintf(a.t("mon.coreLabel"), i, pct)
				ui.Column(c.Key(fmt.Sprintf("core-%d", i))).FillWidth().Height(28).Radius(4).
					Background(d.WellBg).Border(1, d.Line1).Clip().Justify(ui.End).Label(label).Tooltip(label).
					Children(func() {
						bar := ui.Box(c).FillWidth()
						h := bar.AnimateTo("core-fill", fillH, springSmooth)
						bar.Height(h).Radius(3).Background(color)
					})
			}
		})
	})
}

func (a *App) resourceProcessesSection(c *ui.Context, title, header string, procs []resourceProcessSample, accent ui.Color, memory bool) {
	d := design(c)
	if len(procs) == 0 {
		procs = nil
	}
	ui.Column(c).FillWidth().Gap(3).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Padding(0, 0, 4, 0).Children(func() {
			ui.Text(c, title).FontSize(metaSize).FontWeight(600).TextColor(d.Text2).Grow(1).MinWidth(0).SingleLine()
			ui.Text(c, header).FontSize(captionSize).TextColor(d.Text4).Shrink(0).SingleLine()
		})
		if len(procs) == 0 {
			ui.Column(c).FillWidth().Padding(18, 0).Center().Children(func() {
				ui.Text(c, a.t("mon.noProcesses")).FontSize(metaSize).TextColor(d.Text4)
			})
			return
		}
		for _, proc := range procs {
			right := fmt.Sprintf("%.1f%%", proc.CPUPct)
			if memory {
				right = fmt.Sprintf("%s · %.1f%%", formatBytesIEC(proc.RSSBytes), proc.MemPct)
			}
			resourceProcessRow(c, proc, right, accent)
		}
	})
}

func (a *App) resourceChartFooter(c *ui.Context, average, peak float32) {
	d := design(c)
	stats := fmt.Sprintf(a.t("mon.avgPeak"), average, peak)
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, a.t("mon.recentWindow", a.resourceHistoryWindowSeconds())).FontSize(captionSize).TextColor(d.Text4).Grow(1).SingleLine()
		ui.Text(c, stats).FontSize(captionSize).TextColor(d.Text3).Shrink(0).SingleLine()
	})
}

func (a *App) resourceModalFooter(c *ui.Context, x wsl.Distro) {
	d := design(c)
	ui.Row(c).Shrink(0).FillWidth().Padding(11, 22).Gap(10).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
		uptime := ""
		if h := a.ResourceHistory[x.Name]; h != nil {
			uptime = a.formatUptime(h.Last.UptimeSeconds)
		}
		if uptime != "" {
			ui.Text(c, uptime).FontSize(metaSize).TextColor(d.Text3).Grow(1).MinWidth(0).SingleLine()
		} else {
			ui.Spacer(c)
		}
		actionButton(c, a.t("mon.taskManager"), "load", secondary).OnClick(func() {
			a.Launch("taskmgr", x, "")
			a.invalidate()
		})
	})
}

func (a *App) viewResourceModal(c *ui.Context) {
	x, ok := a.SelectedDistro()
	if !ok {
		a.ResourceModal = ""
		return
	}
	open := a.ResourceModal != ""
	ui.DialogBase(c.Key("resource-detail-modal"), &open, func(backdrop, p ui.Element) {
		d := design(c)
		_, height := c.Size()
		backdrop.Background(d.ModalBackdrop).Transition(backdropTransition())
		modalH := min(float32(650), max(float32(420), height-64))
		p.Width(640).MaxWidthPercent(92).Height(modalH).MaxHeightPercent(90).Radius(dialogRadius).Clip().
			Material(glass.Blur{Radius: 24}).Background(modalGlassBg(d)).Border(1, d.Line2).
			Shadow(0, 20, 52, -8, ui.RGBA(0, 0, 0, 0.48)).Transition(modalTransition())
		if d.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}
		a.viewResourceModalBody(c, x)
	})
	if !open {
		a.ResourceModal = ""
	}
}

func (a *App) viewResourceModalBody(c *ui.Context, x wsl.Distro) {
	d := design(c)
	title, iconName, accent := a.t("mon.cpuDetail"), "memory", d.Accent
	if a.ResourceModal == "memory" {
		title, iconName, accent = a.t("mon.memoryDetail"), "load", d.Success
	}
	ui.Column(c).Fill().MinHeight(0).Children(func() {
		ui.Row(c).Shrink(0).FillWidth().Padding(14, 22).Gap(10).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
			ui.Box(c).Size(28, 28).Radius(controlRadius).Background(mix(d.Surface, accent, 0.14)).Center().Shrink(0).Children(func() {
				ui.Icon(c, icons[iconName]).FontSize(iconMd).TextColor(accent)
			})
			ui.Text(c, title).FontSize(sectionSize).FontWeight(600).TextColor(d.Text).Grow(1).MinWidth(0).SingleLine()
			ui.Text(c, x.Name).Font(monoFont).FontSize(metaSize).TextColor(d.Text3).Shrink(0).SingleLine()
			iconButton(c.Key("resource-modal-close"), a.t("common.close"), "close").OnClick(func() {
				a.ResourceModal = ""
				a.invalidate()
			})
		})
		if x.State != wsl.Running {
			ui.Scroll(c.Key("resource-modal-scroll")).Grow(1).MinHeight(0).Children(func() {
				ui.Column(c).FillWidth().Padding(18, 22).Gap(14).Children(func() {
					a.resourceStoppedBanner(c, x)
				})
			})
			return
		}
		raw := a.Resources[x.Name]
		hist := a.ResourceHistory[x.Name]
		ui.Scroll(c.Key("resource-modal-scroll")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(18, 22).Gap(16).Children(func() {
				if a.ResourceModal == "memory" {
					a.viewMemoryDetail(c, x, raw, hist, accent)
				} else {
					a.viewCPUDetail(c, x, raw, hist, accent)
				}
			})
		})
		a.resourceModalFooter(c, x)
	})
}

func (a *App) viewCPUDetail(c *ui.Context, x wsl.Distro, raw wsl.Resources, hist *distroResourceHistory, accent ui.Color) {
	d := design(c)
	primary := "—"
	load := "—"
	if hist != nil && hist.Last.HasCPU {
		primary = fmt.Sprintf("%.1f%%", hist.Last.CPUPct)
	}
	if f := strings.Fields(raw.Load); len(f) >= 3 {
		load = strings.Join(f[:3], " ")
	}
	ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, primary).Font(monoFont).FontSize(34).FontWeight(600).FontFeatures("tnum").TextColor(d.Text).SingleLine()
			ui.Text(c, a.t("mon.currentUsage")).FontSize(captionSize).TextColor(d.Text3).SingleLine()
		})
		ui.Column(c).Shrink(0).AlignItems(ui.End).Gap(2).Children(func() {
			ui.Text(c, a.t("mon.loadValue", load)).Font(monoFont).FontSize(metaSize).FontFeatures("tnum").TextColor(d.Text2).SingleLine()
			ui.Text(c, a.t("mon.loadHint")).FontSize(captionSize).TextColor(d.Text4).SingleLine()
		})
	})
	var cpuPts []float32
	var sample resourceSample
	if hist != nil {
		cpuPts, sample = hist.CPU, hist.Last
	}
	sparklineChart(c, "resource-modal-cpu-chart", cpuPts, 100, accent, a.t("mon.sampling"), 96)
	avg, peak := seriesAveragePeak(cpuPts)
	a.resourceChartFooter(c, avg, peak)
	a.resourceCoresSection(c, sample)
	var procs []resourceProcessSample
	if hist != nil {
		procs = topCPUProcesses(hist.Last.Processes, 8)
	}
	a.resourceProcessesSection(c, a.t("mon.topProcesses"), a.t("mon.cpuUsage"), procs, accent, false)
}

func (a *App) viewMemoryDetail(c *ui.Context, x wsl.Distro, raw wsl.Resources, hist *distroResourceHistory, accent ui.Color) {
	d := design(c)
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
	ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, primary).Font(monoFont).FontSize(34).FontWeight(600).FontFeatures("tnum").TextColor(d.Text).SingleLine()
			ui.Text(c, a.t("mon.currentUsage")).FontSize(captionSize).TextColor(d.Text3).SingleLine()
		})
		ui.Column(c).Shrink(0).AlignItems(ui.End).Gap(2).Children(func() {
			ui.Text(c, totalLine).Font(monoFont).FontSize(metaSize).FontFeatures("tnum").TextColor(d.Text2).SingleLine()
			scope := a.t("mon.rssScope")
			if !isolated {
				scope = a.t("mon.vmScope")
			}
			ui.Text(c, scope).FontSize(captionSize).TextColor(d.Text4).SingleLine()
		})
	})
	sparklineChart(c, "resource-modal-mem-chart", memPts, 100, accent, a.t("mon.sampling"), 96)
	avg, peak := seriesAveragePeak(memPts)
	a.resourceChartFooter(c, avg, peak)
	var procs []resourceProcessSample
	if hist != nil {
		procs = topMemoryProcesses(hist.Last.Processes, 10)
	}
	a.resourceProcessesSection(c, a.t("mon.topMemory"), a.t("mon.memoryUsage"), procs, accent, true)
}
