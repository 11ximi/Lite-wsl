package app

import (
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/actions"
)

func (a *App) viewActions(c *ui.Context) {
	d := design(c)
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		pageHeader(c, a.t("page.actions"), a.t("desc.actions"), func() {
			actionButton(c, a.t("actions.add"), "plus", primary).OnClick(func() {
				a.EditingActionID = ""
				a.ActionDraft = actions.Action{Scope: "all"}
				a.ActionDistrosText = ""
				a.ActionEditorOpen = true
			})
		})
		notice(c, a.ActionMsg, false)
		if !a.ActionEditorOpen {
			notice(c, a.ActionErr, true)
		}
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Padding(0, 4).Children(func() {
				ui.Text(c, a.t("actions.library")).FontSize(captionSize).FontWeight(600).TextColor(d.Text3)
				ui.Spacer(c)
				selected, hasSelected := a.SelectedDistro()
				if hasSelected {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, a.t("backup.target")).FontSize(captionSize).TextColor(d.Text3)
						badge(c, selected.Name, d.Accent, d.AccentSoft)
					})
				} else {
					ui.Text(c, a.t("actions.noTarget")).FontSize(captionSize).TextColor(d.Text3)
				}
			})
			selected, hasSelected := a.SelectedDistro()
			settingGroup(c).Children(func() {
				list := a.Actions.List()
				if len(list) == 0 {
					ui.Column(c).Padding(28, 16).Center().Gap(8).Children(func() {
						ui.Box(c).Size(44, 44).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
							ui.Icon(c, icons["code"]).FontSize(20).TextColor(d.Text3)
						})
						ui.Text(c, a.t("actions.empty")).FontSize(bodySize).TextColor(d.Text3)
					})
					return
				}
				shown := 0
				for _, act := range list {
					if hasSelected && !actions.Match(act, selected) {
						continue
					}
					i := shown
					shown++
					if i > 0 {
						insetSeparator(c)
					}
					ui.Row(c.Key(act.ID)).Padding(10, 14).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
						ui.Column(c).Grow(1).MinWidth(160).Gap(2).Children(func() {
							ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
								ui.Text(c, act.Name).FontSize(bodySize).FontWeight(600).Grow(1).MinWidth(0).SingleLine().Tooltip(act.Name)
								badge(c, act.Scope, d.Text3, d.SubtleFill)
							})
							ui.Text(c, act.Command).Font(monoFont).FontSize(metaSize).TextColor(d.Text3).SingleLine()
						})
						actionButton(c, a.t("actions.run"), "play", secondary).Label(a.t("actions.run") + " " + act.Name).Height(compactControlHeight).Disabled(!hasSelected).OnClick(func() { a.RunAction(act, selected); a.invalidate() })
						iconButton(c, a.t("actions.edit")+" "+act.Name, "edit").OnClick(func() {
							a.EditingActionID = act.ID
							a.ActionDraft = act
							a.ActionDistrosText = strings.Join(act.Distros, ",")
							a.ActionEditorOpen = true
						})
						dangerIconButton(c, a.t("actions.delete")+" "+act.Name, "trash").Size(compactControlHeight, compactControlHeight).OnClick(func() {
							a.Confirm = &Confirm{Kind: "actiondelete", Input: act.ID, Text: act.Name}
							a.invalidate()
						})
					})
				}
			})
			ui.Text(c, a.t("actions.libraryHint")).FontSize(captionSize).TextColor(d.Text3).Padding(2, 4)
		})

		panel(c).Children(func() {
			sectionHeading(c, a.t("actions.transfer"), a.t("actions.transferHint"), "")
			field(c, "actions-path", a.t("actions.path"), a.t("actions.pathHint"), &a.ActionsPath)
			ui.Row(c).Gap(8).Wrap().Children(func() {
				a.pathPicker(c, "actions-json-input", &a.ActionsPath, "open-json")
				a.pathPicker(c, "actions-json-output", &a.ActionsPath, "save-json")
			})
			separator(c)
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				actionButton(c, a.t("actions.import"), "install", secondary).OnClick(func() {
					if a.ActionsPath != "" {
						a.ImportActions(a.ActionsPath)
					}
					a.invalidate()
				})
				actionButton(c, a.t("actions.export"), "backup", secondary).OnClick(func() { a.SaveActionsExport(a.ActionsPath); a.invalidate() })
			})
		})
	})
	if a.ActionEditorOpen {
		a.viewActionEditor(c)
	}
}

func (a *App) viewActionEditor(c *ui.Context) {
	ui.DialogBase(c.Key("action-editor"), &a.ActionEditorOpen, func(backdrop, p ui.Element) {
		d := design(c)
		_, height := c.Size()
		backdrop.Background(d.ModalBackdrop).Transition(backdropTransition())
		p.Width(580).MaxWidthPercent(92).MaxHeight(height-56).Padding(18, 20).Gap(14).Radius(dialogRadius).
			Material(glass.Blur{Radius: 24}).Background(modalGlassBg(d)).
			Border(1, d.Line2).Shadow(0, 18, 48, -8, ui.RGBA(0, 0, 0, 0.38)).Transition(modalTransition())
		if d.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("actions.new")).FontSize(sectionSize).FontWeight(600)
			ui.Spacer(c)
			iconButton(c, a.t("common.close"), "close").OnClick(func() { a.ActionEditorOpen = false })
		})
		ui.Scroll(c).MaxHeight(height - 200).Children(func() {
			ui.Column(c).Gap(12).Children(func() {
				ui.Grid(c).Columns(2).Gap(12).Children(func() {
					field(c, "act-id", a.t("actions.id"), "", &a.ActionDraft.ID)
					field(c, "act-name", a.t("actions.name"), "", &a.ActionDraft.Name)
				})
				field(c, "act-command", a.t("actions.command"), "", &a.ActionDraft.Command)
				field(c, "act-scope", a.t("actions.scope"), a.t("actions.scopeHint"), &a.ActionDraft.Scope)
				field(c, "act-distros", a.t("actions.distros"), "", &a.ActionDistrosText)
				field(c, "act-pattern", a.t("actions.pattern"), "", &a.ActionDraft.Pattern)
				separator(c)
				ui.Checkbox(c, &a.ActionDraft.RunInTerminal, a.t("actions.runInTerminal"))
				ui.Checkbox(c, &a.ActionDraft.Confirm, a.t("actions.confirm"))
				ui.Checkbox(c, &a.ActionDraft.RequiresStopped, a.t("actions.requiresStopped"))
				ui.Checkbox(c, &a.ActionDraft.RequiresSudo, a.t("actions.requiresSudo"))
				notice(c, a.ActionErr, true)
			})
		})
		separator(c)
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			actionButton(c, a.t("common.cancel"), "", secondary).OnClick(func() { a.ActionEditorOpen = false })
			actionButton(c, a.t("actions.save"), "check", primary).OnClick(func() {
				a.AddAction()
				if a.ActionErr == "" {
					a.ActionEditorOpen = false
				}
				a.invalidate()
			})
		})
	})
}
