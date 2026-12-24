package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

func (a *App) OpenSettings() {
	a.ResourceModal = ""
	if a.SettingsTab == 1 {
		a.SettingsTab = 0
	}
	a.ensureSettingsBaseline()
	a.SettingsOpen = true
}

func (a *App) CloseSettings() {
	a.SettingsOpen = false
	a.SettingsQuery = ""
}

// isDangerConfirm 标识需要使用危险样式的确认操作。
func isDangerConfirm(kind string) bool {
	switch kind {
	case "unregister", "shutdown", "stop", "restart", "restartwsl", "clearglobal", "clearconf", "actiondelete", "discardwslconfig", "reloadwslconfig":
		return true
	}
	return false
}

func (a *App) confirmDistroList(names []string) string {
	if len(names) == 0 {
		return a.t("no running distributions detected")
	}
	if len(names) > 3 {
		return a.t("%s (%d total distributions)", strings.Join(names[:3], a.t(", ")), len(names))
	}
	return strings.Join(names, a.t(", "))
}

func firstActiveTask(list []tasks.Task) (tasks.Task, bool) {
	for _, t := range list {
		if t.State == tasks.Running || t.State == tasks.Pending {
			return t, true
		}
	}
	return tasks.Task{}, false
}

// viewTasks 在左下侧栏页脚展示状态灯、WSL 版本/状态与任务活动入口，
// 不再占用横跨全窗的底部状态条；活动详情在任务活动页查看。
func (a *App) viewTasks() {
	if a.Tasks == nil {
		return
	}
	ui.Dynamic(func() {
		_ = a.revisionSignal().Get()
		a.viewTasksContent()
	})
}

func (a *App) viewTasksContent() {
	d := design()
	list := a.Tasks.Snapshot()
	active, failed := 0, 0
	lastValue := ""
	lastError := ""
	for _, t := range list {
		if t.State == tasks.Running || t.State == tasks.Pending {
			active++
		}
		if t.State == tasks.Failed {
			failed++
		}
		lastValue = t.Title + " · " + a.stateText(t.State)
		lastError = t.Err
		if t.State != tasks.Failed && t.Stage != "" && t.Stage != a.stateText(t.State) {
			lastValue += " · " + t.Stage
		}
	}
	wslVer, _, _ := parseWSLVersionSummary(a.DetailInfo.WSLVersion)

	ui.Column().Style(style.NoShrink(true), style.Width(style.Fill)).Children(func() {
		ui.Row().Style(style.Height(statusBarHeight), style.NoShrink(true), style.Width(style.Fill), style.Padding(0, 10, 0, 10), style.Gap(6), style.Align(style.Center)).Children(func() {
			dotColor := d.Success
			statusTxt := a.t("Workspace ready")
			if a.Loading {
				dotColor = d.Accent
				statusTxt = a.t("Loading…")
			}
			if a.Demo {
				dotColor = d.Accent
				statusTxt = a.t("Demo mode")
			}
			if a.ListErr != "" {
				dotColor = d.Danger
				statusTxt = a.t("WSL is unavailable. Check installation and permissions.")
			}
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dotColor), style.NoShrink(true))
			statusLabel := statusTxt
			if wslVer != "" && !a.Demo {
				statusLabel = "WSL " + wslVer
			}
			ui.Text(statusLabel).Style(style.Font(monoFont), style.FontSize(captionSize), style.TextColor(d.Text2), style.SingleLine(true), style.NoShrink(true)).Tooltip(statusTxt)
			ui.Spacer()

			taskLabel := a.t("Activity")
			if active > 0 || failed > 0 {
				taskLabel = fmt.Sprintf("%s %d / %d", a.t("Activity"), active, failed)
			}
			taskBtn := ui.ButtonBase().Label(taskLabel).Tooltip(taskLabel+"\n"+lastValue+"\n"+lastError).
				Style(style.Height(20), style.Padding(0, 6), style.Gap(4), style.Radius(4), style.FontSize(captionSize))
			tfg := d.Text2
			if failed > 0 {
				tfg = d.Danger
			} else if active > 0 {
				tfg = d.Accent
			}
			taskBtn.Style(
				style.Background(style.Transparent), style.TextColor(tfg),
				style.Hover(style.Background(d.HoverSidebar), style.TextColor(d.Text)),
				style.Pressed(style.Background(d.PressedSurface), style.TextColor(d.Text)),
			)
			taskBtn.Children(func() {
				ui.Icon(iconSVG("load")).Style(style.FontSize(iconXs))
				ui.Text(taskLabel).Style(style.SingleLine(true), style.FontFeatures("tnum"))
			}).OnClick(func() { a.SettingsOpen = false; a.Page = "activity" })
		})
		if len(list) > 0 {
			last := list[len(list)-1]
			valueColor := d.Text3
			if last.State == tasks.Failed {
				valueColor = d.Danger
			} else if active > 0 {
				valueColor = d.Text2
			}
			ui.Row().Style(style.NoShrink(true), style.Width(style.Fill), style.Padding(0, 10, 4, 10), style.Gap(4), style.Align(style.Center)).Children(func() {
				ui.Text(lastValue).Style(style.FontSize(captionSize), style.TextColor(valueColor), style.Grow(1), style.MinWidth(0), style.SingleLine(true)).Tooltip(lastValue + "\n" + lastError)
				if active > 0 {
					cancelTarget, ok := firstActiveTask(list)
					if !ok {
						cancelTarget = last
					}
					cancelBtn := ui.ButtonBase().Label(a.t("Cancel task")+" "+cancelTarget.Title).Tooltip(a.t("Cancel task")+" "+cancelTarget.Title).
						Style(style.Width(20), style.Height(20), style.Align(style.Center), style.Justify(style.Center), style.Radius(4), style.NoShrink(true))
					cancelBtn.Style(
						style.Background(style.Transparent), style.TextColor(d.Text3),
						style.Hover(style.Background(d.DangerSoft), style.TextColor(d.Danger)),
						style.Pressed(style.Background(d.DangerSoft), style.TextColor(d.Danger)),
					)
					cancelBtn.Children(func() { ui.Icon(iconSVG("close")).Style(style.FontSize(iconXs)) }).OnClick(func() {
						a.Confirm = &Confirm{Kind: "taskcancel", Input: cancelTarget.ID}
						a.invalidate()
					})
				}
			})
		}
	})
}

