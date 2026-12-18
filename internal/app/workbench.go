package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

const workbenchBreakpoint float32 = 960

type directoryRow struct {
	key, label string
	index      int
	count      int
	folded     *bool
}

func (a *App) syncDistroSelection() {
	indices := a.filteredDistros()
	for i, idx := range indices {
		if a.Distros[idx].Name == a.Selected {
			a.ListIndex = i
			return
		}
	}
	if len(indices) == 0 {
		a.clearSelection()
		return
	}
	a.ListIndex = 0
	a.Select(a.Distros[indices[0]].Name)
}

func (a *App) directoryRows() []directoryRow {
	var rows []directoryRow
	for _, group := range []struct {
		key, label string
		state      wsl.State
		folded     *bool
	}{
		{"running", a.t("sidebar.running"), wsl.Running, &a.SidebarRunningFolded},
		{"stopped", a.t("sidebar.stopped"), wsl.Stopped, &a.SidebarStoppedFolded},
		{"other", a.t("sidebar.other"), "", nil},
	} {
		var indices []int
		for _, idx := range a.filteredDistros() {
			x := a.Distros[idx]
			if x.State == group.state || group.key == "other" && x.State != wsl.Running && x.State != wsl.Stopped {
				indices = append(indices, idx)
			}
		}
		if len(indices) == 0 {
			continue
		}
		rows = append(rows, directoryRow{key: "group-" + group.key, label: group.label, index: -1, count: len(indices), folded: group.folded})
		if group.folded != nil && *group.folded && a.Query == "" {
			continue
		}
		for _, idx := range indices {
			rows = append(rows, directoryRow{key: identity(a.Distros[idx]), label: a.Distros[idx].Name, index: idx})
		}
	}
	return rows
}

