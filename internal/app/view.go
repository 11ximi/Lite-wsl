package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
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

func (a *App) View(c *ui.Context) {
	a.configureDesign(c)
	d := design(c)
	width, _ := c.Size()

	a.syncResourceSampling()

	// 全局快捷键。
	if c.Shortcut(0, ui.KeyF5) || c.Shortcut(ui.Cmd, ui.KeyR) {
		a.Refresh()
	}
	if c.Shortcut(ui.Cmd, ui.KeyComma) {
		if a.SettingsOpen {
			a.CloseSettings()
		} else {
			a.OpenSettings()
		}
		a.invalidate()
	}
	dismissedSidebarThisFrame := false
	if c.Shortcut(0, ui.KeyEscape) {
		switch {
		case a.Confirm != nil:
			a.Confirm = nil
		case a.ManageModalOp != "":
			a.ManageModalOp = ""
			a.ManageValue = ""
		case a.ResourceModal != "":
			a.ResourceModal = ""
		case a.CommandPaletteOpen:
			a.CloseCommandPalette()
		case a.WSLConfigEditorOpen:
			a.CloseWSLConfigEditor()
		case a.ActionEditorOpen:
			a.ActionEditorOpen = false
		case a.SettingsOpen:
			a.CloseSettings()
		case a.SidebarHoverOpen:
			a.SidebarHoverOpen = false
			a.SidebarHoverDismissed = true
			dismissedSidebarThisFrame = true
		case a.DetailOpen && width < workbenchBreakpoint:
			a.DetailOpen = false
		case a.Query != "":
			a.Query = ""
		}
		a.invalidate()
	}

	pad := pagePadFor(width)
	blocked := a.SettingsOpen || a.Confirm != nil || a.ManageModalOp != "" || a.ActionEditorOpen || a.CommandPaletteOpen || a.WSLConfigEditorOpen || a.ResourceModal != ""
	if !blocked && c.Shortcut(ui.Cmd, ui.KeyB) {
		a.SidebarCollapsed = !a.SidebarCollapsed
		a.SidebarHoverOpen = false
	}
	if !blocked && c.Shortcut(ui.Cmd, ui.KeyK) {
		a.OpenCommandPalette()
		a.invalidate()
	}
	if !blocked && !c.FocusTakesText() && c.Shortcut(0, ui.KeySlash) {
		a.Page = "distros"
		a.SidebarCollapsed = false
		a.SidebarHoverOpen = false
		a.DetailOpen = false
		a.FocusDistroSearch = true
	}
	if a.Page == "distros" {
		a.syncDistroSelection()
	}
	if width < workbenchBreakpoint || !a.SidebarCollapsed || blocked {
		a.SidebarHoverOpen = false
		if !a.SidebarCollapsed || width < workbenchBreakpoint {
			a.SidebarHoverDismissed = false
		}
	}

	tbLayout := applicationTitleBarLayout(width, c.TitleBar())
	showDockedSidebar := width >= workbenchBreakpoint && !a.SidebarCollapsed
	cardInsetLeft := float32(8)

	root := ui.Column(c).Fill()
	if c.Vibrancy() && !d.Opaque {
		// 必须把窗口的隐式根元素设为透明：只给内容列设透明盖不住根元素绘制的主题底色，
		// Acrylic 材质会被整层不透明底色挡住。Opaque 特殊主题保持不透明。
		c.Root().Background(ui.Transparent)
		root.Background(ui.Transparent)
	} else {
		root.Background(shellChrome(c, d))
	}
	root.Children(func() {
		a.viewApplicationTitleBar(c)
		// 壳层底色只画在标题栏与侧边栏上；主区域不再铺一层壳层底色，
		// 否则工作区卡片会叠在壳层之上，两层半透明叠加后几乎不透明，玻璃被间接盖住。
		workspaceBg := workspacePaneBg(c, d)
		if a.Page == "settings" && c.Vibrancy() && !d.Opaque {
			// 打开设置页时把工作区玻璃调高透度（更实但仍半透明），避免设置项直接穿透、与下层信息混杂。
			workspaceBg = settingsGlassBg(d)
		}
		ui.Row(c).Grow(1).FillWidth().MinHeight(0).AlignItems(ui.Stretch).Background(shellChrome(c, d)).Children(func() {
			if showDockedSidebar {
				// 侧栏与主区域之间的空隙由整行壳层底色（强调色玻璃）填充，不能再留出完全透明、
				// 直接露出材质的“缝”。
				a.viewDistroDirectory(c, false)
			}
			// Arc 风格右侧圆角内容卡片：切换发行版与页面时仅更新卡片内部，外层壳层保持静止。
			ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Padding(4, 8, 6, cardInsetLeft).Children(func() {
				applyWorkspaceCard(ui.Column(c).Grow(1).FillWidth().MinWidth(0).MinHeight(0), c, d, workspaceBg).Children(func() {
					switch a.Page {
					case "distros":
						a.viewDistros(c)
					case "settings":
						a.viewSettingsEmbedded(c)
					default:
						ui.Scroll(c.Key("page-scroll-" + a.Page)).Grow(1).Children(func() {
							ui.Column(c).FillWidth().Padding(18, pad, pad, pad).Gap(16).Children(func() {
								notice(c, a.Toast, false)
								switch a.Page {
								case "install":
									a.viewInstall(c)
								case "backup":
									a.viewBackup(c)
								case "actions":
									a.viewActions(c)
								case "activity":
									a.viewActivity(c)
								}
							})
						})
					}
				})
			})
		})
	})

	// 侧边栏折叠后，指针悬停窗口左缘可平滑滑出悬浮侧边栏；按 Esc 收起后需移出左缘再移入才会重新滑出。
	if width >= workbenchBreakpoint && a.SidebarCollapsed && !blocked {
		if px, _, ok := root.PointerPosition(); ok && px > 16 && !dismissedSidebarThisFrame {
			a.SidebarHoverDismissed = false
		}
		edge := ui.Box(c.Key("sidebar-hover-edge")).Absolute().
			Top(tbLayout.Height).Bottom(6).Left(0).Width(8)
		if edge.Hovered() && !a.SidebarHoverDismissed {
			a.SidebarHoverOpen = true
		}
		if a.SidebarHoverOpen {
			flyout := ui.Column(c.Key("sidebar-hover-flyout")).Absolute().
				Top(tbLayout.Height+4).Bottom(6).Left(6).Width(sidebarWidth+4).
				Radius(workspaceRadius).Clip().
				Material(glass.Blur{Radius: 22}).Background(modalSidebarBg(d)).
				Border(1, d.Line2).Shadow(0, 14, 38, -6, ui.RGBA(0, 0, 0, 0.36)).
				Transition(sidebarHoverTransition())
			flyout.Children(func() {
				a.viewDistroDirectory(c, false)
			})
			if !edge.Hovered() && !flyout.Hovered() && !flyout.FocusWithin() {
				a.SidebarHoverOpen = false
			}
		}
	}

	if a.ResourceModal != "" {
		a.viewResourceModal(c)
	}
	if a.SettingsOpen {
		a.viewSettingsModal(c)
	}
	if a.WSLConfigEditorOpen {
		a.viewWSLConfigEditor(c)
	}
	if a.CommandPaletteOpen {
		a.viewCommandPalette(c)
	}
	if a.ManageModalOp != "" {
		a.viewManageModal(c)
	}
	if a.Confirm != nil {
		a.viewConfirm(c)
	}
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
		return a.t("mon.noRunningDistros")
	}
	if len(names) > 3 {
		return a.t("mon.distroListMore", strings.Join(names[:3], a.t("common.listSep")), len(names))
	}
	return strings.Join(names, a.t("common.listSep"))
}

