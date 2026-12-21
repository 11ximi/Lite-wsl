package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/theme"
)

func (a *App) ensureSettingsBaseline() {
	if !a.SettingsBaselineReady {
		a.SettingsBaseline = a.Settings
		a.SettingsBaselinePoll = a.SettingsPoll
		a.SettingsBaselineAutomatic = a.autoUpdateEnabled()
		a.SettingsBaselineAutoInstall = a.autoInstallEnabled()
		a.SettingsBaselineReady = true
	}
}

func (a *App) autoUpdateEnabled() bool {
	if a.Updates == nil {
		return false
	}
	_, _, enabled, _ := a.Updates.Interfaces()
	return enabled
}

func (a *App) autoInstallEnabled() bool {
	if a.Updates == nil {
		return false
	}
	_, _, _, enabled := a.Updates.Interfaces()
	return enabled
}

func (a *App) settingsDirty() bool {
	a.ensureSettingsBaseline()
	return a.Settings.CloseToTray != a.SettingsBaseline.CloseToTray ||
		a.Settings.Notifications != a.SettingsBaseline.Notifications ||
		a.Settings.TerminalCommand != a.SettingsBaseline.TerminalCommand ||
		a.Settings.IDEPath != a.SettingsBaseline.IDEPath ||
		a.Lang != a.SettingsBaseline.Language ||
		a.SettingsPoll != a.SettingsBaselinePoll || a.autoUpdateEnabled() != a.SettingsBaselineAutomatic || a.autoInstallEnabled() != a.SettingsBaselineAutoInstall
}

// viewSettingsModal 使用双栏设置窗，保留工作台上下文。
func (a *App) viewSettingsModal(c *ui.Context) {
	open := a.SettingsOpen
	ui.DialogBase(c.Key("settings-modal"), &open, func(backdrop, p ui.Element) {
		d := design(c)
		_, height := c.Size()
		backdrop.Background(d.ModalBackdrop).Transition(backdropTransition())
		modalH := min(float32(600), max(float32(420), height-60))
		p.Width(780).MaxWidthPercent(92).Height(modalH).MaxHeightPercent(88).
			Radius(dialogRadius).Clip().
			Material(glass.Blur{Radius: 24}).Background(settingsGlassBg(d)).
			Border(1, d.Line2).Shadow(0, 20, 52, -8, ui.RGBA(0, 0, 0, 0.48)).
			Transition(modalTransition())
		if d.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}
		a.viewSettingsTwoPane(c, true)
	})
	if !open {
		a.CloseSettings()
	}
}

// viewSettingsEmbedded 在直接切换 a.Page == "settings" 时呈现同一套 Tern 双栏设置界面。
func (a *App) viewSettingsEmbedded(c *ui.Context) {
	a.viewSettingsTwoPane(c, false)
}

func (a *App) settingsMatchesQuery(parts ...string) bool {
	q := strings.ToLower(strings.TrimSpace(a.SettingsQuery))
	if q == "" {
		return true
	}
	for _, p := range parts {
		if strings.Contains(strings.ToLower(p), q) {
			return true
		}
	}
	return false
}

