package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
		a.Settings.IDEPath != a.SettingsBaseline.IDEPath || a.Lang != a.SettingsBaseline.Language ||
		a.SettingsPoll != a.SettingsBaselinePoll || a.autoUpdateEnabled() != a.SettingsBaselineAutomatic ||
		a.autoInstallEnabled() != a.SettingsBaselineAutoInstall
}

func (a *App) viewSettingsModal() {
	beginPageSignals(a)
	open := pageChoiceSignal(a, &a.SettingsOpen)
	ui.DialogBase(open, func(backdrop, p ui.Element) {
		d := design()
		c := ui.Current()
		modalH := func() float32 { return min(float32(600), max(float32(420), c.Size().Get().Height-60)) }
		backdrop.Style(s.Background(d.ModalBackdrop), backdropTransition())
		p.Key("settings-modal").Material(glass.Blur{Radius: 24}).Style(s.Width(780), s.MaxWidth(s.Percent(92)), s.Height(modalH), s.MaxHeight(s.Percent(88)),
			s.Radius(dialogRadius), s.Overflow(s.Clip), s.Background(settingsGlassBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 52, Spread: -8, Color: s.RGBA(0, 0, 0, 0.48)}), modalTransition())
		if d.Dark {
			p.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true}))
		}
		a.viewSettingsTwoPane(true)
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
	a.ensureSettingsBaseline()
	width := c.Size().Peek().Width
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
	leftBg, rightBg := d.WellBg, d.WorkspaceBg
	if isModal {
		leftBg = tintedSurface(d, d.Shell, 0.22, 0.30)
		rightBg = s.Transparent
	} else if c.Vibrancy().Peek() && !d.Opaque {
		leftBg = tintedSurface(d, d.WellBg, 0.30, 0.38)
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
				ui.Text(a.t("page.settings")).Style(s.FontSize(cardTitleSize), s.FontWeight(600), s.Padding(2, 6), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				if isModal {
					iconButton(a.t("common.close"), "close").Key("settings-close").Style(s.Width(24), s.Height(24)).OnClick(func() { a.CloseSettings(); a.invalidate() })
				}
			})
			sbox := ui.Row().Key("settings-search-box")
			sbox.Style(s.Width(s.Fill), s.Height(controlHeight), s.Padding(0, 5, 0, 8), s.Gap(6), s.Radius(controlRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line1), s.Focused(s.BorderColor(d.Accent)))
			var inp ui.Element
			sbox.Children(func() {
				ui.Icon(icons["search"]).Style(s.FontSize(iconXs), s.TextColor(d.Text3), s.NoShrink(true))
				inp = ui.TextInputBase(query).Placeholder(a.t("settings.search")).Key("settings-search").Style(s.Grow(1), s.MinWidth(0), s.FontSize(bodySize)).Label(a.t("settings.search"))
				ui.Show(func() bool { return query.Get() != "" }, func() {
					ui.ButtonBase().Key("settings-search-clear").Label(a.t("filter.clearSearch")).Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center), s.Radius(4), s.TextColor(d.Text3), s.NoShrink(true)).OnClick(func() { query.Set(""); a.SettingsQuery = ""; a.invalidate() }).Children(func() { ui.Icon(icons["close"]).Style(s.FontSize(11)) })
				})
			})
			ui.Shortcut(ui.Cmd, ui.KeyK, func() { inp.Focus() })
			ui.Dynamic(func() { _ = a.revisionSignal().Get(); a.settingsCategories(d) })
			ui.Spacer()
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(34), s.Padding(0, 6, 0, 8), s.Align(s.Center)).Children(func() {
				ui.Text(a.t("settings.versionTag")).Style(s.Font(monoFont), s.FontSize(10), s.TextColor(d.Text4), s.SingleLine(true))
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					ui.Dynamic(func() {
						_ = a.revisionSignal().Get()
						_ = query.Get()
						a.settingsSections(d, themeColumns, pathInputWidth)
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
		{0, "sliders", a.t("settings.catGeneral")}, {2, "palette", a.t("settings.appearance")},
		{3, "wrench", a.t("settings.launchers")}, {4, "info", a.t("settings.catDiagnostics")},
	}
	for _, cat := range cats {
		active := a.SettingsTab == cat.tab
		btn := ui.ButtonBase().Key("settings-cat-" + cat.icon).Label(cat.label).AccessSelected(active)
		bg, fg := s.Transparent, d.Text3
		if active {
			bg, fg = d.NavSelected, d.Text
		} else {
			bg, fg = s.Transparent, d.Text3
		}
		btn.Style(s.Height(navItemHeight), s.Width(s.Fill), s.Radius(controlRadius), s.Padding(0, 8), s.Gap(7), s.Justify(s.Start), s.Align(s.Center), s.Background(bg), s.TextColor(fg), s.Hover(s.Background(d.HoverSidebar), s.TextColor(d.Text2)))
		btn.Children(func() {
			ui.Icon(icons[cat.icon]).Style(s.FontSize(iconSm), s.NoShrink(true), s.TextColor(fg))
			ui.Text(cat.label).Style(s.FontSize(bodySize), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		}).OnClick(func() { a.SettingsTab = cat.tab; a.SettingsQuery = ""; a.invalidate() })
	}
	if a.SettingsTab == 1 {
		_ = cats
	}
}

func (a *App) settingsSections(d designTokens, themeColumns int, pathInputWidth float32) {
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
	if showAppearance && a.settingsMatchesQuery(a.t("settings.appearance"), a.t("settings.mode"), a.t("theme.classic"), a.t("settings.accent"), a.t("settings.accentHint"), a.t("settings.font"), a.t("settings.fontHint"), "theme", "light", "dark", "accent", "color", "font", "opaque glass") {
		matched++
		a.viewSettingsAppearanceSection(themeColumns)
	}
	languageMatch := showGeneral && a.settingsMatchesQuery(a.t("common.language"), a.t("settings.languageHint"), "language", "english", "中文")
	behaviorMatch := showGeneral && a.settingsMatchesQuery(a.t("settings.behavior"), a.t("settings.closeToTray"), a.t("settings.notifications"), a.t("settings.poll"), "tray", "poll", "notification", "通知")
	wslUpdateMatch := showGeneral && a.settingsMatchesQuery(a.t("wslUpdate.title"), a.t("wslUpdate.hint"), "update wsl", "wsl --update", "升级 wsl", "wsl 更新")
	updatesMatch := (searching && a.settingsMatchesQuery(a.t("update.title"), a.t("update.description"), "update", "GitHub", "更新", "install", "restart")) || (showGeneral && !searching && a.Updates != nil)
	for _, ok := range []bool{languageMatch, behaviorMatch, wslUpdateMatch, updatesMatch} {
		if ok {
			matched++
		}
	}
	// 常规页所有设置项平铺在同一个卡片内（页内不再拆分组/多卡片），块之间用发丝线分隔。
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
				settingRow(a.t("common.language"), a.t("settings.languageHint"), func() {
					lang := pageChoiceSignal(a, &a.LangIdx)
					ui.Segmented(lang, "中文", "English").Label(a.t("common.language")).OnChange(func() { a.SetLanguage(lang.Get()); a.invalidate() })
				})
			}
			if behaviorMatch {
				sep()
				settingRow(a.t("settings.closeToTray"), a.t("settings.trayHint"), func() {
					ternSwitch("close-to-tray", a.t("settings.closeToTray"), &a.Settings.CloseToTray, func(bool) { a.invalidate() })
				})
				sep()
				settingRow(a.t("settings.notifications"), a.t("settings.notificationsHint"), func() {
					ternSwitch("notifications", a.t("settings.notifications"), &a.Settings.Notifications, func(bool) { a.invalidate() })
				})
				sep()
				settingRow(a.t("settings.poll"), a.t("settings.pollHint"), func() {
					settingsInput(a, "poll", a.t("settings.poll"), &a.SettingsPoll, 76)
					ui.Text(a.t("settings.secondsUnit")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
				})
			}
			if wslUpdateMatch {
				sep()
				settingRow(a.t("wslUpdate.title"), a.t("wslUpdate.hint"), func() {
					running := false
					if a.Tasks != nil {
						for _, task := range a.Tasks.Snapshot() {
							if task.Kind == "wsl-update" && (task.State == "pending" || task.State == "running") {
								running = true
							}
						}
					}
					if running {
						ui.Icon(icons["refresh"]).Style(s.FontSize(iconSm), s.TextColor(d.Accent))
						ui.Text(a.t("wslUpdate.running")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
						return
					}
					actionButton(a.t("wslUpdate.action"), "download", secondary).Key("wsl-update-action").OnClick(func() { a.UpdateWSL(); a.invalidate() })
				})
			}
			if updatesMatch && a.Updates != nil {
				sep()
				a.viewUpdates()
			}
		})
	}
	if showDiagnostics && a.settingsMatchesQuery(a.t("settings.catDiagnostics"), a.t("diag.title"), a.t("diag.hint"), "diagnostic", "health", "诊断", "日志") {
		matched++
		a.viewDiagnosticsSection()
	}
	if showTools && a.settingsMatchesQuery(a.t("settings.launchers"), a.t("settings.terminalLabel"), a.t("settings.ideLabel"), "terminal", "ide", "code", "wt", "cmd") {
		matched++
		settingGroup().Children(func() {
			settingRow(a.t("settings.terminalLabel"), a.t("settings.terminalHint"), func() {
				settingsInput(a, "terminal", a.t("settings.terminalLabel"), &a.Settings.TerminalCommand, pathInputWidth)
			})
			insetSeparator()
			settingRow(a.t("settings.ideLabel"), a.t("settings.ideHint"), func() { settingsInput(a, "ide", a.t("settings.ideLabel"), &a.Settings.IDEPath, pathInputWidth) })
		})
	}
	if searching && matched == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Padding(32, 16), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(icons["search"]).Style(s.FontSize(22), s.TextColor(d.Text4))
			ui.Text(a.t("settings.noMatch")).Style(s.FontSize(bodySize), s.TextColor(d.Text3))
		})
	}
}

