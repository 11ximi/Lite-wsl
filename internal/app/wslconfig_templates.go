package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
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
		NameKey: "Everyday development",
		DescKey: "8 GB memory, 4 processors, page reporting and gradual memory reclaim for typical development.",
		Fields: []config.Field{
			{Section: "wsl2", Key: "memory", Value: "8GB"},
			{Section: "wsl2", Key: "processors", Value: "4"},
			{Section: "wsl2", Key: "pageReporting", Value: "true"},
			{Section: "experimental", Key: "autoMemoryReclaim", Value: "gradual"},
		},
	},
	{
		ID:      "lowmemory",
		NameKey: "Low-memory devices",
		DescKey: "4 GB memory, 2 GB swap, 60 s idle timeout and dropcache for memory-constrained laptops.",
		Fields: []config.Field{
			{Section: "wsl2", Key: "memory", Value: "4GB"},
			{Section: "wsl2", Key: "swap", Value: "2GB"},
			{Section: "wsl2", Key: "vmIdleTimeout", Value: "60000"},
			{Section: "experimental", Key: "autoMemoryReclaim", Value: "dropcache"},
		},
	},
	{
		ID:      "network",
		NameKey: "Mirrored networking",
		DescKey: "Enable mirrored networking, DNS tunneling, auto proxy, firewall and localhost forwarding.",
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
		NameKey: "systemd & virtualization",
		DescKey: "Enable systemd, nested virtualization and GUI application support; requires a recent WSL.",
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
		a.WSLConfigErr = a.t("Configuration exceeds 1 MiB; saving refused")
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
		a.WSLConfigErr = a.t("Configuration changed; choose the template again to preview")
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
	a.WSLConfigMsg = a.t("Template applied to draft; save to write the config file")
	a.clearWSLConfigDrafts()
	a.invalidate()
}

func (a *App) viewWSLConfigTemplates() {
	d := design()
	preview := a.activeTemplatePreview()
	panel().Style(s.Gap(10)).Children(func() {
		sectionHeading(a.t("Scenario templates"), a.t("Choose a template to preview field changes; edits stay in the draft and saving still uses backup and atomic write."), "")
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
			for _, tpl := range wslConfigTemplates {
				active := preview != nil && preview.TemplateID == tpl.ID
				bg, bd := glassFieldBg(d), d.Line2
				if active {
					bg, bd = d.AccentSoft, d.Accent
				}
				ui.ButtonBase().Key("wsl-template-"+tpl.ID).Label(a.t(tpl.NameKey)).AccessSelected(active).Tooltip(a.t(tpl.DescKey)).Style(s.Height(controlHeight), s.Padding(0, 12), s.Radius(controlRadius), s.Background(bg), s.BorderWidth(1), s.BorderColor(bd), s.TextColor(d.Text), s.Hover(s.Background(cardGlassHoverBg(d)), s.BorderColor(d.Line3))).Children(func() {
					ui.Text(a.t(tpl.NameKey)).Style(s.FontSize(bodySize), s.SingleLine(true))
				}).OnClick(func() { a.PreviewWSLConfigTemplate(tpl.ID); a.invalidate() })
			}
		})
		if preview != nil {
			tpl, _ := findWSLConfigTemplate(preview.TemplateID)
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(10, 12), s.Radius(rowRadius), s.Background(d.SubtleFill), s.BorderWidth(1), s.BorderColor(d.Line1)).Children(func() {
				ui.Text(a.t(tpl.NameKey)).Style(s.FontSize(metaSize), s.FontWeight(600), s.TextColor(d.Text))
				ui.Text(a.t(tpl.DescKey)).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.LineHeight(1.35))
				for _, change := range preview.Changes {
					old := change.Old
					if old == "" {
						old = a.t("unset")
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(change.Section+"."+change.Key).Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(d.Text3), s.Width(210), s.NoShrink(true), s.SingleLine(true))
						ui.Text(old).Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(d.Text3), s.SingleLine(true), s.MaxWidth(110))
						ui.Text("→").Style(s.FontSize(captionSize), s.TextColor(d.Text4), s.NoShrink(true))
						ui.Text(change.New).Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(d.Success), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
					})
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Text(a.t("Changes apply to the draft only and are not written yet.")).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.Grow(1), s.MinWidth(160))
					actionButton(a.t("Cancel"), "", ghost).Key("template-cancel").OnClick(func() { a.CancelWSLConfigTemplate() })
					actionButton(a.t("Apply to draft"), "check", primary).Key("template-apply").OnClick(func() { a.ApplyWSLConfigTemplate() })
				})
			})
		}
	})
}