func (a *App) viewSettingsTwoPane(c *ui.Context, isModal bool) {
	d := design(c)
	a.ensureSettingsBaseline()
	width, _ := c.Size()
	availableWidth := width
	if isModal {
		availableWidth = min(float32(780), width*0.92)
	} else if width >= workbenchBreakpoint && !a.SidebarCollapsed {
		availableWidth -= sidebarWidth
	}
	compactNav := availableWidth < 700
	themeColumns := 3
	if compactNav {
		themeColumns = 2
	}
	pathInputWidth := float32(236)
	if !isModal && width >= 1100 {
		pathInputWidth = 290
	} else if width < 820 {
		pathInputWidth = 180
	}

	leftBg := d.WellBg
	rightBg := d.WorkspaceBg
	if isModal {
		// 模态面板本身已经绘制 settingsGlassBg + glass.Blur；内层右栏必须透明，
		// 否则两层半透明叠加成近乎不透明，设置窗里的磨砂玻璃会消失。
		leftBg = tintedSurface(c, d, d.Shell, 0.35, 0.45)
		rightBg = ui.Transparent
	} else if c.Vibrancy() && !d.Opaque {
		// 工作区卡片本身已切换为 settingsGlassBg；内层右栏透明避免再叠一层，只让左栏加轻微主题色。
		leftBg = tintedSurface(c, d, d.WellBg, 0.42, 0.52)
		rightBg = ui.Transparent
	}

	ui.Row(c).Fill().MinHeight(0).Background(rightBg).AlignItems(ui.Stretch).Children(func() {
		// 左栏：Tern 设置导航 + 实时搜索框 + 底部版本与 settings.json 标识。
		navW := float32(184)
		if compactNav {
			navW = 152
		}
		ui.Column(c).Width(navW).Shrink(0).FillHeight().Padding(12, 10, 0, 10).Gap(8).
			Background(leftBg).BorderWidth(0, 1, 0, 0).BorderColor(d.Line1).Children(func() {
			ui.Text(c, a.t("page.settings")).FontSize(cardTitleSize).FontWeight(600).Padding(2, 6).SingleLine()

			sbox := ui.Row(c.Key("settings-search-box")).FillWidth().Height(controlHeight).
				Padding(0, 5, 0, 8).Gap(6).Radius(controlRadius).Background(d.FieldBg).Border(1, d.Line1)
			if sbox.FocusWithin() {
				sbox.Border(1, d.Accent)
			}
			sbox.Children(func() {
				ui.Icon(c, icons["search"]).FontSize(iconXs).TextColor(d.Text3).Shrink(0)
				inp := ui.TextInputBase(c.Key("settings-search"), &a.SettingsQuery).Grow(1).MinWidth(0).
					FontSize(bodySize).Label(a.t("settings.search")).Placeholder(a.t("settings.search"))
				if a.SettingsOpen && c.Shortcut(ui.Cmd, ui.KeyK) {
					inp.Focus()
				}
				if inp.Focused() {
					sbox.Border(1, d.Accent)
				}
				if a.SettingsQuery != "" {
					clr := ui.ButtonBase(c.Key("settings-search-clear")).Label(a.t("filter.clearSearch")).
						Size(16, 16).Center().Radius(4).TextColor(d.Text3).Shrink(0)
					if clr.Hovered() {
						clr.Background(d.HoverSidebar).TextColor(d.Text)
					}
					clr.Children(func() { ui.Icon(c, icons["close"]).FontSize(11) }).OnClick(func() {
						a.SettingsQuery = ""
						a.invalidate()
					})
				}
			})

			ui.Column(c).Grow(1).FillWidth().Gap(2).Children(func() {
				type catItem struct {
					tab   int
					icon  string
					label string
				}
				cats := []catItem{
					{0, "sliders", a.t("settings.catGeneral")},
					{2, "palette", a.t("settings.appearance")},
					{3, "wrench", a.t("settings.launchers")},
					{4, "info", a.t("settings.catDiagnostics")},
				}
				for _, cat := range cats {
					active := a.SettingsTab == cat.tab
					btn := ui.ButtonBase(c.Key("settings-cat-"+cat.icon)).Label(cat.label).
						Height(navItemHeight).FillWidth().Radius(controlRadius).Padding(0, 8).Gap(7).
						Justify(ui.Start).AlignItems(ui.Center).AccessSelected(active)
					bg, fg := ui.Transparent, d.Text3
					if active {
						bg, fg = d.NavSelected, d.Text
					} else if btn.Hovered() {
						bg, fg = d.HoverSidebar, d.Text2
					}
					btn.Background(hoverColor(btn, "scat-bg", bg, active || btn.Hovered())).
						TextColor(hoverColor(btn, "scat-fg", fg, active || btn.Hovered()))
					applyPressScale(c, btn)
					btn.Children(func() {
						ic := ui.Icon(c, icons[cat.icon]).FontSize(iconSm).Shrink(0)
						if active {
							ic.TextColor(d.Accent)
						}
						txt := ui.Text(c, cat.label).FontSize(bodySize).SingleLine().Grow(1).MinWidth(0)
						if active {
							txt.FontWeight(500)
						}
					}).OnClick(func() {
						a.SettingsTab = cat.tab
						a.SettingsQuery = ""
						a.invalidate()
					})
				}
			})

			ui.Column(c).Shrink(0).FillWidth().Gap(0).Children(func() {
				ui.Box(c).Height(1).FillWidth().Background(d.Line1)
				ui.Row(c).Height(34).FillWidth().Padding(0, 4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, a.t("settings.versionTag")).Font(monoFont).
						FontSize(10).TextColor(d.Text4).SingleLine()
				})
			})
		})

		// 右栏保留固定标题和关闭入口，内容与底部操作分开滚动。
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Children(func() {
			sectionTitle := a.t("settings.catGeneral")
			switch a.SettingsTab {
			case 1:
				sectionTitle = a.t("settings.global")
			case 2:
				sectionTitle = a.t("settings.appearance")
			case 3:
				sectionTitle = a.t("settings.launchers")
			case 4:
				sectionTitle = a.t("settings.catDiagnostics")
			}

			ui.Row(c).Shrink(0).FillWidth().Padding(14, 22).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, sectionTitle).FontSize(sectionSize).FontWeight(600).LetterSpacing(titleTrack).Grow(1).MinWidth(0).SingleLine()
				if isModal {
					iconButton(c.Key("settings-close"), a.t("common.close"), "close").OnClick(func() {
						a.CloseSettings()
						a.invalidate()
					})
				}
			})
			ui.Scroll(c.Key("settings-scroll")).Grow(1).Children(func() {
				ui.Column(c).FillWidth().Padding(4, 22, 24, 22).Gap(16).Children(func() {
					notice(c, a.Toast, false)
					searching := strings.TrimSpace(a.SettingsQuery) != ""

					if a.SettingsTab == 1 && !searching {
						a.viewSettingsGlobalSection(c)
						return
					}
					if a.SettingsTab == 4 && !searching {
						a.viewDiagnosticsSection(c)
						return
					}

					matched := 0
					showAppearance := searching || a.SettingsTab == 2
					showGeneral := searching || a.SettingsTab == 0
					showTools := searching || a.SettingsTab == 3
					showDiagnostics := searching || a.SettingsTab == 4

					if showAppearance && a.settingsMatchesQuery(
						a.t("settings.appearance"), a.t("settings.mode"), a.t("theme.classic"),
						a.t("settings.accent"), a.t("settings.accentHint"), a.t("settings.font"), a.t("settings.fontHint"),
						"theme", "light", "dark", "arc", "tern", "one dark", "nord", "dracula", "tokyo", "gruvbox", "catppuccin",
						"accent", "color", "font", "opaque glass", "latte", "everforest", "kanagawa", "rose pine", "ayu", "solarized", "github",
					) {
						matched++
						a.viewSettingsAppearanceSection(c, themeColumns)
					}

					if showGeneral && a.settingsMatchesQuery(a.t("common.language"), a.t("settings.languageHint"), "language", "english", "中文") {
						matched++
						settingGroup(c).Children(func() {
							settingRow(c, a.t("common.language"), a.t("settings.languageHint"), func() {
								tabsChanged(c, "language", &a.LangIdx, func(i int) { a.SetLanguage(i); a.invalidate() }, "中文", "English")
							})
						})
					}

					if showGeneral && a.settingsMatchesQuery(
						a.t("settings.behavior"), a.t("settings.closeToTray"), a.t("settings.trayHint"),
						a.t("settings.notifications"), a.t("settings.notificationsHint"),
						a.t("settings.poll"), a.t("settings.pollHint"), "tray", "poll", "notification", "通知",
					) {
						matched++
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							settingGroupLabel(c, a.t("settings.behavior"))
							settingGroup(c).Children(func() {
								settingRow(c, a.t("settings.closeToTray"), a.t("settings.trayHint"), func() {
									ternSwitch(c, "close-to-tray", a.t("settings.closeToTray"), &a.Settings.CloseToTray)
								})
								insetSeparator(c)
								settingRow(c, a.t("settings.notifications"), a.t("settings.notificationsHint"), func() {
									ternSwitch(c, "notifications", a.t("settings.notifications"), &a.Settings.Notifications)
								})
								insetSeparator(c)
								settingRow(c, a.t("settings.poll"), a.t("settings.pollHint"), func() {
									compactInput(c, "poll", a.t("settings.poll"), &a.SettingsPoll, 76)
									ui.Text(c, a.t("settings.secondsUnit")).FontSize(metaSize).TextColor(d.Text3)
								})
							})
						})
					}

					if showGeneral && a.settingsMatchesQuery(
						a.t("wslUpdate.title"), a.t("wslUpdate.hint"), "update wsl", "wsl --update", "升级 wsl", "wsl 更新",
					) {
						matched++
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							settingGroup(c).Children(func() {
								running := false
								if a.Tasks != nil {
									for _, task := range a.Tasks.Snapshot() {
										if task.Kind == "wsl-update" && (task.State == tasks.Pending || task.State == tasks.Running) {
											running = true
										}
									}
								}
								settingRow(c, a.t("wslUpdate.title"), a.t("wslUpdate.hint"), func() {
									if running {
										ui.Icon(c, icons["refresh"]).FontSize(iconSm).TextColor(d.Accent).Shrink(0)
										ui.Text(c, a.t("wslUpdate.running")).FontSize(metaSize).TextColor(d.Text3).SingleLine()
										return
									}
									actionButton(c.Key("wsl-update"), a.t("wslUpdate.action"), "download", secondary).OnClick(func() {
										a.UpdateWSL()
										a.invalidate()
									})
								})
							})
						})
					}

					if showDiagnostics && a.settingsMatchesQuery(
						a.t("settings.catDiagnostics"), a.t("diag.title"), a.t("diag.hint"), "diagnostic", "health", "诊断", "日志",
					) {
						matched++
						a.viewDiagnosticsSection(c)
					}

					if showTools && a.settingsMatchesQuery(
						a.t("settings.launchers"), a.t("settings.terminalLabel"), a.t("settings.terminalHint"),
						a.t("settings.ideLabel"), a.t("settings.ideHint"), "terminal", "ide", "code", "wt", "cmd",
					) {
						matched++
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							settingGroup(c).Children(func() {
								settingRow(c, a.t("settings.terminalLabel"), a.t("settings.terminalHint"), func() {
									compactInput(c, "terminal", a.t("settings.terminalLabel"), &a.Settings.TerminalCommand, pathInputWidth)
								})
								insetSeparator(c)
								settingRow(c, a.t("settings.ideLabel"), a.t("settings.ideHint"), func() {
									compactInput(c, "ide", a.t("settings.ideLabel"), &a.Settings.IDEPath, pathInputWidth)
								})
							})
						})
					}

					if searching && a.settingsMatchesQuery(
						a.t("update.title"), a.t("update.description"), a.t("update.autoInstall"), a.t("update.autoInstallDesc"),
						"update", "GitHub", "自动更新", "检查更新", "自动下载", "自动安装", "重启", "install", "restart",
					) {
						matched++
						a.viewUpdates(c)
					}
					if showGeneral && !searching && a.Updates != nil {
						a.viewUpdates(c)
					}
					if searching && matched == 0 {
						ui.Column(c).FillWidth().Padding(32, 16).Center().Gap(6).Children(func() {
							ui.Icon(c, icons["search"]).FontSize(22).TextColor(d.Text4)
							ui.Text(c, a.t("settings.noMatch")).FontSize(bodySize).TextColor(d.Text3)
						})
					}
				})
			})

			a.viewSettingsStickyBar(c, isModal)
		})
	})
}

