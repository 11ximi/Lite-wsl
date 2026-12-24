package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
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
func (a *App) viewDistros() {
	c := ui.Current()
	width := c.Size()
	rev := a.revisionSignal()
	selectedKey := func() string {
		rev.Get()
		x, ok := a.SelectedDistro()
		if !ok {
			return ""
		}
		return identity(x)
	}
	ui.Show(func() bool { return width.Get().Width < workbenchBreakpoint }, func() {
		ui.Show(func() bool {
			rev.Get()
			return a.DetailOpen
		}, func() {
			ui.DynamicOn(selectedKey, func(key string) {
				if key == "" {
					ui.Dynamic(func() {
						rev.Get()
						notice(a.ListErr, true)
						a.emptyState(len(a.Distros) > 0)
					})
					return
				}
				if x, ok := a.SelectedDistro(); ok {
					a.viewDistroWorkspace(x, true)
				}
			})
		}, func() {
			a.viewDistroDirectory(true)
		})
	}, func() {
		ui.Show(func() bool {
			rev.Get()
			return a.Loading && len(a.Distros) == 0
		}, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(a.t("Loading…")).Style(s.TextColor(design().Text3))
			})
		}, func() {
			ui.DynamicOn(selectedKey, func(key string) {
				if key == "" {
					ui.Dynamic(func() {
						rev.Get()
						notice(a.ListErr, true)
						a.emptyState(len(a.Distros) > 0)
					})
					return
				}
				if x, ok := a.SelectedDistro(); ok {
					a.viewDistroWorkspace(x, false)
				}
			})
		})
	})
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
func (a *App) viewDistroConfig(x wsl.Distro) {
	d := design()
	rev := a.revisionSignal()
	running := x.State == wsl.Running
	hint := a.t("/etc/wsl.conf is read automatically on this page. Saving creates a backup; restart the distribution to apply.")
	readLabel := a.t("Reload")
	if !running {
		hint = a.t("The distribution is stopped, so it cannot be read automatically. Reading confirms starting it first.")
		readLabel = a.t("Read wsl.conf")
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(hint).Style(s.Grow(1), s.MinWidth(0), s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.4))
		actionButton(readLabel, "refresh", secondary).Disabled(func() bool { rev.Get(); return a.ConfBusy }).OnClick(func() { a.ReadConf(); a.invalidate() })
	})
	a.viewStructuredDistro()
	ui.Row().Children(func() {
		actionButton(a.t("Advanced text editor"), "code", ghost).OnClick(func() { a.ConfAdvanced = !a.ConfAdvanced; a.invalidate() })
	})
	ui.Show(func() bool { rev.Get(); return a.ConfAdvanced }, func() {
		editor("wslconf-"+identity(x), a.t("wsl.conf (target distribution)"), &a.ConfText, 200)
	}, nil)
	notice(a.ConfErr, true)
	notice(a.ConfMsg, false)
}

// viewConfigTabs 使用更宽松的等高校验分段控件替代旧紧凑标签。
func (a *App) viewConfigTabs(x wsl.Distro) {
	d := design()
	rev := a.revisionSignal()
	labels := []string{a.t("Global (.wslconfig)"), a.t("Distro (wsl.conf)")}
	selectedTab := ui.NewSignal(a.ConfigSubTab)
	ui.Watch(func() int {
		rev.Get()
		return a.ConfigSubTab
	}, func(v, _ int) {
		if selectedTab.Peek() != v {
			selectedTab.Set(v)
		}
	})
	seg := ui.SegmentedBase(selectedTab)
	seg.Group.Key("workspace-config-tabs")
	seg.Group.Label(a.t("Configuration")).Style(s.Height(36), s.Padding(3), s.Gap(4), s.Radius(controlRadius), s.Background(tintedSurface(d, d.WellBg, 0.30, 0.42)), s.BorderWidth(1), s.BorderColor(d.Line2), s.AlignSelf(s.Start)).Children(func() {
		for i, label := range labels {
			idx := i
			item := seg.Segment().Label(label).Style(s.Height(30), s.Padding(0, 14), s.Radius(chipRadius), s.FontSize(bodySize), s.Align(s.Center), s.Justify(s.Center)).
				Style(s.Dynamic(func() s.Attr {
					if selectedTab.Get() == idx {
						return s.Of(s.Background(cardGlassBg(d)), s.TextColor(d.Text), s.BorderWidth(1), s.BorderColor(d.Line2))
					}
					return s.Of(s.Background(s.Transparent), s.TextColor(d.Text3), s.BorderWidth(1), s.BorderColor(s.Transparent))
				}), s.Hover(s.Background(cardGlassHoverBg(d)), s.TextColor(d.Text)))
			weight := s.Weight(500)
			if i == a.ConfigSubTab {
				weight = 600
			}
			item.Children(func() {
				ui.Text(label).Style(s.SingleLine(true), s.FontWeight(weight))
			})
		}
	})
	seg.Group.OnChange(func() {
		a.ConfigSubTab = selectedTab.Peek()
		if a.ConfigSubTab == 1 {
			a.EnsureDistroConfigLoaded(x)
		}
		a.invalidate()
	})
}

func (a *App) emptyState(search bool) {
	d := design()
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(28)).Children(func() {
		title, body := a.t("Start a new workspace"), a.t("Install a distribution or import an existing tar archive.")
		if search {
			title, body = a.t("No matching distributions"), a.t("Try another name or clear the status filter.")
		}
		ui.Box().Style(s.Width(44), s.Height(44), s.Radius(cardRadius), s.Background(d.SubtleFill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(iconSVG("distros")).Style(s.FontSize(22), s.TextColor(d.Text3))
		})
		ui.Text(title).Style(s.FontSize(sectionSize), s.FontWeight(600))
		ui.Text(body).Style(s.FontSize(bodySize), s.TextColor(d.Text3))
		ui.Box().Style(s.Height(2))
		if search {
			actionButton(a.t("Clear filters"), "refresh", secondary).OnClick(func() { a.Query = ""; a.FilterIdx = 0; a.invalidate() })
		} else {
			actionButton(a.t("Install distribution"), "plus", primary).OnClick(func() { a.Page = "install"; a.invalidate() })
		}
	})
}
