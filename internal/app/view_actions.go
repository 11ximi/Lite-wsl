package app

import (
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/actions"
)

func (a *App) viewActions() {
	beginPageSignals(a)
	d := design()
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(a.t("page.actions"), a.t("desc.actions"), func() {
			actionButton(a.t("actions.add"), "plus", primary).OnClick(func() {
				a.EditingActionID = ""
				a.ActionDraft = actions.Action{Scope: "all"}
				a.ActionDistrosText = ""
				a.ActionEditorOpen = true
				a.invalidate()
			})
		})
		ui.Dynamic(func() { _ = a.revisionSignal().Get(); a.viewActionsContent(d) })
	})
}

func (a *App) viewActionsContent(d designTokens) {
	notice(a.ActionMsg, false)
	if !a.ActionEditorOpen {
		notice(a.ActionErr, true)
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(0, 4)).Children(func() {
			ui.Text(a.t("actions.library")).Style(s.FontSize(captionSize), s.FontWeight(600), s.TextColor(d.Text3))
			ui.Spacer()
			selected, hasSelected := a.SelectedDistro()
			if hasSelected {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(a.t("backup.target")).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
					badge(selected.Name, d.Accent, d.AccentSoft)
				})
			} else {
				ui.Text(a.t("actions.noTarget")).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
			}
		})
		selected, hasSelected := a.SelectedDistro()
		settingGroup().Children(func() {
			list := a.Actions.List()
			if len(list) == 0 {
				ui.Column().Style(s.Padding(28, 16), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(44), s.Height(44), s.Radius(cardRadius), s.Background(d.SubtleFill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Icon(iconSVG("code")).Style(s.FontSize(20), s.TextColor(d.Text3))
					})
					ui.Text(a.t("actions.empty")).Style(s.FontSize(bodySize), s.TextColor(d.Text3))
				})
				return
			}
			shown := 0
			for _, act := range list {
				if hasSelected && !actions.Match(act, selected) {
					continue
				}
				if shown > 0 {
					insetSeparator()
				}
				shown++
				ui.Row().Key(act.ID).Style(s.Padding(10, 14), s.Gap(10), s.Wrap(true), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Text(act.Name).Style(s.FontSize(bodySize), s.FontWeight(600), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).Tooltip(act.Name)
							badge(act.Scope, d.Text3, d.SubtleFill)
						})
						ui.Text(act.Command).Style(s.Font(monoFont), s.FontSize(metaSize), s.TextColor(d.Text3), s.SingleLine(true))
					})
					actionButton(a.t("actions.run"), "play", secondary).Label(a.t("actions.run") + " " + act.Name).Style(s.Height(compactControlHeight)).Disabled(!hasSelected).OnClick(func() { a.RunAction(act, selected); a.invalidate() })
					iconButton(a.t("actions.edit")+" "+act.Name, "edit").OnClick(func() {
						a.EditingActionID = act.ID
						a.ActionDraft = act
						a.ActionDistrosText = strings.Join(act.Distros, ",")
						a.ActionEditorOpen = true
						a.invalidate()
					})
					dangerIconButton(a.t("actions.delete")+" "+act.Name, "trash").Style(s.Width(compactControlHeight), s.Height(compactControlHeight)).OnClick(func() {
						a.Confirm = &Confirm{Kind: "actiondelete", Input: act.ID, Text: act.Name}
						a.invalidate()
					})
				})
			}
		})
		ui.Text(a.t("actions.libraryHint")).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.Padding(2, 4))
	})
	panel().Children(func() {
		sectionHeading(a.t("actions.transfer"), a.t("actions.transferHint"), "")
		field("actions-path", a.t("actions.path"), a.t("actions.pathHint"), &a.ActionsPath)
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			a.pathPicker("actions-json-input", &a.ActionsPath, "open-json")
			a.pathPicker("actions-json-output", &a.ActionsPath, "save-json")
		})
		separator()
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			actionButton(a.t("actions.import"), "install", secondary).OnClick(func() {
				if a.ActionsPath != "" {
					a.ImportActions(a.ActionsPath)
				}
				a.invalidate()
			})
			actionButton(a.t("actions.export"), "backup", secondary).OnClick(func() { a.SaveActionsExport(a.ActionsPath); a.invalidate() })
		})
	})
}