func (a *App) viewActivity() {
	ui.Dynamic(func() {
		_ = a.revisionSignal().Get()
		a.viewActivityContent()
	})
}

func (a *App) viewActivityContent() {
	d := design()
	list := a.Tasks.Snapshot()
	pageHeader(a.t("Activity"), a.t("Cancel only stops the UI wait; it does not roll back or stop the WSL job."), func() {
		actionButton(a.t("Clear finished"), "check", secondary).OnClick(func() { a.Tasks.ClearFinished() })
	})
	if len(list) == 0 {
		panel().Children(func() {
			ui.Column().Style(style.Padding(28, 16), style.Align(style.Center), style.Justify(style.Center), style.Gap(8)).Children(func() {
				ui.Box().Style(style.Width(44), style.Height(44), style.Radius(cardRadius), style.Background(d.SubtleFill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					ui.Icon(iconSVG("load")).Style(style.FontSize(20), style.TextColor(d.Text3))
				})
				ui.Text(a.t("No tasks")).Style(style.FontSize(bodySize), style.FontWeight(500), style.TextColor(d.Text2))
			})
		})
		return
	}
	settingGroup().Children(func() {
		for idx, i := 0, len(list)-1; i >= 0; i-- {
			t := list[i]
			if idx > 0 {
				insetSeparator()
			}
			idx++
			fg, bg := d.Text3, d.SubtleFill
			switch t.State {
			case tasks.Running:
				fg, bg = d.Accent, d.AccentSoft
			case tasks.Succeeded:
				fg, bg = d.Success, d.SuccessSoft
			case tasks.Failed:
				fg, bg = d.Danger, d.DangerSoft
			case tasks.Pending:
				fg, bg = d.Warning, d.WarningSoft
			}
			ui.Column().Key(t.ID).Style(style.Padding(12, 16), style.Gap(6)).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Text(t.Title).Style(style.FontSize(bodySize), style.FontWeight(500), style.Grow(1), style.MinWidth(0), style.SingleLine(true)).Tooltip(t.Title)
					badge(a.stateText(t.State), fg, bg)
					if t.Cancel != nil {
						actionButton(a.t("Cancel task"), "close", destructive).Label(a.t("Cancel task") + " " + t.Title).Style(style.Height(compactControlHeight)).OnClick(func() {
							a.Confirm = &Confirm{Kind: "taskcancel", Input: t.ID}
							a.invalidate()
						})
					}
				})
				if t.Stage != "" {
					ui.Text(t.Stage).Style(style.FontSize(metaSize), style.TextColor(d.Text3))
				}
				if t.BytesDone > 0 {
					text := a.t("Transferred") + fmt.Sprintf(" · %.1f MiB", float64(t.BytesDone)/(1<<20))
					if t.BytesTotal > 0 {
						text += fmt.Sprintf(" / %.1f MiB", float64(t.BytesTotal)/(1<<20))
						ternMeter("task-download-"+t.ID, float32(t.BytesDone)/float32(t.BytesTotal), d.Accent)
					}
					ui.Text(text).Style(style.FontSize(metaSize), style.TextColor(d.Text3))
				}
				if t.Err != "" {
					notice(t.Err, true)
				}
			})
		}
	})
}

func (a *App) stateText(s tasks.State) string {
	switch s {
	case tasks.Succeeded:
		return a.t("Completed")
	case tasks.Failed:
		return a.t("Failed")
	case tasks.Canceled:
		return a.t("Canceled (client wait)")
	case tasks.Pending:
		return a.t("Pending")
	}
	return a.t("Task running")
}

func (a *App) stateLabel(s string) string {
	switch s {
	case "running":
		return a.t("Running")
	case "stopped":
		return a.t("Stopped")
	case "transition":
		return a.t("Transitioning")
	}
	return a.t("Unknown")
}

func (a *App) stepDistroSelection(delta int) {
	rows := a.directoryRows()
	var positions []int
	current := -1
	for i, row := range rows {
		if row.index < 0 {
			continue
		}
		if a.Distros[row.index].Name == a.Selected {
			current = len(positions)
		}
		positions = append(positions, i)
	}
	if len(positions) == 0 {
		return
	}
	next := min(max(current+delta, 0), len(positions)-1)
	rowIndex := positions[next]
	a.Select(a.Distros[rows[rowIndex].index].Name)
	if a.DistroList != nil {
		a.DistroList.ScrollTo(rowIndex, 0)
	}
	a.invalidate()
}

func (a *App) filteredDistros() []int {
	q := strings.ToLower(strings.TrimSpace(a.Query))
	var out []int
	for i, d := range a.Distros {
		if a.FilterIdx == 1 && d.State != wsl.Running {
			continue
		}
		if a.FilterIdx == 2 && d.State != wsl.Stopped {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(d.Name), q) {
			out = append(out, i)
		}
	}
	return out
}