// settingsInput keeps edits local to the mounted field. The draft is updated
// through pageSignal's watch, while the sticky bar observes the same signal.
func settingsInput(a *App, key, label string, value *string, width float32) {
	d := design()
	sig := pageSignal(a, value)
	ui.TextInputBase(sig).Key(key).Label(label).Style(s.Width(width), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.FontSize(bodySize), s.Focused(s.BorderColor(d.Accent)))
}

func (a *App) viewUpdates() {
	d := design()
	current, arch, automatic, autoInstall := a.Updates.Interfaces()
	progress, stage := a.updateProgressSignal(), a.updateStageSignal()
	// 外部直接写入 UpdateInfo（检查结果、测试夹具）时，在 Watch 的 apply 里把进度与阶段同步到
	// 绑定信号（绑定构建期只读）；下载回调只更新信号，不重建整页。
	ui.Watch(func() uint64 { return a.revisionSignal().Get() }, func(uint64, uint64) {
		if r := updateProgressRatio(a.Update.Downloaded, a.Update.Total); progress.Peek() != r {
			progress.Set(r)
		}
		if stage.Peek() != a.Update.Stage {
			stage.Set(a.Update.Stage)
		}
	})
	// 更新设置与常规设置平铺在同一卡片内，不再单独包一层分组卡片与标题。
	settingRow(a.t("update.autoTitle"), a.t("update.description"), func() {
		ternSwitch("updates-auto", a.t("update.auto"), &automatic, func(enabled bool) {
			if err := a.Updates.SetAutomatic(enabled); err != nil {
				a.SettingsErr = err.Error()
			} else {
				a.SettingsMsg = a.t("settings.saved")
			}
			a.invalidate()
		})
	})
	insetSeparator()
	settingRow(a.t("update.autoInstallTitle"), a.t("update.autoInstallDesc"), func() {
		ternSwitch("updates-auto-install", a.t("update.autoInstall"), &autoInstall, func(enabled bool) {
			if err := a.Updates.SetAutoInstall(enabled); err != nil {
				a.SettingsErr = err.Error()
			} else {
				a.SettingsMsg = a.t("settings.saved")
			}
			a.invalidate()
		})
	})
	insetSeparator()
	// 版本检查行：左侧标题与当前版本，中间空位显示检查中/已是最新/下载进度/等待/就绪状态，
	// 右侧「检查更新」按钮。状态与进度同排显示，无需向下滚动即可看到。
	ui.Row().Key("update-check-row").Style(s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.NoShrink(true), s.Gap(2)).Children(func() {
			ui.Text(a.t("update.checkTitle")).Style(s.FontSize(bodySize), s.FontWeight(500))
			ui.Text(fmt.Sprintf("%s %s · %s", a.t("update.current"), current, arch)).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
		})
		a.updateCheckStatus(d, progress, stage, current)
		actionButton(a.t("update.check"), "refresh", ghost).Key("update-check").Disabled(a.Update.Checking).OnClick(func() { a.Updates.Check(); a.invalidate() })
	})
	if a.Update.Available {
		insetSeparator()
		settingRow(a.t("update.available")+" "+a.Update.Version, "", func() {
			switch a.Update.Kind {
			case "":
				actionButton(a.t("update.page"), "globe", ghost).OnClick(func() { a.Updates.OpenPage(a.Update.PageURL) })
				actionButton(a.t("update.download"), "download", primary).Key("update-download").OnClick(func() { a.Updates.Download(); a.invalidate() })
			case "ready":
				actionButton(a.t("update.installRestart"), "check", primary).OnClick(func() { a.Updates.Install(a.Update.Auto); a.invalidate() })
			case "waiting":
				actionButton(a.t("update.installNow"), "check", primary).OnClick(func() { a.Updates.Install(true); a.invalidate() })
			}
		})
	}
	if a.Update.Error != "" {
		ui.Box().Style(s.Padding(4, 10)).Children(func() { notice(a.Update.Error, true) })
	}
}