func (a *App) viewUpdates(c *ui.Context) {
	d := design(c)
	current, arch, automatic, autoInstall := a.Updates.Interfaces()
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroupLabel(c, a.t("update.title"))
		settingGroup(c).Children(func() {
			settingRow(c, a.t("update.autoTitle"), a.t("update.description"), func() {
				ternSwitch(c, "updates-auto", a.t("update.auto"), &automatic, func(enabled bool) {
					if err := a.Updates.SetAutomatic(enabled); err != nil {
						a.SettingsErr = err.Error()
					} else {
						a.SettingsMsg = a.t("settings.saved")
					}
					a.invalidate()
				})
			})
			insetSeparator(c)
			settingRow(c, a.t("update.autoInstallTitle"), a.t("update.autoInstallDesc"), func() {
				ternSwitch(c, "updates-auto-install", a.t("update.autoInstall"), &autoInstall, func(enabled bool) {
					if err := a.Updates.SetAutoInstall(enabled); err != nil {
						a.SettingsErr = err.Error()
					} else {
						a.SettingsMsg = a.t("settings.saved")
					}
					a.invalidate()
				})
			})
			insetSeparator(c)
			settingRow(c, a.t("update.checkTitle"), fmt.Sprintf("%s %s · %s", a.t("update.current"), current, arch), func() {
				actionButton(c, a.t("update.check"), "refresh", ghost).Disabled(a.Update.Checking).OnClick(func() {
					a.Updates.Check()
					a.invalidate()
				})
			})
			if a.Update.Checking {
				ui.Box(c).Padding(4, 10).Children(func() {
					ui.Row(c).FillWidth().Padding(8, 12).Gap(8).AlignItems(ui.Center).Radius(rowRadius).
						Background(d.SubtleFill).Border(1, d.Line1).Children(func() {
						ui.Icon(c, icons["refresh"]).FontSize(iconSm).TextColor(d.Text3).Shrink(0)
						ui.Text(c, a.t("update.checking")).FontSize(metaSize).TextColor(d.Text2).SingleLine()
					})
				})
			} else if !a.Update.Available && a.Update.UpToDate && a.Update.Error == "" {
				ui.Box(c).Padding(4, 10).Children(func() {
					ui.Row(c).FillWidth().Padding(8, 12).Gap(8).AlignItems(ui.Center).Radius(rowRadius).
						Background(d.SuccessSoft).Border(1, mix(d.SuccessSoft, d.Success, 0.22)).Children(func() {
						ui.Icon(c, icons["check"]).FontSize(iconSm).TextColor(d.Success).Shrink(0)
						ui.Text(c, fmt.Sprintf(a.t("update.upToDate"), current)).FontSize(metaSize).TextColor(d.Success).SingleLine()
					})
				})
			}
			if a.Update.Available {
				insetSeparator(c)
				settingRow(c, a.t("update.available")+" "+a.Update.Version, "", func() {
					switch a.Update.Kind {
					case "":
						actionButton(c, a.t("update.page"), "globe", ghost).OnClick(func() { a.Updates.OpenPage(a.Update.PageURL) })
						actionButton(c, a.t("update.download"), "download", primary).OnClick(func() { a.Updates.Download(); a.invalidate() })
					case "ready":
						actionButton(c, a.t("update.installRestart"), "check", primary).OnClick(func() {
							a.Updates.Install(a.Update.Auto)
							a.invalidate()
						})
					case "waiting":
						actionButton(c, a.t("update.installNow"), "check", primary).OnClick(func() { a.Updates.Install(true); a.invalidate() })
					case "installFailed":
						actionButton(c, a.t("update.retry"), "refresh", ghost).OnClick(func() { a.Updates.Install(a.Update.Auto); a.invalidate() })
					}
				})
				if a.Update.Kind == "downloading" || a.Update.Kind == "waiting" || a.Update.Kind == "installing" {
					ui.Text(c, a.Update.Stage).FontSize(metaSize).TextColor(d.Text3).Padding(0, 14)
				}
			}
			if a.Update.Error != "" {
				ui.Box(c).Padding(4, 10).Children(func() { notice(c, a.Update.Error, true) })
			}
		})
	})
}

