package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// View mounts once. The window shell and shortcuts stay mounted; revision and
// window signals drive Dynamic so state changes do not require per-frame views.
func (a *App) View() {
	c := ui.Current()
	if a.Dispatch == nil {
		a.setPost(c.Post)
	}
	a.configureDesign(c)
	a.syncResourceSampling()
	a.registerShortcuts(c)
	ui.Effect(func() {
		a.revisionSignal().Get()
		a.syncResourceSampling()
	})
	ui.Watch(func() selectionNeed {
		a.revisionSignal().Get()
		if a.Page != "distros" {
			return selectionNeed{skip: true}
		}
		indices := a.filteredDistros()
		if len(indices) == 0 {
			return selectionNeed{clear: true}
		}
		for _, idx := range indices {
			if a.Distros[idx].Name == a.Selected {
				return selectionNeed{want: a.Selected}
			}
		}
		return selectionNeed{want: a.Distros[indices[0]].Name}
	}, func(need, _ selectionNeed) {
		if need.skip {
			return
		}
		changed := false
		if need.clear {
			if a.Selected != "" || a.DetailOpen {
				a.clearSelection()
				changed = true
			}
		} else if need.want != "" && need.want != a.Selected {
			a.Select(need.want)
			changed = true
		}
		if changed {
			a.invalidate()
		}
	})

	// Keep the main shell mounted while overlays open/close so the dialog
	// can restore focus to its trigger. Only page/layout/theme changes remount it;
	// page content updates itself through reactive bindings and local Dynamic.
	ui.DynamicOn(func() string {
		rev := a.revisionSignal().Get()
		_ = rev
		width := c.Size().Get().Width
		themeName := a.Settings.Theme
		if themeName == "system" {
			if a.systemDark() {
				themeName += ":dark"
			} else {
				themeName += ":light"
			}
		}
		prefs := c.Preferences()
		return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%t|%.2f|%t|%t|%t", a.Page, themeName,
			a.Settings.AccentColor, a.Settings.FontFamily, a.Lang,
			a.windowMaterialMode(),
			a.SidebarCollapsed, width, c.Vibrancy().Get(),
			prefs.ReduceTransparency, prefs.HighContrast)
	}, func(string) {
		a.viewRoot(c)
	})

	// 所有居中悬浮模态挂在 viewRoot 之外，避免在设置弹窗中切换主题、强调色、字体、
	// 语言或窗口材质时连带销毁并重建 DialogBase，造成闪回主页与焦点丢失。
	ui.Show(func() bool { a.revisionSignal().Get(); return a.ResourceModal != "" }, func() { a.viewResourceModal() }, nil)
	ui.Show(func() bool { a.revisionSignal().Get(); return a.SettingsOpen }, func() { a.viewSettingsModal() }, nil)
	ui.Show(func() bool { a.revisionSignal().Get(); return a.WSLConfigEditorOpen }, func() { a.viewWSLConfigEditor() }, nil)
	ui.Show(func() bool { a.revisionSignal().Get(); return a.CommandPaletteOpen }, func() { a.viewCommandPalette() }, nil)
	ui.Show(func() bool { a.revisionSignal().Get(); return a.ActionEditorOpen }, func() { a.viewActionEditor() }, nil)
	ui.Show(func() bool { a.revisionSignal().Get(); return a.ManageModalOp != "" }, func() { a.viewManageModal() }, nil)
	ui.Show(func() bool { a.revisionSignal().Get(); return a.Confirm != nil }, func() { a.viewConfirm() }, nil)
}

func (a *App) registerShortcuts(c *ui.Context) {
	ui.Shortcut(0, ui.KeyF5, func() { a.Refresh() })
	ui.Shortcut(ui.Cmd, ui.KeyR, func() { a.Refresh() })
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		if a.SettingsOpen {
			a.CloseSettings()
		} else {
			a.OpenSettings()
		}
		a.invalidate()
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		width := c.Size().Get().Width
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
		case a.DetailOpen && width < workbenchBreakpoint:
			a.DetailOpen = false
		case a.Query != "":
			a.Query = ""
		default:
			return
		}
		a.invalidate()
	})
	ui.Shortcut(ui.Cmd, ui.KeyB, func() {
		if a.viewBlocked() {
			return
		}
		a.SidebarCollapsed = !a.SidebarCollapsed
		a.SidebarHoverOpen = false
		a.invalidate()
	})
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		if a.viewBlocked() {
			return
		}
		a.OpenCommandPalette()
		a.invalidate()
	})
	ui.Shortcut(0, ui.KeySlash, func() {
		if a.viewBlocked() || ui.Current().FocusTakesText() {
			return
		}
		a.Page = "distros"
		a.SidebarCollapsed = false
		a.SidebarHoverOpen = false
		a.DetailOpen = false
		a.FocusDistroSearch = true
		a.invalidate()
	})
}

func (a *App) viewBlocked() bool {
	return a.SettingsOpen || a.Confirm != nil || a.ManageModalOp != "" || a.ActionEditorOpen ||
		a.CommandPaletteOpen || a.WSLConfigEditorOpen || a.ResourceModal != ""
}

type selectionNeed struct {
	want  string
	clear bool
	skip  bool
}

