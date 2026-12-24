package main

import (
	"context"
	"errors"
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

func runSetupCommand(isSetup, isUninstall, isWorker, silent bool, sourceDir, targetDir string, removeData bool) {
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
		// Windows 锁住运行中的可执行文件：若当前进程位于目标安装目录内，
		// 先将自身拷贝到临时目录启动 --uninstall-worker，再立即退出解锁目标文件。
		if runtime.GOOS == "windows" && strings.EqualFold(filepath.Clean(exeDir), filepath.Clean(targetDir)) {
			if _, err := setup.SpawnUninstallWorker(sys, targetDir, silent, removeData); err != nil {
				log.Printf("启动卸载进程失败: %v", err)
				os.Exit(1)
			}
			return
		}
	}

	if isWorker {
		defer func() {
			if exePath != "" {
				_ = sys.ScheduleSelfDelete(exePath)
			}
		}()
		if strings.TrimSpace(targetDir) == "" {
			targetDir = sys.ReadInstalledDir()
		}
	}

	if isSetup && strings.TrimSpace(targetDir) == "" {
		targetDir = sys.DefaultInstallDir()
	}

	if silent {
		var err error
		if isUninstall || isWorker {
			err = setup.Uninstall(context.Background(), sys, setup.UninstallOptions{
				TargetDir:      targetDir,
				RemoveUserData: removeData,
				UserDataDir:    userDataDir,
			}, nil)
		} else {
			// 静默升级沿用现有开机自启状态，全新静默安装默认不写入自启。
			launchAtStartup, startMinimized := sys.ReadAutostart()
			if !setup.IsUpgrade(targetDir) {
				launchAtStartup, startMinimized = false, false
			}
			err = setup.Install(context.Background(), sys, setup.InstallOptions{
				SourceDir:       sourceDir,
				TargetDir:       targetDir,
				Version:         app.Version,
				DesktopShortcut: true,
				StartMenu:       true,
				LaunchAtStartup: launchAtStartup,
				StartMinimized:  startMinimized,
			}, nil)
		}
		if err != nil {
			var running *setup.ErrAppRunning
			if errors.As(err, &running) {
				fmt.Fprintf(os.Stderr, "%s 正在运行，请先退出后再试。\n", running.Process)
				os.Exit(2)
			}
			fmt.Fprintf(os.Stderr, "操作失败: %v\n", err)
			os.Exit(1)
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
