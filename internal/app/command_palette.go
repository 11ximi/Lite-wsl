package app

import (
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

type paletteItem struct {
	id       string
	group    string
	label    string
	subtitle string
	icon     string
	shortcut string
	run      func()
}

func (a *App) OpenCommandPalette() {
	a.CommandPaletteOpen = true
	a.CommandQuery = ""
	a.CommandIndex = 0
	for i, item := range a.buildPaletteItems() {
		if d, ok := a.SelectedDistro(); ok && item.id == "distro:"+identity(d) {
			a.CommandIndex = i
			break
		}
	}
	a.FocusCommandPalette = true
	a.SidebarHoverOpen = false
	a.CommandPointerValid = false
}

func (a *App) CloseCommandPalette() {
	a.CommandPaletteOpen = false
	a.CommandQuery = ""
	a.CommandIndex = 0
	a.CommandPointerValid = false
}

func (a *App) buildPaletteItems() []paletteItem {
	var all []paletteItem

	// 发行版
	gDistros := a.t("cmd.groupDistros")
	for _, d := range a.Distros {
		distro := d
		sub := a.stateLabel(string(distro.State))
		if distro.Default {
			sub += " · " + a.t("distro.default")
		}
		all = append(all, paletteItem{
			id:       "distro:" + identity(distro),
			group:    gDistros,
			label:    distro.Name,
			subtitle: sub,
			icon:     "distros",
			run: func() {
				a.Select(distro.Name)
				a.Page = "distros"
				a.DetailOpen = true
				a.SettingsOpen = false
			},
		})
	}

	// 当前发行版与全局快捷操作
	gActions := a.t("cmd.groupActions")
	if sel, ok := a.SelectedDistro(); ok {
		all = append(all, paletteItem{
			id:    "act:terminal",
			group: gActions,
			label: a.t("distro.terminal") + " · " + sel.Name,
			icon:  "terminal",
			run:   func() { a.Launch("terminal", sel, "") },
		})
		if sel.State == wsl.Running {
			all = append(all,
				paletteItem{
					id:    "act:stop",
					group: gActions,
					label: a.t("distro.stop") + " · " + sel.Name,
					icon:  "stop",
					run:   func() { a.AskLifecycle("stop", sel) },
				},
				paletteItem{
					id:    "act:restart",
					group: gActions,
					label: a.t("distro.restart") + " · " + sel.Name,
					icon:  "refresh",
					run:   func() { a.AskLifecycle("restart", sel) },
				},
			)
		} else if sel.State == wsl.Stopped {
			all = append(all, paletteItem{
				id:    "act:start",
				group: gActions,
				label: a.t("distro.start") + " · " + sel.Name,
				icon:  "play",
				run:   func() { a.runLifecycle("start", sel) },
			})
		}
		all = append(all,
			paletteItem{
				id:    "act:explorer",
				group: gActions,
				label: a.t("distro.explorer") + " · " + sel.Name,
				icon:  "folder",
				run:   func() { a.Launch("explorer", sel, "") },
			},
			paletteItem{
				id:    "act:ide",
				group: gActions,
				label: a.t("distro.ide") + " · " + sel.Name,
				icon:  "code",
				run:   func() { a.Launch("ide", sel, "") },
			},
		)
	}

	if a.Update.Available {
		all = append(all, paletteItem{
			id: "act:update", group: gActions, label: a.t("update.available") + " " + a.Update.Version,
			icon: "download",
			run: func() {
				a.OpenSettings()
				a.SettingsTab = 0
				a.SettingsQuery = a.t("update.title")
			},
		})
	}
	all = append(all,
		paletteItem{
			id:       "act:edit-wslconfig",
			group:    gActions,
			label:    a.t("cmd.editWslConfig"),
			subtitle: a.WSLConfigPath,
			icon:     "file-text",
			run:      func() { a.OpenWSLConfigEditor() },
		},
		paletteItem{
			id:       "act:refresh",
			group:    gActions,
			label:    a.t("common.refresh"),
			icon:     "refresh",
			shortcut: "F5",
			run:      func() { a.Refresh() },
		},
		paletteItem{
			id:       "act:sidebar",
			group:    gActions,
			label:    a.t("sidebar.toggle"),
			icon:     "sidebar",
			shortcut: "Ctrl+B",
			run:      func() { a.SidebarCollapsed = !a.SidebarCollapsed; a.SidebarHoverOpen = false },
		},
		paletteItem{
			id:    "act:shutdown",
			group: gActions,
			label: a.t("distro.shutdown"),
			icon:  "power",
			run:   func() { a.AskLifecycle("shutdown", wsl.Distro{}) },
		},
	)

	// 页面导航
	gPages := a.t("cmd.groupPages")
	for _, p := range []struct{ page, label, icon string }{
		{"distros", a.t("page.distros"), "distros"},
		{"install", a.t("page.install"), "plus"},
		{"backup", a.t("page.backup"), "backup"},
		{"actions", a.t("page.actions"), "actions"},
		{"activity", a.t("page.activity"), "load"},
	} {
		target := p.page
		all = append(all, paletteItem{
			id:    "page:" + target,
			group: gPages,
			label: p.label,
			icon:  p.icon,
			run: func() {
				a.Page = target
				a.SettingsOpen = false
				a.DetailOpen = false
			},
		})
	}

	// 设置分类（全局 .wslconfig 跳转到工作区配置页）
	gSettings := a.t("cmd.groupSettings")
	for _, s := range []struct {
		tab   int
		label string
		icon  string
		key   string
	}{
		{0, a.t("settings.catGeneral"), "sliders", "Ctrl+,"},
		{2, a.t("settings.appearance"), "palette", ""},
		{3, a.t("settings.launchers"), "wrench", ""},
	} {
		tab := s.tab
		all = append(all, paletteItem{
			id:       "settings:" + s.icon,
			group:    gSettings,
			label:    a.t("page.settings") + " · " + s.label,
			icon:     s.icon,
			shortcut: s.key,
			run: func() {
				a.SettingsTab = tab
				a.OpenSettings()
			},
		})
	}
	all = append(all, paletteItem{
		id:    "settings:globe",
		group: gSettings,
		label: a.t("settings.global"),
		icon:  "globe",
		run: func() {
			a.SettingsOpen = false
			a.Page = "distros"
			a.DetailTab = 1
			a.ConfigSubTab = 0
			a.DetailOpen = true
		},
	})

	q := strings.ToLower(strings.TrimSpace(a.CommandQuery))
	if q == "" {
		return all
	}
	var filtered []paletteItem
	for _, item := range all {
		hay := strings.ToLower(item.label + " " + item.subtitle + " " + item.group)
		if strings.Contains(hay, q) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (a *App) viewCommandPalette(c *ui.Context) {
	open := a.CommandPaletteOpen
	ui.DialogBase(c.Key("command-palette"), &open, func(backdrop, p ui.Element) {
		d := design(c)
		_, height := c.Size()
		items := a.buildPaletteItems()
		if a.CommandIndex >= len(items) {
			a.CommandIndex = max(len(items)-1, 0)
		}
		if a.CommandIndex < 0 {
			a.CommandIndex = 0
		}

		runSelected := func() {
			if len(items) == 0 {
				return
			}
			chosen := items[a.CommandIndex]
			a.CloseCommandPalette()
			chosen.run()
			a.invalidate()
		}
		revealSelection := false
		if p.OverlayShortcut(0, ui.KeyDown) && len(items) > 0 {
			a.CommandIndex = (a.CommandIndex + 1) % len(items)
			revealSelection = true
		} else if p.OverlayShortcut(0, ui.KeyUp) && len(items) > 0 {
			a.CommandIndex = (a.CommandIndex - 1 + len(items)) % len(items)
			revealSelection = true
		} else if p.OverlayShortcut(0, ui.KeyEnter) && len(items) > 0 {
			runSelected()
			return
		}

		backdrop.Background(d.ModalBackdrop).Transition(backdropTransition())
		maxH := min(float32(460), max(float32(280), height-100))
		p.Width(540).MaxWidthPercent(92).MaxHeight(maxH).Radius(dialogRadius).Clip().
			Material(glass.Blur{Radius: 24}).Background(modalGlassBg(d)).
			Border(1, d.Line2).Shadow(0, 20, 56, -8, ui.RGBA(0, 0, 0, 0.50)).
			Transition(paletteTransition())
		if d.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}

		ui.Column(c).FillWidth().Children(func() {
			// 搜索输入行
			ui.Row(c).FillWidth().Height(46).Padding(0, 14).Gap(10).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
				ui.Icon(c, icons["search"]).FontSize(iconMd).TextColor(d.Text3).Shrink(0)
				inp := ui.TextInputBase(c.Key("command-palette-input"), &a.CommandQuery).
					Grow(1).MinWidth(0).FontSize(copySize).
					Label(a.t("cmd.placeholder")).Placeholder(a.t("cmd.placeholder"))
				if a.FocusCommandPalette {
					inp.Focus()
					a.FocusCommandPalette = false
				}
				if inp.Changed() {
					a.CommandIndex = 0
				}
				if inp.Submitted() {
					runSelected()
					return
				}
				if a.CommandQuery != "" {
					iconButton(c.Key("command-palette-clear"), a.t("filter.clearSearch"), "close").Size(20, 20).OnClick(func() {
						a.CommandQuery = ""
						a.CommandIndex = 0
						a.FocusCommandPalette = true
					})
				}
				badge(c, "Esc", d.Text3, d.SubtleFill)
			})

			// 结果列表
			if len(items) == 0 {
				ui.Column(c).FillWidth().Padding(32, 16).Center().Gap(6).Children(func() {
					ui.Icon(c, icons["search"]).FontSize(20).TextColor(d.Text4)
					ui.Text(c, a.t("cmd.empty")).FontSize(bodySize).TextColor(d.Text3)
				})
			} else {
				ui.Scroll(c.Key("command-palette-list")).MaxHeight(maxH - 80).Children(func() {
					ui.Column(c).FillWidth().Padding(6, 6).Gap(2).Children(func() {
						lastGroup := ""
						for i, item := range items {
							if item.group != lastGroup {
								lastGroup = item.group
								ui.Text(c, item.group).FontSize(captionSize).FontWeight(600).
									TextColor(d.Text3).Padding(8, 10, 3, 10)
							}
							idx := i
							active := idx == a.CommandIndex
							row := ui.ButtonBase(c.Key(item.id)).Label(item.label).
								FillWidth().Height(34).Padding(0, 10).Gap(10).Radius(controlRadius).
								Justify(ui.Start).AlignItems(ui.Center).AccessSelected(active)
							if row.Hovered() {
								px, py, over := row.PointerPosition()
								if over && (!a.CommandPointerValid || px != a.CommandPointerX || py != a.CommandPointerY) {
									a.CommandPointerX, a.CommandPointerY, a.CommandPointerValid = px, py, true
									a.CommandIndex = idx
									active = true
								}
							}
							if active && revealSelection {
								row.ScrollIntoView()
							}
							bg, fg := ui.Transparent, d.Text2
							if active {
								bg, fg = d.AccentSoft, d.Text
							} else if row.Hovered() {
								bg, fg = d.HoverSurface, d.Text
							}
							row.Background(hoverColor(row, "cp-bg", bg, active || row.Hovered())).TextColor(fg)
							row.Children(func() {
								ic := ui.Icon(c, icons[item.icon]).FontSize(iconSm).Shrink(0)
								if active {
									ic.TextColor(d.Accent)
								}
								ui.Text(c, item.label).FontSize(bodySize).SingleLine().Grow(1).MinWidth(0)
								if item.subtitle != "" {
									ui.Text(c, item.subtitle).FontSize(captionSize).TextColor(d.Text3).SingleLine().MaxWidth(180)
								}
								if item.shortcut != "" {
									badge(c, item.shortcut, d.Text3, d.Line1)
								}
							}).OnClick(func() {
								chosen := items[idx]
								a.CloseCommandPalette()
								chosen.run()
								a.invalidate()
							})
						}
					})
				})
			}

			// 底部键盘提示
			ui.Row(c).FillWidth().Height(30).Padding(0, 14).AlignItems(ui.Center).
				Background(d.WellBg).BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
				ui.Text(c, a.t("cmd.hint")).FontSize(captionSize).TextColor(d.Text3)
			})
		})
	})
	if !open {
		a.CloseCommandPalette()
	}
}
