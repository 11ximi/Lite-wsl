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
	a.ResourceModal = ""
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

// viewDistroConfig 在工作区内显示当前发行版的配置内容。运行中的发行版自动读取，
// 停止态仅提示并在用户点击读取时确认启动。
func (a *App) viewDistroConfig(c *ui.Context, x wsl.Distro) {
	d := design(c)
	running := x.State == wsl.Running
	hint := a.t("detail.configAutoHint")
	readLabel := a.t("settings.reloadConf")
	if !running {
		hint = a.t("detail.configStoppedHint")
		readLabel = a.t("settings.readConf")
	}
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, hint).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.4)
		actionButton(c, readLabel, "refresh", secondary).Disabled(a.ConfBusy).OnClick(func() { a.ReadConf() })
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

// viewConfigTabs 使用更宽松的等高校验分段控件替代旧紧凑标签。
func (a *App) viewConfigTabs(c *ui.Context, x wsl.Distro) {
	d := design(c)
	labels := []string{a.t("conf.tabGlobal"), a.t("conf.tabDistro")}
	seg := ui.SegmentedBase(c.Key("workspace-config-tabs"), &a.ConfigSubTab, len(labels))
	seg.Track.Label(a.t("detail.configuration")).Height(36).Padding(3).Gap(4).Radius(controlRadius).
		Background(d.WellBg).Border(1, d.Line2).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			selected := a.ConfigSubTab == i
			item := seg.Segment(i).Label(label).Height(30).Padding(0, 14).Radius(chipRadius).FontSize(bodySize).Center()
			bg, fg, bd := ui.Transparent, d.Text3, ui.Transparent
			if selected {
				bg, fg, bd = d.Surface, d.Text, d.Line2
			} else if item.Hovered() {
				bg, fg = d.HoverSurface, d.Text
			}
			item.Background(hoverColor(item, "config-tab-bg", bg, selected || item.Hovered())).TextColor(fg).
				Border(1, bd).Children(func() {
				weight := 500
				if selected {
					weight = 600
				}
				ui.Text(c, label).SingleLine().FontWeight(weight)
			})
		}
	})
	if seg.Track.Changed() {
		if a.ConfigSubTab == 1 {
			a.EnsureDistroConfigLoaded(x)
		}
	}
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
