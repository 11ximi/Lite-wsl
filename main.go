package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync/atomic"
	"time"

	kitplatform "github.com/11ximi/lite-kit/platform"
	"github.com/egoist/mygo"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/app"
	"lite-wsl/internal/config"
	"lite-wsl/internal/platform"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/setup"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

func configureRuntimeMemory() {
	// 面向常驻托盘的轻量桌面壳：收紧 GC 触发阈值与软上限，保持堆紧凑。
	debug.SetGCPercent(40)
	debug.SetMemoryLimit(32 << 20)
}

func main() {
	configureRuntimeMemory()
	demo := flag.Bool("demo", false, "使用模拟数据预览界面，不访问真实 WSL")
	dataOverride := flag.String("data-dir", "", "指定独立应用数据目录")
	var sf setupFlags
	addSetupFlags(flag.CommandLine, &sf)
	minimizedStart := flag.Bool("minimized", false, "静默启动：仅驻留系统托盘，不显示主窗口")
	flag.Parse()

	if setup.IsUninstallerName(os.Args[0]) {
		sf.uninstall = true
	}
	if sf.setup || sf.uninstall || sf.worker {
		runSetupCommand(sf)
		return
	}
	processStarted := time.Now()
	if runtime.GOOS != "windows" && !*demo {
		log.Fatal("正式运行仅支持 Windows；Linux/WSL 请显式使用 --demo")
	}

	mygo.App.SetName("Lite WSL")
	dataDir := *dataOverride
	if dataDir == "" {
		if *demo {
			var e error
			dataDir, e = os.MkdirTemp("", "lite-wsl-demo-")
			if e != nil {
				log.Fatal(e)
			}
			defer os.RemoveAll(dataDir)
		} else {
			if dir, e := mygo.App.Path(mygo.PathUserData); e == nil && dir != "" {
				dataDir = dir
			} else {
				base, e := os.UserConfigDir()
				if e != nil {
					log.Fatal(e)
				}
				dataDir = filepath.Join(base, "Lite WSL")
			}
		}
	}

	if e := os.MkdirAll(dataDir, 0700); e != nil {
		log.Fatal(e)
	}

	client := wsl.New(platform.ExecRunner{})
	client.Registry = platform.Registrations
	var backend app.Backend = app.Real{Client: client}
	if *demo {
		backend = app.NewDemo()
	}

	acts := actions.NewService(filepath.Join(dataDir, "actions.json"))
	loadErr := acts.Load()
	store := settings.NewStore(dataDir)
	a := app.New(backend, store, acts, tasks.NewManager())
	a.Demo = *demo
	home, _ := os.UserHomeDir()
	a.WSLConfigPath = config.WSLConfigPath(home)
	if *demo {
		a.WSLConfigPath = filepath.Join(dataDir, ".wslconfig")
	}
	a.LoadWSLConfig()
	if loadErr != nil {
		a.Toast = loadErr.Error()
	}
	// 开机自启以 Windows 当前用户 Run 注册表项为准：启动时用它校准设置页显示，
	// 设置保存时再写回，避免安装向导写入后与应用设置不一致。
	if runtime.GOOS == "windows" && !*demo {
		sys := setup.DefaultSystem()
		if enabled, silent := sys.ReadAutostart(); enabled != a.Settings.LaunchAtStartup || silent != a.Settings.StartMinimized {
			a.Settings.LaunchAtStartup, a.Settings.StartMinimized = enabled, silent
		}
		a.StartupApply = func(enabled, silent bool) error {
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			return sys.SetAutostart(filepath.Dir(exe), enabled, silent)
		}
	}
	a.ThemeApply = func(name string) {
		if name == "system" {
			mygo.Theme.SetSource(mygo.ThemeSystem)
			return
		}
		mygo.Theme.SetSource(themeSource(name))
	}
	a.SystemDark = mygo.Theme.IsDark
	a.ApplyTheme()

	appContext, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()
	a.Context = appContext
	refreshRequests := make(chan struct{}, 1)
	var poller *app.Poller
	mygo.App.SetName("Lite WSL")
	mygo.App.WhenReady(func() {
		var alive atomic.Bool
		alive.Store(true)
		var updater *app.AutoUpdater
		if !*demo {
			updater = app.NewAutoUpdater(a, platform.ExecRunner{}, app.CurrentVersion(), runtime.GOARCH)
			a.Updates = updater
		}
		opts := mainWindowOptions(a)
		// 静默启动由 --minimized 触发（开机自启 Run 项带同一参数）：窗口先不显示，
		// 托盘初始化失败时再回退显示窗口，避免用户失去入口。
		opts.Hidden = *minimizedStart
		if *minimizedStart {
			a.SetWindowVisible(false)
		}
		win := mygo.NewWindow(opts)
		if e := win.SetIcon(app.WindowIcon()); e != nil {
			log.Println("窗口图标不可用:", e)
		}
		a.MaterialApply = func(mode string, _ float64) {
			if !alive.Load() {
				return
			}
			vib := windowVibrancyFor(mode, kitplatform.SupportsSystemMaterial())
			win.SetVibrancy(vib)
			bg := windowBackgroundFor(mode, runtime.GOOS != "linux", kitplatform.SupportsSystemMaterial())
			win.SetBackgroundColor(bg)
		}
		a.Dispatch = func(f func()) {
			if !alive.Load() {
				return
			}
			win.Update(func() {
				if alive.Load() {
					f()
				}
			})
		}
		a.Invalidate = func() {
			if alive.Load() {
				win.Invalidate()
			}
		}

		var tray *mygo.Tray
		showWindow := func() {
			if win.IsMinimized() {
				win.Restore()
			}
			win.Show()
			win.Focus()
			if poller != nil {
				poller.Configure(time.Duration(a.Settings.PollSeconds)*time.Second, true)
			}
		}
		a.OnQuitPrompt = showWindow
		a.Notify = func(title, body string) {
			n := mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: body})
			n.OnClick(func() { showWindow() })
			if err := n.Show(); err != nil {
				log.Println("桌面通知不可用:", err)
			}
		}
		a.CopyText = func(text string) { mygo.Clipboard.WriteText(text) }
		trayRefresh := func() { a.Refresh() }
		trayQuit := func() { a.RequestQuit() }
		setupTray := func() {
			tr, err := a.SetupTray(showWindow, trayRefresh, trayQuit)
			if err == nil {
				tray = tr
			}
		}
		setupTray()
		if *minimizedStart && tray == nil {
			win.Show()
			win.Focus()
		}

		// quitting 区分用户主动退出与普通关窗；退出时 OnClose 不能再拦成托盘。
		var quitting atomic.Bool
		win.OnClose(func(e *mygo.CloseEvent) {
			if shouldHideOnClose(a.Settings.CloseToTray, tray != nil, quitting.Load()) {
				e.PreventDefault()
				win.Hide()
				if poller != nil {
					poller.Configure(time.Duration(a.Settings.PollSeconds)*time.Second, false)
				}
				return
			}
			// 最后窗口关闭后再进入 OnBeforeQuit 已无法显示确认框；在销毁前拦截长任务。
			if shouldPromptBusyOnClose(a.Tasks != nil && a.Tasks.BusyAny(), quitting.Load()) {
				e.PreventDefault()
				win.Show()
				win.Focus()
				a.Confirm = &app.Confirm{Kind: "quit"}
				a.NotifyChanged()
			}
		})
		a.OnQuitConfirmed = func() { quitting.Store(true); mygo.App.Quit() }
		a.OnRelaunchConfirmed = func() { quitting.Store(true); mygo.App.Relaunch() }
		mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
			if quitting.Load() {
				return
			}
			if e.SessionEnding {
				quitting.Store(true)
				return
			}
			if a.Tasks == nil || !a.Tasks.BusyAny() {
				quitting.Store(true)
				return
			}
			// 窗口已经销毁时无法展示确认框，直接放行退出；正常关窗已在 OnClose 提前拦截。
			if !alive.Load() {
				quitting.Store(true)
				return
			}
			e.PreventDefault()
			showWindow()
			a.Confirm = &app.Confirm{Kind: "quit"}
			a.NotifyChanged()
		})
		mygo.App.OnQuitCanceled(func() { quitting.Store(false); a.Confirm = nil; a.NotifyChanged() })
		hideTrimmer := kitplatform.NewIdleTrimmer(kitplatform.DefaultIdleTrimDelay, func() bool {
			return alive.Load() && (!win.IsVisible() || win.IsMinimized())
		})
		cancelHideTrim := hideTrimmer.Cancel
		scheduleHideTrim := hideTrimmer.Schedule

		win.OnClosed(func() {
			alive.Store(false)
			hideTrimmer.Close()
			cancelApp()
			if poller != nil {
				poller.Stop()
			}
			if updater != nil {
				updater.Close()
			}
		})
		mygo.App.OnQuit(func() {
			alive.Store(false)
			hideTrimmer.Close()
			cancelApp()
			if poller != nil {
				poller.Stop()
			}
			if tray != nil {
				tray.Destroy()
			}
			if updater != nil {
				updater.Close()
			}
		})

		var pending app.Snapshot
		var snapshotErr error
		poller = app.NewPoller(time.Duration(a.Settings.PollSeconds)*time.Second, func(ctx context.Context) (map[string]wsl.Resources, string) {
			// 25 秒预算只约束这一轮等待：到期时采样结果降级为提示，不清空已拿到的列表与部分资源。
			ctx, cancel := context.WithTimeout(ctx, app.SnapshotTimeout)
			defer cancel()
			pending, snapshotErr = app.FetchSnapshot(ctx, backend, a.NeedsResourceSample())
			return pending.Resources, pending.Note
		}, func(_ map[string]wsl.Resources, _ string) {
			snap, fetchErr := pending, snapshotErr
			if !alive.Load() {
				return
			}
			mygo.RunOnMain(func() {
				if !alive.Load() || !poller.Active() {
					return
				}
				changed := false
				if fetchErr != nil {
					a.Loading = false
					if a.ListErr != fetchErr.Error() {
						a.ListErr = fetchErr.Error()
						changed = true
					}
				} else {
					changed = a.ApplySnapshot(snap)
				}
				if changed {
					a.SyncTray(tray, showWindow, trayRefresh, trayQuit)
					a.NotifyChanged()
				}
			})
		})
		win.OnShow(func() {
			cancelHideTrim()
			a.SetWindowVisible(true)
			if poller != nil {
				poller.Configure(time.Duration(a.Settings.PollSeconds)*time.Second, true)
			}
		})
		win.OnHide(func() {
			a.SetWindowVisible(false)
			if poller != nil {
				poller.Configure(time.Duration(a.Settings.PollSeconds)*time.Second, false)
			}
			scheduleHideTrim()
		})
		win.OnFocus(func() {
			cancelHideTrim()
			a.SetWindowVisible(true)
			if poller != nil {
				poller.Configure(time.Duration(a.Settings.PollSeconds)*time.Second, true)
			}
		})
		win.OnBlur(func() {
			if !win.IsVisible() || win.IsMinimized() {
				a.SetWindowVisible(false)
				scheduleHideTrim()
			}
			if poller != nil {
				poller.Configure(time.Duration(a.Settings.PollSeconds)*time.Second, false)
			}
		})
		a.ChoosePath = func(kind string, apply func(string, error)) {
			go func() {
				path := ""
				var err error
				if kind == "save-tar" || kind == "save-json" {
					ext := "tar"
					if kind == "save-json" {
						ext = "json"
					}
					path, err = mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: win, DefaultPath: "backup." + ext, Filters: []mygo.FileFilter{{Name: ext, Extensions: []string{ext}}}})
				} else {
					paths, e := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Directory: kind == "new-directory" || kind == "directory"})
					err = e
					if len(paths) > 0 {
						path = paths[0]
					}
				}
				if !alive.Load() {
					return
				}
				win.Update(func() {
					if alive.Load() {
						apply(path, err)
					}
				})
			}()
		}
		a.RuntimeApply = func(s settings.Settings) {
			client.ConfigureLaunchers(s.TerminalCommand, s.IDEPath)
			poller.Configure(time.Duration(s.PollSeconds)*time.Second, win.IsVisible())
		}
		a.RuntimeApply(a.Settings)
		// 完成回调只通知轮询器，不从任务 goroutine 读取界面状态。
		a.RequestRefresh = func() {
			select {
			case refreshRequests <- struct{}{}:
			default:
			}
		}
		go func() {
			for {
				select {
				case <-appContext.Done():
					return
				case <-refreshRequests:
					poller.Refresh()
					if updater != nil {
						updater.ResumeAuto()
					}
				}
			}
		}()
		a.Loading = true
		if os.Getenv("LITE_WSL_STARTUP_LOG") != "" {
			_ = os.WriteFile(os.Getenv("LITE_WSL_STARTUP_LOG"), []byte(fmt.Sprintf("main_start=%s window_ready=%s elapsed_ms=%.1f endpoint=window_content_created\n", processStarted.Format(time.RFC3339Nano), time.Now().Format(time.RFC3339Nano), float64(time.Since(processStarted).Microseconds())/1000)), 0600)
		}
		if *minimizedStart {
			poller.Configure(time.Duration(a.Settings.PollSeconds)*time.Second, false)
		}
		poller.Start(appContext)
		if updater != nil {
			updater.CheckAuto()
		}

	})
	if e := mygo.App.Run(); e != nil {
		log.Fatal(e)
	}
}

