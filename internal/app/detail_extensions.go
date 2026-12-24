package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func (a *App) LoadDetails() {
	d, ok := a.SelectedDistro()
	if !ok {
		return
	}
	a.DetailInfo = wsl.DetailInfo{ID: d.ID, Path: d.Path}
	a.DetailCaps = wsl.Capabilities{}
	a.DetailErr = ""
	b, ok := a.Backend.(AdvancedBackend)
	if !ok {
		return
	}
	a.DetailBusy = true
	type result struct {
		info wsl.DetailInfo
		caps wsl.Capabilities
	}
	async(a, func(ctx context.Context) (result, error) {
		caps, e := b.Capabilities(ctx)
		if e != nil {
			return result{}, e
		}
		info, e := b.Details(ctx, d)
		return result{info, caps}, e
	}, func(v result, e error) {
		x, ok := a.SelectedDistro()
		if !ok || identity(x) != identity(d) {
			return
		}
		a.DetailBusy = false
		a.DetailInfo = v.info
		a.DetailCaps = v.caps
		if e != nil {
			a.DetailErr = e.Error()
		}
	})
}

func (a *App) openManageModal(op, initial string) {
	a.ManageModalOp = op
	a.ManageValue = initial
	a.SidebarHoverOpen = false
}

func manageRow(iconName string, iconColor s.Color, title, desc, meta string, action func()) {
	d := design()
	ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(14), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Box().Style(s.Width(34), s.Height(34), s.Radius(controlRadius), s.Background(mix(d.Surface, iconColor, 0.13)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
			ui.Icon(iconSVG(iconName)).Style(s.FontSize(iconSm), s.TextColor(iconColor))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(180), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(bodySize), s.FontWeight(600), s.TextColor(d.Text))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
			if meta != "" {
				ui.Text(meta).Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(d.Text2), s.SingleLine(true)).Tooltip(meta)
			}
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(action)
	})
}

