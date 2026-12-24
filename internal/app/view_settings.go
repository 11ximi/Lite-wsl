package app

import (
	"fmt"
	"strings"

	kiti18n "github.com/11ximi/lite-kit/i18n"
	"github.com/11ximi/lite-ui/appearanceui"
	"github.com/11ximi/lite-ui/languageui"
	"github.com/11ximi/lite-ui/startupui"
	"github.com/11ximi/lite-ui/updateui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

func (a *App) viewSettingsModal() {
	beginPageSignals(a)
	open := pageChoiceSignal(a, &a.SettingsOpen)
	ui.DialogBase(open, func(backdrop, p ui.Element) {
		c := ui.Current()
		modalH := func() float32 { return min(float32(600), max(float32(420), c.Size().Get().Height-60)) }
		backdrop.Style(
			s.Background(func() s.Color {
				a.revisionSignal().Get()
				return design().ModalBackdrop
			}),
			backdropTransition(),
		)
		p.Key("settings-modal").Material(panelGlassMaterial(design())).Style(
			s.Width(780), s.MaxWidth(s.Percent(92)), s.Height(modalH), s.MaxHeight(s.Percent(88)),
			s.Radius(dialogRadius), s.Overflow(s.Clip), s.BorderWidth(1),
			modalTransition(),
			s.Dynamic(func() s.Attr {
				a.revisionSignal().Get()
				d := design()
				shadows := []s.BoxShadow{{X: 0, Y: 20, Blur: 52, Spread: -8, Color: s.RGBA(0, 0, 0, 0.48)}}
				if d.Dark {
					shadows = append(shadows, s.BoxShadow{X: 0, Y: 1, Blur: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true})
				}
				return s.Of(
					s.Background(settingsGlassBg(d)),
					s.BorderColor(d.Line2),
					s.Shadow(shadows[0], shadows[1:]...),
				)
			}),
		)
		ui.Effect(func() {
			a.revisionSignal().Get()
			_ = c.Preferences()
			p.Material(panelGlassMaterial(design()))
		})
		ui.DynamicOn(func() string {
			a.revisionSignal().Get()
			themeName := a.Settings.Theme
			if themeName == "system" {
				if a.systemDark() {
					themeName += ":dark"
				} else {
					themeName += ":light"
				}
			}
			prefs := c.Preferences()
			return fmt.Sprintf("%s|%s|%s|%s|%s|%t|%t|%t",
				themeName, a.Settings.AccentColor, a.Settings.FontFamily, a.Lang,
				a.windowMaterialMode(), c.Vibrancy().Get(),
				prefs.ReduceTransparency, prefs.HighContrast)
		}, func(string) {
			a.viewSettingsTwoPane(true)
		})
	})
}

func (a *App) viewSettingsEmbedded() { beginPageSignals(a); a.viewSettingsTwoPane(false) }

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

func (a *App) viewSettingsTwoPane(isModal bool) {
	c := ui.Current()
	d := design()
	width := c.Size().Peek().Width
	availableWidth := width
	if isModal {
		availableWidth = min(float32(780), width*0.92)
	} else if width >= workbenchBreakpoint && !a.SidebarCollapsed {
		availableWidth -= sidebarWidth
	}
	compactNav := availableWidth < 700
	pathInputWidth := float32(236)
	if !isModal && width >= 1100 {
		pathInputWidth = 290
	} else if width < 820 {
		pathInputWidth = 180
	}
	leftBg, rightBg := d.WellBg, d.WorkspaceBg
	if isModal {
		leftBg = tintedSurface(d, d.Shell, 0.20, 0.26)
		rightBg = s.Transparent
	} else if c.Vibrancy().Peek() {
		leftBg = tintedSurface(d, d.WellBg, 0.22, 0.30)
		rightBg = s.Transparent
	}
	query := pageSignal(a, &a.SettingsQuery)
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Background(rightBg), s.Align(s.Stretch)).Children(func() {
		navW := float32(184)
		if compactNav {
			navW = 152
		}
		ui.Column().Style(s.Width(navW), s.NoShrink(true), s.Height(s.Fill), s.Padding(12, 10, 0, 10), s.Gap(8), s.Background(leftBg), s.BorderWidth(0, 1, 0, 0), s.BorderColor(d.Line1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(a.t("Settings")).Style(s.FontSize(cardTitleSize), s.FontWeight(600), s.Padding(2, 6), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				if isModal {
					iconButton(a.t("Close"), "close").Key("settings-close").Style(s.Width(24), s.Height(24)).OnClick(func() { a.CloseSettings(); a.invalidate() })
				}
			})
			sbox := ui.Row().Key("settings-search-box")
			sbox.Style(s.Width(s.Fill), s.Height(controlHeight), s.Padding(0, 5, 0, 8), s.Gap(6), s.Radius(controlRadius), s.Background(glassFieldBg(d)), s.BorderWidth(1), s.BorderColor(d.Line1), s.Focused(s.BorderColor(d.Accent)))
			var inp ui.Element
			sbox.Children(func() {
				ui.Icon(iconSVG("search")).Style(s.FontSize(iconXs), s.TextColor(d.Text3), s.NoShrink(true))
				inp = ui.TextInputBase(query).Placeholder(a.t("Search settings…")).Key("settings-search").Style(s.Grow(1), s.MinWidth(0), s.FontSize(bodySize)).Label(a.t("Search settings…"))
				ui.Show(func() bool { return query.Get() != "" }, func() {
					ui.ButtonBase().Key("settings-search-clear").Label(a.t("Clear search")).Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center), s.Radius(4), s.TextColor(d.Text3), s.NoShrink(true)).OnClick(func() { query.Set(""); a.SettingsQuery = ""; a.invalidate() }).Children(func() { ui.Icon(iconSVG("close")).Style(s.FontSize(11)) })
				})
			})
			ui.Shortcut(ui.Cmd, ui.KeyK, func() { inp.Focus() })
			ui.Dynamic(func() { _ = a.revisionSignal().Get(); a.settingsCategories(d) })
			ui.Spacer()
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(34), s.Padding(0, 6, 0, 8), s.Align(s.Center)).Children(func() {
				ui.Text(a.t("v0.6.2 · settings.json")).Style(s.Font(monoFont), s.FontSize(10), s.TextColor(d.Text4), s.SingleLine(true))
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					type sectionsKey struct {
						tab      int
						query    string
						theme    string
						accent   string
						font     string
						material string
						lang     string
						rev      uint64
					}
					ui.DynamicOn(func() sectionsKey {
						rev := a.revisionSignal().Get()
						q := query.Get()
						k := sectionsKey{
							tab:      a.SettingsTab,
							query:    q,
							theme:    a.Settings.Theme,
							accent:   a.Settings.AccentColor,
							font:     a.Settings.FontFamily,
							material: a.windowMaterialMode(),
							lang:     a.Lang,
						}
						// 外观页控件均自带细粒度 Watch 同步（如材质不透明度滑杆），
						// 不因 revision 变动重建整块元素树，确保滑杆可连续平滑拖动。
						if a.SettingsTab != 2 || strings.TrimSpace(q) != "" {
							k.rev = rev
						}
						return k
					}, func(sectionsKey) {
						a.settingsSections(d, pathInputWidth)
					})
				})
			})
			ui.Dynamic(func() { _ = a.revisionSignal().Get(); a.viewSettingsStickyBar(isModal) })
		})
	})
}

