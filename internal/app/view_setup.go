package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/i18n"
	"lite-wsl/internal/setup"
	"lite-wsl/internal/theme"
)

// SetupMode identifies whether the setup window installs or uninstalls Lite WSL.
type SetupMode string

const (
	SetupModeInstall   SetupMode = "install"
	SetupModeUninstall SetupMode = "uninstall"
)

// SetupUI drives the self-hosted Arc-styled installer and uninstaller window.
// It shares only the Arc design tokens and i18n catalog; normal app startup
// never allocates it.
type SetupUI struct {
	Mode        SetupMode
	Version     string
	SourceDir   string
	TargetDir   string
	UserDataDir string
	Lang        string
	System      setup.System
	SystemDark  func() bool
	Dispatch    func(func())
	ChooseDir   func(current string, apply func(string, error))
	OnClose     func()
	Sync        bool // tests run install/uninstall synchronously when true

	DesktopShortcut bool
	StartMenu       bool
	LaunchAtStartup bool
	StartMinimized  bool
	LaunchAfter     bool
	RemoveUserData  bool

	mu          sync.Mutex
	stage       string // "ready" | "working" | "done"
	statusKey   string
	errText     string
	progressVal float32

	rev          *ui.Signal[uint64]
	progressSig  *ui.Signal[float32]
	stageSig     *ui.Signal[string]
	targetDirSig *ui.Signal[string]
	desktopSig   *ui.Signal[bool]
	startMenuSig *ui.Signal[bool]
	startupSig   *ui.Signal[bool]
	silentSig    *ui.Signal[bool]
	launchSig    *ui.Signal[bool]
	removeSig    *ui.Signal[bool]
}

// NewSetupUI constructs a SetupUI initialized with sane defaults.
func NewSetupUI(mode SetupMode, sys setup.System, version, sourceDir, targetDir, userDataDir string) *SetupUI {
	if sys == nil {
		sys = setup.DefaultSystem()
	}
	if strings.TrimSpace(targetDir) == "" {
		targetDir = sys.DefaultInstallDir()
	}
	if strings.TrimSpace(version) == "" {
		version = Version
	}
	// 升级时沿用当前注册表里的开机自启状态，避免安装向导默认值覆盖用户已有选择。
	startup, silent := false, false
	if mode == SetupModeInstall {
		startup, silent = sys.ReadAutostart()
	}
	return &SetupUI{
		Mode:            mode,
		Version:         version,
		SourceDir:       sourceDir,
		TargetDir:       targetDir,
		UserDataDir:     userDataDir,
		Lang:            "zh",
		System:          sys,
		DesktopShortcut: true,
		StartMenu:       true,
		LaunchAtStartup: startup,
		StartMinimized:  silent,
		LaunchAfter:     true,
		RemoveUserData:  false,
		stage:           "ready",
	}
}

func (u *SetupUI) t(text string, args ...any) string { return i18n.TFor(u.Lang, text, args...) }
func (u *SetupUI) tc(text, ctx string, args ...any) string {
	return i18n.TCFor(u.Lang, text, ctx, args...)
}

func (u *SetupUI) ensureSignals() {
	if u.rev == nil {
		u.rev = ui.NewSignal[uint64](0)
	}
	if u.progressSig == nil {
		u.progressSig = ui.NewSignal[float32](0)
	}
	if u.stageSig == nil {
		u.stageSig = ui.NewSignal("")
	}
	if u.targetDirSig == nil {
		u.targetDirSig = ui.NewSignal(u.TargetDir)
	}
	if u.desktopSig == nil {
		u.desktopSig = ui.NewSignal(u.DesktopShortcut)
	}
	if u.startMenuSig == nil {
		u.startMenuSig = ui.NewSignal(u.StartMenu)
	}
	if u.startupSig == nil {
		u.startupSig = ui.NewSignal(u.LaunchAtStartup)
	}
	if u.silentSig == nil {
		u.silentSig = ui.NewSignal(u.StartMinimized)
	}
	if u.launchSig == nil {
		u.launchSig = ui.NewSignal(u.LaunchAfter)
	}
	if u.removeSig == nil {
		u.removeSig = ui.NewSignal(u.RemoveUserData)
	}
}

func (u *SetupUI) bump() {
	apply := func() {
		u.ensureSignals()
		u.mu.Lock()
		p, sk := u.progressVal, u.statusKey
		u.mu.Unlock()
		u.progressSig.Set(p)
		if sk != "" {
			u.stageSig.Set(u.t(sk))
		}
		u.rev.Update(func(v uint64) uint64 { return v + 1 })
	}
	if u.Dispatch != nil {
		u.Dispatch(apply)
		return
	}
	apply()
}