// shouldHideOnClose 只拦截普通关窗；主动退出和系统会话结束时必须放行。
func shouldHideOnClose(closeToTray, trayAvailable, quitting bool) bool {
	return closeToTray && trayAvailable && !quitting
}

// shouldPromptBusyOnClose 在窗口销毁前拦截仍有长任务的关闭请求。
func shouldPromptBusyOnClose(busy, quitting bool) bool { return busy && !quitting }

// themeSource 在任何 App 就绪检查之前就能决定原生外观来源。
// 固定主题按自身深浅选择，system 交给 MyGo 跟随系统。
func themeSource(name string) mygo.ThemeSource {
	if name == "system" {
		return mygo.ThemeSystem
	}
	if theme.IsDark(name, false) {
		return mygo.ThemeDark
	}
	return mygo.ThemeLight
}

func windowVibrancyFor(mode string, systemMaterial bool) mygo.Vibrancy {
	if (mode == "" || mode == "glass") && systemMaterial {
		return mygo.VibrancyGlass
	}
	return mygo.VibrancyNone
}

func windowBackgroundFor(mode string, materialAvail, systemMaterial bool) string {
	if mode == "" {
		mode = "glass"
	}
	if materialAvail && (mode == "transparent" || (mode == "glass" && systemMaterial)) {
		return "#00000000"
	}
	return ""
}

// mainWindowOptions 保留原生窗口边缘、阴影与三键，使用 36px 简洁顶栏并对齐 lite-music 的透明玻璃配置。
// Windows 11 22H2+ 默认启用原生 Glass/Acrylic 材质；Win10/Win11 21H2 由窗口内着色器玻璃或透明模式承接。
func mainWindowOptions(a *app.App) mygo.WindowOptions {
	mode := "glass"
	if a != nil && a.Settings.WindowMaterial != "" {
		mode = a.Settings.WindowMaterial
	}
	sysMat := kitplatform.SupportsSystemMaterial()
	matAvail := runtime.GOOS != "linux"
	return mygo.WindowOptions{
		Title:           "Lite WSL",
		TitleBarStyle:   mygo.TitleBarHidden,
		TitleBarHeight:  36,
		Width:           1220,
		Height:          800,
		MinWidth:        960,
		MinHeight:       640,
		Vibrancy:        windowVibrancyFor(mode, sysMat),
		Transparent:     matAvail,
		BackgroundColor: windowBackgroundFor(mode, matAvail, sysMat),
		Content:         mainContent(a),
	}
}