func (a *App) settingsCategories(d designTokens) {
	cats := []struct {
		tab         int
		icon, label string
	}{
		{0, "sliders", a.t("General")}, {2, "palette", a.t("Appearance")},
		{3, "wrench", a.t("External tools")}, {4, "info", a.t("Diagnostics")},
	}
	for _, cat := range cats {
		active := a.SettingsTab == cat.tab
		btn := ui.ButtonBase().Key("settings-cat-" + cat.icon).Label(cat.label).AccessSelected(active)
		bg, fg := s.Transparent, d.Text3
		if active {
			bg, fg = d.NavSelected, d.Text
		}
		btn.Style(s.Height(navItemHeight), s.Width(s.Fill), s.Radius(controlRadius), s.Padding(0, 8), s.Gap(7), s.Justify(s.Start), s.Align(s.Center), s.Background(bg), s.TextColor(fg), s.Hover(s.Background(d.HoverSidebar), s.TextColor(d.Text2)))
		btn.Children(func() {
			ui.Icon(iconSVG(cat.icon)).Style(s.FontSize(iconSm), s.NoShrink(true), s.TextColor(fg))
			ui.Text(cat.label).Style(s.FontSize(bodySize), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		}).OnClick(func() { a.SettingsTab = cat.tab; a.SettingsQuery = ""; a.invalidate() })
	}
}

func (a *App) settingsSections(d designTokens, pathInputWidth float32) {
	searching := strings.TrimSpace(a.SettingsQuery) != ""
	if a.SettingsTab == 1 {
		a.viewSettingsGlobalSection()
		return
	}
	matched := 0
	showAppearance := searching || a.SettingsTab == 2
	showGeneral := searching || a.SettingsTab == 0
	showTools := searching || a.SettingsTab == 3
	showDiagnostics := searching || a.SettingsTab == 4
	if showAppearance && a.settingsMatchesQuery(a.t("Appearance"), a.t("Color mode"), a.t("Accent color"), a.t("Overrides the accent; reset restores the theme's own color."), a.t("Interface font"), a.t("Choose an installed font; empty uses the built-in stack."), "主题", "theme", "light", "dark", "accent", "color", "font", "material", "glass", "transparent", "opacity", "材质", "玻璃", "透明") {
		matched++
		a.viewSettingsAppearanceSection()
	}
	languageMatch := showGeneral && a.settingsMatchesQuery(a.t("Language"), a.t("Changes the interface language."), "language", "english", "中文")
	behaviorMatch := showGeneral && a.settingsMatchesQuery(a.t("Workspace preferences"), a.t("Close window to tray"), a.t("Launch at startup"), a.t("Start minimized"), a.t("Desktop notifications"), a.t("Resource poll seconds"), "tray", "poll", "notification", "startup", "自启", "通知")
	wslUpdateMatch := showGeneral && a.settingsMatchesQuery(a.t("Upgrade WSL"), a.t("Updates WSL itself without touching installed distributions."), "update wsl", "wsl --update", "升级 wsl", "wsl 更新")
	updatesMatch := (searching && a.settingsMatchesQuery(a.t("Software updates"), a.t("Checks signed stable releases from GitHub."), "update", "GitHub", "更新", "install", "restart")) || (showGeneral && !searching && a.Updates != nil)
	for _, ok := range []bool{languageMatch, behaviorMatch, wslUpdateMatch, updatesMatch} {
		if ok {
			matched++
		}
	}
	// 常规页所有设置项平铺在同一个卡片内，全部采用点击即生效保存。
	if languageMatch || behaviorMatch || wslUpdateMatch || (updatesMatch && a.Updates != nil) {
		settingGroup().Children(func() {
			first := true
			sep := func() {
				if !first {
					insetSeparator()
				}
				first = false
			}
			if languageMatch {
				sep()
				languageui.Row(languageui.Config{
					Tokens:        d,
					Lang:          a.Lang,
					Title:         a.t("Language"),
					Desc:          a.t("Changes the interface language."),
					IncludeSystem: false,
					Current:       func() string { return a.Lang },
					Watch:         func() uint64 { return a.revisionSignal().Get() },
					OnChange: func(code string) {
						if code == kiti18n.English {
							a.SetLanguage(1)
						} else {
							a.SetLanguage(0)
						}
						_ = a.persistSettings(false)
						a.invalidate()
					},
				})
			}
			if behaviorMatch {
				sep()
				settingRow(a.t("Close window to tray"), a.t("Exit directly when the tray is unavailable."), func() {
					arcSwitch("close-to-tray", a.t("Close window to tray"), &a.Settings.CloseToTray, func(bool) {
						_ = a.persistSettings(false)
						a.invalidate()
					})
				})
				sep()
				startupui.Rows(startupui.Config{
					Tokens:       d,
					Lang:         a.Lang,
					StartupTitle: a.t("Launch at startup"),
					StartupDesc:  a.t("Start Lite WSL automatically when you sign in to Windows."),
					SilentTitle:  a.t("Start minimized"),
					SilentDesc:   a.t("Start in the system tray without showing the main window; requires launch at startup."),
					Enabled:      func() bool { return a.Settings.LaunchAtStartup },
					Silent:       func() bool { return a.Settings.StartMinimized },
					Watch:        func() uint64 { return a.revisionSignal().Get() },
					OnChange: func(enabled, silent bool) error {
						err := a.applyStartupSetting(enabled, silent)
						a.invalidate()
						return err
					},
				})
				sep()
				settingRow(a.t("Desktop notifications"), a.t("Notify when tasks finish, fail or a new release is found."), func() {
					arcSwitch("notifications", a.t("Desktop notifications"), &a.Settings.Notifications, func(bool) {
						_ = a.persistSettings(false)
						a.invalidate()
					})
				})
				sep()
				settingRow(a.t("Resource poll seconds"), a.t("2–120 seconds; only running distributions."), func() {
					settingsInstantInput(a, "poll", a.t("Resource poll seconds"), &a.SettingsPoll, 76, func() {
						a.SaveSettings()
						a.invalidate()
					})
					ui.Text(a.t("sec")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
					actionButton(a.t("Apply"), "check", secondary).Key("apply-poll").Label(a.t("Apply") + " " + a.t("Resource poll seconds")).OnClick(func() {
						a.SaveSettings()
						a.invalidate()
					})
				})
			}
			if wslUpdateMatch {
				sep()
				settingRow(a.t("Upgrade WSL"), a.t("Updates WSL itself without touching installed distributions."), func() {
					running := false
					if a.Tasks != nil {
						for _, task := range a.Tasks.Snapshot() {
							if task.Kind == "wsl-update" && (task.State == "pending" || task.State == "running") {
								running = true
							}
						}
					}
					if running {
						ui.Icon(iconSVG("refresh")).Style(s.FontSize(iconSm), s.TextColor(d.Accent))
						ui.Text(a.t("Upgrading WSL…")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
						return
					}
					actionButton(a.t("Check & upgrade"), "download", secondary).Key("wsl-update-action").OnClick(func() { a.UpdateWSL(); a.invalidate() })
				})
			}
			if updatesMatch && a.Updates != nil {
				sep()
				a.viewUpdates()
			}
		})
	}
	if showDiagnostics && a.settingsMatchesQuery(a.t("Diagnostics"), a.t("Health & diagnostics"), a.t("Read-only status and error summary for troubleshooting WSL."), "diagnostic", "health", "诊断", "日志") {
		matched++
		a.viewDiagnosticsSection()
	}
	if showTools && a.settingsMatchesQuery(a.t("External tools"), a.t("Terminal launcher"), a.t("IDE command"), "terminal", "ide", "code", "wt", "cmd") {
		matched++
		settingGroup().Children(func() {
			settingRow(a.t("Terminal launcher"), a.t("Use auto, wt, cmd or a custom command."), func() {
				settingsInstantInput(a, "terminal", a.t("Terminal launcher"), &a.Settings.TerminalCommand, pathInputWidth, func() {
					_ = a.persistSettings(false)
					a.invalidate()
				})
				actionButton(a.t("Apply"), "check", secondary).Key("apply-terminal").Label(a.t("Apply") + " " + a.t("Terminal launcher")).OnClick(func() {
					_ = a.persistSettings(false)
					a.invalidate()
				})
			})
			insetSeparator()
			settingRow(a.t("IDE command"), a.t("Leave empty to use code."), func() {
				settingsInstantInput(a, "ide", a.t("IDE command"), &a.Settings.IDEPath, pathInputWidth, func() {
					_ = a.persistSettings(false)
					a.invalidate()
				})
				actionButton(a.t("Apply"), "check", secondary).Key("apply-ide").Label(a.t("Apply") + " " + a.t("IDE command")).OnClick(func() {
					_ = a.persistSettings(false)
					a.invalidate()
				})
			})
		})
	}
	if searching && matched == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Padding(32, 16), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(iconSVG("search")).Style(s.FontSize(22), s.TextColor(d.Text4))
			ui.Text(a.t("No matching settings")).Style(s.FontSize(bodySize), s.TextColor(d.Text3))
		})
	}
}

