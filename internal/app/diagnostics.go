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
	add(a.t("App version"), "Lite WSL "+current+" · "+arch, 0)

	wslVer, kernelVer, winVer := parseWSLVersionSummary(a.DetailInfo.WSLVersion)
	wslLevel := 0
	if wslVer == "" {
		wslVer = a.t("Not read yet (select a distribution and refresh details)")
		wslLevel = 1
	}
	add(a.t("WSL version"), wslVer, wslLevel)
	if kernelVer != "" {
		add(a.t("Linux kernel"), kernelVer, 0)
	}
	if winVer != "" {
		add(a.t("Windows version"), winVer, 0)
	}

	if a.ListErr != "" {
		add(a.t("Distribution list"), a.t("List error")+": "+a.ListErr, 2)
	} else {
		running, stopped := 0, 0
		for _, d := range a.Distros {
			if d.State == "running" {
				running++
			} else {
				stopped++
			}
		}
		add(a.t("Distribution list"), a.t("%d distributions · %d running · %d stopped", len(a.Distros), running, stopped), 0)
	}

	confLevel := 0
	confValue := a.t("Not loaded")
	if a.WSLConfigErr != "" {
		confLevel = 2
		confValue = a.t("Invalid") + ": " + a.WSLConfigErr
	} else if strings.TrimSpace(a.WSLConfigText) != "" {
		if _, err := config.Parse([]byte(a.WSLConfigText)); err != nil {
			confLevel = 2
			confValue = a.t("Invalid") + ": " + err.Error()
		} else {
			confValue = a.t("Valid") + " · " + a.WSLConfigPath
		}
	} else if a.WSLConfigPath != "" {
		confValue = a.t("Empty or not created") + " · " + a.WSLConfigPath
	}
	add(a.t("Global settings (.wslconfig)"), confValue, confLevel)

	if a.ConfErr != "" {
		add(a.t("Distribution settings (wsl.conf)"), a.t("Invalid")+": "+a.ConfErr, 2)
	} else if a.ConfLoaded {
		add(a.t("Distribution settings (wsl.conf)"), a.t("Valid"), 0)
	} else {
		add(a.t("Distribution settings (wsl.conf)"), a.t("Not loaded; load from the Config page of a running distribution"), 1)
	}

	if a.Update.Error != "" {
		add(a.t("App update"), a.t("Invalid")+": "+a.Update.Error, 2)
	} else if a.Update.Available {
		add(a.t("App update"), a.t("Version %s available", a.Update.Version), 0)
	} else if a.Update.Checking {
		add(a.t("App update"), a.t("Checking for updates…"), 1)
	} else {
		add(a.t("App update"), a.t("Not checked or up to date"), 0)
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
			add(a.t("Recent failures"), a.t("%d failed, latest: %s", n, msg), 2)
		} else {
			add(a.t("Recent failures"), a.t("No failed tasks"), 0)
		}
	}

	if a.DetailInfo.VHDKnown {
		value := formatBytesIEC(uint64(max(a.DetailInfo.VHDBytes, 0)))
		if a.DetailInfo.VHDCapacityKnown {
			value += " / " + formatBytesIEC(uint64(max(a.DetailInfo.VHDCapacity, 0)))
		}
		add(a.t("VHDX file / virtual capacity"), value, 0)
	}
	if a.DetailInfo.DiskUsage.Known {
		add(a.t("Linux disk used / total"), fmt.Sprintf("%s / %s",
			formatBytesIEC(a.DetailInfo.DiskUsage.UsedBytes),
			formatBytesIEC(a.DetailInfo.DiskUsage.TotalBytes)), 0)
	}
	return rows, strings.Join(lines, "\n")
}

func (a *App) copyDiagnosticReport() {
	_, report := a.diagnosticReport()
	if a.CopyText == nil {
		a.Toast = a.t("Clipboard is unavailable in this environment")
		return
	}
	a.CopyText(report)
	a.Toast = a.t("Diagnostic report copied to clipboard")
	a.invalidate()
}

func (a *App) viewDiagnosticsSection() {
	d := design()
	rev := a.revisionSignal()
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		panel().Style(s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(200), s.Gap(2)).Children(func() {
					ui.Text(a.t("Health & diagnostics")).Style(s.FontSize(sectionSize), s.FontWeight(600))
					ui.Text(a.t("Read-only status and error summary for troubleshooting WSL.")).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
				})
				actionButton(a.tc("Refresh", "diagnostics"), "refresh", ghost).OnClick(func() {
					a.Refresh()
					if _, ok := a.SelectedDistro(); ok {
						a.LoadDetails()
					}
					a.invalidate()
				})
				actionButton(a.t("Copy report"), "file-text", secondary).OnClick(func() {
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
		ui.Text(a.t("Diagnostics only read local state; they do not modify configs or start/stop distributions.")).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
	})
}