// updateCheckStatus 在版本检查行中部的空位渲染更新状态，省去向下滚动查看提示：
// 下载阶段显示阶段文字、百分比与进度条（总长度未知时 ProgressBar 显示不确定动画），
// 检查中/已是最新/等待/就绪/安装中显示对应图标与小字说明；空状态用弹性占位让按钮贴右。
func (a *App) updateCheckStatus(d designTokens, progress *ui.Signal[float32], stage *ui.Signal[string], current string) {
	if a.Update.Available {
		kind := a.Update.Kind
		if kind == "" {
			// 「发现新版本」行在下方（带操作按钮），这里保留占位不重复提示。
			ui.Box().Style(s.Grow(1))
			return
		}
		stageText := a.Update.Stage
		if kind == "downloading" {
			if stageText == "" {
				stageText = a.t("update.downloading")
			}
			ui.Column().Key("update-status").Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(icons["download"]).Style(s.FontSize(iconSm), s.TextColor(d.Accent), s.NoShrink(true))
					ui.Text(func() string {
						if v := stage.Get(); v != "" {
							return v
						}
						return stageText
					}).Style(s.FontSize(captionSize), s.TextColor(d.Text2), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).Tooltip(func() string {
						if v := stage.Get(); v != "" {
							return v
						}
						return stageText
					})
					ui.Text(func() string {
						p := progress.Get()
						if p < 0 {
							return ""
						}
						return fmt.Sprintf("%d%%", int(p*100+0.5))
					}).Style(s.Font(monoFont), s.FontSize(captionSize), s.FontFeatures("tnum"), s.TextColor(d.Text2), s.NoShrink(true))
				})
				ui.ProgressBar(func() float64 { return float64(progress.Get()) }).Key("update-download-progress").
					Label(a.t("update.progressLabel")).
					Style(s.Width(s.Fill), s.Height(6), s.Background(d.Line2), s.TextColor(d.Accent))
			})
			return
		}
		icon, color := "load", d.Accent
		switch kind {
		case "waiting":
			icon, color = "load", d.Warning
			if stageText == "" {
				stageText = a.t("update.waiting")
			}
		case "ready":
			icon, color = "check", d.Success
			if stageText == "" {
				stageText = a.t("update.ready")
			}
		case "installing":
			if stageText == "" {
				stageText = a.t("update.installing")
			}
		}
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Icon(icons[icon]).Style(s.FontSize(iconSm), s.TextColor(color), s.NoShrink(true))
			ui.Text(stageText).Style(s.FontSize(captionSize), s.TextColor(d.Text2), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).Tooltip(stageText)
		})
		return
	}
	if a.Update.Checking {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Spinner().Label(a.t("update.checking")).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
			ui.Text(a.t("update.checking")).Style(s.FontSize(captionSize), s.TextColor(d.Text2), s.SingleLine(true))
		})
		return
	}
	if a.Update.UpToDate && a.Update.Error == "" {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Icon(icons["check"]).Style(s.FontSize(iconSm), s.TextColor(d.Success), s.NoShrink(true))
			ui.Textf(a.t("update.upToDate"), current).Style(s.FontSize(captionSize), s.TextColor(d.Text2), s.SingleLine(true))
		})
		return
	}
	// 错误等情况由下方 notice 展示；弹性占位让按钮保持在右侧。
	ui.Box().Style(s.Grow(1))
}