// settingsInstantInput 保持输入控件焦点稳定，并在按下回车时立即保存。
func settingsInstantInput(a *App, key, label string, value *string, width float32, onSubmit func()) {
	d := design()
	sig := pageSignal(a, value)
	raw := ui.TextInputBase(sig)
	if onSubmit != nil {
		raw.OnSubmit(onSubmit)
	}
	raw.Key(key).Label(label).Style(s.Width(width), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.Background(glassFieldBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2), s.FontSize(bodySize), s.Focused(s.BorderColor(d.Accent)))
}

func (a *App) viewUpdates() {
	d := design()
	current, arch, automatic, autoInstall := a.Updates.Interfaces()
	progress, stage := a.updateProgressSignal(), a.updateStageSignal()
	ui.Watch(func() uint64 { return a.revisionSignal().Get() }, func(uint64, uint64) {
		if r := updateProgressRatio(a.Update.Downloaded, a.Update.Total); progress.Peek() != r {
			progress.Set(r)
		}
		if stage.Peek() != a.Update.Stage {
			stage.Set(a.Update.Stage)
		}
	})
	updateui.Section(updateui.Config{
		Tokens: d,
		Lang:   a.Lang,
		State: updateui.State{
			AppName:        "Lite WSL",
			CurrentVersion: current,
			Arch:           arch,
			AutoCheck:      automatic,
			AutoInstall:    autoInstall,
			Checking:       a.Update.Checking,
			UpToDate:       a.Update.UpToDate,
			Available:      a.Update.Available,
			Version:        a.Update.Version,
			PageURL:        a.Update.PageURL,
			Kind:           updateui.Kind(a.Update.Kind),
			Stage:          a.Update.Stage,
			Error:          a.Update.Error,
		},
		ProgressSig: progress,
		StageSig:    stage,
		OnAutoCheck: func(enabled bool) error {
			if err := a.Updates.SetAutomatic(enabled); err != nil {
				return err
			}
			err := a.persistSettings(false)
			a.invalidate()
			return err
		},
		OnAutoInstall: func(enabled bool) error {
			if err := a.Updates.SetAutoInstall(enabled); err != nil {
				return err
			}
			err := a.persistSettings(false)
			a.invalidate()
			return err
		},
		OnError: func(err error) {
			a.SettingsErr = err.Error()
			a.invalidate()
		},
		OnCheck:    func() { a.Updates.Check(); a.invalidate() },
		OnDownload: func() { a.Updates.Download(); a.invalidate() },
		OnInstall: func(forceNow bool) {
			if forceNow {
				a.Updates.Install(true)
			} else {
				a.Updates.Install(a.Update.Auto)
			}
			a.invalidate()
		},
		OnOpenPage: func(url string) { a.Updates.OpenPage(url) },
	})
}

