package app

import (
	liteicons "github.com/11ximi/lite-ui/icons"
	"github.com/egoist/mygo/ui"
)

// iconSVG 委托给共享 lite-ui/icons 仓库（24×24 视口、1.45 线宽、按需懒解析并缓存）。
func iconSVG(name string) *ui.SVG {
	return liteicons.Get(name)
}
