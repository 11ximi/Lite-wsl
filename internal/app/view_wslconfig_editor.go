package app

import (
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
)

// viewWSLConfigEditor edits the same draft as the structured form; closing
// keeps unsaved text for either editor, and saving still uses conflict checks.
func (a *App) viewWSLConfigEditor() {
	beginPageSignals(a)
	open := pageChoiceSignal(a, &a.WSLConfigEditorOpen)
	rev := a.revisionSignal()
	ui.DialogBase(open, func(backdrop, p ui.Element) {
		d := design()
		c := ui.Current()
		modalH := func() float32 { return min(float32(620), max(float32(400), c.Size().Get().Height-56)) }
		backdrop.Style(s.Background(d.ModalBackdrop), backdropTransition())
		p.Key("wslconfig-editor").Material(glass.Blur{Radius: 24}).Style(s.Width(760), s.MaxWidth(s.Percent(94)), s.Height(modalH), s.MaxHeight(s.Percent(90)),
			s.Radius(dialogRadius), s.Overflow(s.Clip), s.Background(modalGlassBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2),
			s.Shadow(s.BoxShadow{X: 0, Y: 22, Blur: 56, Spread: -8, Color: s.RGBA(0, 0, 0, 0.50)}), drawerTransition())
		if d.Dark {
			p.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true}))
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Padding(14, 18), s.Gap(10), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(d.Line1)).Children(func() {
				ui.Box().Style(s.Width(30), s.Height(30), s.Radius(controlRadius), s.Background(d.AccentSoft), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					ui.Icon(iconSVG("file-text")).Style(s.FontSize(iconSm), s.TextColor(d.Accent))
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(a.t("Edit .wslconfig")).Style(s.FontSize(sectionSize), s.FontWeight(600), s.SingleLine(true))
						// 编辑区输入不会重建对话框，未保存标记需绑定 revision。
						ui.Show(func() bool { rev.Get(); return a.wslConfigDirty() }, func() {
							badge(a.t("Unsaved changes"), d.Warning, d.WarningSoft)
						}, nil)
					})
					ui.Text(a.WSLConfigPath).Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(d.Text3), s.SingleLine(true)).Tooltip(a.WSLConfigPath)
				})
				actionButton(a.t("Back to form"), "sliders", ghost).Key("wslconfig-back-form").OnClick(func() { a.CloseWSLConfigEditor(); open.Set(false); a.invalidate() })
				iconButton(a.t("Close"), "close").Key("wslconfig-close").OnClick(func() { a.CloseWSLConfigEditor(); open.Set(false); a.invalidate() })
			})
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(14, 18, 10, 18), s.Gap(10)).Children(func() {
				ui.Text(a.t("Preserves comments, unknown keys, BOM, and line endings. Returning to the form keeps unsaved drafts.")).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.LineHeight(1.4))
				text := pageSignal(a, &a.WSLConfigText)
				ed := ui.TextArea(text)
				ed.Key("wslconfig-raw-editor").Label(a.t(".wslconfig (unsaved edits)"))
				ed.Style(s.Grow(1), s.MinHeight(0), s.Font(monoFont), s.FontSize(metaSize), s.Padding(12), s.Radius(rowRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.TextColor(d.Text), s.Focused(s.BorderColor(d.Accent)))
				if a.FocusWSLConfigEditor {
					a.FocusWSLConfigEditor = false
					ed.AutoFocus()
				}
				if a.WSLConfigCaretTop {
					a.WSLConfigCaretTop = false
					ed.SetTextSelection(0, 0)
				}
				ui.Watch(text.Get, func(next, prev string) {
					if next == prev {
						return
					}
					a.WSLConfigMsg = ""
					if len(next) > config.MaxConfigBytes {
						a.WSLConfigErr = "配置超过 1 MiB，拒绝保存"
					} else if doc, e := config.Parse([]byte(next)); e != nil {
						a.WSLConfigErr = e.Error()
					} else {
						a.WSLConfig = doc
						a.WSLConfigErr = ""
						a.clearWSLConfigDrafts()
					}
					// 输入只更新文本信号；递增 revision 让错误提示、统计、未保存标记与保存按钮可用性一起刷新。
					a.invalidate()
				})
				ui.Dynamic(func() { _ = a.revisionSignal().Get(); notice(a.WSLConfigErr, true); notice(a.WSLConfigMsg, false) })
			})
			ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Padding(10, 18), s.Gap(8), s.Align(s.Center), s.Background(modalSidebarBg(d)), s.BorderWidth(1, 0, 0, 0), s.BorderColor(d.Line1)).Children(func() {
				ui.Dynamic(func() {
					_ = a.revisionSignal().Get()
					text := a.WSLConfigText
					lines := 1 + strings.Count(text, "\n")
					byteCount := len(text)
					ui.Textf(a.t("%d lines · %d bytes"), lines, byteCount).Style(s.Font(monoFont), s.FontSize(captionSize), s.FontFeatures("tnum"), s.TextColor(d.Text3), s.Grow(1), s.SingleLine(true))
				})
				ui.Show(func() bool { rev.Get(); return strings.TrimSpace(a.WSLConfigText) != "" }, func() {
					actionButton(a.t("Clear file"), "trash", ghost).Key("wslconfig-clear").OnClick(func() { a.RequestClearWSLConfig(); a.invalidate() })
				}, nil)
				actionButton(a.t("Reload .wslconfig"), "refresh", secondary).Key("wslconfig-editor-reload").OnClick(func() { a.RequestReloadWSLConfig(); a.invalidate() })
				actionButton(a.t("Save .wslconfig"), "check", primary).Key("wslconfig-editor-save").Disabled(func() bool {
					rev.Get()
					return a.WSLConfig == nil || a.WSLConfigErr != ""
				}).OnClick(func() { a.SaveWSLConfig(); a.invalidate() })
			})
		})
	})
}
