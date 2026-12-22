package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

const workbenchBreakpoint float32 = 960

type directoryRow struct {
	key, label string
	index      int
	count      int
	folded     *bool
	foldedNow  bool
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

func (a *App) directorySelectedKey() string {
	if a.Page != "distros" || a.Selected == "" {
		return ""
	}
	for _, idx := range a.filteredDistros() {
		if a.Distros[idx].Name == a.Selected {
			return identity(a.Distros[idx])
		}
	}
	return ""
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
		rows = append(rows, directoryRow{key: "group-" + group.key, label: group.label, index: -1, count: len(indices), folded: group.folded, foldedNow: group.folded != nil && *group.folded && a.Query == ""})
		if group.folded != nil && *group.folded && a.Query == "" {
			continue
		}
		for _, idx := range indices {
			rows = append(rows, directoryRow{key: identity(a.Distros[idx]), label: a.Distros[idx].Name, index: idx})
		}
	}
	return rows
}

// directoryInput keeps the editable query in a signal while App.Query remains
// the business source of truth for handlers and tests. Revision updates bring
// external writes (clear, Esc, shortcuts) back without remounting the input.
func directoryInput(a *App) *ui.Signal[string] {
	query := ui.NewSignal(a.Query)
	ui.Watch(func() string {
		a.revisionSignal().Get()
		return a.Query
	}, func(v, _ string) {
		if query.Peek() != v {
			query.Set(v)
		}
	})
	return query
}

func findDistro(a *App, id string) wsl.Distro {
	for _, d := range a.Distros {
		if identity(d) == id {
			return d
		}
	}
	return wsl.Distro{}
}

func (a *App) workspaceBodyKey(x wsl.Distro) string {
	cur := findDistro(a, identity(x))
	raw, hasRaw := a.Resources[cur.Name]
	hist := a.ResourceHistory[cur.Name]
	var lastAt int64
	var histLen [3]int
	if hist != nil {
		lastAt = hist.Last.At
		histLen = [3]int{len(hist.CPU), len(hist.Mem), len(hist.Net)}
	}
	return fmt.Sprintf("%d|%d|%v|%v|%v|%s|%s|%s|%s|%s|%s|%v|%v|%+v|%+v|%s|%v|%d|%d|%v|%d|%d|%d|%d",
		a.DetailTab, a.ConfigSubTab, a.ConfLoaded, a.ConfBusy, a.ConfAdvanced,
		a.ConfIdentity, a.ConfErr, a.ConfMsg, a.ListErr, a.Toast, a.resourceNotice(),
		a.DetailBusy, a.DetailErr, a.DetailInfo, a.DetailCaps, cur.State,
		hasRaw, raw.SampledAt, lastAt, len(raw.Processes), histLen[0], histLen[1], histLen[2], len(raw.Memory))
}

func (a *App) scrollDirectoryToSelected() {
	key := a.directorySelectedKey()
	if key == "" || a.DistroList == nil {
		return
	}
	for i, row := range a.directoryRows() {
		if row.key == key {
			a.DistroList.ScrollTo(i, 0)
			return
		}
	}
}

