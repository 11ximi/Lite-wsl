package app

import "github.com/egoist/mygo/ui"

func (a *App) viewInstall(c *ui.Context) {
	d := design(c)
	pageHeader(c, a.t("page.install"), a.t("desc.install"), func() {
		actionButton(c, a.t("install.online"), "refresh", secondary).OnClick(func() { a.RefreshOnline(); a.invalidate() })
	})
	notice(c, a.OnlineErr, true)
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		settingGroupLabel(c, a.t("install.catalog"))
		if len(a.Online) == 0 {
			panel(c).Children(func() {
				ui.Column(c).Padding(28, 16).Center().Gap(8).Children(func() {
					ui.Box(c).Size(44, 44).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
						ui.Icon(c, icons["install"]).FontSize(20).TextColor(d.Text3)
					})
					ui.Text(c, a.t("install.catalog")).FontSize(cardTitleSize).FontWeight(600)
					ui.Text(c, a.t("install.fetchHint")).FontSize(metaSize).TextColor(d.Text3)
				})
			})
			return
		}
		settingGroup(c).Children(func() {
			for i, o := range a.Online {
				if i > 0 {
					insetSeparator(c)
				}
				ui.Row(c.Key(o.Name)).Padding(10, 16).Gap(12).Wrap().AlignItems(ui.Center).Children(func() {
					letter, col := distroEmblem(o.Name, d)
					if !d.Dark {
						col = ensureContrast(col, d.Surface, false)
					}
					ui.Box(c).Size(32, 32).Radius(8).Background(mix(d.Surface, col, 0.13)).Border(1, mix(d.Surface, col, 0.25)).Center().Shrink(0).Children(func() {
						ui.Text(c, letter).Font(monoFont).FontSize(13.5).Bold().TextColor(col).SingleLine()
					})
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, o.Name).FontSize(bodySize).FontWeight(600).SingleLine().Tooltip(o.Name)
						ui.Text(c, o.Description).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.35)
					})
					name := o.Name
					actionButton(c, a.t("install.install"), "plus", primary).
						Label(a.t("install.install") + " " + name).
						Tooltip(a.t("install.install") + " " + name).
						OnClick(func() { a.Install(name); a.invalidate() })
				})
			}
		})
		ui.Text(c, a.t("install.catalogHint")).FontSize(captionSize).TextColor(d.Text3).Padding(2, 4)
	})
}