func (a *App) viewAccentSetting() {
	appearanceui.AccentPicker(appearanceui.AccentConfig{
		Tokens:     design(),
		Lang:       a.Lang,
		Title:      a.t("Accent color"),
		Desc:       a.t("Overrides the accent; reset restores the theme's own color."),
		InputLabel: a.t("Accent hex"),
		ApplyLabel: a.t("Apply"),
		ResetLabel: a.tc("Reset", "default"),
		Current:    func() string { return a.Settings.AccentColor },
		Draft:      &a.AccentDraft,
		Watch:      func() uint64 { return a.revisionSignal().Get() },
		OnApply:    func(hex string) { a.SetAccentColor(hex); a.invalidate() },
		OnInvalid:  func(raw string) { a.SetAccentColor(raw); a.invalidate() },
	})
}

func (a *App) viewFontSetting() {
	appearanceui.FontPicker(appearanceui.FontConfig{
		Tokens:           design(),
		Lang:             a.Lang,
		Title:            a.t("Interface font"),
		Desc:             a.t("Choose an installed font; empty uses the built-in stack."),
		Placeholder:      a.t("Built-in font stack"),
		ApplyLabel:       a.t("Apply"),
		ApplyAccessLabel: a.t("Apply") + " " + a.t("Interface font"),
		ResetLabel:       a.tc("Reset", "default"),
		ResetAccessLabel: a.tc("Reset", "default") + " " + a.t("Interface font"),
		Current:          func() string { return a.Settings.FontFamily },
		Choices:          a.fontChoices(),
		Draft:            &a.FontDraft,
		Watch:            func() uint64 { return a.revisionSignal().Get() },
		OnApply:          func(f string) { a.SetFontFamily(f); a.invalidate() },
		OnInvalid:        func(raw string) { a.SetFontFamily(raw); a.invalidate() },
	})
}

