package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/app"
	"lite-wsl/internal/setup"
)

// setupFlags 是安装/卸载入口的命令行参数。
// 必须包含 lite-kit 卸载交接进程会传入的 --wait-pid 与 --remove-user-data，
// 否则标准 flag 解析会以未知参数直接退出，导致交接后的卸载静默失败。
type setupFlags struct {
	setup, uninstall, worker, silent bool
	source, dir                      string
	removeData                       bool
	waitPID                          int
}

// addSetupFlags 在 fs 上注册安装/卸载入口参数。
func addSetupFlags(fs *flag.FlagSet, f *setupFlags) {
	fs.BoolVar(&f.setup, "setup", false, "启动自研图形安装向导")
	fs.BoolVar(&f.uninstall, "uninstall", false, "启动自研图形卸载向导")
	fs.BoolVar(&f.worker, "uninstall-worker", false, "由卸载流程在临时目录启动的清理进程")
	fs.BoolVar(&f.silent, "silent", false, "无界面静默安装或卸载")
	fs.StringVar(&f.source, "source", "", "安装源目录（默认使用当前程序所在目录）")
	fs.StringVar(&f.dir, "dir", "", "安装或卸载目标目录")
	fs.BoolVar(&f.removeData, "remove-data", false, "卸载时同时删除用户配置目录")
	fs.BoolVar(&f.removeData, "remove-user-data", false, "卸载时同时删除用户配置目录（lite-kit 交接参数）")
	fs.IntVar(&f.waitPID, "wait-pid", 0, "卸载清理进程等待退出的父进程 PID")
}

// exitSetupError 把安装/卸载失败统一报告到 stderr 并以稳定退出码结束。
func exitSetupError(err error) {
	var running *setup.ErrAppRunning
	if errors.As(err, &running) {
		fmt.Fprintf(os.Stderr, "%s 正在运行，请先退出后再试。\n", running.Process)
		os.Exit(2)
	}
	fmt.Fprintf(os.Stderr, "操作失败: %v\n", err)
	os.Exit(1)
}

func runSetupCommand(f setupFlags) {
	isSetup, isUninstall, isWorker, silent := f.setup, f.uninstall, f.worker, f.silent
	sourceDir, targetDir, removeData, waitPID := f.source, f.dir, f.removeData, f.waitPID
	sys := setup.DefaultSystem()
	exePath, _ := sys.ExecutablePath()
	exeDir := filepath.Dir(exePath)

	if strings.TrimSpace(sourceDir) == "" {
		sourceDir = exeDir
	}
	userDataDir := ""
	if base, err := os.UserConfigDir(); err == nil && base != "" {
		userDataDir = filepath.Join(base, "Lite WSL")
	}

	if isUninstall && !isWorker {
		if strings.TrimSpace(targetDir) == "" {
			if installed := sys.ReadInstalledDir(); installed != "" {
				targetDir = installed
			} else {
				targetDir = exeDir
			}
		}
		// 静默卸载优先走 lite-kit 同卷零拷贝快速卸载（跨卷自动回退 --uninstall-worker）。
		if silent {
			err := setup.HandOffUninstall(context.Background(), sys, setup.UninstallOptions{
				TargetDir:      targetDir,
				RemoveUserData: removeData,
				UserDataDir:    userDataDir,
			}, true)
			if err != nil {
				exitSetupError(err)
			}
			return
		}
		// Windows 锁住运行中的可执行文件：若图形卸载从安装目录内启动，
		// 先拷贝到唯一临时文件拉起 --uninstall-worker，再立即退出解锁目标文件。
		if runtime.GOOS == "windows" && strings.EqualFold(filepath.Clean(exeDir), filepath.Clean(targetDir)) {
			if _, err := setup.SpawnUninstallWorker(sys, targetDir, false, removeData); err != nil {
				log.Printf("启动卸载进程失败: %v", err)
				os.Exit(1)
			}
			return
		}
	}

	if isWorker {
		if strings.TrimSpace(targetDir) == "" {
			targetDir = sys.ReadInstalledDir()
		}
		// 静默清理进程由 lite-kit 交接启动：需按 --wait-pid 等父进程退出后再删除，
		// 并由 RunWorker 负责自删临时副本。
		if silent {
			err := setup.RunWorker(context.Background(), sys, setup.UninstallOptions{
				TargetDir:      targetDir,
				RemoveUserData: removeData,
				UserDataDir:    userDataDir,
			}, waitPID, nil)
			if err != nil {
				exitSetupError(err)
			}
			return
		}
		defer func() {
			if exePath != "" {
				_ = sys.ScheduleSelfDelete(exePath)
			}
		}()
	}

	if isSetup && strings.TrimSpace(targetDir) == "" {
		targetDir = sys.DefaultInstallDir()
	}

	if silent {
		// 静默卸载与卸载清理进程已在上面处理完毕，这里只余静默安装/升级。
		// 静默升级沿用现有开机自启状态，全新静默安装默认不写入自启。
		launchAtStartup, startMinimized := sys.ReadAutostart()
		if !setup.IsUpgrade(targetDir) {
			launchAtStartup, startMinimized = false, false
		}
		err := setup.Install(context.Background(), sys, setup.InstallOptions{
			SourceDir:       sourceDir,
			TargetDir:       targetDir,
			Version:         app.Version,
			DesktopShortcut: true,
			StartMenu:       true,
			LaunchAtStartup: launchAtStartup,
			StartMinimized:  startMinimized,
		}, nil)
		if err != nil {
			exitSetupError(err)
		}
		return
	}

	mode := app.SetupModeInstall
	title := "Lite WSL Setup"
	if isUninstall || isWorker {
		mode = app.SetupModeUninstall
		title = "Uninstall Lite WSL"
	}

	u := app.NewSetupUI(mode, sys, app.Version, sourceDir, targetDir, userDataDir)
	u.RemoveUserData = removeData
	u.SystemDark = mygo.Theme.IsDark

	mygo.App.SetName("Lite WSL")
	mygo.Theme.SetSource(mygo.ThemeSystem)
	mygo.App.WhenReady(func() {
		var alive atomic.Bool
		alive.Store(true)

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:          title,
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 36,
			Width:          600,
			Height:         520,
			MinWidth:       560,
			MinHeight:      480,
			Vibrancy:       mygo.VibrancyAcrylic,
			Content:        ui.View(u.View),
		})
		if e := win.SetIcon(app.WindowIcon()); e != nil {
			log.Println("窗口图标不可用:", e)
		}
		u.Dispatch = func(fn func()) {
			if !alive.Load() {
				return
			}
			win.Update(func() {
				if alive.Load() {
					fn()
				}
			})
		}
		u.ChooseDir = func(current string, apply func(string, error)) {
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent:      win,
					Directory:   true,
					DefaultPath: current,
				})
				picked := ""
				if len(paths) > 0 {
					picked = paths[0]
				}
				if !alive.Load() {
					return
				}
				win.Update(func() {
					if alive.Load() {
						apply(picked, err)
					}
				})
			}()
		}
		u.OnClose = func() {
			alive.Store(false)
			mygo.App.Quit()
		}
		win.OnClosed(func() {
			alive.Store(false)
			mygo.App.Quit()
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