func (a *App) viewDistroDirectory(c *ui.Context, narrow bool) {
	d := design(c)
	col := ui.Column(c.Key("distro-directory")).FillHeight().MinHeight(0).Gap(8)
	if narrow {
		col.FillWidth().Grow(1)
	} else {
		// Arc 风格：竖向侧边栏直接画在窗口壳层上，不加厚重分隔线。
		col.Width(sidebarWidth).Shrink(0).Padding(0, 4, 4, 4)
	}
	col.Children(func() {
		ui.Column(c).Padding(12, 10, 0, 10).Gap(8).Children(func() {
			ui.Row(c).Height(controlHeight).FillWidth().Padding(0, 6, 0, 9).Gap(6).Radius(controlRadius).
				Background(d.FieldBg).Border(1, d.Line2).Children(func() {
				ui.Icon(c, icons["search"]).FontSize(iconSm).TextColor(d.Text3).Shrink(0)
				search := ui.TextInputBase(c.Key("directory-search"), &a.Query).Label(a.t("common.search")).
					Placeholder(a.t("common.search")).FontSize(bodySize).Grow(1).MinWidth(0)
				if a.FocusDistroSearch {
					search.Focus()
					a.FocusDistroSearch = false
				}
				if a.Query != "" {
					iconButton(c, a.t("filter.clearSearch"), "close").Size(18, 18).OnClick(func() { a.Query = "" })
				}
			})
			ui.Row(c).FillWidth().Gap(2).Children(func() {
				for i, label := range []string{a.t("filter.all"), a.t("filter.running"), a.t("filter.stopped")} {
					btn := ui.ButtonBase(c.Key(i)).Label(label).Height(24).Grow(1).Padding(0, 4).Radius(controlRadius).
						FontSize(metaSize).AccessSelected(a.FilterIdx == i)
					bg, fg := ui.Transparent, d.Text3
					if a.FilterIdx == i {
						bg, fg = d.NavSelected, d.Text
					} else if btn.Hovered() {
						bg, fg = d.HoverSidebar, d.Text
					}
					btn.Background(hoverColor(btn, "filter-bg", bg, btn.Hovered() || a.FilterIdx == i)).TextColor(fg).
						Children(func() { ui.Text(c, label).SingleLine() }).OnClick(func() { a.FilterIdx = i })
				}
			})
		})

		rows := a.directoryRows()
		a.DistroList.Key = func(i int) any { return rows[i].key }
		a.DistroList.Label = func(i int) string { return rows[i].label }
		a.DistroList.Selected = nil
		if len(rows) > 0 {
			ui.List(c.Key("directory-list"), &a.DistroList, len(rows)).Grow(1).FillWidth().MinHeight(0).Padding(0, 8).Gap(0).
				Label(a.t("nav.distros")).Rows(func(row ui.ListRow) {
				rc := row.Context
				entry := rows[row.Index]
				if entry.index < 0 {
					topPad := float32(2)
					if row.Index > 0 {
						topPad = 12
					}
					ui.Row(rc).FillWidth().Padding(topPad, 0, 2, 0).Children(func() {
						fold := ui.ButtonBase(rc).Label(entry.label).Height(22).FillWidth().Padding(0, 6).Gap(5).
							FontSize(11).TextColor(d.Text3).Radius(chipRadius).AlignItems(ui.Center)
						if fold.Hovered() {
							fold.Background(d.HoverSidebar).TextColor(d.Text2)
						}
						fold.Children(func() {
							icon := "chevron-down"
							if entry.folded != nil && *entry.folded && a.Query == "" {
								icon = "chevron"
							}
							ui.Icon(rc, icons[icon]).FontSize(10).TextColor(d.Text4)
							ui.Text(rc, entry.label).FontWeight(600).Grow(1).SingleLine()
							ui.Text(rc, fmt.Sprint(entry.count)).FontSize(10.5).FontFeatures("tnum").
								TextColor(d.Text4).Padding(0, 5).Radius(pillRadius).Background(d.Line1)
						}).OnClick(func() {
							if entry.folded != nil {
								*entry.folded = !*entry.folded
							}
						})
					})
					return
				}
				x := a.Distros[entry.index]
				selected := a.Page == "distros" && x.Name == a.Selected
				// 连续 1px 细竖引导线 + 右缩进，清晰体现发行版隶属于上方分组（选中项点亮强调色）。
				ui.Row(rc).FillWidth().Height(navItemHeight).Padding(0, 0, 0, 10).Gap(8).AlignItems(ui.Center).Children(func() {
					railColor := d.Line2
					if selected {
						railColor = d.Accent
					}
					ui.Box(rc).Width(1).Height(navItemHeight).Background(railColor).Shrink(0)
					btn := ui.ButtonBase(rc).Label(x.Name).Tooltip(x.Name+" · "+a.stateLabel(string(x.State))).
						Grow(1).MinWidth(0).Height(navItemHeight-2).Padding(0, 9).Gap(7).Radius(controlRadius).AccessSelected(selected)
					bg, fg := ui.Transparent, d.Text2
					if x.State != wsl.Running {
						fg = d.Text3
					}
					if selected {
						bg, fg = d.SidebarActive, d.Text
						if !d.Dark {
							btn.Shadow(0, 1, 2, 0, ui.RGBA(15, 23, 42, 0.06))
						}
					} else if btn.Hovered() {
						bg, fg = d.HoverSidebar, d.Text
					}
					btn.Background(hoverColor(btn, "directory-bg", bg, selected || btn.Hovered())).TextColor(fg)
					btn.Children(func() {
						if x.State == wsl.Running {
							ui.Box(rc).Size(6, 6).Radius(3).Background(d.Success).Shrink(0)
						} else if x.State == wsl.Transition {
							ui.Box(rc).Size(6, 6).Radius(3).Background(d.Warning).Shrink(0)
						} else {
							ui.Box(rc).Size(6, 6).Radius(3).Border(1.2, d.Text4).Shrink(0)
						}
						nameTxt := ui.Text(rc, x.Name).FontSize(bodySize).Grow(1).MinWidth(0).SingleLine()
						if selected {
							nameTxt.FontWeight(600)
						}
						if x.Default {
							ui.Icon(rc, icons["star"]).FontSize(iconXs).TextColor(d.Accent).Tooltip(a.t("distro.default")).Shrink(0)
						}
					}).OnClick(func() {
						a.Select(x.Name)
						a.Page = "distros"
						a.DetailOpen = narrow
						a.SidebarHoverOpen = false
					})
				})
			})
		}
		if a.DistroList.FocusWithin(c) && !c.FocusTakesText() && !a.SettingsOpen && a.Confirm == nil && !a.ActionEditorOpen && !a.CommandPaletteOpen && !a.WSLConfigEditorOpen {
			if c.Shortcut(0, ui.KeyDown) {
				a.stepDistroSelection(1)
			} else if c.Shortcut(0, ui.KeyUp) {
				a.stepDistroSelection(-1)
			}
			if c.Shortcut(0, ui.KeyEnter) {
				a.DetailOpen = narrow
			}
		}
		if len(rows) == 0 {
			ui.Column(c).Grow(1).Center().Padding(12).Gap(8).Children(func() {
				label := a.t("empty.search")
				if a.Loading {
					label = a.t("status.loading")
				} else if len(a.Distros) == 0 {
					label = a.t("empty.title")
				}
				ui.Text(c, label).FontSize(metaSize).TextColor(d.Text3)
				actionButton(c, a.t("filter.clear"), "refresh", ghost).OnClick(func() { a.Query = ""; a.FilterIdx = 0 })
			})
		}
		if narrow {
			notice(c, a.ListErr, true)
			notice(c, a.ResourceNote, true)
			notice(c, a.Toast, false)
		}
		ui.Column(c).Padding(8).Gap(2).BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
			for _, item := range []struct{ page, label, icon string }{
				{"install", a.t("nav.install"), "plus"}, {"backup", a.t("nav.backup"), "backup"},
				{"actions", a.t("nav.actions"), "actions"},
			} {
				btn := actionButton(c.Key("directory-"+item.page), item.label, item.icon, ghost).FillWidth().Justify(ui.Start).
					AccessSelected(a.Page == item.page)
				if a.Page == item.page {
					btn.Background(d.SidebarActive).TextColor(d.Text)
				}
				btn.OnClick(func() { a.Page = item.page; a.DetailOpen = false; a.SettingsOpen = false; a.SidebarHoverOpen = false })
			}
			if a.Tasks != nil {
				for _, task := range a.Tasks.Snapshot() {
					if task.State == tasks.Running {
						ui.Text(c, a.t("task.running")).FontSize(captionSize).TextColor(d.Accent).Padding(0, 10)
						break
					}
				}
			}
		})
	})
}