func (a *App) viewDistroDirectory(narrow bool) {
	c := ui.Current()
	d := design()
	rev := a.revisionSignal()
	col := ui.Column().Key("distro-directory").Style(s.Height(s.Fill), s.MinHeight(0), s.Gap(8))
	if narrow {
		col.Style(s.Width(s.Fill), s.Grow(1))
	} else {
		// Arc 风格：竖向侧边栏直接画在窗口壳层上，不加厚重分隔线。
		col.Style(s.Width(sidebarWidth), s.NoShrink(true), s.Padding(0, 4, 4, 4))
	}
	col.Children(func() {
		ui.Column().Style(s.Padding(12, 10, 0, 10), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Height(controlHeight), s.Width(s.Fill), s.Padding(0, 6, 0, 9), s.Gap(6), s.Radius(controlRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2)).Children(func() {
				ui.Icon(icons["search"]).Style(s.FontSize(iconSm), s.TextColor(d.Text3), s.NoShrink(true))
				query := directoryInput(a)
				var search ui.Element
				ui.TextInputBase(query).Placeholder(a.t("common.search")).Key("directory-search").Label(a.t("common.search")).
					Style(s.FontSize(bodySize), s.Grow(1), s.MinWidth(0)).
					OnChange(func() {
						a.Query = query.Peek()
						a.invalidate()
					}).Ref(&search)
				ui.Watch(func() bool {
					rev.Get()
					return a.FocusDistroSearch
				}, func(want, _ bool) {
					if !want {
						return
					}
					a.FocusDistroSearch = false
					if search.Valid() {
						search.Focus()
					}
				})
				ui.Show(func() bool {
					rev.Get()
					return a.Query != ""
				}, func() {
					iconButton(a.t("filter.clearSearch"), "close").Style(s.Width(18), s.Height(18)).OnClick(func() {
						a.Query = ""
						a.invalidate()
					})
				}, nil)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				for i, label := range []string{a.t("filter.all"), a.t("filter.running"), a.t("filter.stopped")} {
					idx := i
					btn := ui.ButtonBase().Key(idx).Label(label).
						Style(s.Height(24), s.Grow(1), s.Padding(0, 4), s.Radius(controlRadius), s.FontSize(metaSize)).
						AccessSelected(func() bool { rev.Get(); return a.FilterIdx == idx })
					btn.Style(s.Dynamic(func() s.Attr {
						rev.Get()
						if a.FilterIdx == idx {
							return s.Of(s.Background(d.NavSelected), s.TextColor(d.Text))
						}
						return s.Of(s.Background(s.Transparent), s.TextColor(d.Text3))
					}), s.Hover(s.Background(d.HoverSidebar), s.TextColor(d.Text)))
					btn.Children(func() { ui.Text(label).Style(s.SingleLine(true)) }).OnClick(func() {
						a.FilterIdx = idx
						a.invalidate()
					})
				}
			})
		})

		selected := ui.NewSignal(a.directorySelectedKey())
		ui.Watch(func() string {
			rev.Get()
			return a.directorySelectedKey()
		}, func(v, _ string) {
			if selected.Peek() != v {
				selected.Set(v)
				a.scrollDirectoryToSelected()
			}
		})
		ui.Watch(selected.Get, func(key, _ string) {
			if key == a.directorySelectedKey() {
				return
			}
			if strings.HasPrefix(key, "group-") || key == "" {
				selected.Set(a.directorySelectedKey())
				return
			}
			for _, idx := range a.filteredDistros() {
				x := a.Distros[idx]
				if identity(x) != key {
					continue
				}
				if x.Name != a.Selected {
					a.Select(x.Name)
				}
				a.Page = "distros"
				a.DetailOpen = narrow
				a.SidebarHoverOpen = false
				a.scrollDirectoryToSelected()
				a.invalidate()
				return
			}
			selected.Set(a.directorySelectedKey())
		})

		list := ui.List(func() []directoryRow {
			rev.Get()
			return a.directoryRows()
		}, func(entry directoryRow) string { return entry.key }, func(entry directoryRow, row ui.ListRow) {
			if entry.index < 0 {
				topPad := float32(2)
				if row.Index() > 0 {
					topPad = 12
				}
				ui.Row().Style(s.Width(s.Fill), s.Padding(topPad, 0, 2, 0)).Children(func() {
					icon := "chevron-down"
					if entry.foldedNow {
						icon = "chevron"
					}
					fold := ui.ButtonBase().Label(entry.label).
						Style(s.Height(22), s.Width(s.Fill), s.Padding(0, 6), s.Gap(5), s.FontSize(11), s.TextColor(d.Text3), s.Radius(chipRadius), s.Align(s.Center)).
						Style(s.Hover(s.Background(d.HoverSidebar), s.TextColor(d.Text2)))
					fold.Children(func() {
						ui.Icon(icons[icon]).Style(s.FontSize(10), s.TextColor(d.Text4))
						ui.Text(entry.label).Style(s.FontWeight(600), s.Grow(1), s.SingleLine(true))
						ui.Text(fmt.Sprint(entry.count)).Style(s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(d.Text4), s.Padding(0, 5), s.Radius(pillRadius), s.Background(d.Line1))
					}).OnClick(func() {
						if entry.folded != nil {
							*entry.folded = !*entry.folded
							a.invalidate()
						}
					})
				})
				return
			}
			x := a.Distros[entry.index]
			selectedRow := a.Page == "distros" && x.Name == a.Selected
			// 发行版列表项不画左侧树形竖线，直接以状态点、名称、默认星标与选中胶囊表达层级。
			ui.Row().Style(s.Width(s.Fill), s.Height(navItemHeight), s.Padding(0, 0, 0, 10), s.Align(s.Center)).Children(func() {
				btn := ui.ButtonBase().Label(x.Name).Tooltip(x.Name+" · "+a.stateLabel(string(x.State))).
					Style(s.Grow(1), s.MinWidth(0), s.Height(navItemHeight-2), s.Padding(0, 9), s.Gap(7), s.Radius(controlRadius)).
					AccessSelected(selectedRow)
				bg, fg := s.Transparent, d.Text2
				if x.State != wsl.Running {
					fg = d.Text3
				}
				attrs := []s.Attr{s.Background(bg), s.TextColor(fg), s.Hover(s.Background(d.HoverSidebar), s.TextColor(d.Text))}
				if selectedRow {
					attrs = []s.Attr{s.Background(d.SidebarActive), s.TextColor(d.Text)}
					if !d.Dark {
						attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGBA(15, 23, 42, 0.06)}))
					}
				}
				btn.Style(attrs...)
				btn.Children(func() {
					if x.State == wsl.Running {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(d.Success), s.NoShrink(true))
					} else if x.State == wsl.Transition {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(d.Warning), s.NoShrink(true))
					} else {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.BorderWidth(1.2), s.BorderColor(d.Text4), s.NoShrink(true))
					}
					weight := s.Weight(400)
					if selectedRow {
						weight = 600
					}
					ui.Text(x.Name).Style(s.FontSize(bodySize), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontWeight(weight))
					if x.Default {
						ui.Icon(icons["star"]).Style(s.FontSize(iconXs), s.TextColor(d.Accent), s.NoShrink(true)).Tooltip(a.t("distro.default"))
					}
				}).OnClick(func() {
					if selected.Peek() != identity(x) {
						selected.Set(identity(x))
					} else {
						if a.Selected != x.Name {
							a.Select(x.Name)
						}
						a.Page = "distros"
						a.DetailOpen = narrow
						a.SidebarHoverOpen = false
						a.invalidate()
					}
				})
			})
		}).RowLabel(func(entry directoryRow) string { return entry.label }).
			Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(0, 8), s.Gap(0)).
			Label(a.t("nav.distros")).RowStyle(s.Background(s.Transparent)).Select(selected)
		list.Key("directory-list")
		a.DistroList = list
		listKeysEnabled := func() bool {
			if !a.DistroList.FocusWithin() || c.FocusTakesText() {
				return false
			}
			return !a.SettingsOpen && a.Confirm == nil && !a.ActionEditorOpen && !a.CommandPaletteOpen && !a.WSLConfigEditorOpen && a.ManageModalOp == "" && a.ResourceModal == ""
		}
		ui.Shortcut(0, ui.KeyDown, func() {
			if listKeysEnabled() {
				a.stepDistroSelection(1)
				a.invalidate()
			}
		})
		ui.Shortcut(0, ui.KeyUp, func() {
			if listKeysEnabled() {
				a.stepDistroSelection(-1)
				a.invalidate()
			}
		})
		ui.Shortcut(0, ui.KeyEnter, func() {
			if listKeysEnabled() {
				a.DetailOpen = narrow
				a.invalidate()
			}
		})

		ui.Show(func() bool {
			rev.Get()
			return len(a.directoryRows()) == 0
		}, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(12), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					rev.Get()
					if a.Loading {
						return a.t("status.loading")
					}
					if len(a.Distros) == 0 {
						return a.t("empty.title")
					}
					return a.t("empty.search")
				}).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
				actionButton(a.t("filter.clear"), "refresh", ghost).OnClick(func() { a.Query = ""; a.FilterIdx = 0; a.invalidate() })
			})
		}, nil)
		if narrow {
			ui.Dynamic(func() {
				rev.Get()
				notice(a.ListErr, true)
				notice(a.resourceNotice(), true)
				notice(a.Toast, false)
			})
		}
		ui.Column().Style(s.Padding(8), s.Gap(2), s.BorderColor(d.Line1), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			for _, item := range []struct{ page, label, icon string }{
				{"install", a.t("nav.install"), "plus"}, {"backup", a.t("nav.backup"), "backup"},
				{"actions", a.t("nav.actions"), "actions"},
			} {
				it := item
				btn := actionButton(it.label, it.icon, ghost).Style(s.Width(s.Fill), s.Justify(s.Start)).
					AccessSelected(func() bool { rev.Get(); return a.Page == it.page })
				btn.Style(s.Dynamic(func() s.Attr {
					rev.Get()
					if a.Page == it.page {
						return s.Of(s.Background(d.SidebarActive), s.TextColor(d.Text))
					}
					return s.Of(s.Background(s.Transparent), s.TextColor(d.Text3))
				}))
				btn.OnClick(func() {
					a.Page = it.page
					a.DetailOpen = false
					a.SettingsOpen = false
					a.SidebarHoverOpen = false
					a.invalidate()
				})
			}
		})
		a.viewTasks()
	})
}

