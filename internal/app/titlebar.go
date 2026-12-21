package app

import (
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

const applicationTitleBarHeight float32 = 36

type titleBarLayout struct {
	Height, RightPadding float32
}

// applicationTitleBarLayout 统一真实窗口与 headless 的顶栏布局，右侧严格预留原生三键安全区。
func applicationTitleBarLayout(width float32, bar ui.TitleBar) titleBarLayout {
	return titleBarLayout{
		Height:       max(applicationTitleBarHeight, bar.Height),
		RightPadding: min(max(bar.Right, 0), max(width, 0)),
	}
}

func (a *App) viewBrandButton(c *ui.Context) {
	d := design(c)
	ui.ButtonBase(c.Key("titlebar-brand")).Label(a.t("nav.distros")).Gap(7).Padding(0, 4).Shrink(0).
		AlignItems(ui.Center).Children(func() {
		if src := brandIcon(); src != nil {
			ui.Image(c, src).Size(18, 18).Radius(4).Clip().Shrink(0)
		} else {
			ui.Icon(c, icons["terminal"]).FontSize(iconSm).TextColor(d.Accent)
		}
		ui.Text(c, "Lite WSL").FontSize(metaSize).FontWeight(600).TextColor(d.Text).SingleLine()
	}).OnClick(func() { a.Page = "distros"; a.DetailOpen = false })
}

func (a *App) viewSidebarToggleButton(c *ui.Context, width float32) {
	iconButton(c.Key("titlebar-sidebar"), a.t("sidebar.toggle"), "sidebar").
		Tooltip(a.t("sidebar.toggle") + " (Ctrl+B)").OnClick(func() {
		if width < workbenchBreakpoint {
			a.Page = "distros"
			a.DetailOpen = false
		} else {
			a.SidebarCollapsed = !a.SidebarCollapsed
			a.SidebarHoverOpen = false
		}
	})
}

// viewApplicationTitleBar 采用 Arc 风格无缝顶栏：
// 遵循 Windows 习惯把真实应用图标与名称放在最左上角；侧栏展开时，折叠按钮对齐侧栏右缘（类似 Arc / Linear）；
// 宽度 ≥ 900 时居中展示 Ctrl+K 命令栏胶囊，窄窗回退为搜索图标按钮。
func (a *App) viewApplicationTitleBar(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	layout := applicationTitleBarLayout(width, c.TitleBar())
	docked := width >= workbenchBreakpoint && !a.SidebarCollapsed

	ui.Row(c.Key("application-titlebar")).Height(layout.Height).Shrink(0).FillWidth().
		Background(shellChrome(c, d)).
		Padding(0, layout.RightPadding+8, 0, 10).Gap(8).AlignItems(ui.Center).Children(func() {
		if docked {
			// 与下方 228 DIP 侧边栏等宽对齐：左为品牌图标与名称，右为侧栏折叠开关。
			ui.Row(c).Width(sidebarWidth - 18).Shrink(0).AlignItems(ui.Center).Children(func() {
				a.viewBrandButton(c)
				ui.Spacer(c)
				a.viewSidebarToggleButton(c, width)
			})
			ui.Text(c, a.t("page."+a.Page)).FontSize(metaSize).TextColor(d.Text3).SingleLine().MinWidth(0)
		} else {
			a.viewBrandButton(c)
			a.viewSidebarToggleButton(c, width)
			ui.Text(c, "/").FontSize(metaSize).TextColor(d.Text4)
			ui.Text(c, a.t("page."+a.Page)).FontSize(metaSize).TextColor(d.Text3).SingleLine().MinWidth(0)
		}

		ui.Box(c.Key("titlebar-drag")).Grow(1).FillHeight().Role(ui.RoleGroup).Label(a.t("titlebar.drag")).DragWindow()

		if width >= 900 {
			pillW := min(float32(280), max(float32(180), width*0.24))
			btn := ui.ButtonBase(c.Key("titlebar-command")).Label(a.t("cmd.trigger")).
				Tooltip(a.t("cmd.trigger")+" (Ctrl+K)").
				Width(pillW).Height(26).Padding(0, 10).Gap(7).Radius(pillRadius).Shrink(0).
				AlignItems(ui.Center)
			bg, bd := d.FieldBg, d.Line2
			if btn.Hovered() {
				bg, bd = d.HoverSurface, d.Line3
			}
			if btn.Pressed() {
				bg, bd = d.PressedSurface, d.Line3
			}
			instant := btn.Hovered() || btn.Pressed()
			btn.Background(hoverColor(btn, "cmd-pill-bg", bg, instant)).
				Border(1, hoverColor(btn, "cmd-pill-bd", bd, instant))
			applyPressScale(c, btn)
			btn.Children(func() {
				ui.Icon(c, icons["search"]).FontSize(iconSm).TextColor(d.Text3).Shrink(0)
				ui.Text(c, a.t("cmd.placeholder")).FontSize(metaSize).TextColor(d.Text3).SingleLine().Grow(1).MinWidth(0)
				ui.Text(c, "Ctrl+K").Font(monoFont).FontSize(captionSize).TextColor(d.Text4).SingleLine().Shrink(0)
			}).OnClick(func() {
				a.OpenCommandPalette()
				a.invalidate()
			})
			ui.Box(c.Key("titlebar-drag-right")).Grow(1).FillHeight().DragWindow()
		} else {
			iconButton(c.Key("titlebar-command"), a.t("cmd.trigger"), "search").Tooltip(a.t("cmd.trigger") + " (Ctrl+K)").OnClick(func() {
				a.OpenCommandPalette()
				a.invalidate()
			})
		}

		if a.Update.Available {
			iconButton(c.Key("titlebar-update"), a.t("update.available")+" "+a.Update.Version, "download").
				Tooltip(a.t("update.available") + " " + a.Update.Version).OnClick(func() {
				a.OpenSettings()
				a.SettingsTab = 0
				a.SettingsQuery = a.t("update.title")
				a.invalidate()
			})
		}
		iconButton(c.Key("titlebar-refresh"), a.t("common.refresh"), "refresh").OnClick(func() { a.Refresh() })
		if width < workbenchBreakpoint || a.SidebarCollapsed {
			iconButton(c.Key("titlebar-install"), a.t("header.install"), "plus").OnClick(func() { a.Page = "install" })
			iconButton(c.Key("titlebar-backup"), a.t("header.import"), "backup").OnClick(func() { a.Page = "backup"; a.BackupTab = 0 })
			iconButton(c.Key("titlebar-actions"), a.t("nav.actions"), "actions").OnClick(func() { a.Page = "actions" })
		}
		iconButton(c.Key("titlebar-shutdown"), a.t("distro.shutdown"), "power").OnClick(func() { a.AskLifecycle("shutdown", wsl.Distro{}) })
		iconButton(c.Key("titlebar-settings"), a.t("nav.settings"), "settings").OnClick(func() { a.OpenSettings() })
	})
}