func (a *App) viewSettingsAppearanceSection() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		settingGroup().Children(func() {
			appearanceui.ThemeModeRow(appearanceui.ThemeModeConfig{
				Tokens:  design(),
				Lang:    a.Lang,
				Title:   a.t("Color mode"),
				Desc:    a.t("Follow the system or choose light or dark."),
				Current: func() string { return a.Settings.Theme },
				OnChange: func(mode string) {
					switch mode {
					case "light":
						a.SetTheme(1)
					case "dark":
						a.SetTheme(2)
					default:
						a.SetTheme(0)
					}
					a.invalidate()
				},
			})
			insetSeparator()
			a.viewAccentSetting()
			insetSeparator()
			a.viewFontSetting()
			if windowMaterialAvailable {
				insetSeparator()
				appearanceui.MaterialRows(appearanceui.MaterialConfig{
					Tokens:          design(),
					Lang:            a.Lang,
					Mode:            func() string { return a.windowMaterialMode() },
					Opacity:         func() float64 { return a.materialOpacityValue() },
					Watch:           func() uint64 { return a.revisionSignal().Get() },
					OnModeChange:    func(mode string) { a.SetWindowMaterial(mode) },
					OnOpacityChange: func(op float64) { a.SetMaterialOpacity(op) },
				})
			}
		})
	})
}