// viewManagement 采用按职责分组的直观操作行布局：
// 存储与位置 / 环境设置 / 备份与迁移 / 危险操作；每项点击后弹出专属参数弹窗并二次确认。
func (a *App) viewManagement(d wsl.Distro) {
	tok := design()
	rev := a.revisionSignal()
	ui.Show(func() bool { rev.Get(); return a.DetailBusy }, func() {
		ui.Text(a.t("Loading…")).Style(s.FontSize(metaSize), s.TextColor(tok.Muted))
	}, func() {
		caps := a.DetailCaps
		path := d.Path
		if path == "" {
			path = a.DetailInfo.Path
		}
		pathMeta := ""
		if path != "" {
			pathMeta = fmt.Sprintf(a.t("Current path: %s"), path)
		}
		vhdMeta := ""
		if a.DetailInfo.VHDKnown {
			capText := "—"
			if a.DetailInfo.VHDCapacityKnown {
				capText = formatBytesIEC(uint64(max(a.DetailInfo.VHDCapacity, 0)))
			}
			vhdMeta = fmt.Sprintf(a.t("VHDX file %s · virtual capacity %s"), formatBytesIEC(uint64(max(a.DetailInfo.VHDBytes, 0))), capText)
		}
		diskMeta := vhdMeta
		if a.DetailInfo.DiskUsage.Known {
			diskMeta = fmt.Sprintf(a.t("Linux used %s / %s · free %s"),
				formatBytesIEC(a.DetailInfo.DiskUsage.UsedBytes),
				formatBytesIEC(a.DetailInfo.DiskUsage.TotalBytes),
				formatBytesIEC(a.DetailInfo.DiskUsage.AvailableBytes))
			if vhdMeta != "" {
				diskMeta += " · " + vhdMeta
			}
		}

		notice(a.DetailErr, true)

		// 1. 存储与位置
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			settingGroupLabel(a.t("Storage & location"))
			settingGroup().Children(func() {
				manageRow("disk", tok.Accent, a.t("Disk space"), a.t("Shows Linux filesystem usage separately from the VHDX file size and virtual capacity. Stopped distros are not started automatically."), diskMeta, func() {
					actionButton(a.tc("Refresh", "analysis"), "refresh", ghost).OnClick(func() {
						a.LoadDetails()
						a.invalidate()
					})
				})
				insetSeparator()
				manageRow("disk", tok.Success, a.t("Compact and reclaim space"), a.t("Reclaim Windows disk space released by deleted Linux files; the distro must be stopped."), "", func() {
					if d.Version != 2 {
						badge(a.t("WSL 2 only"), tok.Text3, tok.SubtleFill)
						return
					}
					if !caps.Compact {
						badge(a.t("Unsupported by WSL"), tok.Text3, tok.SubtleFill)
						return
					}
					if d.State != wsl.Stopped {
						badge(a.t("Requires stopping distro"), tok.Warning, tok.WarningSoft)
						return
					}
					actionButton(a.t("Compact now"), "disk", secondary).OnClick(func() {
						a.Confirm = &Confirm{Kind: "manage", Distro: d, Input: "compact"}
						a.invalidate()
					})
				})
				insetSeparator()
				manageRow("folder", tok.Accent, a.t("Move installation"), a.t("Move the distribution virtual disk and registration to a new absolute path. Stop the distro first."), pathMeta, func() {
					if !caps.Move {
						badge(a.t("Unsupported by WSL"), tok.Text3, tok.SubtleFill)
						return
					}
					actionButton(a.t("Move…"), "move", secondary).OnClick(func() {
						a.openManageModal("move", "")
						a.invalidate()
					})
				})
				insetSeparator()
				manageRow("disk", tok.Accent, a.t("Expand disk"), a.t("Expand the maximum WSL 2 virtual disk (VHDX) capacity. Shut down all WSL first."), vhdMeta, func() {
					if !caps.Resize {
						badge(a.t("Unsupported by WSL"), tok.Text3, tok.SubtleFill)
						return
					}
					if d.Version != 2 {
						badge(a.t("WSL 2 only"), tok.Text3, tok.SubtleFill)
						return
					}
					actionButton(a.t("Resize…"), "plus", secondary).OnClick(func() {
						a.openManageModal("resize", "")
						a.invalidate()
					})
				})
			})
		})

		// 2. 环境设置
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			settingGroupLabel(a.t("Environment"))
			settingGroup().Children(func() {
				manageRow("user", tok.Success, a.t("Set default user"), a.t("Set the default Linux user when launching a terminal (must already exist)."), "", func() {
					if !caps.DefaultUser {
						badge(a.t("Unsupported by WSL"), tok.Text3, tok.SubtleFill)
						return
					}
					actionButton(a.t("Change…"), "user", secondary).OnClick(func() {
						a.openManageModal("user", "")
						a.invalidate()
					})
				})
				insetSeparator()
				manageRow("star", tok.Warning, a.t("Default distribution"), a.t("Use this distribution when running wsl.exe without specifying a name."), "", func() {
					if d.Default {
						badge(a.tc("Default", "manage"), tok.Accent, tok.AccentSoft)
						return
					}
					actionButton(a.t("Set default"), "star", secondary).OnClick(func() {
						a.runLifecycle("default", d)
						a.invalidate()
					})
				})
			})
		})

		// 3. 危险操作
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text(a.t("Danger zone")).Style(s.FontSize(captionSize), s.FontWeight(600), s.TextColor(tok.Danger), s.Padding(0, 4))
			ui.Column().Style(s.Width(s.Fill), s.Radius(cardRadius), s.Background(tok.DangerSoft), s.BorderWidth(1), s.BorderColor(mix(tok.DangerSoft, tok.Danger, 0.25))).Children(func() {
				manageRow("trash", tok.Danger, a.t("Unregister distribution"), a.t("Unregistering permanently removes this distribution and its virtual disk. Export a backup first."), "", func() {
					actionButton(a.t("Unregister"), "trash", dangerSolid).OnClick(func() {
						a.AskLifecycle("unregister", d)
						a.invalidate()
					})
				})
			})
		})
	})
}

