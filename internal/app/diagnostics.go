package app

import (
	"fmt"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
	"lite-wsl/internal/tasks"
)

type diagnosticRow struct {
	Label, Value string
	Level        int // 0 ok, 1 warning, 2 error
}

// diagnosticReport 汇总只读状态与最近错误，供设置页诊断中心和复制报告使用。
func (a *App) diagnosticReport() ([]diagnosticRow, string) {
	var rows []diagnosticRow
	var lines []string
	add := func(label, value string, level int) {
		rows = append(rows, diagnosticRow{Label: label, Value: value, Level: level})
		lines = append(lines, label+": "+value)
	}

	current, arch := Version, runtime.GOARCH
	if a.Updates != nil {
		if v, o, _, _ := a.Updates.Interfaces(); v != "" {
			current, arch = v, o
		}
	}
	add(a.t("diag.appVersion"), "Lite WSL "+current+" · "+arch, 0)

	wslVer, kernelVer, winVer := parseWSLVersionSummary(a.DetailInfo.WSLVersion)
	wslLevel := 0
	if wslVer == "" {
		wslVer = a.t("diag.wslUnknown")
		wslLevel = 1
	}
	add(a.t("diag.wslVersion"), wslVer, wslLevel)
	if kernelVer != "" {
		add(a.t("diag.kernel"), kernelVer, 0)
	}
	if winVer != "" {
		add(a.t("diag.windows"), winVer, 0)
	}

	if a.ListErr != "" {
		add(a.t("diag.distroList"), a.t("diag.listError")+": "+a.ListErr, 2)
	} else {
		running, stopped := 0, 0
		for _, d := range a.Distros {
			if d.State == "running" {
				running++
			} else {
				stopped++
			}
		}
		add(a.t("diag.distroList"), a.t("diag.distroSummary", len(a.Distros), running, stopped), 0)
	}

	confLevel := 0
	confValue := a.t("diag.configUnloaded")
	if a.WSLConfigErr != "" {
		confLevel = 2
		confValue = a.t("diag.configError") + ": " + a.WSLConfigErr
	} else if strings.TrimSpace(a.WSLConfigText) != "" {
		if _, err := config.Parse([]byte(a.WSLConfigText)); err != nil {
			confLevel = 2
			confValue = a.t("diag.configError") + ": " + err.Error()
		} else {
			confValue = a.t("diag.configValid") + " · " + a.WSLConfigPath
		}
	} else if a.WSLConfigPath != "" {
		confValue = a.t("diag.configEmpty") + " · " + a.WSLConfigPath
	}
	add(a.t("diag.wslconfig"), confValue, confLevel)

	if a.ConfErr != "" {
		add(a.t("diag.wslconf"), a.t("diag.configError")+": "+a.ConfErr, 2)
	} else if a.ConfLoaded {
		add(a.t("diag.wslconf"), a.t("diag.configValid"), 0)
	} else {
		add(a.t("diag.wslconf"), a.t("diag.wslconfUnloaded"), 1)
	}

	if a.Update.Error != "" {
		add(a.t("diag.updateState"), a.t("diag.configError")+": "+a.Update.Error, 2)
	} else if a.Update.Available {
		add(a.t("diag.updateState"), a.t("diag.updateAvailable", a.Update.Version), 0)
	} else if a.Update.Checking {
		add(a.t("diag.updateState"), a.t("update.checking"), 1)
	} else {
		add(a.t("diag.updateState"), a.t("diag.updateIdle"), 0)
	}

	if a.Tasks != nil {
		list := a.Tasks.Snapshot()
		failed := []tasks.Task{}
		for _, task := range list {
			if task.State == tasks.Failed {
				failed = append(failed, task)
			}
		}
		if n := len(failed); n > 0 {
			last := failed[n-1]
			msg := last.Title
			if last.Err != "" {
				msg += ": " + last.Err
			}
			add(a.t("diag.failedTasks"), a.t("diag.failedCount", n, msg), 2)
		} else {
			add(a.t("diag.failedTasks"), a.t("diag.noFailures"), 0)
		}
	}

	if a.DetailInfo.VHDKnown {
		value := formatBytesIEC(uint64(max(a.DetailInfo.VHDBytes, 0)))
		if a.DetailInfo.VHDCapacityKnown {
			value += " / " + formatBytesIEC(uint64(max(a.DetailInfo.VHDCapacity, 0)))
		}
		add(a.t("diag.vhd"), value, 0)
	}
	if a.DetailInfo.DiskUsage.Known {
		add(a.t("diag.diskUsage"), fmt.Sprintf("%s / %s",
			formatBytesIEC(a.DetailInfo.DiskUsage.UsedBytes),
			formatBytesIEC(a.DetailInfo.DiskUsage.TotalBytes)), 0)
	}
	return rows, strings.Join(lines, "\n")
}

func (a *App) copyDiagnosticReport() {
	_, report := a.diagnosticReport()
	if a.CopyText == nil {
		a.Toast = a.t("diag.copyFailed")
		return
	}
	a.CopyText(report)
	a.Toast = a.t("diag.copied")
	a.invalidate()
}

func (a *App) viewDiagnosticsSection() {
	d := design()
	rev := a.revisionSignal()
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		panel().Style(s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(200), s.Gap(2)).Children(func() {
					ui.Text(a.t("diag.title")).Style(s.FontSize(sectionSize), s.FontWeight(600))
					ui.Text(a.t("diag.hint")).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
				})
				actionButton(a.t("diag.refresh"), "refresh", ghost).OnClick(func() {
					a.Refresh()
					if _, ok := a.SelectedDistro(); ok {
						a.LoadDetails()
					}
					a.invalidate()
				})
				actionButton(a.t("diag.copy"), "file-text", secondary).OnClick(func() {
					a.copyDiagnosticReport()
				})
			})
			separator()
			ui.Dynamic(func() {
				rev.Get()
				rows, _ := a.diagnosticReport()
				for _, row := range rows {
					dot := d.Success
					if row.Level == 1 {
						dot = d.Warning
					} else if row.Level == 2 {
						dot = d.Danger
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
						ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(dot), s.NoShrink(true), s.Margin(5, 0, 0, 0))
						ui.Text(row.Label).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.Width(118), s.NoShrink(true))
						ui.Text(row.Value).Style(s.FontSize(metaSize), s.TextColor(d.Text2), s.Grow(1), s.MinWidth(0)).Tooltip(row.Value)
					})
				}
			})
		})
		ui.Text(a.t("diag.readonlyHint")).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
	})
}