func (a *App) viewActionEditor() {
	beginPageSignals(a)
	open := pageChoiceSignal(a, &a.ActionEditorOpen)
	ui.DialogBase(open, func(backdrop, p ui.Element) {
		d := design()
		c := ui.Current()
		height := func() float32 { return max(float32(200), c.Size().Get().Height-56) }
		backdrop.Style(s.Background(d.ModalBackdrop), backdropTransition())
		p.Style(s.Width(580), s.MaxWidth(s.Percent(92)), s.MaxHeight(height), s.Padding(18, 20), s.Gap(14), s.Radius(dialogRadius),
			s.Background(modalGlassBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2),
			s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 48, Spread: -8, Color: s.RGBA(0, 0, 0, 0.38)}), modalTransition())
		if d.Dark {
			p.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true}))
		}
		p.Material(glass.Blur{Radius: 24})
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text(a.t("actions.new")).Style(s.FontSize(sectionSize), s.FontWeight(600))
			ui.Spacer()
			iconButton(a.t("common.close"), "close").OnClick(func() { a.ActionEditorOpen = false; open.Set(false); a.invalidate() })
		})
		ui.ScrollView().Style(s.MaxHeight(func() float32 { return max(float32(160), height()-200) })).Children(func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(12)).Children(func() {
					field("act-id", a.t("actions.id"), "", &a.ActionDraft.ID)
					field("act-name", a.t("actions.name"), "", &a.ActionDraft.Name)
				})
				field("act-command", a.t("actions.command"), "", &a.ActionDraft.Command)
				field("act-scope", a.t("actions.scope"), a.t("actions.scopeHint"), &a.ActionDraft.Scope)
				field("act-distros", a.t("actions.distros"), "", &a.ActionDistrosText)
				field("act-pattern", a.t("actions.pattern"), "", &a.ActionDraft.Pattern)
				separator()
				runSig := pageSignal(a, &a.ActionDraft.RunInTerminal)
				ui.Checkbox(runSig, a.t("actions.runInTerminal")).OnChange(func() { a.ActionDraft.RunInTerminal = runSig.Get() })
				confirmSig := pageSignal(a, &a.ActionDraft.Confirm)
				ui.Checkbox(confirmSig, a.t("actions.confirm")).OnChange(func() { a.ActionDraft.Confirm = confirmSig.Get() })
				stoppedSig := pageSignal(a, &a.ActionDraft.RequiresStopped)
				ui.Checkbox(stoppedSig, a.t("actions.requiresStopped")).OnChange(func() { a.ActionDraft.RequiresStopped = stoppedSig.Get() })
				sudoSig := pageSignal(a, &a.ActionDraft.RequiresSudo)
				ui.Checkbox(sudoSig, a.t("actions.requiresSudo")).OnChange(func() { a.ActionDraft.RequiresSudo = sudoSig.Get() })
				// 对话框内容只在打开时挂载，保存失败的校验提示需绑定 revision 才会出现。
				ui.Dynamic(func() {
					_ = a.revisionSignal().Get()
					notice(a.ActionErr, true)
				})
			})
		})
		separator()
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			actionButton(a.t("common.cancel"), "", secondary).OnClick(func() { a.ActionEditorOpen = false; open.Set(false); a.invalidate() })
			actionButton(a.t("actions.save"), "check", primary).OnClick(func() {
				a.AddAction()
				if a.ActionErr == "" {
					a.ActionEditorOpen = false
					open.Set(false)
				}
				a.invalidate()
			})
		})
	})
}
