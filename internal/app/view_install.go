package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) viewInstall() {
	beginPageSignals(a)
	d := design()
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(a.t("Discover & install"), a.t("Choose your next environment from the WSL catalog."), func() {
			actionButton(a.t("Fetch online list"), "refresh", secondary).OnClick(func() { a.RefreshOnline(); a.invalidate() })
		})
		ui.Dynamic(func() { _ = a.revisionSignal().Get(); a.installContent(d) })
	})
}

func (a *App) installContent(d designTokens) {
	notice(a.OnlineErr, true)
	settingGroupLabel(a.t("WSL catalog"))
	if len(a.Online) == 0 {
		panel().Children(func() {
			ui.Column().Style(s.Padding(28, 16), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(44), s.Height(44), s.Radius(cardRadius), s.Background(d.SubtleFill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(iconSVG("install")).Style(s.FontSize(20), s.TextColor(d.Text3))
				})
				ui.Text(a.t("WSL catalog")).Style(s.FontSize(cardTitleSize), s.FontWeight(600))
				ui.Text(a.t("Fetch the catalog, then choose a Linux distribution to install.")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
			})
		})
		ui.Text(a.t("Fetched with wsl --list --online. Installation does not launch the distribution.")).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.Padding(2, 4))
		return
	}
	settingGroup().Children(func() {
		for i, o := range a.Online {
			if i > 0 {
				insetSeparator()
			}
			ui.Row().Key(o.Name).Style(s.Padding(10, 16), s.Gap(12), s.Wrap(true), s.Align(s.Center)).Children(func() {
				letter, col := distroEmblem(o.Name, d)
				if !d.Dark {
					col = ensureContrast(col, d.Surface, false)
				}
				ui.Box().Style(s.Width(32), s.Height(32), s.Radius(8), s.Background(mix(d.Surface, col, 0.13)), s.BorderWidth(1), s.BorderColor(mix(d.Surface, col, 0.25)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					ui.Text(letter).Style(s.Font(monoFont), s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(col), s.SingleLine(true))
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(o.Name).Style(s.FontSize(bodySize), s.FontWeight(600), s.SingleLine(true)).Tooltip(o.Name)
					ui.Text(o.Description).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
				})
				name := o.Name
				actionButton(a.t("Install"), "plus", primary).Label(a.t("Install") + " " + name).Tooltip(a.t("Install") + " " + name).OnClick(func() { a.Install(name); a.invalidate() })
			})
		}
	})
	ui.Text(a.t("Fetched with wsl --list --online. Installation does not launch the distribution.")).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.Padding(2, 4))
}
