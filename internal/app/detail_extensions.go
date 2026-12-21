package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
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

func manageRow(c *ui.Context, iconName string, iconColor ui.Color, title, desc, meta string, action func()) {
	d := design(c)
	ui.Row(c).FillWidth().Padding(12, 16).Gap(14).AlignItems(ui.Center).Wrap().Children(func() {
		ui.Box(c).Size(34, 34).Radius(controlRadius).Background(mix(d.Surface, iconColor, 0.13)).Center().Shrink(0).Children(func() {
			ui.Icon(c, icons[iconName]).FontSize(iconSm).TextColor(iconColor)
		})
		ui.Column(c).Grow(1).MinWidth(180).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(bodySize).FontWeight(600).TextColor(d.Text)
			if desc != "" {
				ui.Text(c, desc).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.35)
			}
			if meta != "" {
				ui.Text(c, meta).Font(monoFont).FontSize(captionSize).TextColor(d.Text2).SingleLine().Tooltip(meta)
			}
		})
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(action)
	})
}

// viewManagement 采用按职责分组的直观操作行布局：
// 存储与位置 / 环境设置 / 备份与迁移 / 危险操作；每项点击后弹出专属参数弹窗并二次确认。
func (a *App) viewManagement(c *ui.Context, d wsl.Distro) {
	tok := design(c)
	if a.DetailBusy {
		ui.Text(c, a.t("status.loading")).FontSize(metaSize).TextColor(tok.Muted)
		return
	}
	caps := a.DetailCaps
	path := d.Path
	if path == "" {
		path = a.DetailInfo.Path
	}
	pathMeta := ""
	if path != "" {
		pathMeta = fmt.Sprintf(a.t("manage.currentPath"), path)
	}
	vhdMeta := ""
	if a.DetailInfo.VHDKnown {
		capText := "—"
		if a.DetailInfo.VHDCapacityKnown {
			capText = formatBytesIEC(uint64(max(a.DetailInfo.VHDCapacity, 0)))
		}
		vhdMeta = fmt.Sprintf(a.t("manage.vhdMeta"), formatBytesIEC(uint64(max(a.DetailInfo.VHDBytes, 0))), capText)
	}
	diskMeta := vhdMeta
	if a.DetailInfo.DiskUsage.Known {
		diskMeta = fmt.Sprintf(a.t("manage.diskUsageMeta"),
			formatBytesIEC(a.DetailInfo.DiskUsage.UsedBytes),
			formatBytesIEC(a.DetailInfo.DiskUsage.TotalBytes),
			formatBytesIEC(a.DetailInfo.DiskUsage.AvailableBytes))
		if vhdMeta != "" {
			diskMeta += " · " + vhdMeta
		}
	}

	notice(c, a.DetailErr, true)

	// 1. 存储与位置
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroupLabel(c, a.t("manage.groupStorage"))
		settingGroup(c).Children(func() {
			manageRow(c, "disk", tok.Accent, a.t("manage.diskAnalysis"), a.t("manage.diskAnalysisDesc"), diskMeta, func() {
				actionButton(c.Key("manage-btn-refresh-disk"), a.t("manage.refreshAnalysis"), "refresh", ghost).OnClick(func() {
					a.LoadDetails()
					a.invalidate()
				})
			})
			insetSeparator(c)
			manageRow(c, "disk", tok.Success, a.t("manage.compact"), a.t("manage.compactDesc"), "", func() {
				if d.Version != 2 {
					badge(c, a.t("manage.wsl2Only"), tok.Text3, tok.SubtleFill)
					return
				}
				if !caps.Compact {
					badge(c, a.t("manage.notSupported"), tok.Text3, tok.SubtleFill)
					return
				}
				if d.State != wsl.Stopped {
					badge(c, a.t("manage.requiresStopped"), tok.Warning, tok.WarningSoft)
					return
				}
				actionButton(c.Key("manage-btn-compact"), a.t("manage.compactBtn"), "disk", secondary).OnClick(func() {
					a.Confirm = &Confirm{Kind: "manage", Distro: d, Input: "compact"}
					a.invalidate()
				})
			})
			insetSeparator(c)
			manageRow(c, "folder", tok.Accent, a.t("manage.move"), a.t("manage.moveDesc"), pathMeta, func() {
				if !caps.Move {
					badge(c, a.t("manage.notSupported"), tok.Text3, tok.SubtleFill)
					return
				}
				actionButton(c.Key("manage-btn-move"), a.t("manage.moveBtn"), "move", secondary).OnClick(func() {
					a.openManageModal("move", "")
					a.invalidate()
				})
			})
			insetSeparator(c)
			manageRow(c, "disk", tok.Accent, a.t("manage.resize"), a.t("manage.resizeDesc"), vhdMeta, func() {
				if !caps.Resize {
					badge(c, a.t("manage.notSupported"), tok.Text3, tok.SubtleFill)
					return
				}
				if d.Version != 2 {
					badge(c, a.t("manage.wsl2Only"), tok.Text3, tok.SubtleFill)
					return
				}
				actionButton(c.Key("manage-btn-resize"), a.t("manage.resizeBtn"), "plus", secondary).OnClick(func() {
					a.openManageModal("resize", "")
					a.invalidate()
				})
			})
		})
	})

	// 2. 环境设置
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroupLabel(c, a.t("manage.groupEnv"))
		settingGroup(c).Children(func() {
			manageRow(c, "user", tok.Success, a.t("manage.user"), a.t("manage.userDesc"), "", func() {
				if !caps.DefaultUser {
					badge(c, a.t("manage.notSupported"), tok.Text3, tok.SubtleFill)
					return
				}
				actionButton(c.Key("manage-btn-user"), a.t("manage.userBtn"), "user", secondary).OnClick(func() {
					a.openManageModal("user", "")
					a.invalidate()
				})
			})
			insetSeparator(c)
			manageRow(c, "star", tok.Warning, a.t("manage.defaultTitle"), a.t("manage.defaultDesc"), "", func() {
				if d.Default {
					badge(c, a.t("manage.isDefault"), tok.Accent, tok.AccentSoft)
					return
				}
				actionButton(c.Key("manage-btn-default"), a.t("distro.setDefault"), "star", secondary).OnClick(func() {
					a.runLifecycle("default", d)
					a.invalidate()
				})
			})
		})
	})

	// 3. 危险操作
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, a.t("detail.dangerZone")).FontSize(captionSize).FontWeight(600).TextColor(tok.Danger).Padding(0, 4)
		ui.Column(c).FillWidth().Radius(cardRadius).Background(tok.DangerSoft).
			Border(1, mix(tok.DangerSoft, tok.Danger, 0.25)).Children(func() {
			manageRow(c, "trash", tok.Danger, a.t("confirm.unregister.title"), a.t("detail.dangerHint"), "", func() {
				actionButton(c.Key("manage-btn-unregister"), a.t("distro.unregister"), "trash", dangerSolid).OnClick(func() {
					a.AskLifecycle("unregister", d)
					a.invalidate()
				})
			})
		})
	})
}