func (a *App) viewDistroWorkspace(c *ui.Context, x wsl.Distro, narrow bool) {
	d := design(c)
	ui.Column(c.Key("workspace-" + identity(x))).Fill().MinHeight(0).Children(func() {
		// 紧凑两行顶区：第 1 行「身份 + 状态 + 生命周期」，第 2 行「左：无框图标标签 | 右：外部工具直达」，两侧按钮尺寸字号完全统一。
		ui.Column(c).Shrink(0).FillWidth().Padding(14, 20, 10, 20).Gap(10).
			BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
				if narrow {
					iconButton(c.Key("workspace-back"), a.t("detail.back"), "arrow-left").OnClick(func() { a.DetailOpen = false })
				}
				ui.Text(c, x.Name).FontSize(17).FontWeight(600).SingleLine().Tooltip(x.Name)
				statusPill(c, x.State, a.stateLabel(string(x.State)))
				if x.Version == 1 {
					badge(c, "WSL 1", d.Warning, d.WarningSoft)
				}
				if x.Default {
					badge(c, a.t("distro.default"), d.Accent, d.AccentSoft)
				}
				ui.Spacer(c)
				ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
					actionButton(c.Key("workspace-terminal"), a.t("distro.terminal"), "terminal", primary).
						Label(a.t("distro.terminal") + " " + x.Name).OnClick(func() { a.Launch("terminal", x, "") })
					if x.State == wsl.Running {
						actionButton(c, a.t("distro.stop"), "stop", secondary).Label(a.t("distro.stop") + " " + x.Name).
							OnClick(func() { a.AskLifecycle("stop", x) })
						actionButton(c, a.t("distro.restart"), "refresh", ghost).OnClick(func() { a.AskLifecycle("restart", x) })
					} else {
						actionButton(c, a.t("distro.start"), "play", secondary).Label(a.t("distro.start") + " " + x.Name).
							Disabled(x.State != wsl.Stopped).OnClick(func() { a.runLifecycle("start", x) })
					}
				})
			})
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
				ui.Row(c.Key("workspace-tabs")).Gap(4).AlignItems(ui.Center).Children(func() {
					for i, item := range []struct{ label, icon string }{
						{a.t("detail.overview"), "load"},
						{a.t("detail.configuration"), "sliders"},
						{a.t("detail.management"), "wrench"},
					} {
						idx := i
						selected := a.DetailTab == idx
						btn := ui.ButtonBase(c.Key(idx)).Label(item.label).Gap(6).Height(controlHeight).
							Padding(0, 10).Radius(controlRadius).FontSize(bodySize).AccessSelected(selected)
						bg, fg := ui.Transparent, d.Text3
						if selected {
							bg, fg = d.Line2, d.Text
							if !d.Dark {
								bg = d.Line1
							}
						} else if btn.Hovered() {
							bg, fg = d.Line1, d.Text
						}
						btn.Background(hoverColor(btn, "wtab-bg", bg, selected || btn.Hovered())).
							TextColor(hoverColor(btn, "wtab-fg", fg, selected || btn.Hovered()))
						applyPressScale(c, btn)
						btn.Children(func() {
							ic := ui.Icon(c, icons[item.icon]).FontSize(iconSm)
							if selected {
								ic.TextColor(d.Accent)
							}
							txt := ui.Text(c, item.label).SingleLine()
							if selected {
								txt.FontWeight(600)
							} else {
								txt.FontWeight(500)
							}
						}).OnClick(func() {
							a.DetailTab = idx
							if idx == 1 && a.ConfigSubTab == 1 {
								a.EnsureDistroConfigLoaded(x)
							}
						})
					}
				})
				ui.Spacer(c)
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					actionButton(c, a.t("distro.explorer"), "folder", ghost).OnClick(func() { a.Launch("explorer", x, "") })
					actionButton(c, a.t("distro.ide"), "code", ghost).OnClick(func() { a.Launch("ide", x, "") })
				})
			})
		})
		ui.Scroll(c.Key("workspace-body")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(18, 20).Gap(16).Children(func() {
				notice(c, a.ListErr, true)
				notice(c, a.ResourceNote, true)
				notice(c, a.Toast, false)
				switch a.DetailTab {
				case 0:
					a.viewResourceMonitor(c, x)
				case 1:
					a.viewConfigTabs(c, x)
					if a.ConfigSubTab == 0 {
						a.viewSettingsGlobalSection(c)
					} else {
						a.viewDistroConfig(c, x)
					}
				case 2:
					a.viewManagement(c, x)
				}
			})
		})
		if a.DetailTab == 1 {
			if a.ConfigSubTab == 0 {
				a.viewWSLConfigStickyBar(c, d.WellBg)
			} else {
				ui.Row(c).Shrink(0).FillWidth().Padding(10, 20).Justify(ui.End).Background(d.WellBg).
					BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
					actionButton(c, a.t("settings.saveConf"), "check", primary).
						Disabled(!a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(x) || a.ConfErr != "").OnClick(func() { a.WriteConf() })
				})
			}
		}
	})
}