func (a *App) viewConfirm(c *ui.Context) {
	cf := a.Confirm
	open := true
	ui.DialogBase(c.Key("confirmation"), &open, func(backdrop, p ui.Element) {
		d := design(c)
		danger := isDangerConfirm(cf.Kind)
		backdrop.Background(d.ModalBackdrop).Transition(backdropTransition())
		p.Width(440).MaxWidthPercent(90).Padding(20, 22).Gap(14).Radius(dialogRadius).
			Material(glass.Blur{Radius: 24}).Background(modalGlassBg(d)).
			Border(1, d.Line2).Shadow(0, 16, 44, -6, ui.RGBA(0, 0, 0, 0.45)).Transition(modalTransition())
		if d.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			iconBg, iconFg, iconName := d.AccentSoft, d.Accent, "info"
			if danger {
				iconBg, iconFg, iconName = d.DangerSoft, d.Danger, "alert"
			}
			ui.Box(c).Size(36, 36).Radius(rowRadius).Background(iconBg).Center().Shrink(0).Children(func() {
				ui.Icon(c, icons[iconName]).FontSize(iconLg).TextColor(iconFg)
			})
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				title := a.t("confirm.title")
				switch cf.Kind {
				case "unregister":
					title = a.t("confirm.unregister.title")
				case "actiondelete":
					title = a.t("actions.deleteTitle")
				case "discardwslconfig", "reloadwslconfig":
					title = a.t("wslconf.discardTitle")
				case "restartwsl":
					title = a.t("confirm.restartWsl.title")
				case "manage":
					if cf.Input == "compact" {
						title = a.t("manage.compact")
					}
				}
				ui.Text(c, title).FontSize(sectionSize).FontWeight(600)
				ui.Text(c, a.t("confirm.caution")).FontSize(metaSize).TextColor(d.Text3)
			})
		})
		body := func(s string) {
			ui.Text(c, s).FontSize(bodySize).TextColor(d.Text2).LineHeight(1.5)
		}
		switch cf.Kind {
		case "unregister":
			body(a.t("confirm.unregister.body", cf.Distro.Name))
			field(c, "unregister-name", a.t("confirm.nameField"), "", &cf.Input)
		case "shutdown":
			body(a.t("confirm.shutdown.body"))
		case "stop":
			body(a.t("confirm.stop.body", cf.Distro.Name))
		case "restart":
			body(a.t("confirm.restart.body", cf.Distro.Name))
		case "readconf":
			body(a.t("settings.confirmStartRead", cf.Distro.Name))
		case "manage":
			if cf.Input == "compact" {
				body(a.t("manage.compactConfirm", cf.Distro.Name))
			} else {
				body(a.t("manage.confirm", cf.Distro.Name, cf.Input, cf.Text))
			}
		case "clearglobal":
			body(a.t("conf.clearGlobal"))
		case "clearconf":
			body(a.t("conf.clearConfirm"))
		case "writeconf":
			body(a.t("settings.confirmStartWrite", cf.Distro.Name))
		case "action":
			for _, x := range a.Actions.List() {
				if x.ID == cf.Input {
					body(a.t("actions.confirmRun", cf.Distro.Name, x.Name))
				}
			}
		case "actiondelete":
			body(a.t("actions.deleteBody", cf.Text))
		case "taskcancel":
			if task, ok := a.Tasks.Task(cf.Input); ok {
				body(a.t("confirm.cancelTask", task.Title))
			}
		case "quit":
			body(a.t("quit.busy"))
		case "discardwslconfig", "reloadwslconfig":
			body(a.t("wslconf.discardBody"))
		case "restartwsl":
			body(a.t("confirm.restartWsl.body", a.confirmDistroList(cf.Names)))
		}
		notice(c, cf.Err, true)
		separator(c)
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			cancelLabel := a.t("common.cancel")
			if cf.Kind == "restartwsl" {
				cancelLabel = a.t("confirm.restartWsl.later")
			}
			actionButton(c, cancelLabel, "", secondary).OnClick(func() { a.Confirm = nil; a.invalidate() })
			label := a.t("common.confirm")
			if cf.Kind == "unregister" {
				label = a.t("confirm.unregister.action")
			} else if cf.Kind == "actiondelete" {
				label = a.t("actions.deleteConfirm")
			} else if cf.Kind == "discardwslconfig" || cf.Kind == "reloadwslconfig" {
				label = a.t("wslconf.discardAction")
			} else if cf.Kind == "restartwsl" {
				label = a.t("confirm.restartWsl.now")
			}
			kind := primary
			if danger {
				kind = dangerSolid
			}
			actionButton(c, label, "", kind).OnClick(func() { a.ConfirmRun(); a.invalidate() })
		})
	})
	if !open {
		a.Confirm = nil
	}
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
func (a *App) viewTasks(c *ui.Context) {
	if a.Tasks == nil {
		return
	}
	d := design(c)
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

	ui.Column(c).Shrink(0).FillWidth().Children(func() {
		ui.Row(c).Height(statusBarHeight).Shrink(0).FillWidth().Padding(0, 10, 0, 10).Gap(6).AlignItems(ui.Center).Children(func() {
			dotColor := d.Success
			statusTxt := a.t("status.ready")
			if a.Loading {
				dotColor = d.Accent
				statusTxt = a.t("status.loading")
			}
			if a.Demo {
				dotColor = d.Accent
				statusTxt = a.t("status.demo")
			}
			if a.ListErr != "" {
				dotColor = d.Danger
				statusTxt = a.t("status.wslMissing")
			}
			ui.Box(c).Size(6, 6).Radius(3).Background(dotColor).Shrink(0)
			statusLabel := statusTxt
			if wslVer != "" && !a.Demo {
				statusLabel = "WSL " + wslVer
			}
			ui.Text(c, statusLabel).Font(monoFont).FontSize(captionSize).TextColor(d.Text2).SingleLine().Shrink(0).Tooltip(statusTxt)
			ui.Spacer(c)

			taskLabel := a.t("nav.activity")
			if active > 0 || failed > 0 {
				taskLabel = fmt.Sprintf("%s %d / %d", a.t("nav.activity"), active, failed)
			}
			taskBtn := ui.ButtonBase(c).Label(taskLabel).Tooltip(taskLabel+"\n"+lastValue+"\n"+lastError).
				Height(20).Padding(0, 6).Gap(4).Radius(4).FontSize(captionSize)
			tbg, tfg := ui.Transparent, d.Text2
			if failed > 0 {
				tfg = d.Danger
			} else if active > 0 {
				tfg = d.Accent
			}
			if taskBtn.Hovered() {
				tbg, tfg = d.HoverSidebar, d.Text
			}
			taskBtn.Background(hoverColor(taskBtn, "tb-bg", tbg, taskBtn.Hovered())).
				TextColor(hoverColor(taskBtn, "tb-fg", tfg, taskBtn.Hovered()))
			taskBtn.Children(func() {
				ui.Icon(c, icons["load"]).FontSize(iconXs)
				ui.Text(c, taskLabel).SingleLine().FontFeatures("tnum")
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
			ui.Row(c).Shrink(0).FillWidth().Padding(0, 10, 4, 10).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, lastValue).FontSize(captionSize).TextColor(valueColor).Grow(1).MinWidth(0).SingleLine().Tooltip(lastValue + "\n" + lastError)
				if active > 0 {
					cancelTarget, ok := firstActiveTask(list)
					if !ok {
						cancelTarget = last
					}
					cancelBtn := ui.ButtonBase(c).Label(a.t("task.cancel")+" "+cancelTarget.Title).Tooltip(a.t("task.cancel")+" "+cancelTarget.Title).
						Size(20, 20).Center().Radius(4).Shrink(0)
					cbg, cfg := ui.Transparent, d.Text3
					if cancelBtn.Hovered() {
						cbg, cfg = d.DangerSoft, d.Danger
					}
					cancelBtn.Background(hoverColor(cancelBtn, "tc-bg", cbg, cancelBtn.Hovered())).
						TextColor(hoverColor(cancelBtn, "tc-fg", cfg, cancelBtn.Hovered()))
					cancelBtn.Children(func() { ui.Icon(c, icons["close"]).FontSize(iconXs) }).OnClick(func() {
						a.Confirm = &Confirm{Kind: "taskcancel", Input: cancelTarget.ID}
					})
				}
			})
		}
	})
}

