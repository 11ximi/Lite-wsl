//go:build frame_probe

package main

import (
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/app"
)

// mainContent 在探针构建里包装 App.View：连续请求固定帧数并把帧间隔写入
// LITE_WSL_FRAME_LOG。用法见 docs/VERIFICATION.md 的「帧节奏」一节。
func mainContent(a *app.App) mygo.Content {
	path := os.Getenv("LITE_WSL_FRAME_LOG")
	if path == "" {
		path = "frame-probe.json"
	}
	return ui.View(frameProbeContent(a, path, 300))
}