func (a *App) viewManageModal(c *ui.Context) {
	d, ok := a.SelectedDistro()
	if !ok {
		a.ManageModalOp = ""
		return
	}
	op := a.ManageModalOp
	open := true
	ui.DialogBase(c.Key("manage-modal-"+op), &open, func(backdrop, p ui.Element) {
		tok := design(c)
		backdrop.Background(tok.ModalBackdrop).Transition(backdropTransition())
		p.Width(480).MaxWidthPercent(92).Padding(20, 22).Gap(14).Radius(dialogRadius).
			Material(glass.Blur{Radius: 24}).Background(modalGlassBg(tok)).
			Border(1, tok.Line2).Shadow(0, 18, 48, -8, ui.RGBA(0, 0, 0, 0.45)).
			Transition(modalTransition())
		if tok.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}

		title, desc, iconName, reqBadge := "", "", "wrench", ""
		switch op {
		case "move":
			title, desc, iconName, reqBadge = a.t("manage.move"), a.t("manage.moveDesc"), "folder", a.t("manage.requiresStopped")
		case "resize":
			title, desc, iconName, reqBadge = a.t("manage.resize"), a.t("manage.resizeDesc"), "disk", a.t("manage.requiresShutdown")
		case "user":
			title, desc, iconName = a.t("manage.user"), a.t("manage.userDesc"), "user"
		}

		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(34, 34).Radius(controlRadius).Background(tok.AccentSoft).Center().Shrink(0).Children(func() {
				ui.Icon(c, icons[iconName]).FontSize(iconSm).TextColor(tok.Accent)
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, title).FontSize(sectionSize).FontWeight(600).SingleLine()
					badge(c, d.Name, tok.Text2, tok.SubtleFill)
				})
				if reqBadge != "" {
					ui.Text(c, reqBadge).FontSize(captionSize).TextColor(tok.Warning)
				}
			})
			iconButton(c.Key("manage-modal-close"), a.t("common.close"), "close").OnClick(func() {
				a.ManageModalOp = ""
				a.ManageValue = ""
				a.invalidate()
			})
		})

		ui.Text(c, desc).FontSize(metaSize).TextColor(tok.Text3).LineHeight(1.4)

		switch op {
		case "move":
			if cur := d.Path; cur != "" {
				ui.Text(c, fmt.Sprintf(a.t("manage.currentPath"), cur)).Font(monoFont).FontSize(captionSize).TextColor(tok.Text2)
			}
			a.pathField(c, "manage-move-input", "manage-directory", title, a.t("manage.movePlaceholder"), &a.ManageValue, "new-directory")
		case "resize":
			if a.DetailInfo.VHDKnown {
				capText := "—"
				if a.DetailInfo.VHDCapacityKnown {
					capText = formatBytesIEC(uint64(max(a.DetailInfo.VHDCapacity, 0)))
				}
				ui.Text(c, fmt.Sprintf(a.t("manage.currentVhd"), formatBytesIEC(uint64(max(a.DetailInfo.VHDBytes, 0))), capText)).
					Font(monoFont).FontSize(captionSize).TextColor(tok.Text2)
			}
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, a.t("manage.presets")).FontSize(captionSize).FontWeight(500).TextColor(tok.Text3)
				ui.Row(c).FillWidth().Gap(6).Wrap().Children(func() {
					for _, preset := range []string{"64GB", "128GB", "256GB", "512GB", "1TB"} {
						pVal := preset
						selected := strings.EqualFold(strings.TrimSpace(a.ManageValue), pVal)
						kind := secondary
						if selected {
							kind = primary
						}
						actionButton(c.Key("preset-"+pVal), pVal, "", kind).Height(compactControlHeight).OnClick(func() {
							a.ManageValue = pVal
							a.invalidate()
						})
					}
				})
			})
			field(c, "manage-resize-input", title, a.t("manage.resizePlaceholder"), &a.ManageValue)
		case "user":
			field(c, "manage-user-input", title, a.t("manage.userPlaceholder"), &a.ManageValue)
		}

		separator(c)
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			actionButton(c, a.t("common.cancel"), "", secondary).OnClick(func() {
				a.ManageModalOp = ""
				a.ManageValue = ""
				a.invalidate()
			})
			val := strings.TrimSpace(a.ManageValue)
			actionButton(c, a.t("common.confirm"), "check", primary).Disabled(val == "").OnClick(func() {
				a.ManageModalOp = ""
				a.Confirm = &Confirm{Kind: "manage", Distro: d, Input: op, Text: val}
				a.invalidate()
			})
		})
	})
	if !open {
		a.ManageModalOp = ""
		a.ManageValue = ""
	}
}

func (a *App) runManagement(d wsl.Distro, op, value string) {
	b, ok := a.Backend.(AdvancedBackend)
	if !ok {
		a.DetailErr = a.t("manage.unsupported")
		return
	}
	_, e := a.Tasks.Submit(a.taskContext(), "manage:"+d.Name, "manage", a.t("detail.management")+" "+d.Name, func(ctx context.Context, stage func(string)) error { stage(op); return b.Manage(ctx, d, op, value) })
	if e != nil {
		a.DetailErr = e.Error()
	}
}