func (a *App) viewAccentSetting(c *ui.Context) {
	d := design(c)
	current := theme.NormalizeAccent(a.Settings.AccentColor)
	ui.Column(c).FillWidth().Padding(11, 14).Gap(8).Children(func() {
		ui.Column(c).FillWidth().Gap(2).Children(func() {
			ui.Text(c, a.t("settings.accent")).FontSize(bodySize).FontWeight(500)
			ui.Text(c, a.t("settings.accentHint")).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.35)
		})
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
			for _, hex := range theme.AccentPresets {
				color := ui.Hex(hex)
				selected := strings.EqualFold(current, hex)
				swatch := ui.ButtonBase(c.Key("accent-"+hex)).Label(a.t("settings.accentPreset", hex)).Tooltip(hex).
					Size(24, 24).Radius(pillRadius).Background(color).Border(2, d.Line2).AccessSelected(selected).Center()
				if selected {
					swatch.Border(2, d.Text)
					swatch.Children(func() { ui.Icon(c, icons["check"]).FontSize(12).TextColor(readableOn(color)) })
				}
				applyPressScale(c, swatch)
				swatch.OnClick(func() { a.SetAccentColor(hex); a.invalidate() })
			}
			compactInput(c, "accent-hex", a.t("settings.accentHex"), &a.AccentDraft, 96)
			actionButton(c.Key("accent-apply"), a.t("settings.apply"), "check", secondary).OnClick(func() {
				a.SetAccentColor(a.AccentDraft)
				a.invalidate()
			})
			if current != "" {
				actionButton(c.Key("accent-reset"), a.t("settings.restoreDefault"), "refresh", ghost).OnClick(func() {
					a.SetAccentColor("")
					a.invalidate()
				})
			}
		})
	})
}