func (a *App) viewAccentSetting() {
	d := design()
	current := theme.NormalizeAccent(a.Settings.AccentColor)
	ui.Column().Style(s.Width(s.Fill), s.Padding(11, 14), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Text(a.t("settings.accent")).Style(s.FontSize(bodySize), s.FontWeight(500))
			ui.Text(a.t("settings.accentHint")).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
			for _, hex := range theme.AccentPresets {
				color := s.Hex(hex)
				selected := strings.EqualFold(current, hex)
				swatch := ui.ButtonBase().Key("accent-" + hex).Label(a.t("settings.accentPreset", hex)).Tooltip(hex).AccessSelected(selected)
				swatch.Style(s.Width(24), s.Height(24), s.Radius(pillRadius), s.Background(color), s.BorderWidth(2), s.BorderColor(d.Line2), s.Align(s.Center), s.Justify(s.Center), s.When(selected, s.BorderColor(d.Text)))
				if selected {
					swatch.Children(func() { ui.Icon(icons["check"]).Style(s.FontSize(12), s.TextColor(readableOn(color))) })
				}
				swatch.OnClick(func() { a.SetAccentColor(hex); a.invalidate() })
			}
			settingsInput(a, "accent-hex", a.t("settings.accentHex"), &a.AccentDraft, 96)
			actionButton(a.t("settings.apply"), "check", secondary).Key("apply-accent").OnClick(func() { a.SetAccentColor(a.AccentDraft); a.invalidate() })
			if current != "" {
				actionButton(a.t("settings.restoreDefault"), "refresh", ghost).Key("restore-accent").OnClick(func() { a.SetAccentColor(""); a.invalidate() })
			}
		})
	})
}