func (u *SetupUI) isDark(c *ui.Context) bool {
	if u.SystemDark != nil {
		return u.SystemDark()
	}
	return c.Theme().Dark
}

func (u *SetupUI) tokens(c *ui.Context) designTokens {
	dark := u.isDark(c)
	t := theme.Light
	if dark {
		t = theme.Dark
	}
	return tokensFor(t, dark)
}

func (u *SetupUI) configureTheme(c *ui.Context, d designTokens) {
	designStore.Store(c, designState{tokens: d})
	base := ui.LightTheme()
	if d.Dark {
		base = ui.DarkTheme()
	}
	base.Dark = d.Dark
	base.Background, base.Surface = d.Canvas, d.Surface
	base.SurfaceHover, base.SurfacePressed = d.HoverSurface, d.PressedSurface
	base.Text, base.TextMuted, base.Border = d.Text, d.Muted, d.Border
	base.Accent, base.AccentHover = d.AccentFill, d.AccentHover
	base.AccentPressed, base.AccentText = d.AccentPressed, d.OnAccent
	base.Success, base.Danger, base.Warning, base.Focus = d.Success, d.Danger, d.Warning, d.Accent
	base.Selection = d.Selection
	base.FontSize, base.Radius, base.Spacing = bodySize, controlRadius, 4
	base.Font = uiFont
	c.SetTheme(base)
}

func (u *SetupUI) Stage() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.stage
}

func (u *SetupUI) ErrorText() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.errText
}

func (u *SetupUI) runWork() {
	u.ensureSignals()
	u.TargetDir = strings.TrimSpace(u.targetDirSig.Peek())
	u.DesktopShortcut = u.desktopSig.Peek()
	u.StartMenu = u.startMenuSig.Peek()
	u.LaunchAtStartup = u.startupSig.Peek()
	u.StartMinimized = u.silentSig.Peek()
	u.RemoveUserData = u.removeSig.Peek()

	u.mu.Lock()
	if u.stage == "working" {
		u.mu.Unlock()
		return
	}
	u.stage = "working"
	u.errText = ""
	u.progressVal = 0.08
	u.statusKey = "Checking running processes…"
	u.mu.Unlock()
	u.bump()

	exec := func() {
		onProgress := func(stageKey string, frac float32) {
			u.mu.Lock()
			u.statusKey = stageKey
			u.progressVal = frac
			u.mu.Unlock()
			u.bump()
		}
		var err error
		if u.Mode == SetupModeUninstall {
			err = setup.Uninstall(context.Background(), u.System, setup.UninstallOptions{
				TargetDir:      u.TargetDir,
				RemoveUserData: u.RemoveUserData,
				UserDataDir:    u.UserDataDir,
			}, onProgress)
		} else {
			err = setup.Install(context.Background(), u.System, setup.InstallOptions{
				SourceDir:       u.SourceDir,
				TargetDir:       u.TargetDir,
				Version:         u.Version,
				DesktopShortcut: u.DesktopShortcut,
				StartMenu:       u.StartMenu,
				LaunchAtStartup: u.LaunchAtStartup,
				StartMinimized:  u.StartMinimized,
			}, onProgress)
		}

		u.mu.Lock()
		if err != nil {
			u.stage = "ready"
			var running *setup.ErrAppRunning
			if errors.As(err, &running) {
				u.errText = u.t("%s is currently running. Quit it from the system tray and try again.", running.Process)
			} else {
				u.errText = err.Error()
			}
		} else {
			u.stage = "done"
			u.progressVal = 1
			u.statusKey = "Done"
		}
		u.mu.Unlock()
		u.bump()
	}

	if u.Sync {
		exec()
		return
	}
	go exec()
}

func (u *SetupUI) finishAndClose() {
	if u.Mode == SetupModeInstall && u.Stage() == "done" && u.launchSig.Peek() {
		exe := filepath.Join(u.TargetDir, setup.AppExe)
		_ = u.System.LaunchDetached(exe)
	}
	if u.OnClose != nil {
		u.OnClose()
	}
}