func (a *App) viewFontSetting(c *ui.Context) {
	settingRow(c, a.t("settings.font"), a.t("settings.fontHint"), func() {
		ui.Combobox(c.Key("font-family"), &a.FontDraft, a.fontChoices()).
			Label(a.t("settings.font")).Placeholder(a.t("settings.fontDefault")).Width(190).Height(controlHeight)
		actionButton(c.Key("font-apply"), a.t("settings.apply"), "check", secondary).
			Label(a.t("settings.apply") + " " + a.t("settings.font")).OnClick(func() {
			a.SetFontFamily(a.FontDraft)
			a.invalidate()
		})
		if a.Settings.FontFamily != "" {
			actionButton(c.Key("font-reset"), a.t("settings.restoreDefault"), "refresh", ghost).
				Label(a.t("settings.restoreDefault") + " " + a.t("settings.font")).OnClick(func() {
				a.SetFontFamily("")
				a.invalidate()
			})
		}
	})
}

func (a *App) viewSettingsAppearanceSection(c *ui.Context, columns int) {
	d := design(c)
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroup(c).Children(func() {
			settingRow(c, a.t("settings.mode"), a.t("settings.modeHint"), func() {
				ui.Row(c.Key("appearance-mode")).Height(controlHeight).Gap(2).Padding(2).Radius(controlRadius).
					Background(d.TrackBg).Border(1, d.Line2).Shrink(0).Children(func() {
					modeIcons := [3]string{"system", "sun", "moon"}
					for i, name := range []string{"system", "light", "dark"} {
						selected := a.ThemeIdx == i
						e := ui.ButtonBase(c.Key(name)).Label(a.t("theme."+name)).Height(controlHeight-6).Padding(0, 8).Gap(5).
							Radius(4).FontSize(metaSize).AccessSelected(selected)
						bg, fg := ui.Transparent, d.Text3
						if selected {
							bg = d.Surface
							if d.Dark {
								bg = d.Inset
							}
							fg = d.Text
						} else if e.Hovered() {
							bg, fg = d.HoverSurface, d.Text
						}
						e.Background(hoverColor(e, "mode-bg", bg, selected || e.Hovered())).
							TextColor(hoverColor(e, "mode-fg", fg, selected || e.Hovered()))
						e.Children(func() {
							ui.Icon(c, icons[modeIcons[i]]).FontSize(iconXs)
							txt := ui.Text(c, a.t("theme."+name)).SingleLine()
							if selected {
								txt.FontWeight(600)
							}
						}).OnClick(func() {
							a.SetTheme(i)
							a.SettingsBaseline.Theme = a.Settings.Theme
							a.invalidate()
						})
					}
				})
			})

			insetSeparator(c)
			a.viewAccentSetting(c)
			insetSeparator(c)
			a.viewFontSetting(c)
			insetSeparator(c)

			// 主题卡按可用空间排为两列或三列，并提供完整名称提示。
			ui.Column(c).FillWidth().Padding(11, 14).Gap(9).Children(func() {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Baseline).Children(func() {
					ui.Text(c, a.t("theme.classic")).FontSize(bodySize).FontWeight(500)
					ui.Text(c, a.t("theme.classicHint")).FontSize(metaSize).TextColor(d.Text3).SingleLine()
				})
				type swatchItem struct {
					id   string
					name string
					th   theme.Theme
					dark bool
				}
				swatches := []swatchItem{
					{id: "dark", name: theme.Dark.Name, th: theme.Dark, dark: true},
					{id: "light", name: theme.Light.Name, th: theme.Light, dark: false},
				}
				for _, id := range theme.Classic {
					if t, ok := theme.Lookup(id); ok {
						swatches = append(swatches, swatchItem{id: t.ID, name: t.Name, th: t, dark: t.Appearance == "dark"})
					}
				}
				for _, t := range theme.Extra {
					swatches = append(swatches, swatchItem{id: t.ID, name: t.Name, th: t, dark: t.Appearance == "dark"})
				}
				ui.Grid(c).Key("classic-themes").Columns(columns).Gap(8).Children(func() {
					for _, sw := range swatches {
						thumb := tokensFor(sw.th, sw.dark)
						selected := a.Settings.Theme == sw.id
						card := ui.ButtonBase(c.Key("swatch-"+sw.id)).Label(sw.name).Tooltip(sw.name).Column().AlignItems(ui.Stretch).Justify(ui.Start).
							Gap(6).Padding(8, 9).Radius(rowRadius).Background(thumb.Canvas).AccessSelected(selected)
						bd := thumb.Line2
						bdW := float32(1)
						if selected {
							bd = d.Accent
							bdW = 1.5
						} else if card.Hovered() {
							bd = thumb.Line4
						}
						card.Border(bdW, hoverColor(card, "tc-bd", bd, selected || card.Hovered()))
						applyPressScale(c, card)
						card.Children(func() {
							ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
								txt := ui.Text(c, sw.name).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(thumb.Text).SingleLine()
								if selected {
									txt.FontWeight(600)
									ui.Icon(c, icons["check"]).FontSize(11).TextColor(thumb.Accent).Shrink(0)
								}
							})
							ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
								for _, dot := range []ui.Color{thumb.Accent, thumb.Success, thumb.Warning, thumb.Danger, thumb.Text, thumb.Inset} {
									ui.Box(c).Size(6, 6).Radius(3).Background(dot).Shrink(0)
								}
							})

						}).OnClick(func() {
							a.SetThemeID(sw.id)
							a.SettingsBaseline.Theme = a.Settings.Theme
							a.invalidate()
						})
					}
				})
			})

		})
	})
}