func (a *App) viewManageModal() {
	rev := a.revisionSignal()
	open := ui.NewSignal(a.ManageModalOp != "")
	ui.Watch(func() bool {
		rev.Get()
		return a.ManageModalOp != ""
	}, func(v, _ bool) {
		if open.Peek() != v {
			open.Set(v)
		}
	})
	ui.Watch(open.Get, func(v, _ bool) {
		if !v && a.ManageModalOp != "" {
			a.ManageModalOp = ""
			a.ManageValue = ""
			a.invalidate()
		}
	})
	ui.DialogBase(open, func(backdrop, p ui.Element) {
		tok := design()
		backdrop.Style(s.Background(tok.ModalBackdrop), backdropTransition())
		p.Key("manage-modal-"+a.ManageModalOp).Style(s.Width(480), s.MaxWidth(s.Percent(92)), s.Padding(20, 22), s.Gap(14), s.Radius(dialogRadius),
			s.Background(modalGlassBg(tok)), s.BorderWidth(1), s.BorderColor(tok.Line2),
			s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 48, Spread: -8, Color: s.RGBA(0, 0, 0, 0.45)}), modalTransition()).
			Material(glass.Blur{Radius: 24})
		if tok.Dark {
			p.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true}))
		}
		ui.DynamicOn(func() string {
			rev.Get()
			d, ok := a.SelectedDistro()
			if !ok || a.ManageModalOp == "" {
				return ""
			}
			return fmt.Sprintf("%s|%s|%+v|%+v|%s|%s|%d|%v", a.ManageModalOp, a.ManageValue, a.DetailInfo, a.DetailCaps, d.Name, d.Path, d.Version, d.Default)
		}, func(key string) {
			if key == "" {
				return
			}
			d, ok := a.SelectedDistro()
			if !ok || a.ManageModalOp == "" {
				return
			}
			op := a.ManageModalOp
			title, desc, iconName, reqBadge := "", "", "wrench", ""
			switch op {
			case "move":
				title, desc, iconName, reqBadge = a.t("Move installation"), a.t("Move the distribution virtual disk and registration to a new absolute path. Stop the distro first."), "folder", a.t("Requires stopping distro")
			case "resize":
				title, desc, iconName, reqBadge = a.t("Expand disk"), a.t("Expand the maximum WSL 2 virtual disk (VHDX) capacity. Shut down all WSL first."), "disk", a.t("Requires WSL shutdown")
			case "user":
				title, desc, iconName = a.t("Set default user"), a.t("Set the default Linux user when launching a terminal (must already exist)."), "user"
			}

			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(34), s.Height(34), s.Radius(controlRadius), s.Background(tok.AccentSoft), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					ui.Icon(iconSVG(iconName)).Style(s.FontSize(iconSm), s.TextColor(tok.Accent))
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(title).Style(s.FontSize(sectionSize), s.FontWeight(600), s.SingleLine(true))
						badge(d.Name, tok.Text2, tok.SubtleFill)
					})
					if reqBadge != "" {
						ui.Text(reqBadge).Style(s.FontSize(captionSize), s.TextColor(tok.Warning))
					}
				})
				iconButton(a.t("Close"), "close").OnClick(func() {
					a.ManageModalOp = ""
					a.ManageValue = ""
					a.invalidate()
				})
			})

			ui.Text(desc).Style(s.FontSize(metaSize), s.TextColor(tok.Text3), s.LineHeight(1.4))

			switch op {
			case "move":
				if cur := d.Path; cur != "" {
					ui.Textf(a.t("Current path: %s"), cur).Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(tok.Text2))
				}
				a.pathField("manage-move-input", "manage-directory", title, a.t("e.g. D:\\WSL\\Ubuntu"), &a.ManageValue, "new-directory")
			case "resize":
				if a.DetailInfo.VHDKnown {
					capText := "—"
					if a.DetailInfo.VHDCapacityKnown {
						capText = formatBytesIEC(uint64(max(a.DetailInfo.VHDCapacity, 0)))
					}
					ui.Textf(a.t("File size %s / Virtual %s"), formatBytesIEC(uint64(max(a.DetailInfo.VHDBytes, 0))), capText).
						Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(tok.Text2))
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Text(a.t("Presets")).Style(s.FontSize(captionSize), s.FontWeight(500), s.TextColor(tok.Text3))
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
						for _, preset := range []string{"64GB", "128GB", "256GB", "512GB", "1TB"} {
							pVal := preset
							selected := strings.EqualFold(strings.TrimSpace(a.ManageValue), pVal)
							kind := secondary
							if selected {
								kind = primary
							}
							actionButton(pVal, "", kind).Style(s.Height(compactControlHeight)).OnClick(func() {
								a.ManageValue = pVal
								a.invalidate()
							})
						}
					})
				})
				field("manage-resize-input", title, a.t("e.g. 256GB"), &a.ManageValue)
			case "user":
				field("manage-user-input", title, a.t("e.g. ubuntu"), &a.ManageValue)
			}

			separator()
			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				actionButton(a.t("Cancel"), "", secondary).OnClick(func() {
					a.ManageModalOp = ""
					a.ManageValue = ""
					a.invalidate()
				})
				val := strings.TrimSpace(a.ManageValue)
				actionButton(a.t("Confirm"), "check", primary).Disabled(val == "").OnClick(func() {
					a.ManageModalOp = ""
					a.Confirm = &Confirm{Kind: "manage", Distro: d, Input: op, Text: val}
					a.invalidate()
				})
			})
		})
	})
}

func (a *App) runManagement(d wsl.Distro, op, value string) {
	b, ok := a.Backend.(AdvancedBackend)
	if !ok {
		a.DetailErr = a.t("Management capabilities are unavailable. Refresh details or use Store WSL supporting these options.")
		return
	}
	_, e := a.Tasks.Submit(a.taskContext(), "manage:"+d.Name, "manage", a.t("Manage")+" "+d.Name, func(ctx context.Context, stage func(string)) error { stage(op); return b.Manage(ctx, d, op, value) })
	if e != nil {
		a.DetailErr = e.Error()
	}
}