func (a *App) viewFontSetting() {
	settingRow(a.t("settings.font"), a.t("settings.fontHint"), func() {
		font := pageSignal(a, &a.FontDraft)
		ui.Combobox(font, a.fontChoices()).Placeholder(a.t("settings.fontDefault")).Key("font-family").Label(a.t("settings.font")).Style(s.Width(190), s.Height(controlHeight))
		actionButton(a.t("settings.apply"), "check", secondary).Label(a.t("settings.apply") + " " + a.t("settings.font")).Key("apply-font").OnClick(func() { a.SetFontFamily(a.FontDraft); a.invalidate() })
		if a.Settings.FontFamily != "" {
			actionButton(a.t("settings.restoreDefault"), "refresh", ghost).Label(a.t("settings.restoreDefault") + " " + a.t("settings.font")).Key("restore-font").OnClick(func() { a.SetFontFamily(""); a.invalidate() })
		}
	})
}

func (a *App) viewSettingsAppearanceSection(columns int) {
	d := design()
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		settingGroup().Children(func() {
			settingRow(a.t("settings.mode"), a.t("settings.modeHint"), func() {
				mode := pageChoiceSignal(a, &a.ThemeIdx)
				modeBox := ui.Row().Key("appearance-mode")
				modeBox.Style(s.Height(controlHeight), s.Gap(2), s.Padding(2), s.Radius(controlRadius), s.Background(d.TrackBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.NoShrink(true))
				modeBox.Children(func() {
					modeIcons := [3]string{"system", "sun", "moon"}
					for i, name := range []string{"system", "light", "dark"} {
						i, name, icon := i, name, modeIcons[i]
						selected := a.ThemeIdx == i
						e := ui.ButtonBase().Key(name).Label(a.t("theme." + name)).AccessSelected(selected)
						bg, fg := s.Transparent, d.Text3
						if selected {
							bg, fg = d.Surface, d.Text
							if d.Dark {
								bg = d.Inset
							}
						}
						e.Style(s.Height(controlHeight-6), s.Padding(0, 8), s.Gap(5), s.Radius(4), s.FontSize(metaSize), s.Background(bg), s.TextColor(fg), s.Hover(s.Background(d.HoverSurface), s.TextColor(d.Text)))
						e.Children(func() {
							ui.Icon(icons[icon]).Style(s.FontSize(iconXs))
							ui.Text(a.t("theme."+name)).Style(s.SingleLine(true), s.When(selected, s.FontWeight(600)))
						})
						e.OnClick(func() { mode.Set(i); a.SetTheme(i); a.SettingsBaseline.Theme = a.Settings.Theme; a.invalidate() })
					}
				})
			})
			insetSeparator()
			a.viewAccentSetting()
			insetSeparator()
			a.viewFontSetting()
			insetSeparator()
			ui.Column().Style(s.Width(s.Fill), s.Padding(11, 14), s.Gap(9)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Baseline)).Children(func() {
					ui.Text(a.t("theme.classic")).Style(s.FontSize(bodySize), s.FontWeight(500))
					ui.Text(a.t("theme.classicHint")).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.SingleLine(true))
				})
				type swatchItem struct {
					id, name string
					th       theme.Theme
					dark     bool
				}
				swatches := []swatchItem{{"dark", theme.Dark.Name, theme.Dark, true}, {"light", theme.Light.Name, theme.Light, false}}
				for _, id := range theme.Classic {
					if t, ok := theme.Lookup(id); ok {
						swatches = append(swatches, swatchItem{t.ID, t.Name, t, t.Appearance == "dark"})
					}
				}
				for _, t := range theme.Extra {
					swatches = append(swatches, swatchItem{t.ID, t.Name, t, t.Appearance == "dark"})
				}
				ui.Box().Key("classic-themes").Style(s.Columns(s.Repeat(columns, s.Fr(1))), s.Gap(8)).Children(func() {
					for _, sw := range swatches {
						thumb := tokensFor(sw.th, sw.dark)
						selected := a.Settings.Theme == sw.id
						card := ui.ButtonBase().Key("swatch-" + sw.id).Label(sw.name).Tooltip(sw.name).AccessSelected(selected)
						bd := thumb.Line2
						bdW := float32(1)
						if selected {
							bd, bdW = d.Accent, 1.5
						}
						card.Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Gap(6), s.Padding(8, 9), s.Radius(rowRadius), s.Background(thumb.Canvas), s.BorderWidth(bdW), s.BorderColor(bd), s.Hover(s.BorderColor(thumb.Line4)))
						card.Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
								ui.Text(sw.name).Style(s.Grow(1), s.MinWidth(0), s.FontSize(metaSize), s.TextColor(thumb.Text), s.SingleLine(true), s.When(selected, s.FontWeight(600)))
								if selected {
									ui.Icon(icons["check"]).Style(s.FontSize(11), s.TextColor(thumb.Accent), s.NoShrink(true))
								}
							})
							ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
								for _, dot := range []s.Color{thumb.Accent, thumb.Success, thumb.Warning, thumb.Danger, thumb.Text, thumb.Inset} {
									ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot), s.NoShrink(true))
								}
							})
						}).OnClick(func() { a.SetThemeID(sw.id); a.SettingsBaseline.Theme = a.Settings.Theme; a.invalidate() })
					}
				})
			})
		})
	})
}