func (a *App) viewSettingsGlobalSection(c *ui.Context) {
	d := design(c)
	dirty := a.wslConfigDirty()
	ui.Column(c).FillWidth().Gap(16).Children(func() {
		// 文件入口卡片：点击路径或「直接编辑文件」按钮以平滑弹出层打开原始 INI 编辑器。
		panel(c).Gap(10).Children(func() {
			sectionHeading(c, a.t("settings.wslTitle"), a.t("settings.wslHint"), "")
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
				entry := ui.ButtonBase(c.Key("wslconfig-file-entry")).Label(a.WSLConfigPath).
					Grow(1).MinWidth(180).Height(34).Padding(0, 12).Gap(8).Radius(controlRadius).
					Justify(ui.Start).AlignItems(ui.Center).Tooltip(a.t("wslconf.editFile"))
				bg, bd := d.FieldBg, d.Line2
				if entry.Hovered() {
					bg, bd = d.HoverSurface, d.Line3
				}
				entry.Background(hoverColor(entry, "wce-bg", bg, entry.Hovered())).
					Border(1, hoverColor(entry, "wce-bd", bd, entry.Hovered()))
				entry.Children(func() {
					ui.Icon(c, icons["file-text"]).FontSize(iconSm).TextColor(d.Accent).Shrink(0)
					ui.Text(c, a.WSLConfigPath).Grow(1).MinWidth(0).Font(monoFont).
						FontSize(metaSize).TextColor(d.Text).SingleLine()
					if dirty {
						ui.Box(c).Size(6, 6).Radius(3).Background(d.Warning).Shrink(0)
					}
				}).OnClick(func() {
					a.OpenWSLConfigEditor()
					a.invalidate()
				})
				actionButton(c.Key("wslconfig-open-editor"), a.t("wslconf.editFile"), "code", secondary).OnClick(func() {
					a.OpenWSLConfigEditor()
					a.invalidate()
				})
				a.pathPicker(c, "global-config", &a.WSLConfigPath, "open-config")
			})
			notice(c, a.WSLConfigErr, true)
			notice(c, a.WSLConfigMsg, false)
		})

		a.viewWSLConfigTemplates(c)

		a.viewStructuredGlobal(c)
	})
}