func (a *App) viewRoot(c *ui.Context) {
	d := design()
	width := c.Size().Peek().Width
	vibrancy := c.Vibrancy().Peek()
	blocked := a.viewBlocked()
	if width < workbenchBreakpoint || !a.SidebarCollapsed || blocked {
		a.SidebarHoverOpen = false
		if !a.SidebarCollapsed || width < workbenchBreakpoint {
			a.SidebarHoverDismissed = false
		}
	}

	pad := pagePadFor(width)
	tbLayout := applicationTitleBarLayout(width, c.TitleBar().Peek())
	showDockedSidebar := width >= workbenchBreakpoint && !a.SidebarCollapsed
	const cardInsetLeft float32 = 8

	fallbackMat := fallbackShellMaterial(d)
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
	if windowRootTransparent(c) {
		// The implicit window root must be transparent for acrylic/transparent to show through.
		c.Root().Style(style.Background(style.Transparent))
		root.Style(style.Background(style.Transparent))
	} else {
		c.Root().Style(style.Background(shellChrome(d)))
		root.Style(style.Background(shellChrome(d)))
	}
	root.Children(func() {
		// 与 lite-music 一致的单层全窗壳层：Win11 22H2+ / 透明模式下通过响应式背景实时跟随
		// 材质不透明度滑杆（不触发 viewRoot 重建），Win10 / 低版本 Win11 叠加着色器玻璃兜底。
		shellSurface := ui.Box().Key("shell-surface").Style(
			style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
		)
		if fallbackMat != nil {
			ui.Effect(func() {
				a.revisionSignal().Get()
				a.materialOpacitySignal().Get()
				shellSurface.Material(fallbackShellMaterial(design()))
			})
		} else {
			shellSurface.Style(style.Background(func() style.Color {
				a.revisionSignal().Get()
				a.materialOpacitySignal().Get()
				return shellChrome(design())
			}))
		}

		a.viewApplicationTitleBar()
		workspaceBg := workspacePaneBg(d)
		if a.Page == "settings" && vibrancy && a.windowMaterialMode() == "glass" {
			workspaceBg = settingsGlassBg(d)
		}
		ui.Row().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0),
			style.Align(style.Stretch), style.Background(style.Transparent)).Children(func() {
			if showDockedSidebar {
				a.viewDistroDirectory(false)
			}
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Padding(4, 8, 6, cardInsetLeft)).Children(func() {
				card := ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.MinWidth(0), style.MinHeight(0))
				applyWorkspaceCard(card, d, workspaceBg).Children(func() {
					switch a.Page {
					case "distros":
						a.viewDistros()
					case "settings":
						a.viewSettingsEmbedded()
					default:
						ui.ScrollView().Key("page-scroll-" + a.Page).Style(style.Grow(1)).Children(func() {
							ui.Column().Style(style.Width(style.Fill), style.Padding(18, pad, pad, pad), style.Gap(16)).Children(func() {
								notice(a.Toast, false)
								switch a.Page {
								case "install":
									a.viewInstall()
								case "backup":
									a.viewBackup()
								case "actions":
									a.viewActions()
								case "activity":
									a.viewActivity()
								}
							})
						})
					}
				})
			})
		})
	})

	hoverOpen := ui.NewSignal(a.SidebarHoverOpen)
	setHoverOpen := func(v bool) {
		a.SidebarHoverOpen = v
		hoverOpen.Set(v)
	}
	ui.Show(func() bool {
		a.revisionSignal().Get()
		return width >= workbenchBreakpoint && a.SidebarCollapsed && !a.viewBlocked()
	}, func() {
		ui.Watch(func() uint64 { return a.revisionSignal().Get() }, func(_, _ uint64) {
			if v := a.SidebarHoverOpen; hoverOpen.Peek() != v {
				hoverOpen.Set(v)
			}
		})
		edge := ui.Box().Key("sidebar-hover-edge").Style(style.Position(style.Absolute),
			style.Top(tbLayout.Height), style.Bottom(6), style.Left(0), style.Width(8))
		edge.OnHover(func(in bool) {
			if in {
				if !a.SidebarHoverDismissed {
					setHoverOpen(true)
				}
				return
			}
			setHoverOpen(false)
			a.SidebarHoverDismissed = false
		})
		ui.Show(func() bool { return hoverOpen.Get() }, func() {
			flyout := ui.Column().Key("sidebar-hover-flyout").Style(style.Position(style.Absolute),
				style.Top(tbLayout.Height+4), style.Bottom(6), style.Left(6), style.Width(sidebarWidth+4),
				style.Radius(workspaceRadius), style.Overflow(style.Clip), style.Background(modalSidebarBg(d)),
				style.BorderWidth(1), style.BorderColor(d.Line2),
				style.Shadow(style.BoxShadow{X: 0, Y: 14, Blur: 38, Spread: -6, Color: style.RGBA(0, 0, 0, 0.36)}))
			flyout.Material(panelGlassMaterial(d)).Style(ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, ExitDuration: 130 * time.Millisecond,
			}), style.Enter(style.X(-16), style.Opacity(0)), style.Exit(style.X(-10), style.Opacity(0)))
			flyout.Children(func() { a.viewDistroDirectory(false) })
			flyout.OnHover(func(in bool) {
				if !in {
					setHoverOpen(false)
				}
			})
		}, nil)
	}, nil)
}