func (a *App) viewSettingsGlobalSection() {
	d := design()
	dirty := a.wslConfigDirty()
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		panel().Style(s.Gap(10)).Children(func() {
			sectionHeading(a.t("settings.wslTitle"), a.t("settings.wslHint"), "")
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				entry := ui.ButtonBase().Key("wslconfig-file-entry").Label(a.WSLConfigPath).Tooltip(a.t("wslconf.editFile"))
				entry.Style(s.Grow(1), s.MinWidth(180), s.Height(34), s.Padding(0, 12), s.Gap(8), s.Radius(controlRadius), s.Justify(s.Start), s.Align(s.Center), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.Hover(s.Background(d.HoverSurface), s.BorderColor(d.Line3)))
				entry.Children(func() {
					ui.Icon(icons["file-text"]).Style(s.FontSize(iconSm), s.TextColor(d.Accent), s.NoShrink(true))
					ui.Text(a.WSLConfigPath).Style(s.Grow(1), s.MinWidth(0), s.Font(monoFont), s.FontSize(metaSize), s.TextColor(d.Text), s.SingleLine(true))
					if dirty {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(d.Warning), s.NoShrink(true))
					}
				}).OnClick(func() { a.OpenWSLConfigEditor(); a.invalidate() })
				actionButton(a.t("wslconf.editFile"), "code", secondary).Key("wslconfig-open-editor").OnClick(func() { a.OpenWSLConfigEditor(); a.invalidate() })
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
		statusText, statusColor = a.t("wslconf.unsaved"), d.Text
	} else if a.WSLConfigMsg != "" {
		statusText, statusColor = a.WSLConfigMsg, d.Success
	}
	ui.Row().Key("wslconfig-sticky-bar").Style(s.NoShrink(true), s.Width(s.Fill), s.Height(34), s.Padding(0, 18), s.Gap(8), s.Align(s.Center), s.Background(barBg), s.BorderWidth(1, 0, 0, 0), s.BorderColor(d.Line1)).Children(func() {
		ui.Text(statusText).Style(s.Grow(1), s.MinWidth(0), s.FontSize(metaSize), s.TextColor(statusColor), s.SingleLine(true)).Tooltip(statusText)
		actionButton(a.t("settings.loadWsl"), "refresh", secondary).Key("wslconfig-reload").OnClick(func() { a.RequestReloadWSLConfig(); a.invalidate() })
		actionButton(a.t("settings.saveWsl"), "check", primary).Key("wslconfig-save").Disabled(a.WSLConfig == nil || a.WSLConfigErr != "").OnClick(func() { a.SaveWSLConfig(); a.invalidate() })
	})
}

