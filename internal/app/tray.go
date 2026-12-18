package app

import (
	_ "embed"
	"log"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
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

// brandIcon 解码并缓存内嵌的 icon.png，使标题栏左上角与任务栏/exe 图标保持一致。
func brandIcon() ui.ImageSource {
	brandIconOnce.Do(func() {
		if src, err := ui.DecodeImage(windowIcon); err == nil {
			brandIconImg = src
		}
	})
	return brandIconImg
}

// SetupTray 失败时返回错误，调用方保留窗口内操作路径，不把托盘设为唯一入口。
// 左键单击托盘图标立即显示并聚焦主窗口；右键弹出快捷菜单。
func (a *App) SetupTray(show func(), openTerminal func(), refresh func(), quit func()) (*mygo.Tray, error) {
	tray, e := mygo.NewTray(mygo.TrayOptions{
		ID:      "lite-wsl",
		Icon:    trayIcon,
		ToolTip: "Lite WSL",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			{Label: a.t("tray.show"), Click: func(*mygo.MenuItem, *mygo.Window) { show() }},
			{Label: a.t("tray.terminal"), Click: func(*mygo.MenuItem, *mygo.Window) { openTerminal() }},
			{Label: a.t("tray.refresh"), Click: func(*mygo.MenuItem, *mygo.Window) { refresh() }},
			mygo.Separator(),
			{Label: a.t("tray.quit"), Click: func(*mygo.MenuItem, *mygo.Window) { quit() }},
		}),
	})
	if e != nil {
		log.Println("托盘不可用:", e)
		return nil, e
	}
	tray.OnClick(func() { show() })
	return tray, nil
}