// View mounts the self-hosted Arc installer/uninstaller interface.
func (u *SetupUI) View() {
	c := ui.Current()
	u.ensureSignals()
	ui.OnCleanup(func() { designStore.Delete(c) })

	ui.Shortcut(0, ui.KeyEscape, func() {
		if u.Stage() != "working" && u.OnClose != nil {
			u.OnClose()
		}
	})

	ui.DynamicOn(func() string {
		u.rev.Get()
		dark := u.isDark(c)
		vib := c.Vibrancy().Get()
		u.mu.Lock()
		st, errTxt := u.stage, u.errText
		u.mu.Unlock()
		return string(u.Mode) + "|" + u.Lang + "|" + st + "|" + errTxt + "|" + boolTag(dark) + "|" + boolTag(vib)
	}, func(string) {
		d := u.tokens(c)
		u.configureTheme(c, d)
		vib := c.Vibrancy().Peek()

		root := ui.Column().Key("setup-root").Style(s.Width(s.Fill), s.Height(s.Fill))
		if vib {
			c.Root().Style(s.Background(s.Transparent))
			root.Style(s.Background(s.Transparent))
		} else {
			root.Style(s.Background(shellChrome(d)))
		}

		root.Children(func() {
			u.viewTitleBar(c, d)
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(shellChrome(d)), s.Padding(4, 12, 12, 12)).Children(func() {
				card := ui.Column().Key("setup-card").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
				applyWorkspaceCard(card, d, workspacePaneBg(d)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(20, 22, 14, 22), s.Gap(14)).Children(func() {
						u.viewBody(d)
					})
					u.viewFooter(d)
				})
			})
		})
	})
}

func boolTag(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func (u *SetupUI) viewTitleBar(c *ui.Context, d designTokens) {
	bar := c.TitleBar()
	size := c.Size()
	layout := func() titleBarLayout { return applicationTitleBarLayout(size.Get().Width, bar.Get()) }
	ui.Row().Key("setup-titlebar").Style(
		s.NoShrink(true), s.Width(s.Fill), s.Background(shellChrome(d)), s.Gap(8), s.Align(s.Center),
		s.Height(func() s.Length { return s.Px(layout().Height) }),
		s.Padding(func() s.Edges { return s.Pad(0, layout().RightPadding+8, 0, 14) }),
	).Children(func() {
		if src := brandIcon(); src != nil {
			ui.Image(func() ui.ImageSource { return src }).Style(s.Width(16), s.Height(16), s.Radius(4), s.Overflow(s.Clip), s.NoShrink(true))
		} else {
			ui.Icon(iconSVG("terminal")).Style(s.FontSize(iconSm), s.TextColor(d.Accent))
		}
		ui.Text("Lite WSL").Style(s.FontSize(metaSize), s.FontWeight(600), s.TextColor(d.Text), s.SingleLine(true))
		badge("v"+u.Version, d.Text2, d.SubtleFill)
		ui.Box().Key("setup-titlebar-drag").Style(s.Grow(1), s.Height(s.Fill)).Role(ui.RoleGroup).Label(u.t("Application title bar drag area")).DragWindow()
	})
}

func (u *SetupUI) viewBody(d designTokens) {
	stage := u.Stage()
	errText := u.ErrorText()
	isUpgrade := u.Mode == SetupModeInstall && setup.IsUpgrade(strings.TrimSpace(u.targetDirSig.Peek()))

	switch stage {
	case "working":
		title := u.t("Installing Lite WSL…")
		iconName := "install"
		accent := d.Accent
		if u.Mode == SetupModeUninstall {
			title = u.t("Uninstalling Lite WSL…")
			iconName = "trash"
			accent = d.Danger
		}
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Justify(s.Center), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
				u.heroBadge(d, iconName, accent, 48)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Text(title).Style(s.FontSize(20), s.FontWeight(600), s.TextColor(d.Text), s.SingleLine(true))
					ui.Text(func() string {
						if txt := u.stageSig.Get(); txt != "" {
							return txt
						}
						return u.t("Checking running processes…")
					}).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.SingleLine(true))
				})
			})
			arcMeterOf("setup-progress", func() float32 { return u.progressSig.Get() }, accent)
			ui.Text(u.t("Please keep this window open while it runs")).Style(s.FontSize(captionSize), s.TextColor(d.Text4))
		})

	case "done":
		title := u.t("Installation complete")
		if isUpgrade {
			title = u.t("Upgrade complete")
		}
		desc := u.t("Lite WSL is ready at %s", u.TargetDir)
		if u.Mode == SetupModeUninstall {
			title = u.t("Uninstall complete")
			desc = u.t("Lite WSL has been cleanly removed from your system.")
		}
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Justify(s.Center), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
				u.heroBadge(d, "check", d.Success, 48)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Text(title).Style(s.FontSize(20), s.FontWeight(600), s.TextColor(d.Text), s.SingleLine(true))
					ui.Text(desc).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.4))
				})
			})
			if u.Mode == SetupModeInstall {
				u.setupOptionCard(d, func() {
					u.setupOptionRow(d, u.launchSig, "setup-launch-now", u.t("Launch Lite WSL now"), u.t("Open the main window as soon as installation finishes"))
				})
			}
		})

	default: // "ready"
		if u.Mode == SetupModeUninstall {
			u.viewUninstallReady(d, errText)
		} else {
			u.viewInstallReady(d, isUpgrade, errText)
		}
	}
}

