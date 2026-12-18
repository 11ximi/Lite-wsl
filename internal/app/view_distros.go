package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

// clearSelection 释放选择与详情状态，供筛选结果为空时同步界面。
func (a *App) clearSelection() {
	a.ListIndex = -1
	if a.Selected == "" {
		a.DetailOpen = false
		return
	}
	a.Selected = ""
	a.ConfTarget = ""
	a.ConfLoaded = false
	a.ConfBusy = false
	a.ConfGeneration++
	a.ConfOriginal = ""
	a.ConfIdentity = ""
	a.ConfText = ""
	a.ConfMsg = ""
	a.ConfErr = ""
	a.DetailOpen = false
	a.DetailInfo = wsl.DetailInfo{}
	a.DetailCaps = wsl.Capabilities{}
	a.DetailErr = ""
	a.DetailBusy = false
}

// viewDistros 在宽窗直接展示当前工作区，窄窗在目录与工作区之间切换。
func (a *App) viewDistros(c *ui.Context) {
	width, _ := c.Size()
	if width < workbenchBreakpoint && !a.DetailOpen {
		a.viewDistroDirectory(c, true)
		return
	}
	if a.Loading && len(a.Distros) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() {
			ui.Text(c, a.t("status.loading")).TextColor(design(c).Text3)
		})
		return
	}
	if x, ok := a.SelectedDistro(); ok {
		a.viewDistroWorkspace(c, x, width < workbenchBreakpoint)
	} else {
		notice(c, a.ListErr, true)
		a.emptyState(c, len(a.Distros) > 0)
	}
}

// compactCardMetric 为概览资源条压缩数值，完整含义由相邻说明与提示保留。
func compactCardMetric(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || s == "—" {
		return "—"
	}
	if left, right, ok := strings.Cut(s, " / "); ok {
		left = strings.TrimSpace(left)
		rightFields := strings.Fields(strings.TrimSpace(right))
		if len(rightFields) >= 2 && !strings.ContainsAny(left, "GMKTiB% ") {
			return left + " " + rightFields[len(rightFields)-1]
		}
		if len(s) > 11 && left != "" {
			return left
		}
	}
	return s
}

// viewDistroConfig 在工作区内显示当前发行版的配置内容。
func (a *App) viewDistroConfig(c *ui.Context, x wsl.Distro) {
	d := design(c)
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, a.t("detail.configHint")).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.4)
		actionButton(c, a.t("settings.readConf"), "refresh", secondary).Disabled(a.ConfBusy).OnClick(func() { a.ReadConf() })
	})
	a.viewStructuredDistro(c)
	ui.Row(c).Children(func() {
		actionButton(c, a.t("conf.advanced"), "code", ghost).OnClick(func() { a.ConfAdvanced = !a.ConfAdvanced })
	})
	if a.ConfAdvanced {
		editor(c, "wslconf-"+identity(x), a.t("settings.distroConfig"), &a.ConfText, 200)
	}
	notice(c, a.ConfErr, true)
	notice(c, a.ConfMsg, false)
}

func (a *App) emptyState(c *ui.Context, search bool) {
	d := design(c)
	ui.Column(c).Grow(1).Center().Gap(10).Padding(28).Children(func() {
		title, body := a.t("empty.title"), a.t("empty.body")
		if search {
			title, body = a.t("empty.search"), a.t("empty.searchBody")
		}
		ui.Box(c).Size(44, 44).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
			ui.Icon(c, icons["distros"]).FontSize(22).TextColor(d.Text3)
		})
		ui.Text(c, title).FontSize(sectionSize).FontWeight(600)
		ui.Text(c, body).FontSize(bodySize).TextColor(d.Text3)
		ui.Box(c).Height(2)
		if search {
			actionButton(c, a.t("filter.clear"), "refresh", secondary).OnClick(func() { a.Query = ""; a.FilterIdx = 0 })
		} else {
			actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install" })
		}
	})
}
