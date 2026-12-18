package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
)

// viewWSLConfigEditor 以平滑的悬浮编辑面板展开完整 .wslconfig INI 文本。
// 它与图形化设置共享同一份 App.WSLConfig / App.WSLConfigText 草稿语义，
// 关闭面板或返回图形设置不会丢弃未保存修改；保存仍走备份、原子替换与冲突检测。
func (a *App) viewWSLConfigEditor(c *ui.Context) {
	open := a.WSLConfigEditorOpen
	ui.DialogBase(c.Key("wslconfig-editor"), &open, func(backdrop, p ui.Element) {
		d := design(c)
		_, height := c.Size()
		dirty := a.wslConfigDirty()
		lines := 1 + strings.Count(a.WSLConfigText, "\n")
		byteCount := len(a.WSLConfigText)

		backdrop.Background(d.ModalBackdrop).Transition(backdropTransition())
		modalH := min(float32(620), max(float32(400), height-56))
		p.Width(760).MaxWidthPercent(94).Height(modalH).MaxHeightPercent(90).
			Radius(dialogRadius).Clip().
			Material(glass.Blur{Radius: 24}).Background(modalGlassBg(d)).
			Border(1, d.Line2).Shadow(0, 22, 56, -8, ui.RGBA(0, 0, 0, 0.50)).
			Transition(drawerTransition())
		if d.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}

		ui.Column(c).Fill().MinHeight(0).Children(func() {
			// 顶栏
			ui.Row(c).Shrink(0).FillWidth().Padding(14, 18).Gap(10).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
				ui.Box(c).Size(30, 30).Radius(controlRadius).Background(d.AccentSoft).Center().Shrink(0).Children(func() {
					ui.Icon(c, icons["file-text"]).FontSize(iconSm).TextColor(d.Accent)
				})
				ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, a.t("wslconf.editorTitle")).FontSize(sectionSize).FontWeight(600).SingleLine()
						if dirty {
							badge(c, a.t("wslconf.unsaved"), d.Warning, d.WarningSoft)
						}
					})
					ui.Text(c, a.WSLConfigPath).Font(monoFont).FontSize(captionSize).TextColor(d.Text3).
						SingleLine().Tooltip(a.WSLConfigPath)
				})
				actionButton(c.Key("wslconf-back-form"), a.t("wslconf.backToForm"), "sliders", ghost).OnClick(func() {
					a.CloseWSLConfigEditor()
					a.invalidate()
				})
				iconButton(c.Key("wslconf-close"), a.t("common.close"), "close").OnClick(func() {
					a.CloseWSLConfigEditor()
					a.invalidate()
				})
			})

			// 编辑区
			ui.Column(c).Grow(1).FillWidth().MinHeight(0).Padding(14, 18, 10, 18).Gap(10).Children(func() {
				ui.Text(c, a.t("wslconf.editorHint")).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.4)
				ed := editor(c, "wslconfig-raw-editor", a.t("settings.wslconfig"), &a.WSLConfigText, 0, a.WSLConfigCaretTop)
				a.WSLConfigCaretTop = false
				if a.FocusWSLConfigEditor {
					ed.Focus()
					a.FocusWSLConfigEditor = false
				}
				if ed.Changed() {
					a.WSLConfigMsg = ""
					if len(a.WSLConfigText) > config.MaxConfigBytes {
						a.WSLConfigErr = "配置超过 1 MiB，拒绝保存"
					} else if doc, e := config.Parse([]byte(a.WSLConfigText)); e != nil {
						a.WSLConfigErr = e.Error()
					} else {
						a.WSLConfig = doc
						a.WSLConfigErr = ""
						a.clearWSLConfigDrafts()
					}
				}
				notice(c, a.WSLConfigErr, true)
				notice(c, a.WSLConfigMsg, false)
			})

			// 底部操作条
			ui.Row(c).Shrink(0).FillWidth().Padding(10, 18).Gap(8).AlignItems(ui.Center).
				Background(modalSidebarBg(d)).BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
				ui.Text(c, fmt.Sprintf(a.t("wslconf.stats"), lines, byteCount)).
					Font(monoFont).FontSize(captionSize).FontFeatures("tnum").TextColor(d.Text3).Grow(1).SingleLine()
				if strings.TrimSpace(a.WSLConfigText) != "" {
					actionButton(c.Key("wslconf-clear"), a.t("wslconf.clear"), "trash", ghost).OnClick(func() {
						a.RequestClearWSLConfig()
						a.invalidate()
					})
				}
				actionButton(c.Key("wslconf-reload"), a.t("settings.loadWsl"), "refresh", secondary).OnClick(func() {
					a.RequestReloadWSLConfig()
					a.invalidate()
				})
				actionButton(c.Key("wslconf-save"), a.t("settings.saveWsl"), "check", primary).
					Disabled(a.WSLConfig == nil || a.WSLConfigErr != "").OnClick(func() {
					a.SaveWSLConfig()
					a.invalidate()
				})
			})
		})
	})
	if !open {
		a.CloseWSLConfigEditor()
	}
}