func (a *App) viewWSLConfigStickyBar(c *ui.Context, barBg ui.Color) {
	d := design(c)
	ui.Row(c.Key("wslconfig-sticky-bar")).Shrink(0).FillWidth().Height(34).Padding(0, 18).Gap(8).AlignItems(ui.Center).
		Background(barBg).BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
		wslDirty := a.wslConfigDirty()
		statusText := a.WSLConfigPath
		statusColor := d.Text3
		if a.WSLConfigErr != "" {
			statusText, statusColor = a.WSLConfigErr, d.Danger
		} else if wslDirty {
			statusText, statusColor = a.t("wslconf.unsaved"), d.Text
		} else if a.WSLConfigMsg != "" {
			statusText, statusColor = a.WSLConfigMsg, d.Success
		}
		ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
			if wslDirty && a.WSLConfigErr == "" {
				ui.Box(c).Size(6, 6).Radius(3).Background(d.Warning).Shrink(0)
			}
			ui.Text(c, statusText).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(statusColor).SingleLine().Tooltip(statusText)
		})
		actionButton(c.Key("sticky-wsl-load"), a.t("settings.loadWsl"), "refresh", secondary).OnClick(func() { a.RequestReloadWSLConfig(); a.invalidate() })
		actionButton(c.Key("sticky-wsl-save"), a.t("settings.saveWsl"), "check", primary).Disabled(a.WSLConfig == nil || a.WSLConfigErr != "").OnClick(func() { a.SaveWSLConfig(); a.invalidate() })
	})
}