func (a *App) viewDistroWorkspace(x wsl.Distro, narrow bool) {
	d := design()
	rev := a.revisionSignal()
	ui.Column().Key("workspace-"+identity(x)).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.DynamicOn(func() string {
			rev.Get()
			cur := findDistro(a, identity(x))
			return fmt.Sprintf("%s|%s|%d|%v", cur.Name, cur.State, cur.Version, cur.Default)
		}, func(_ string) {
			cur := findDistro(a, identity(x))
			// 紧凑两行顶区：第 1 行「身份 + 状态 + 生命周期」，第 2 行「左：无框图标标签 | 右：外部工具直达」，两侧按钮尺寸字号完全统一。
			ui.Column().Style(s.NoShrink(true), s.Width(s.Fill), s.Padding(14, 20, 10, 20), s.Gap(10), s.BorderColor(d.Line1), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
					if narrow {
						iconButton(a.t("detail.back"), "arrow-left").OnClick(func() { a.DetailOpen = false; a.invalidate() })
					}
					ui.Text(cur.Name).Style(s.FontSize(17), s.FontWeight(600), s.SingleLine(true)).Tooltip(cur.Name)
					statusPill(cur.State, a.stateLabel(string(cur.State)))
					if cur.Version == 1 {
						badge("WSL 1", d.Warning, d.WarningSoft)
					}
					if cur.Default {
						badge(a.t("distro.default"), d.Accent, d.AccentSoft)
					}
					ui.Spacer()
					ui.Row().Style(s.Gap(6), s.Align(s.Center), s.NoShrink(true)).Children(func() {
						actionButton(a.t("distro.terminal"), "terminal", primary).
							Label(a.t("distro.terminal") + " " + cur.Name).OnClick(func() { a.Launch("terminal", cur, "") })
						if cur.State == wsl.Running {
							actionButton(a.t("distro.stop"), "stop", secondary).Label(a.t("distro.stop") + " " + cur.Name).
								OnClick(func() { a.AskLifecycle("stop", cur); a.invalidate() })
							actionButton(a.t("distro.restart"), "refresh", ghost).OnClick(func() { a.AskLifecycle("restart", cur); a.invalidate() })
						} else {
							actionButton(a.t("distro.start"), "play", secondary).Label(a.t("distro.start") + " " + cur.Name).
								Disabled(cur.State != wsl.Stopped).OnClick(func() { a.runLifecycle("start", cur); a.invalidate() })
						}
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Row().Key("workspace-tabs").Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						for i, item := range []struct{ label, icon string }{
							{a.t("detail.overview"), "load"},
							{a.t("detail.configuration"), "sliders"},
							{a.t("detail.management"), "wrench"},
						} {
							idx := i
							it := item
							btn := ui.ButtonBase().Key(idx).Label(it.label).
								Style(s.Gap(6), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.FontSize(bodySize)).
								AccessSelected(func() bool { rev.Get(); return a.DetailTab == idx })
							btn.Style(s.Dynamic(func() s.Attr {
								rev.Get()
								if a.DetailTab == idx {
									bg := d.Line2
									if !d.Dark {
										bg = d.Line1
									}
									return s.Of(s.Background(bg), s.TextColor(d.Text))
								}
								return s.Of(s.Background(s.Transparent), s.TextColor(d.Text3))
							}), s.Hover(s.Background(d.Line1), s.TextColor(d.Text)))
							applyPressScale(btn)
							btn.Children(func() {
								ui.Icon(icons[it.icon]).Style(s.FontSize(iconSm), s.Dynamic(func() s.Attr {
									rev.Get()
									if a.DetailTab == idx {
										return s.TextColor(d.Accent)
									}
									return s.TextColor(d.Text3)
								}))
								weight := s.Weight(500)
								if a.DetailTab == idx {
									weight = 600
								}
								ui.Text(it.label).Style(s.SingleLine(true), s.FontWeight(weight))
							}).OnClick(func() {
								a.DetailTab = idx
								if idx == 1 && a.ConfigSubTab == 1 {
									a.EnsureDistroConfigLoaded(cur)
								}
								a.invalidate()
							})
						}
					})
					ui.Spacer()
					ui.Row().Style(s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
						actionButton(a.t("distro.explorer"), "folder", ghost).OnClick(func() { a.Launch("explorer", cur, "") })
						actionButton(a.t("distro.ide"), "code", ghost).OnClick(func() { a.Launch("ide", cur, "") })
					})
				})
			})
		})
		ui.ScrollView().Key("workspace-body").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.DynamicOn(func() string {
				rev.Get()
				return a.workspaceBodyKey(x)
			}, func(_ string) {
				ui.Column().Style(s.Width(s.Fill), s.Padding(18, 20), s.Gap(16)).Children(func() {
					notice(a.ListErr, true)
					notice(a.resourceNotice(), true)
					notice(a.Toast, false)
					cur := findDistro(a, identity(x))
					switch a.DetailTab {
					case 0:
						a.viewResourceMonitor(cur)
					case 1:
						a.viewConfigTabs(cur)
						if a.ConfigSubTab == 0 {
							a.viewSettingsGlobalSection()
						} else {
							a.viewDistroConfig(cur)
						}
					case 2:
						a.viewManagement(cur)
					}
				})
			})
		})
		ui.Show(func() bool { rev.Get(); return a.DetailTab == 1 && a.ConfigSubTab == 0 }, func() {
			a.viewWSLConfigStickyBar(d.WellBg)
		}, nil)
		ui.Show(func() bool { rev.Get(); return a.DetailTab == 1 && a.ConfigSubTab == 1 }, func() {
			ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Padding(10, 20), s.Justify(s.End), s.Background(d.WellBg), s.BorderColor(d.Line1), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				actionButton(a.t("settings.saveConf"), "check", primary).
					Disabled(func() bool {
						rev.Get()
						return !a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(x) || a.ConfErr != ""
					}).OnClick(func() { a.WriteConf(); a.invalidate() })
			})
		}, nil)
	})
}
