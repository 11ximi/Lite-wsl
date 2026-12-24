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
	// state 与 isDefault 进入行数据：List 对相同 key 且相等的行会保留旧元素，
	// 状态点/文字色/工具提示/星标靠它们变化触发重建，避免显示构建时的旧状态。
	state     wsl.State
	isDefault bool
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
		{"running", a.t("RUNNING"), wsl.Running, &a.SidebarRunningFolded},
		{"stopped", a.t("STOPPED"), wsl.Stopped, &a.SidebarStoppedFolded},
		{"other", a.t("OTHER"), "", nil},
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
			x := a.Distros[idx]
			rows = append(rows, directoryRow{key: identity(x), label: x.Name, index: idx, state: x.State, isDefault: x.Default})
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
	previewID := ""
	if p := a.activeTemplatePreview(); p != nil {
		previewID = p.TemplateID
	}
	// 资源监控页（DetailTab == 0）通过响应式 Text/Draw/Show 就地更新指标与曲线，
	// 不把 SampledAt/histLen 拼入 key，避免每次轮询销毁并重建整棵资源监视子树。
	return fmt.Sprintf("%d|%d|%v|%v|%v|%s|%s|%s|%s|%s|%s|%v|%v|%+v|%+v|%s|%s|%s|%v|%s",
		a.DetailTab, a.ConfigSubTab, a.ConfLoaded, a.ConfBusy, a.ConfAdvanced,
		a.ConfIdentity, a.ConfErr, a.ConfMsg, a.ListErr, a.Toast, a.resourceNotice(),
		a.DetailBusy, a.DetailErr, a.DetailInfo, a.DetailCaps, cur.State,
		// 详情工作区的全局 .wslconfig 表单与模板预览同在此 body 内，错误/提示/脏状态/预览变化需重建。
		a.WSLConfigErr, a.WSLConfigMsg, a.wslConfigDirty(), previewID)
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
			ui.Row().Style(s.Height(controlHeight), s.Width(s.Fill), s.Padding(0, 6, 0, 9), s.Gap(6), s.Radius(controlRadius), s.Background(shellFieldBg(d)), s.BorderWidth(1), s.BorderColor(glassLine(d, d.Line2))).Children(func() {
				ui.Icon(iconSVG("search")).Style(s.FontSize(iconSm), s.TextColor(d.Text3), s.NoShrink(true))
				query := directoryInput(a)
				var search ui.Element
				ui.TextInputBase(query).Placeholder(a.t("Search distributions")).Key("directory-search").Label(a.t("Search distributions")).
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
					iconButton(a.t("Clear search"), "close").Style(s.Width(18), s.Height(18)).OnClick(func() {
						a.Query = ""
						a.invalidate()
					})
				}, nil)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				for i, label := range []string{a.t("All"), a.t("Running"), a.t("Stopped")} {
					idx := i
					btn := ui.ButtonBase().Key(idx).Label(label).
						Style(s.Height(24), s.Grow(1), s.Padding(0, 4), s.Radius(controlRadius), s.FontSize(metaSize)).
						AccessSelected(func() bool { rev.Get(); return a.FilterIdx == idx })
					btn.Style(s.Dynamic(func() s.Attr {
						rev.Get()
						if a.FilterIdx == idx {
							return s.Of(s.Background(shellActiveBg(d)), s.TextColor(d.Text), s.BorderWidth(1), s.BorderColor(glassLine(d, s.Transparent)))
						}
						return s.Of(s.Background(s.Transparent), s.TextColor(d.Text3), s.BorderWidth(1), s.BorderColor(s.Transparent))
					}), s.Hover(s.Background(shellHoverBg(d)), s.TextColor(d.Text)))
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
						Style(s.Hover(s.Background(shellHoverBg(d)), s.TextColor(d.Text2)))
					fold.Children(func() {
						ui.Icon(iconSVG(icon)).Style(s.FontSize(10), s.TextColor(d.Text4))
						ui.Text(entry.label).Style(s.FontWeight(600), s.Grow(1), s.SingleLine(true))
						ui.Text(fmt.Sprint(entry.count)).Style(s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(d.Text4), s.Padding(0, 5), s.Radius(pillRadius), s.Background(shellHoverBg(d)))
					}).OnClick(func() {
						if entry.folded != nil {
							*entry.folded = !*entry.folded
							a.invalidate()
						}
					})
				})
				return
			}
			// 发行版列表项不画左侧树形竖线，直接以状态点、名称、默认星标与选中胶囊表达层级。
			// 选中态读取行绑定（row.Selected）而不是构建期快照：行按 key 保留，
			// 否则切换选中后旧行会残留 SidebarActive 胶囊，与新选中行叠成双选中；
			// 状态、默认标记从 entry 读取，配合 directoryRows 的字段变化触发重建。
			ui.Row().Style(s.Width(s.Fill), s.Height(navItemHeight), s.Padding(0, 0, 0, 10), s.Align(s.Center)).Children(func() {
				btn := ui.ButtonBase().Label(entry.label).Tooltip(entry.label+" · "+a.stateLabel(string(entry.state))).
					TooltipPlacement(ui.Placement{Side: ui.SideRight, Align: s.Center, Offset: 6}).
					Style(s.Grow(1), s.MinWidth(0), s.Height(navItemHeight-2), s.Padding(0, 9), s.Gap(7), s.Radius(controlRadius)).
					AccessSelected(row.Selected)
				btn.Style(s.Dynamic(func() s.Attr {
					if row.Selected() {
						if !d.Dark {
							return s.Of(s.Background(shellActiveBg(d)), s.TextColor(d.Text), s.BorderWidth(1), s.BorderColor(glassLine(d, s.Transparent)), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGBA(15, 23, 42, 0.06)}))
						}
						return s.Of(s.Background(shellActiveBg(d)), s.TextColor(d.Text), s.BorderWidth(1), s.BorderColor(glassLine(d, s.Transparent)))
					}
					fg := d.Text2
					if entry.state != wsl.Running {
						fg = d.Text3
					}
					return s.Of(s.Background(s.Transparent), s.TextColor(fg), s.BorderWidth(1), s.BorderColor(s.Transparent))
				}), s.Hover(s.Background(shellHoverBg(d)), s.TextColor(d.Text)), s.Pressed(s.Background(shellActiveBg(d)), s.TextColor(d.Text)))
				btn.Children(func() {
					if entry.state == wsl.Running {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(d.Success), s.NoShrink(true))
					} else if entry.state == wsl.Transition {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(d.Warning), s.NoShrink(true))
					} else {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.BorderWidth(1.2), s.BorderColor(d.Text4), s.NoShrink(true))
					}
					ui.Text(entry.label).Style(s.FontSize(bodySize), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Dynamic(func() s.Attr {
						if row.Selected() {
							return s.Of(s.FontWeight(600))
						}
						return s.Of(s.FontWeight(400))
					}))
					if entry.isDefault {
						ui.Icon(iconSVG("star")).Style(s.FontSize(iconXs), s.TextColor(d.Accent), s.NoShrink(true)).Tooltip(a.t("Default"))
					}
				}).OnClick(func() {
					if selected.Peek() != entry.key {
						selected.Set(entry.key)
					} else {
						if a.Selected != entry.label {
							a.Select(entry.label)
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
			Label(a.t("Distributions")).RowStyle(s.Background(s.Transparent)).Select(selected).
			// 关闭 List 内建的 Accent/灰色选中底色，选中外观统一由行内按钮的 SidebarActive 胶囊表达，
			// 避免内建底色被按钮裁切后在行边缘露出蓝色残块。
			SelectionColor(s.Transparent)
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
						return a.t("Loading…")
					}
					if len(a.Distros) == 0 {
						return a.t("Start a new workspace")
					}
					return a.t("No matching distributions")
				}).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
				actionButton(a.t("Clear filters"), "refresh", ghost).OnClick(func() { a.Query = ""; a.FilterIdx = 0; a.invalidate() })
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
		ui.Column().Style(s.Padding(8), s.Gap(2), s.BorderColor(glassLine(d, d.Line1)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			for _, item := range []struct{ page, label, icon string }{
				{"install", a.t("Online install"), "plus"}, {"backup", a.t("Import / Export"), "backup"},
				{"actions", a.t("Custom actions"), "actions"},
			} {
				it := item
				btn := actionButton(it.label, it.icon, ghost).Style(s.Width(s.Fill), s.Justify(s.Start)).
					AccessSelected(func() bool { rev.Get(); return a.Page == it.page })
				btn.Style(s.Dynamic(func() s.Attr {
					rev.Get()
					if a.Page == it.page {
						return s.Of(s.Background(shellActiveBg(d)), s.TextColor(d.Text), s.BorderWidth(1), s.BorderColor(glassLine(d, s.Transparent)))
					}
					return s.Of(s.Background(s.Transparent), s.TextColor(d.Text3), s.BorderWidth(1), s.BorderColor(s.Transparent))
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
			ui.Column().Style(s.NoShrink(true), s.Width(s.Fill), s.Padding(14, 20, 10, 20), s.Gap(10), s.BorderColor(glassLine(d, d.Line1)), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
					if narrow {
						iconButton(a.t("Back to distributions"), "arrow-left").OnClick(func() { a.DetailOpen = false; a.invalidate() })
					}
					ui.Text(cur.Name).Style(s.FontSize(17), s.FontWeight(600), s.SingleLine(true)).Tooltip(cur.Name)
					statusPill(cur.State, a.stateLabel(string(cur.State)))
					if cur.Version == 1 {
						badge("WSL 1", d.Warning, d.WarningSoft)
					}
					if cur.Default {
						badge(a.t("Default"), d.Accent, d.AccentSoft)
					}
					ui.Spacer()
					ui.Row().Style(s.Gap(6), s.Align(s.Center), s.NoShrink(true)).Children(func() {
						actionButton(a.t("Terminal"), "terminal", primary).
							Label(a.t("Terminal") + " " + cur.Name).OnClick(func() { a.Launch("terminal", cur, "") })
						if cur.State == wsl.Running {
							actionButton(a.t("Stop"), "stop", secondary).Label(a.t("Stop") + " " + cur.Name).
								OnClick(func() { a.AskLifecycle("stop", cur); a.invalidate() })
							actionButton(a.t("Restart"), "refresh", ghost).OnClick(func() { a.AskLifecycle("restart", cur); a.invalidate() })
						} else {
							actionButton(a.t("Start"), "play", secondary).Label(a.t("Start") + " " + cur.Name).
								Disabled(cur.State != wsl.Stopped).OnClick(func() { a.runLifecycle("start", cur); a.invalidate() })
						}
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Row().Key("workspace-tabs").Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						for i, item := range []struct{ label, icon string }{
							{a.t("Resources"), "load"},
							{a.t("Configuration"), "sliders"},
							{a.t("Manage"), "wrench"},
						} {
							idx := i
							it := item
							btn := ui.ButtonBase().Key(idx).Label(it.label).
								Style(s.Gap(6), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.FontSize(bodySize)).
								AccessSelected(func() bool { rev.Get(); return a.DetailTab == idx })
							btn.Style(s.Dynamic(func() s.Attr {
								rev.Get()
								if a.DetailTab == idx {
									return s.Of(s.Background(shellActiveBg(d)), s.TextColor(d.Text))
								}
								return s.Of(s.Background(s.Transparent), s.TextColor(d.Text3))
							}), s.Hover(s.Background(shellHoverBg(d)), s.TextColor(d.Text)))
							applyPressScale(btn)
							btn.Children(func() {
								ui.Icon(iconSVG(it.icon)).Style(s.FontSize(iconSm), s.Dynamic(func() s.Attr {
									rev.Get()
									if a.DetailTab == idx {
										return s.TextColor(d.Accent)
									}
									return s.TextColor(d.Text3)
								}))
								ui.Text(it.label).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
									rev.Get()
									if a.DetailTab == idx {
										return s.Of(s.FontWeight(600))
									}
									return s.Of(s.FontWeight(500))
								}))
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
						actionButton(a.t("Explorer"), "folder", ghost).OnClick(func() { a.Launch("explorer", cur, "") })
						actionButton(a.t("Open in IDE"), "code", ghost).OnClick(func() { a.Launch("ide", cur, "") })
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
			// Show 仅在条件翻转时重建内容，底条里的未保存/错误状态需自行跟随 revision。
			ui.Dynamic(func() {
				rev.Get()
				a.viewWSLConfigStickyBar(tintedSurface(d, d.WellBg, 0.34, 0.46))
			})
		}, nil)
		ui.Show(func() bool { rev.Get(); return a.DetailTab == 1 && a.ConfigSubTab == 1 }, func() {
			ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Padding(10, 20), s.Justify(s.End), s.Background(tintedSurface(d, d.WellBg, 0.34, 0.46)), s.BorderColor(d.Line1), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				actionButton(a.t("Save wsl.conf"), "check", primary).
					Disabled(func() bool {
						rev.Get()
						return !a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(x) || a.ConfErr != ""
					}).OnClick(func() { a.WriteConf(); a.invalidate() })
			})
		}, nil)
	})
}