// heroBadge 渲染头部图标徽章：品牌图标直接使用应用图标本身，其余图标放在主题色浅底徽章内。
func (u *SetupUI) heroBadge(d designTokens, iconName string, accent s.Color, size float32) {
	if iconName == "brand" {
		if src := brandIcon(); src != nil {
			ui.Image(func() ui.ImageSource { return src }).Style(s.Width(size), s.Height(size), s.Radius(12), s.Overflow(s.Clip), s.NoShrink(true))
			return
		}
		iconName = "terminal"
	}
	ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(12),
		s.Background(mix(d.Surface, accent, 0.16)),
		s.BorderWidth(1), s.BorderColor(mix(d.Line1, accent, 0.28)),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Icon(iconSVG(iconName)).Style(s.FontSize(size*0.48), s.TextColor(accent))
	})
}

// setupHero 渲染页面头部：大图标、标题与说明副标题。
func (u *SetupUI) setupHero(d designTokens, iconName string, accent s.Color, title, subtitle string) {
	ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
		u.heroBadge(d, iconName, accent, 48)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(title).Style(s.FontSize(20), s.FontWeight(600), s.TextColor(d.Text), s.SingleLine(true))
			ui.Text(subtitle).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
		})
	})
}

// setupOptionCard 承载一组带说明的开关选项，行间用发丝线分隔。
func (u *SetupUI) setupOptionCard(d designTokens, rows func()) {
	ui.Column().Key("setup-options").Style(
		s.Width(s.Fill), s.Radius(cardRadius), s.Overflow(s.Clip),
		s.Background(d.Surface), s.BorderWidth(1), s.BorderColor(d.Line1),
	).Children(rows)
}

// setupOptionRow 渲染一行带标题、说明与开关的选项，开关直接绑定 SetupUI 的信号。
func (u *SetupUI) setupOptionRow(d designTokens, sig *ui.Signal[bool], key, title, desc string) ui.Element {
	var sw ui.Element
	ui.Row().Style(s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(bodySize), s.FontWeight(500), s.TextColor(d.Text))
			ui.Text(desc).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
		})
		sw = ui.Switch(sig, "").Key(key).Label(title)
	})
	return sw
}

func (u *SetupUI) viewInstallReady(d designTokens, isUpgrade bool, errText string) {
	title := u.t("Install Lite WSL")
	subtitle := u.t("Version v%s · Fresh install", u.Version)
	if isUpgrade {
		title = u.t("Upgrade Lite WSL")
		subtitle = u.t("Version v%s · In-place upgrade preserves your settings and data", u.Version)
	}

	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).Children(func() {
		u.setupHero(d, "brand", d.Accent, title, subtitle)

		if errText != "" {
			notice(errText, true)
		}

		// Target path group
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text(u.t("Install location")).Style(s.FontSize(metaSize), s.FontWeight(500), s.TextColor(d.Text2))
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				inp := ui.TextInput(u.targetDirSig).Key("setup-target-dir").Label(u.t("Install location")).
					Style(s.Grow(1), s.MinWidth(0), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius),
						s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.Focused(s.BorderColor(d.Accent)),
						s.Font(monoFont), s.FontSize(metaSize))
				inp.OnChange(func() { u.TargetDir = u.targetDirSig.Peek() })
				browse := actionButton(u.tc("Change…", "setup"), "folder", secondary).Key("setup-browse")
				browse.Disabled(u.ChooseDir == nil)
				browse.OnClick(func() {
					if u.ChooseDir == nil {
						return
					}
					u.ChooseDir(u.targetDirSig.Peek(), func(path string, err error) {
						if err == nil && strings.TrimSpace(path) != "" {
							u.TargetDir = path
							u.targetDirSig.Set(path)
							u.bump()
						}
					})
				})
			})
		})

		// Options card
		u.setupOptionCard(d, func() {
			u.setupOptionRow(d, u.desktopSig, "setup-opt-desktop", u.t("Create desktop shortcut"), u.t("Place a Lite WSL icon on your desktop"))
			insetSeparator()
			u.setupOptionRow(d, u.startMenuSig, "setup-opt-startmenu", u.t("Create Start Menu shortcuts"), u.t("Find and launch Lite WSL from the Start menu"))
			insetSeparator()
			u.setupOptionRow(d, u.startupSig, "setup-opt-startup", u.t("Launch at startup"), u.t("Run Lite WSL automatically when you sign in to Windows")).
				OnChange(func() {
					if !u.startupSig.Peek() {
						u.silentSig.Set(false)
					}
				})
			insetSeparator()
			silentDisabled := func() bool { return !u.startupSig.Get() }
			u.setupOptionRow(d, u.silentSig, "setup-opt-silent", u.t("Start minimized"), u.t("Stay in the system tray without opening the main window")).
				Disabled(silentDisabled).AccessDisabled(silentDisabled)
		})
	})
}

