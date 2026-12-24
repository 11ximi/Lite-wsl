package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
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
	gDistros := a.t("Distributions")
	for _, d := range a.Distros {
		distro := d
		sub := a.stateLabel(string(distro.State))
		if distro.Default {
			sub += " · " + a.t("Default")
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
	gActions := a.t("Quick actions")
	if sel, ok := a.SelectedDistro(); ok {
		all = append(all, paletteItem{
			id:    "act:terminal",
			group: gActions,
			label: a.t("Terminal") + " · " + sel.Name,
			icon:  "terminal",
			run:   func() { a.Launch("terminal", sel, "") },
		})
		if sel.State == wsl.Running {
			all = append(all,
				paletteItem{
					id:    "act:stop",
					group: gActions,
					label: a.t("Stop") + " · " + sel.Name,
					icon:  "stop",
					run:   func() { a.AskLifecycle("stop", sel) },
				},
				paletteItem{
					id:    "act:restart",
					group: gActions,
					label: a.t("Restart") + " · " + sel.Name,
					icon:  "refresh",
					run:   func() { a.AskLifecycle("restart", sel) },
				},
			)
		} else if sel.State == wsl.Stopped {
			all = append(all, paletteItem{
				id:    "act:start",
				group: gActions,
				label: a.t("Start") + " · " + sel.Name,
				icon:  "play",
				run:   func() { a.runLifecycle("start", sel) },
			})
		}
		all = append(all,
			paletteItem{
				id:    "act:explorer",
				group: gActions,
				label: a.t("Explorer") + " · " + sel.Name,
				icon:  "folder",
				run:   func() { a.Launch("explorer", sel, "") },
			},
			paletteItem{
				id:    "act:ide",
				group: gActions,
				label: a.t("Open in IDE") + " · " + sel.Name,
				icon:  "code",
				run:   func() { a.Launch("ide", sel, "") },
			},
		)
	}

	if a.Update.Available {
		all = append(all, paletteItem{
			id: "act:update", group: gActions, label: a.t("New version available") + " " + a.Update.Version,
			icon: "download",
			run: func() {
				a.OpenSettings()
				a.SettingsTab = 0
				a.SettingsQuery = a.t("Software updates")
			},
		})
	}
	all = append(all,
		paletteItem{
			id:       "act:edit-wslconfig",
			group:    gActions,
			label:    a.t("Edit .wslconfig file directly"),
			subtitle: a.WSLConfigPath,
			icon:     "file-text",
			run:      func() { a.OpenWSLConfigEditor() },
		},
		paletteItem{
			id:       "act:refresh",
			group:    gActions,
			label:    a.t("Refresh"),
			icon:     "refresh",
			shortcut: "F5",
			run:      func() { a.Refresh() },
		},
		paletteItem{
			id:       "act:sidebar",
			group:    gActions,
			label:    a.t("Toggle sidebar"),
			icon:     "sidebar",
			shortcut: "Ctrl+B",
			run:      func() { a.SidebarCollapsed = !a.SidebarCollapsed; a.SidebarHoverOpen = false },
		},
		paletteItem{
			id:    "act:shutdown",
			group: gActions,
			label: a.t("Shut down WSL"),
			icon:  "power",
			run:   func() { a.AskLifecycle("shutdown", wsl.Distro{}) },
		},
	)

	// 页面导航
	gPages := a.t("Navigation")
	for _, p := range []struct{ page, label, icon string }{
		{"distros", a.t("Distributions"), "distros"},
		{"install", a.t("Discover & install"), "plus"},
		{"backup", a.t("Import & backup"), "backup"},
		{"actions", a.t("Custom actions"), "actions"},
		{"activity", a.t("Activity"), "load"},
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
	gSettings := a.t("Settings")
	for _, s := range []struct {
		tab   int
		label string
		icon  string
		key   string
	}{
		{0, a.t("General"), "sliders", "Ctrl+,"},
		{2, a.t("Appearance"), "palette", ""},
		{3, a.t("External tools"), "wrench", ""},
	} {
		tab := s.tab
		all = append(all, paletteItem{
			id:       "settings:" + s.icon,
			group:    gSettings,
			label:    a.t("Settings") + " · " + s.label,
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
		label: a.t("WSL configuration"),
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

func (a *App) viewCommandPalette() {
	c := ui.Current()
	open := ui.NewSignal(a.CommandPaletteOpen)
	ui.Watch(func() bool { return open.Get() }, func(isOpen, _ bool) {
		if !isOpen && a.CommandPaletteOpen {
			a.CloseCommandPalette()
			a.invalidate()
		}
	})

	ui.DialogBase(open, func(backdrop, p ui.Element) {
		d := design()
		// Declare the panel's glass material before the long callback body so
		// the modal-style regression check finds it beside the dialog root.
		p.Material(glass.Blur{Radius: 24}).Style(s.Background(modalGlassBg(d)))
		height := c.Size().Peek().Height
		maxH := min(float32(460), max(float32(280), height-100))

		itemsAtMount := a.buildPaletteItems()
		if a.CommandIndex >= len(itemsAtMount) {
			a.CommandIndex = max(len(itemsAtMount)-1, 0)
			if a.CommandIndex < 0 {
				a.CommandIndex = 0
			}
		}
		query := ui.NewSignal(a.CommandQuery)
		index := ui.NewSignal(a.CommandIndex)
		rows := ui.NewSignalFunc([]paletteEntry(nil), nil)
		refs := map[string]*ui.Element{}

		refresh := func(q string, resetIndex bool) {
			a.CommandQuery = q
			if resetIndex {
				a.CommandIndex = 0
				index.Set(0)
			}
			all := a.buildPaletteItems()
			entries := make([]paletteEntry, 0, len(all)+8)
			lastGroup := ""
			for i, item := range all {
				if item.group != lastGroup {
					lastGroup = item.group
					entries = append(entries, paletteEntry{key: "group:" + item.group, header: item.group})
				}
				entries = append(entries, paletteEntry{key: item.id, item: item, index: i})
			}
			rows.Set(entries)
		}
		refresh(a.CommandQuery, false)

		pick := func(idx int) {
			items := a.buildPaletteItems()
			if idx < 0 || idx >= len(items) {
				return
			}
			chosen := items[idx]
			a.CloseCommandPalette()
			chosen.run()
			a.invalidate()
		}
		runSelected := func() { pick(index.Peek()) }
		move := func(delta int) {
			items := a.buildPaletteItems()
			if len(items) == 0 {
				return
			}
			idx := (index.Peek() + delta + len(items)) % len(items)
			index.Set(idx)
			a.CommandIndex = idx
			if ref := refs[items[idx].id]; ref != nil {
				ref.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}

		p.OverlayShortcut(0, ui.KeyDown, func() { move(1) })
		p.OverlayShortcut(0, ui.KeyUp, func() { move(-1) })
		p.OverlayShortcut(0, ui.KeyEnter, runSelected)

		backdrop.Style(
			s.Background(d.ModalBackdrop),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}, ExitDuration: 140 * time.Millisecond}),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		)
		shadow := s.BoxShadow{X: 0, Y: 20, Blur: 56, Spread: -8, Color: s.RGBA(0, 0, 0, 0.50)}
		panelStyle := s.Of(
			s.Width(540), s.MaxWidth(s.Percent(92)), s.MaxHeight(maxH), s.Radius(dialogRadius),
			s.Overflow(s.Clip), s.Background(modalGlassBg(d)),
			s.BorderWidth(1), s.BorderColor(d.Line2), s.Shadow(shadow),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, ExitDuration: 110 * time.Millisecond}),
			s.Enter(s.Y(-8), s.Scale(0.98), s.Opacity(0)),
			s.Exit(s.Y(-4), s.Opacity(0)),
		)
		if d.Dark {
			panelStyle = s.Of(panelStyle, s.Shadow(shadow, s.BoxShadow{X: 0, Y: 1, Blur: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true}))
		}
		p.Key("command-palette").Style(panelStyle)

		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(46), s.Padding(0, 14), s.Gap(10), s.Align(s.Center),
				s.BorderColor(d.Line1), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Icon(iconSVG("search")).Style(s.FontSize(iconMd), s.TextColor(d.Text3), s.NoShrink(true))
				inp := ui.TextInput(query)
				inp.Placeholder(a.t("Search distros, pages, or commands…")).Key("command-palette-input").Label(a.t("Search distros, pages, or commands…"))
				inp.OnChange(func() { refresh(query.Peek(), true) })
				inp.OnSubmit(runSelected)
				inp.AutoFocus()
				inp.Style(s.Grow(1), s.MinWidth(0), s.FontSize(copySize))
				if a.FocusCommandPalette {
					a.FocusCommandPalette = false
				}
				ui.Show(func() bool { return query.Get() != "" }, func() {
					iconButton(a.t("Clear search"), "close").Style(s.Width(20), s.Height(20)).OnClick(func() {
						query.Set("")
						a.FocusCommandPalette = true
						refresh("", true)
						inp.Focus()
					})
				}, nil)
				badge("Esc", d.Text3, d.SubtleFill)
			})

			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(32, 16), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					ui.Icon(iconSVG("search")).Style(s.FontSize(20), s.TextColor(d.Text4))
					ui.Text(a.t("No matching commands or distributions")).Style(s.FontSize(bodySize), s.TextColor(d.Text3))
				})
			}, func() {
				ui.ScrollView().Key("command-palette-list").Style(s.MaxHeight(maxH - 80)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(6, 6), s.Gap(2)).Children(func() {
						ui.For(rows, func(r paletteEntry) string { return r.key }, func(r paletteEntry) {
							if r.item.id == "" {
								ui.Text(r.header).Style(s.FontSize(captionSize), s.FontWeight(600), s.TextColor(d.Text3), s.Padding(8, 10, 3, 10))
								return
							}
							item, idx := r.item, r.index
							active := func() bool { return index.Get() == idx }
							row := ui.ButtonBase().Key(item.id).Label(item.label)
							refVar := row
							row.Ref(&refVar)
							refs[item.id] = &refVar
							row.AccessSelected(func() bool { return active() })
							row.OnHover(func(in bool) {
								if in && index.Peek() != idx {
									index.Set(idx)
									a.CommandIndex = idx
								}
							})
							row.OnClick(func() { pick(idx) })
							row.Style(
								s.Width(s.Fill), s.Height(34), s.Padding(0, 10), s.Gap(10), s.Radius(controlRadius),
								s.Justify(s.Start), s.Align(s.Center),
								s.Dynamic(func() s.Attr {
									if active() {
										return s.Of(s.Background(d.AccentSoft), s.TextColor(d.Text))
									}
									return s.Of(s.Background(s.Transparent), s.TextColor(d.Text2),
										s.Hover(s.Background(d.HoverSurface), s.TextColor(d.Text)))
								}),
							)
							row.Children(func() {
								ui.Icon(iconSVG(item.icon)).Style(s.FontSize(iconSm), s.NoShrink(true),
									s.TextColor(func() s.Color {
										if active() {
											return d.Accent
										}
										return d.Text2
									}))
								ui.Text(item.label).Style(s.FontSize(bodySize), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
								if item.subtitle != "" {
									ui.Text(item.subtitle).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.SingleLine(true), s.MaxWidth(180))
								}
								if item.shortcut != "" {
									badge(item.shortcut, d.Text3, d.Line1)
								}
							})
						})
					})
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Height(30), s.Padding(0, 14), s.Align(s.Center),
				s.Background(d.WellBg), s.BorderColor(d.Line1), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Text(a.t("↑↓ Select · Enter Run · Esc Close")).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
			})
		})
	})
}

type paletteEntry struct {
	key    string
	header string
	item   paletteItem
	index  int
}
