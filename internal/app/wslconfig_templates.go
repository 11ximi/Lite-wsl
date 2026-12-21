package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
)

type wslConfigTemplate struct {
	ID      string
	NameKey string
	DescKey string
	Fields  []config.Field
}

var wslConfigTemplates = []wslConfigTemplate{
	{
		ID:      "balanced",
		NameKey: "template.balanced",
		DescKey: "template.balancedDesc",
		Fields: []config.Field{
			{Section: "wsl2", Key: "memory", Value: "8GB"},
			{Section: "wsl2", Key: "processors", Value: "4"},
			{Section: "wsl2", Key: "pageReporting", Value: "true"},
			{Section: "experimental", Key: "autoMemoryReclaim", Value: "gradual"},
		},
	},
	{
		ID:      "lowmemory",
		NameKey: "template.lowmemory",
		DescKey: "template.lowmemoryDesc",
		Fields: []config.Field{
			{Section: "wsl2", Key: "memory", Value: "4GB"},
			{Section: "wsl2", Key: "swap", Value: "2GB"},
			{Section: "wsl2", Key: "vmIdleTimeout", Value: "60000"},
			{Section: "experimental", Key: "autoMemoryReclaim", Value: "dropcache"},
		},
	},
	{
		ID:      "network",
		NameKey: "template.network",
		DescKey: "template.networkDesc",
		Fields: []config.Field{
			{Section: "wsl2", Key: "networkingMode", Value: "mirrored"},
			{Section: "wsl2", Key: "dnsTunneling", Value: "true"},
			{Section: "wsl2", Key: "autoProxy", Value: "true"},
			{Section: "wsl2", Key: "firewall", Value: "true"},
			{Section: "wsl2", Key: "localhostForwarding", Value: "true"},
		},
	},
	{
		ID:      "systemd",
		NameKey: "template.systemd",
		DescKey: "template.systemdDesc",
		Fields: []config.Field{
			{Section: "boot", Key: "systemd", Value: "true"},
			{Section: "wsl2", Key: "nestedVirtualization", Value: "true"},
			{Section: "wsl2", Key: "guiApplications", Value: "true"},
		},
	},
}

type wslConfigFieldChange struct {
	Section, Key, Old, New string
}

type wslConfigTemplatePreview struct {
	TemplateID string
	BaseText   string
	NewText    string
	Changes    []wslConfigFieldChange
}

func findWSLConfigTemplate(id string) (wslConfigTemplate, bool) {
	for _, tpl := range wslConfigTemplates {
		if tpl.ID == id {
			return tpl, true
		}
	}
	return wslConfigTemplate{}, false
}

// PreviewWSLConfigTemplate 校验场景模板并生成字段级差异预览；
// 预览只修改内存草稿，不写磁盘，实际保存仍走备份、原子写与冲突检测。
func (a *App) PreviewWSLConfigTemplate(id string) {
	tpl, ok := findWSLConfigTemplate(id)
	if !ok {
		return
	}
	if !a.flushWSLConfigDrafts() {
		return
	}
	if len(a.WSLConfigText) > config.MaxConfigBytes {
		a.WSLConfigErr = a.t("wslconf.tooLarge")
		return
	}
	doc, err := config.Parse([]byte(a.WSLConfigText))
	if err != nil {
		a.WSLConfigErr = err.Error()
		return
	}
	newText, err := config.UpdateFields(a.WSLConfigText, tpl.Fields)
	if err != nil {
		a.WSLConfigErr = err.Error()
		return
	}
	changes := make([]wslConfigFieldChange, 0, len(tpl.Fields))
	for _, field := range tpl.Fields {
		old, _ := doc.Get(field.Section, field.Key)
		changes = append(changes, wslConfigFieldChange{
			Section: field.Section, Key: field.Key,
			Old: strings.TrimSpace(old), New: strings.TrimSpace(field.Value),
		})
	}
	a.WSLTemplatePreview = &wslConfigTemplatePreview{
		TemplateID: id,
		BaseText:   a.WSLConfigText,
		NewText:    newText,
		Changes:    changes,
	}
	a.WSLConfigErr = ""
}

func (a *App) activeTemplatePreview() *wslConfigTemplatePreview {
	p := a.WSLTemplatePreview
	if p == nil || p.BaseText != a.WSLConfigText {
		return nil
	}
	return p
}