func (a *App) viewSettingsGlobalSection() {
	d := design()
	dirty := a.wslConfigDirty()
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		panel().Style(s.Gap(10)).Children(func() {
			sectionHeading(a.t(".wslconfig editor"), a.t("Global VM settings; saving creates a backup."), "")
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				entry := ui.ButtonBase().Key("wslconfig-file-entry").Label(a.WSLConfigPath).Tooltip(a.t("Edit file"))
				entry.Style(s.Grow(1), s.MinWidth(180), s.Height(34), s.Padding(0, 12), s.Gap(8), s.Radius(controlRadius), s.Justify(s.Start), s.Align(s.Center), s.Background(glassFieldBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2), s.Hover(s.Background(cardGlassHoverBg(d)), s.BorderColor(d.Line3)))
				entry.Children(func() {
					ui.Icon(iconSVG("file-text")).Style(s.FontSize(iconSm), s.TextColor(d.Accent), s.NoShrink(true))
					ui.Text(a.WSLConfigPath).Style(s.Grow(1), s.MinWidth(0), s.Font(monoFont), s.FontSize(metaSize), s.TextColor(d.Text), s.SingleLine(true))
					if dirty {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(d.Warning), s.NoShrink(true))
					}
				}).OnClick(func() { a.OpenWSLConfigEditor(); a.invalidate() })
				actionButton(a.t("Edit file"), "code", secondary).Key("wslconfig-open-editor").OnClick(func() { a.OpenWSLConfigEditor(); a.invalidate() })
				a.pathPicker("global-config", &a.WSLConfigPath, "open-config")
			})
			notice(a.WSLConfigErr, true)
			notice(a.WSLConfigMsg, false)
		})
		a.viewWSLConfigTemplates()
		a.viewStructuredGlobal()
	})
}