func (u *SetupUI) viewUninstallReady(d designTokens, errText string) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).Children(func() {
		u.setupHero(d, "trash", d.Danger, u.t("Uninstall Lite WSL"), u.t("Removes the application files, shortcuts, and Windows uninstall entry."))

		if errText != "" {
			notice(errText, true)
		}

		ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(4), s.Radius(cardRadius), s.Background(d.Surface), s.BorderWidth(1), s.BorderColor(d.Line1)).Children(func() {
			ui.Text(u.t("Installed location")).Style(s.FontSize(captionSize), s.FontWeight(500), s.TextColor(d.Text3))
			ui.Text(u.TargetDir).Style(s.Font(monoFont), s.FontSize(metaSize), s.TextColor(d.Text), s.SingleLine(true))
		})

		if strings.TrimSpace(u.UserDataDir) != "" {
			u.setupOptionCard(d, func() {
				u.setupOptionRow(d, u.removeSig, "setup-remove-data", u.t("Also remove user settings and custom actions"), u.t("Never touches any WSL distributions or VHDX files; only removes %s", u.UserDataDir))
			})
		}
	})
}

func (u *SetupUI) viewFooter(d designTokens) {
	stage := u.Stage()
	errText := u.ErrorText()
	isUpgrade := u.Mode == SetupModeInstall && setup.IsUpgrade(strings.TrimSpace(u.targetDirSig.Peek()))

	ui.Row().Style(
		s.NoShrink(true), s.Width(s.Fill), s.Padding(12, 18), s.Gap(8), s.Align(s.Center),
		s.Background(d.WellBg), s.BorderWidth(1, 0, 0, 0), s.BorderColor(d.Line1),
	).Children(func() {
		if stage == "ready" && u.Mode == SetupModeInstall {
			ui.Text(u.t("You can change startup options later in Settings")).Style(s.Grow(1), s.MinWidth(0), s.FontSize(captionSize), s.TextColor(d.Text4), s.SingleLine(true))
		} else {
			ui.Spacer()
		}
		langLabel := "EN"
		if u.Lang == "en" {
			langLabel = "中文"
		}
		actionButton(langLabel, "globe", ghost).Key("setup-lang").Disabled(stage == "working").OnClick(func() {
			if u.Lang == "en" {
				u.Lang = "zh"
			} else {
				u.Lang = "en"
			}
			u.bump()
		})
		switch stage {
		case "done":
			actionButton(u.t("Finish"), "check", primary).Key("setup-finish").OnClick(func() {
				u.finishAndClose()
			})
		case "working":
			// Non-cancelable while atomic writes/registry updates are in progress.
			ui.Text(u.t("Checking running processes…")).Style(s.FontSize(captionSize), s.TextColor(d.Text4), s.Opacity(0))
		default:
			actionButton(u.t("Cancel"), "", ghost).Key("setup-cancel").OnClick(func() {
				if u.OnClose != nil {
					u.OnClose()
				}
			})
			if u.Mode == SetupModeUninstall {
				label := u.t("Uninstall")
				if errText != "" {
					label = u.t("Retry")
				}
				actionButton(label, "trash", dangerSolid).Key("setup-primary").OnClick(func() { u.runWork() })
			} else {
				label := u.tc("Install", "setup")
				if isUpgrade {
					label = u.t("Upgrade")
				}
				if errText != "" {
					label = u.t("Retry")
				}
				actionButton(label, "install", primary).Key("setup-primary").OnClick(func() { u.runWork() })
			}
		}
	})
}

// SetupIdleDuration keeps the uninstaller window alive briefly before exit if needed.
const SetupIdleDuration = 150 * time.Millisecond