func (a *App) CancelWSLConfigTemplate() {
	a.WSLTemplatePreview = nil
	a.invalidate()
}

// ApplyWSLConfigTemplate 将预览结果写入共享的 .wslconfig 草稿与文本编辑器状态，
// 不直接落盘；用户随后可继续编辑，或用现有保存流程备份并原子写入。
func (a *App) ApplyWSLConfigTemplate() {
	if !a.flushWSLConfigDrafts() {
		return
	}
	p := a.activeTemplatePreview()
	if p == nil {
		a.WSLConfigErr = a.t("template.stale")
		return
	}
	doc, err := config.Parse([]byte(p.NewText))
	if err != nil {
		a.WSLConfigErr = err.Error()
		return
	}
	a.WSLConfigText = p.NewText
	a.WSLConfig = doc
	a.WSLTemplatePreview = nil
	a.WSLConfigErr = ""
	a.WSLConfigMsg = a.t("template.applied")
	a.clearWSLConfigDrafts()
	a.invalidate()
}

func (a *App) viewWSLConfigTemplates(c *ui.Context) {
	d := design(c)
	preview := a.activeTemplatePreview()
	panel(c).Gap(10).Children(func() {
		sectionHeading(c, a.t("template.title"), a.t("template.hint"), "")
		ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
			for _, tpl := range wslConfigTemplates {
				active := preview != nil && preview.TemplateID == tpl.ID
				btn := ui.ButtonBase(c.Key("wsl-template-"+tpl.ID)).Label(a.t(tpl.NameKey)).
					Height(controlHeight).Padding(0, 12).Radius(controlRadius).TextColor(d.Text)
				bg, bd := d.FieldBg, d.Line2
				if active {
					bg, bd = d.AccentSoft, d.Accent
				} else if btn.Hovered() {
					bg, bd = d.HoverSurface, d.Line3
				}
				btn.Background(hoverColor(btn, "tpl-bg-"+tpl.ID, bg, active || btn.Hovered())).
					Border(1, hoverColor(btn, "tpl-bd-"+tpl.ID, bd, active || btn.Hovered())).
					AccessSelected(active).Tooltip(a.t(tpl.DescKey)).Children(func() {
					ui.Text(c, a.t(tpl.NameKey)).FontSize(bodySize).SingleLine()
				}).OnClick(func() {
					a.PreviewWSLConfigTemplate(tpl.ID)
					a.invalidate()
				})
			}
		})
		if preview != nil {
			tpl, _ := findWSLConfigTemplate(preview.TemplateID)
			ui.Column(c).FillWidth().Gap(8).Padding(10, 12).Radius(rowRadius).
				Background(d.SubtleFill).Border(1, d.Line1).Children(func() {
				ui.Text(c, a.t(tpl.NameKey)).FontSize(metaSize).FontWeight(600).TextColor(d.Text)
				ui.Text(c, a.t(tpl.DescKey)).FontSize(captionSize).TextColor(d.Text3).LineHeight(1.35)
				for _, change := range preview.Changes {
					old := change.Old
					if old == "" {
						old = a.t("template.unset")
					}
					ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, change.Section+"."+change.Key).Font(monoFont).FontSize(captionSize).
							TextColor(d.Text3).Width(210).Shrink(0).SingleLine()
						ui.Text(c, old).Font(monoFont).FontSize(captionSize).TextColor(d.Text3).
							SingleLine().MaxWidth(110)
						ui.Text(c, "→").FontSize(captionSize).TextColor(d.Text4).Shrink(0)
						ui.Text(c, change.New).Font(monoFont).FontSize(captionSize).TextColor(d.Success).
							SingleLine().Grow(1).MinWidth(0)
					})
				}
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Text(c, a.t("template.draftOnly")).FontSize(captionSize).TextColor(d.Text3).Grow(1).MinWidth(160)
					actionButton(c.Key("wsl-template-cancel"), a.t("common.cancel"), "", ghost).OnClick(func() {
						a.CancelWSLConfigTemplate()
					})
					actionButton(c.Key("wsl-template-apply"), a.t("template.apply"), "check", primary).OnClick(func() {
						a.ApplyWSLConfigTemplate()
					})
				})
			})
		}
	})
}
