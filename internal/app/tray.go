package app

import (
	_ "embed"
	"log"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

//go:embed tray.png
var trayIcon []byte

//go:embed icon.png
var windowIcon []byte

// WindowIcon 返回窗口与任务栏使用的高分辨率图标。
func WindowIcon() []byte { return windowIcon }

var (
	brandIconOnce sync.Once
	brandIconImg  ui.ImageSource
)

// brandIcon 解码并缓存内嵌的 64×64 tray.png（标题栏仅 18×18 DIP，在 1×–3.5× DPI 下均清晰），
// 相比解码 256×256 icon.png 可减少 16× 位图与 mipmap 内存占用；WindowIcon() 仍保留 256×256。
func brandIcon() ui.ImageSource {
	brandIconOnce.Do(func() {
		if src, err := ui.DecodeImage(trayIcon); err == nil {
			brandIconImg = src
		}
	})
	return brandIconImg
}

func (a *App) trayToolTip() string {
	running := 0
	for _, d := range a.Distros {
		if d.State == wsl.Running {
			running++
		}
	}
	return a.t("Lite WSL · %d running", running)
}

func (a *App) trayTerminalDistro() (wsl.Distro, bool) {
	if d, ok := a.SelectedDistro(); ok {
		return d, true
	}
	for _, d := range a.Distros {
		if d.Default {
			return d, true
		}
	}
	if len(a.Distros) > 0 {
		return a.Distros[0], true
	}
	return wsl.Distro{}, false
}

// BuildTrayMenu 生成托盘右键菜单：窗口、默认终端、刷新、按发行版分组的快捷操作与退出。
func (a *App) BuildTrayMenu(show, refresh, quit func()) *mygo.Menu {
	items := []*mygo.MenuItem{
		{Label: a.t("Show window"), Click: func(*mygo.MenuItem, *mygo.Window) { show() }},
		{Label: a.t("Open default terminal"), Click: func(*mygo.MenuItem, *mygo.Window) {
			if d, ok := a.trayTerminalDistro(); ok {
				a.Launch("terminal", d, "")
			} else {
				a.Toast = a.t("Select or set a default distribution first")
				a.invalidate()
			}
		}},
		{Label: a.t("Refresh"), Click: func(*mygo.MenuItem, *mygo.Window) { refresh() }},
		mygo.Separator(),
	}
	if len(a.Distros) == 0 {
		items = append(items, &mygo.MenuItem{Label: a.t("No distributions"), Disabled: true})
	} else {
		group := &mygo.MenuItem{Label: a.t("Distribution actions"), Submenu: nil}
		for _, distro := range a.Distros {
			d := distro
			sub := []*mygo.MenuItem{
				{Label: a.t("Open terminal"), Click: func(*mygo.MenuItem, *mygo.Window) { a.Launch("terminal", d, "") }},
				{Label: a.t("Open File Explorer"), Click: func(*mygo.MenuItem, *mygo.Window) { a.Launch("explorer", d, "") }},
			}
			if d.State == wsl.Running {
				sub = append(sub, &mygo.MenuItem{Label: a.t("Stop distribution…"), Click: func(*mygo.MenuItem, *mygo.Window) {
					show()
					a.AskLifecycle("stop", d)
					a.invalidate()
				}})
			} else if d.State == wsl.Stopped {
				sub = append(sub, &mygo.MenuItem{Label: a.t("Start distribution"), Click: func(*mygo.MenuItem, *mygo.Window) {
					a.runLifecycle("start", d)
					a.invalidate()
				}})
			}
			group.Submenu = append(group.Submenu, &mygo.MenuItem{
				Label:   d.Name,
				Submenu: sub,
			})
		}
		items = append(items, group)
	}
	items = append(items, mygo.Separator(), &mygo.MenuItem{Label: a.t("Quit"), Click: func(*mygo.MenuItem, *mygo.Window) { quit() }})
	return mygo.NewMenu(items)
}

// SetupTray 失败时返回错误，调用方保留窗口内操作路径，不把托盘设为唯一入口。
// 左键单击托盘图标立即显示并聚焦主窗口；右键弹出快捷菜单。
func (a *App) SetupTray(show func(), refresh func(), quit func()) (*mygo.Tray, error) {
	tray, e := mygo.NewTray(mygo.TrayOptions{
		ID:      "lite-wsl",
		Icon:    trayIcon,
		ToolTip: "Lite WSL",
		Menu:    a.BuildTrayMenu(show, refresh, quit),
	})
	if e != nil {
		log.Println("托盘不可用:", e)
		return nil, e
	}
	tray.SetToolTip(a.trayToolTip())
	tray.OnClick(func() { show() })
	return tray, nil
}

// SyncTray 在列表变化后刷新托盘菜单，使运行中/停止状态保持最新。
func (a *App) SyncTray(tray *mygo.Tray, show func(), refresh func(), quit func()) {
	if tray == nil {
		return
	}
	tray.SetMenu(a.BuildTrayMenu(show, refresh, quit))
	tray.SetToolTip(a.trayToolTip())
}