func (a *App) viewSettingsStickyBar(c *ui.Context, isModal bool) {
	d := design(c)
	dirty := a.settingsDirty()
	barBg := d.Sidebar
	if isModal {
		barBg = modalSidebarBg(d)
	}
	if a.SettingsTab == 1 {
		a.viewWSLConfigStickyBar(c, barBg)
		return
	}
	ui.Row(c.Key("settings-sticky-bar")).Shrink(0).FillWidth().Height(34).Padding(0, 18).Gap(8).AlignItems(ui.Center).
		Background(barBg).BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
			switch {
			case a.SettingsErr != "":
				ui.Icon(c, icons["alert"]).FontSize(iconSm).TextColor(d.Danger).Shrink(0)
				ui.Text(c, a.SettingsErr).FontSize(metaSize).TextColor(d.Danger).SingleLine().Grow(1).MinWidth(0)
			case dirty:
				ui.Box(c).Size(6, 6).Radius(3).Background(d.Warning).Shrink(0)
				ui.Text(c, a.t("settings.unsaved")).FontSize(metaSize).FontWeight(500).TextColor(d.Text).SingleLine()
			case a.SettingsMsg != "":
				ui.Icon(c, icons["check"]).FontSize(iconSm).TextColor(d.Success).Shrink(0)
				ui.Text(c, a.SettingsMsg).FontSize(metaSize).TextColor(d.Success).SingleLine()
			default:
				ui.Text(c, a.t("settings.savedStatus")).FontSize(metaSize).TextColor(d.Text3).SingleLine()
			}
		})
		if dirty {
			actionButton(c, a.t("settings.reset"), "", ghost).OnClick(func() {
				a.Settings.CloseToTray = a.SettingsBaseline.CloseToTray
				a.Settings.Notifications = a.SettingsBaseline.Notifications
				a.Settings.TerminalCommand = a.SettingsBaseline.TerminalCommand
				a.Settings.IDEPath = a.SettingsBaseline.IDEPath
				a.SettingsPoll = a.SettingsBaselinePoll
				if a.Updates != nil {
					_ = a.Updates.SetAutomatic(a.SettingsBaselineAutomatic)
					_ = a.Updates.SetAutoInstall(a.SettingsBaselineAutoInstall)
				}
				if a.SettingsBaseline.Language == "en" {
					a.SetLanguage(1)
				} else {
					a.SetLanguage(0)
				}
				a.SettingsErr = ""
				a.invalidate()
			})
		}
		if dirty {
			actionButton(c, a.t("settings.save"), "check", primary).OnClick(func() {
				a.SaveSettings()
				if a.SettingsErr == "" {
					a.SettingsBaseline = a.Settings
					a.SettingsBaselinePoll = a.SettingsPoll
					a.SettingsBaselineAutomatic = a.autoUpdateEnabled()
					a.SettingsBaselineAutoInstall = a.autoInstallEnabled()
				}
				a.invalidate()
			})
		}
	})
}
