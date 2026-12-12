//go:build !frame_probe

package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/app"
)

// mainContent 是发行构建的窗口内容：直接渲染 App.View，不含任何探针开销。
func mainContent(a *app.App) mygo.Content { return ui.View(a.View) }