func (a *App) viewActivity(c *ui.Context) {
	d := design(c)
	list := a.Tasks.Snapshot()
	pageHeader(c, a.t("nav.activity"), a.t("task.cancelHint"), func() {
		actionButton(c, a.t("task.clear"), "check", secondary).OnClick(func() { a.Tasks.ClearFinished() })
	})
	if len(list) == 0 {
		panel(c).Children(func() {
			ui.Column(c).Padding(28, 16).Center().Gap(8).Children(func() {
				ui.Box(c).Size(44, 44).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
					ui.Icon(c, icons["load"]).FontSize(20).TextColor(d.Text3)
				})
				ui.Text(c, a.t("task.none")).FontSize(bodySize).FontWeight(500).TextColor(d.Text2)
			})
		})
		return
	}
	settingGroup(c).Children(func() {
		for idx, i := 0, len(list)-1; i >= 0; i-- {
			t := list[i]
			if idx > 0 {
				insetSeparator(c)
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
			ui.Column(c.Key(t.ID)).Padding(12, 16).Gap(6).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, t.Title).FontSize(bodySize).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Tooltip(t.Title)
					badge(c, a.stateText(t.State), fg, bg)
					if t.Cancel != nil {
						actionButton(c, a.t("task.cancel"), "close", destructive).Label(a.t("task.cancel") + " " + t.Title).Height(compactControlHeight).OnClick(func() {
							a.Confirm = &Confirm{Kind: "taskcancel", Input: t.ID}
						})
					}
				})
				if t.Stage != "" {
					ui.Text(c, t.Stage).FontSize(metaSize).TextColor(d.Text3)
				}
				if t.BytesDone > 0 {
					text := a.t("task.transferred") + fmt.Sprintf(" · %.1f MiB", float64(t.BytesDone)/(1<<20))
					if t.BytesTotal > 0 {
						text += fmt.Sprintf(" / %.1f MiB", float64(t.BytesTotal)/(1<<20))
						ternMeter(c, "task-download-"+t.ID, float32(t.BytesDone)/float32(t.BytesTotal), d.Accent)
					}
					ui.Text(c, text).FontSize(metaSize).TextColor(d.Text3)
				}
				if t.Err != "" {
					notice(c, t.Err, true)
				}
			})
		}
	})
}

func (a *App) stateText(s tasks.State) string {
	switch s {
	case tasks.Succeeded:
		return a.t("task.succeeded")
	case tasks.Failed:
		return a.t("task.failed")
	case tasks.Canceled:
		return a.t("task.canceled")
	case tasks.Pending:
		return a.t("task.pending")
	}
	return a.t("task.running")
}

func (a *App) stateLabel(s string) string {
	switch s {
	case "running":
		return a.t("distro.running")
	case "stopped":
		return a.t("distro.stopped")
	case "transition":
		return a.t("distro.transition")
	}
	return a.t("distro.unknown")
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
	a.DistroList.ScrollIntoView(rowIndex)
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
