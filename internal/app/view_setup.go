package app

import (
	"context"
	"errors"
	"strings"
	"sync"

	kitsetup "github.com/11ximi/lite-kit/setup"
	"github.com/11ximi/lite-ui/icons"
	"github.com/11ximi/lite-ui/setupui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/i18n"
	"lite-wsl/internal/setup"
)

// SetupMode identifies whether the setup window installs or uninstalls Lite WSL.
type SetupMode string

const (
	SetupModeInstall   SetupMode = "install"
	SetupModeUninstall SetupMode = "uninstall"
)

// SetupUI adapts the shared github.com/11ximi/lite-ui/setupui window for Lite WSL.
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

	mu    sync.Mutex
	inner *setupui.UI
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
	}
}

func (u *SetupUI) t(text string, args ...any) string { return i18n.TFor(u.Lang, text, args...) }
func (u *SetupUI) tc(text, ctx string, args ...any) string {
	return i18n.TCFor(u.Lang, text, ctx, args...)
}

func (u *SetupUI) buildConfig() setupui.Config {
	mode := kitsetup.ModeInstall
	if u.Mode == SetupModeUninstall {
		mode = kitsetup.ModeUninstall
	}
	eng := &wslSetupEngine{
		sys:         u.System,
		version:     u.Version,
		userDataDir: u.UserDataDir,
	}
	cfg := setupui.Config{
		AppName:             setup.AppName,
		AppExeName:          setup.AppExe,
		InstallDirName:      "LiteWsl",
		Version:             u.Version,
		FallbackIcon:        "terminal",
		BrandIcon:           wslBrandIcon,
		WindowIcon:          WindowIcon(),
		Lang:                u.Lang,
		UserDataDir:         u.UserDataDir,
		SupportsSilentStart: true,
		Sync:                u.Sync,
		Options: kitsetup.Options{
			Mode:               mode,
			Source:             u.SourceDir,
			Dir:                u.TargetDir,
			Desktop:            u.DesktopShortcut,
			DesktopSet:         true,
			StartMenu:          u.StartMenu,
			StartMenuSet:       true,
			AutoStart:          u.LaunchAtStartup,
			AutoStartSet:       true,
			AutoStartSilent:    u.StartMinimized,
			AutoStartSilentSet: true,
			RemoveUserData:     u.RemoveUserData,
		},
		Engine:     eng,
		SystemDark: u.SystemDark,
		Dispatch:   u.Dispatch,
		ChooseDir:  u.ChooseDir,
		OnClose:    u.OnClose,
		RemoveDataTitle: setupui.LocalizedText{
			EN: "Also remove user settings and custom actions",
			ZH: "同时删除用户设置与自定义命令",
		},
		FormatError: func(err error, lang string) string {
			var running *setup.ErrAppRunning
			if errors.As(err, &running) {
				return i18n.TFor(lang, "%s is currently running. Quit it from the system tray and try again.", running.Process)
			}
			return ""
		},
	}
	if strings.TrimSpace(u.UserDataDir) != "" {
		cfg.RemoveDataSubtitle = setupui.LocalizedText{
			EN: i18n.TFor("en", "Never touches any WSL distributions or VHDX files; only removes %s", u.UserDataDir),
			ZH: i18n.TFor("zh", "Never touches any WSL distributions or VHDX files; only removes %s", u.UserDataDir),
		}
	}
	return cfg
}

func (u *SetupUI) ensureInner() *setupui.UI {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.inner != nil {
		return u.inner
	}
	u.inner = setupui.New(u.buildConfig())
	return u.inner
}

// RunWindow launches the shared native setup window via lite-ui/setupui.RunWindow.
func (u *SetupUI) RunWindow() error {
	return setupui.RunWindow(u.buildConfig())
}

func wslBrandIcon(size float32) ui.Element {
	if src := brandIcon(); src != nil {
		radius := float32(12)
		if size <= 20 {
			radius = 4
		}
		return ui.Image(func() ui.ImageSource { return src }).Style(
			s.Width(size), s.Height(size), s.Radius(radius), s.Overflow(s.Clip), s.NoShrink(true),
		)
	}
	return ui.Icon(icons.Get("terminal")).Style(s.FontSize(size*0.65), s.NoShrink(true))
}

// Stage returns the current setup stage ("ready", "working", or "done").
func (u *SetupUI) Stage() string {
	return string(u.ensureInner().Stage())
}

// ErrorText returns the current inline error text.
func (u *SetupUI) ErrorText() string {
	return u.ensureInner().ErrorText()
}

// PreventClose reports whether closing the window should be blocked while work runs.
func (u *SetupUI) PreventClose() bool {
	return u.ensureInner().PreventClose()
}

// PreferredWindowSize returns the tailored setup window dimensions for the active mode.
func (u *SetupUI) PreferredWindowSize() (int, int) {
	return u.ensureInner().PreferredWindowSize()
}

// View mounts the shared Arc installer/uninstaller interface.
func (u *SetupUI) View() {
	u.ensureInner().View()
}

type wslSetupEngine struct {
	sys         setup.System
	version     string
	userDataDir string
}

func (e *wslSetupEngine) DefaultDir() string {
	return e.sys.DefaultInstallDir()
}

func (e *wslSetupEngine) IsInstalled(dir string) bool {
	return setup.IsUpgrade(dir)
}

func (e *wslSetupEngine) ReadAutoStart() (bool, bool) {
	return e.sys.ReadAutostart()
}

func (e *wslSetupEngine) Install(ctx context.Context, opts kitsetup.Options, progress func(kitsetup.Progress)) error {
	return setup.Install(ctx, e.sys, setup.InstallOptions{
		SourceDir:       opts.Source,
		TargetDir:       opts.Dir,
		Version:         e.version,
		DesktopShortcut: opts.Desktop,
		StartMenu:       opts.StartMenu,
		LaunchAtStartup: opts.AutoStart,
		StartMinimized:  opts.AutoStartSilent,
	}, func(stage string, frac float32) {
		if progress != nil {
			label := stage
			if frac >= 1 {
				label = "done"
			}
			progress(kitsetup.Progress{Label: label, Fraction: float64(frac)})
		}
	})
}

func (e *wslSetupEngine) Uninstall(ctx context.Context, opts kitsetup.Options, progress func(kitsetup.Progress)) error {
	return setup.Uninstall(ctx, e.sys, setup.UninstallOptions{
		TargetDir:      opts.Dir,
		RemoveUserData: opts.RemoveUserData,
		UserDataDir:    e.userDataDir,
	}, func(stage string, frac float32) {
		if progress != nil {
			label := stage
			if frac >= 1 {
				label = "done"
			}
			progress(kitsetup.Progress{Label: label, Fraction: float64(frac)})
		}
	})
}

func (e *wslSetupEngine) HandOffUninstall(ctx context.Context, opts kitsetup.Options) error {
	return setup.HandOffUninstall(ctx, e.sys, setup.UninstallOptions{
		TargetDir:      opts.Dir,
		RemoveUserData: opts.RemoveUserData,
		UserDataDir:    e.userDataDir,
	}, opts.Silent)
}

func (e *wslSetupEngine) Launch(exe, _ string) error {
	return e.sys.LaunchDetached(exe)
}
