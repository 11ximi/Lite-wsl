package app

import (
	s "github.com/egoist/mygo/style"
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

func (a *App) viewBrandButton() {
	d := design()
	ui.ButtonBase().Key("titlebar-brand").Label(a.t("nav.distros")).Style(s.Gap(7), s.Padding(0, 4), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		if src := brandIcon(); src != nil {
			ui.Image(func() ui.ImageSource { return src }).Style(s.Width(18), s.Height(18), s.Radius(4), s.Overflow(s.Clip), s.NoShrink(true))
		} else {
			ui.Icon(iconSVG("terminal")).Style(s.FontSize(iconSm), s.TextColor(d.Accent))
		}
		ui.Text("Lite WSL").Style(s.FontSize(metaSize), s.FontWeight(600), s.TextColor(d.Text), s.SingleLine(true))
	}).OnClick(func() {
		a.Page = "distros"
		a.DetailOpen = false
		a.invalidate()
	})
}

func (a *App) viewSidebarToggleButton(width float32) {
	iconButton(a.t("sidebar.toggle"), "sidebar").
		Tooltip(a.t("sidebar.toggle") + " (Ctrl+B)").OnClick(func() {
		if width < workbenchBreakpoint {
			a.Page = "distros"
			a.DetailOpen = false
		} else {
			a.SidebarCollapsed = !a.SidebarCollapsed
			a.SidebarHoverOpen = false
		}
		a.invalidate()
	})
}

// viewApplicationTitleBar 采用 Arc 风格无缝顶栏：
// 遵循 Windows 习惯把真实应用图标与名称放在最左上角；侧栏展开时，折叠按钮对齐侧栏右缘（类似 Arc / Linear）；
// 宽度 ≥ 900 时居中展示 Ctrl+K 命令栏胶囊，窄窗回退为搜索图标按钮。
func (a *App) viewApplicationTitleBar() {
	c := ui.Current()
	d := design()
	size := c.Size()
	bar := c.TitleBar()
	rev := a.revisionSignal()
	width := func() float32 { return size.Get().Width }
	layout := func() titleBarLayout { return applicationTitleBarLayout(width(), bar.Get()) }

	ui.Row().Key("application-titlebar").Style(s.NoShrink(true), s.Width(s.Fill), s.Background(shellChrome(d)), s.Gap(8), s.Align(s.Center),
		s.Height(func() s.Length { return s.Px(layout().Height) }),
		s.Padding(func() s.Edges {
			l := layout()
			return s.Pad(0, l.RightPadding+8, 0, 10)
		})).Children(func() {
		ui.Show(func() bool {
			rev.Get()
			return width() >= workbenchBreakpoint && !a.SidebarCollapsed
		}, func() {
			// 与下方 228 DIP 侧边栏等宽对齐：左为品牌图标与名称，右为侧栏折叠开关。
			ui.Row().Style(s.Width(sidebarWidth-18), s.NoShrink(true), s.Align(s.Center)).Children(func() {
				a.viewBrandButton()
				ui.Spacer()
				a.viewSidebarToggleButton(width())
			})
			ui.Text(func() string {
				rev.Get()
				return a.t("page." + a.Page)
			}).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.SingleLine(true), s.MinWidth(0))
		}, func() {
			a.viewBrandButton()
			a.viewSidebarToggleButton(width())
			ui.Text("/").Style(s.FontSize(metaSize), s.TextColor(d.Text4))
			ui.Text(func() string {
				rev.Get()
				return a.t("page." + a.Page)
			}).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.SingleLine(true), s.MinWidth(0))
		})

		ui.Box().Key("titlebar-drag").Style(s.Grow(1), s.Height(s.Fill)).Role(ui.RoleGroup).Label(a.t("titlebar.drag")).DragWindow()

		ui.Show(func() bool { return width() >= 900 }, func() {
			btn := ui.ButtonBase().Key("titlebar-command").Label(a.t("cmd.trigger")).
				Tooltip(a.t("cmd.trigger")+" (Ctrl+K)").
				Style(s.Height(26), s.Padding(0, 10), s.Gap(7), s.Radius(pillRadius), s.NoShrink(true), s.Align(s.Center),
					s.Width(func() s.Length { return s.Px(min(float32(280), max(float32(180), width()*0.24))) }),
					s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2),
					s.Hover(s.Background(d.HoverSurface), s.BorderColor(d.Line3)),
					s.Pressed(s.Background(d.PressedSurface), s.BorderColor(d.Line3)))
			applyPressScale(btn)
			btn.Children(func() {
				ui.Icon(iconSVG("search")).Style(s.FontSize(iconSm), s.TextColor(d.Text3), s.NoShrink(true))
				ui.Text(a.t("cmd.placeholder")).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				ui.Text("Ctrl+K").Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(d.Text4), s.SingleLine(true), s.NoShrink(true))
			}).OnClick(func() {
				a.OpenCommandPalette()
				a.invalidate()
			})
			ui.Box().Key("titlebar-drag-right").Style(s.Grow(1), s.Height(s.Fill)).DragWindow()
		}, func() {
			iconButton(a.t("cmd.trigger"), "search").Tooltip(a.t("cmd.trigger") + " (Ctrl+K)").OnClick(func() {
				a.OpenCommandPalette()
				a.invalidate()
			})
		})

		ui.Show(func() bool { rev.Get(); return a.Update.Available }, func() {
			iconButton(a.t("update.available")+" "+a.Update.Version, "download").
				Tooltip(a.t("update.available") + " " + a.Update.Version).OnClick(func() {
				a.OpenSettings()
				a.SettingsTab = 0
				a.SettingsQuery = a.t("update.title")
				a.invalidate()
			})
		}, nil)
		iconButton(a.t("common.refresh"), "refresh").OnClick(func() { a.Refresh(); a.invalidate() })
		ui.Show(func() bool {
			rev.Get()
			return width() < workbenchBreakpoint || a.SidebarCollapsed
		}, func() {
			iconButton(a.t("header.install"), "plus").OnClick(func() { a.Page = "install"; a.invalidate() })
			iconButton(a.t("header.import"), "backup").OnClick(func() { a.Page = "backup"; a.BackupTab = 0; a.invalidate() })
			iconButton(a.t("nav.actions"), "actions").OnClick(func() { a.Page = "actions"; a.invalidate() })
		}, nil)
		iconButton(a.t("distro.shutdown"), "power").OnClick(func() { a.AskLifecycle("shutdown", wsl.Distro{}); a.invalidate() })
		iconButton(a.t("nav.settings"), "settings").OnClick(func() { a.OpenSettings(); a.invalidate() })
	})
}