func (a *App) viewWSLConfigStickyBar(barBg s.Color) {
	d := design()
	statusText, statusColor := a.WSLConfigPath, d.Text3
	if a.WSLConfigErr != "" {
		statusText, statusColor = a.WSLConfigErr, d.Danger
	} else if a.wslConfigDirty() {
		statusText, statusColor = a.t("Unsaved changes"), d.Text
	} else if a.WSLConfigMsg != "" {
		statusText, statusColor = a.WSLConfigMsg, d.Success
	}
	ui.Row().Key("wslconfig-sticky-bar").Style(s.NoShrink(true), s.Width(s.Fill), s.Height(34), s.Padding(0, 18), s.Gap(8), s.Align(s.Center), s.Background(barBg), s.BorderWidth(1, 0, 0, 0), s.BorderColor(d.Line1)).Children(func() {
		ui.Text(statusText).Style(s.Grow(1), s.MinWidth(0), s.FontSize(metaSize), s.TextColor(statusColor), s.SingleLine(true)).Tooltip(statusText)
		actionButton(a.t("Reload .wslconfig"), "refresh", secondary).Key("wslconfig-reload").OnClick(func() { a.RequestReloadWSLConfig(); a.invalidate() })
		actionButton(a.t("Save .wslconfig"), "check", primary).Key("wslconfig-save").Disabled(a.WSLConfig == nil || a.WSLConfigErr != "").OnClick(func() { a.SaveWSLConfig(); a.invalidate() })
	})
}

// viewSettingsStickyBar 仅在 .wslconfig 编辑页展示显式保存栏；常规设置全部点击即生效，
// 右下角与左侧版本栏保持 34 DIP 等高基线，展示已保存或错误状态。
func (a *App) viewSettingsStickyBar(isModal bool) {
	d := design()
	barBg := tintedSurface(d, d.WellBg, 0.34, 0.46)
	if isModal {
		barBg = modalSidebarBg(d)
	}
	if a.SettingsTab == 1 {
		a.viewWSLConfigStickyBar(barBg)
		return
	}
	ui.Row().Key("settings-sticky-bar").Style(s.NoShrink(true), s.Width(s.Fill), s.Height(34), s.Padding(0, 18), s.Gap(6), s.Align(s.Center), s.Background(barBg), s.BorderWidth(1, 0, 0, 0), s.BorderColor(d.Line1)).Children(func() {
		switch {
		case a.SettingsErr != "":
			ui.Icon(iconSVG("alert")).Style(s.FontSize(iconSm), s.TextColor(d.Danger), s.NoShrink(true))
			ui.Text(a.SettingsErr).Style(s.FontSize(metaSize), s.TextColor(d.Danger), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		case a.SettingsMsg != "":
			ui.Icon(iconSVG("check")).Style(s.FontSize(iconSm), s.TextColor(d.Success), s.NoShrink(true))
			ui.Text(a.SettingsMsg).Style(s.FontSize(metaSize), s.TextColor(d.Success), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		default:
			ui.Text(a.t("All changes saved")).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		}
	})
}