func (a *App) viewSettingsStickyBar(isModal bool) {
	d := design()
	dirty := a.settingsDirty()
	barBg := d.Sidebar
	if isModal {
		barBg = modalSidebarBg(d)
	}
	if a.SettingsTab == 1 {
		a.viewWSLConfigStickyBar(barBg)
		return
	}
	ui.Row().Key("settings-sticky-bar").Style(s.NoShrink(true), s.Width(s.Fill), s.Height(34), s.Padding(0, 18), s.Gap(8), s.Align(s.Center), s.Background(barBg), s.BorderWidth(1, 0, 0, 0), s.BorderColor(d.Line1)).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			switch {
			case a.SettingsErr != "":
				ui.Icon(icons["alert"]).Style(s.FontSize(iconSm), s.TextColor(d.Danger))
				ui.Text(a.SettingsErr).Style(s.FontSize(metaSize), s.TextColor(d.Danger), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			case dirty:
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(d.Warning))
				ui.Text(a.t("settings.unsaved")).Style(s.FontSize(metaSize), s.FontWeight(500), s.TextColor(d.Text))
			case a.SettingsMsg != "":
				ui.Icon(icons["check"]).Style(s.FontSize(iconSm), s.TextColor(d.Success))
				ui.Text(a.SettingsMsg).Style(s.FontSize(metaSize), s.TextColor(d.Success))
			default:
				ui.Text(a.t("settings.savedStatus")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
			}
		})
		if dirty {
			actionButton(a.t("settings.reset"), "", ghost).Key("settings-reset").OnClick(func() {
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
			actionButton(a.t("settings.save"), "check", primary).Key("settings-save").OnClick(func() {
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
