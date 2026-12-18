package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
)

func (a *App) configDrafts() map[string]string {
	if a.ConfigDrafts == nil {
		a.ConfigDrafts = map[string]string{}
	}
	return a.ConfigDrafts
}

func (a *App) configFocus() map[string]bool {
	if a.ConfigFocus == nil {
		a.ConfigFocus = map[string]bool{}
	}
	return a.ConfigFocus
}

type wslTextFieldSpec struct {
	key, section, name string
}

// wslTextFields 列出 .wslconfig 图形表单中所有通过文本输入框编辑的字段，
// 用于在切换至直接文件编辑或保存前统一刷新与校验未失焦草稿。
var wslTextFields = []wslTextFieldSpec{
	{"memory", "wsl2", "memory"},
	{"processors", "wsl2", "processors"},
	{"swap", "wsl2", "swap"},
	{"swapFile", "wsl2", "swapFile"},
	{"vmIdleTimeout", "wsl2", "vmIdleTimeout"},
	{"kernel", "wsl2", "kernel"},
	{"kernelCommandLine", "wsl2", "kernelCommandLine"},
}

// clearConfigDrafts 丢弃所有未提交的结构化字段草稿。
func (a *App) clearConfigDrafts() {
	a.ConfigDrafts = map[string]string{}
	a.ConfigFocus = map[string]bool{}
}

// clearWSLConfigDrafts 仅清理 .wslconfig 相关的文本草稿，不影响发行版 wsl.conf 草稿。
func (a *App) clearWSLConfigDrafts() {
	for _, spec := range wslTextFields {
		dk := "field:" + spec.key
		delete(a.ConfigDrafts, dk)
		delete(a.ConfigFocus, dk)
	}
}

// clearDistroConfigDrafts 仅清理发行版 wsl.conf 相关的文本草稿。
func (a *App) clearDistroConfigDrafts() {
	dk := "field:default-user"
	delete(a.ConfigDrafts, dk)
	delete(a.ConfigFocus, dk)
}

func (a *App) hasPendingWSLConfigDraft() bool {
	if len(a.ConfigDrafts) == 0 {
		return false
	}
	doc, err := config.Parse([]byte(a.WSLConfigText))
	if err != nil {
		return true
	}
	for _, spec := range wslTextFields {
		if draft, ok := a.ConfigDrafts["field:"+spec.key]; ok {
			stored, _ := doc.Get(spec.section, spec.name)
			if strings.TrimSpace(draft) != strings.TrimSpace(stored) {
				return true
			}
		}
	}
	return false
}

// flushWSLConfigDrafts 将当前所有待提交的 .wslconfig 表单草稿一次性校验并写回共享文档。
// 任一字段非法时保留草稿与错误提示并返回 false，防止静默丢弃或写入中间态。
func (a *App) flushWSLConfigDrafts() bool {
	if len(a.ConfigDrafts) == 0 {
		return true
	}
	for _, spec := range wslTextFields {
		dk := "field:" + spec.key
		value, ok := a.ConfigDrafts[dk]
		if !ok {
			continue
		}
		if strings.TrimSpace(value) == "" {
			// 空白字段表示保留原配置；删除键走直接文本编辑。
			delete(a.ConfigDrafts, dk)
			continue
		}
		if !a.commitConfigField(&a.WSLConfigText, &a.WSLConfigErr, spec.section, spec.name, value) {
			return false
		}
		delete(a.ConfigDrafts, dk)
		delete(a.ConfigFocus, dk)
	}
	return true
}

func commitConfigField(text *string, errText *string, section, name, value string) bool {
	updated, e := config.UpdateField(*text, section, name, value)
	if e != nil {
		*errText = e.Error()
		return false
	}
	*text = updated
	*errText = ""
	return true
}

func (a *App) commitConfigField(text *string, errText *string, section, name, value string) bool {
	if !commitConfigField(text, errText, section, name, value) {
		return false
	}
	if text == &a.WSLConfigText {
		if doc, pe := config.Parse([]byte(*text)); pe == nil {
			a.WSLConfig = doc
		}
	}
	return true
}

// configField 在输入期间只保存草稿，失焦后才校验并写回文档：
// 逐字符输入 “16GB” 的中间态不会被当作配置值写入。
func (a *App) configField(c *ui.Context, key, label, hint, section, name string, text *string, errText *string) {
	doc, e := config.Parse([]byte(*text))
	if e != nil {
		*errText = e.Error()
		return
	}
	stored, _ := doc.Get(section, name)
	draftKey := "field:" + key
	value, hasDraft := a.ConfigDrafts[draftKey]
	if !hasDraft {
		value = stored
	}
	input := field(c, key, label, hint, &value)
	if input.Changed() {
		a.configDrafts()[draftKey] = value
		hasDraft = true
	}
	focus := a.configFocus()
	if input.Focused() {
		focus[draftKey] = true
		return
	}
	if !focus[draftKey] {
		return
	}
	delete(focus, draftKey)
	if !hasDraft {
		return
	}
	if strings.TrimSpace(value) == "" {
		// 空白字段表示保留原配置；删除键仍走直接文本编辑。
		delete(a.ConfigDrafts, draftKey)
		*errText = ""
		return
	}
	if !a.commitConfigField(text, errText, section, name, value) {
		// 保留草稿与错误，用户回到输入框修正后才能保存。
		return
	}
	delete(a.ConfigDrafts, draftKey)
}

var networkingModes = []string{"nat", "mirrored", "bridged", "virtioproxy", "consomme", "none"}
var autoMemoryReclaimModes = []string{"", "disabled", "gradual", "dropcache"}

func (a *App) configDropdownRow(c *ui.Context, key, label, hint, section, name, currentLabel string, options []struct{ value, label string }) {
	d := design(c)
	settingRow(c, label, hint, func() {
		btn := ui.ButtonBase(c.Key(key)).Label(currentLabel).Height(controlHeight).MinWidth(132).Padding(0, 10).Gap(8).Radius(controlRadius).
			FontSize(bodySize).TextColor(d.Text)
		bg, bd := d.FieldBg, d.Line2
		if btn.Hovered() {
			bg, bd = d.HoverSurface, d.Line3
		}
		btn.Background(hoverColor(btn, "dd-bg-"+key, bg, btn.Hovered())).
			Border(1, hoverColor(btn, "dd-bd-"+key, bd, btn.Hovered()))
		applyPressScale(c, btn)
		btn.Children(func() {
			ui.Text(c, currentLabel).Grow(1).SingleLine()
			ui.Icon(c, icons["chevron-down"]).FontSize(iconXs).TextColor(d.Muted)
		}).PopoverMenuButton(func(m *ui.Menu) {
			for _, opt := range options {
				if m.Item(opt.label).Checked(opt.label == currentLabel).Chosen() {
					var updated string
					var err error
					if opt.value == "" {
						updated, err = config.DeleteField(a.WSLConfigText, section, name)
					} else {
						updated, err = config.UpdateField(a.WSLConfigText, section, name, opt.value)
					}
					if err != nil {
						a.WSLConfigErr = err.Error()
					} else {
						a.WSLConfigText = updated
						a.WSLConfigErr = ""
						if doc, pe := config.Parse([]byte(updated)); pe == nil {
							a.WSLConfig = doc
						}
					}
				}
			}
		})
	})
}

func (a *App) configNetworkMode(c *ui.Context) {
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		a.WSLConfigErr = e.Error()
		return
	}
	value, _ := doc.Get("wsl2", "networkingMode")
	if value == "" {
		value = "nat"
	}
	var opts []struct{ value, label string }
	for _, mode := range networkingModes {
		opts = append(opts, struct{ value, label string }{mode, mode})
	}
	hint := a.t("wslconf.net." + value)
	if strings.Contains(hint, "需要添加词条") {
		hint = a.t("conf.networkHint")
	}
	a.configDropdownRow(c, "wsl-networking-mode", a.t("conf.network"), hint, "wsl2", "networkingMode", value, opts)
}

func (a *App) configAutoMemoryReclaim(c *ui.Context) {
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		a.WSLConfigErr = e.Error()
		return
	}
	value, _ := doc.Get("experimental", "autoMemoryReclaim")
	currentLabel := a.t("wslconf.defaultOption")
	if value != "" {
		currentLabel = value
	}
	opts := []struct{ value, label string }{
		{"", a.t("wslconf.defaultOption")},
		{"disabled", "disabled"},
		{"gradual", "gradual"},
		{"dropcache", "dropcache"},
	}
	hintKey := "wslconf.reclaim.default"
	if value != "" {
		hintKey = "wslconf.reclaim." + value
	}
	hint := a.t(hintKey)
	if strings.Contains(hint, "需要添加词条") {
		hint = a.t("wslconf.reclaimHint")
	}
	a.configDropdownRow(c, "wsl-auto-reclaim", a.t("wslconf.autoReclaim"), hint, "experimental", "autoMemoryReclaim", currentLabel, opts)
}

// configGlobalBool 渲染 .wslconfig 中的布尔开关；未设置时按 WSL 默认值 defaultOn 显示。
func (a *App) configGlobalBool(c *ui.Context, key, label, hint, section, name string, defaultOn bool) {
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		return
	}
	raw, exists := doc.Get(section, name)
	enabled := defaultOn
	if exists {
		enabled = strings.EqualFold(strings.TrimSpace(raw), "true")
	}
	settingRow(c, label, hint, func() {
		ternSwitch(c, "wsl-"+key, label, &enabled, func(next bool) {
			val := "false"
			if next {
				val = "true"
			}
			a.commitConfigField(&a.WSLConfigText, &a.WSLConfigErr, section, name, val)
		})
	})
}

func (a *App) viewStructuredDistro(c *ui.Context) {
	d := design(c)
	if !a.ConfLoaded {
		notice(c, a.t("conf.readFirst"), false)
		return
	}
	ui.Column(c).FillWidth().Padding(16).Gap(14).Radius(rowRadius).Background(d.SubtleFill).Children(func() {
		ui.Text(c, a.t("conf.structuredHint")).FontSize(metaSize).TextColor(d.Muted).LineHeight(1.35)
		x, ok := a.SelectedDistro()
		if ok && x.Version != 1 {
			a.configBool(c, "systemd", a.t("conf.systemdHint"), "boot", "systemd")
		}
		a.configField(c, "default-user", a.t("manage.user"), a.t("conf.userHint"), "user", "default", &a.ConfText, &a.ConfErr)
		a.configBool(c, a.t("conf.interop"), a.t("wslconf.interopHint"), "interop", "enabled")
	})
}

// viewStructuredGlobal 以类似 WSL Settings 的分组卡片呈现常用 .wslconfig 选项，
// 所有读写与校验统一经 internal/config/fields.go 落到共享的 WSLConfigText / WSLConfig。
func (a *App) viewStructuredGlobal(c *ui.Context) {
	// 1. 内存与处理器
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroupLabel(c, a.t("wslconf.groupMemory"))
		settingGroup(c).Children(func() {
			ui.Column(c).FillWidth().Padding(14).Gap(14).Children(func() {
				ui.Grid(c).Columns(2).Gap(16).Children(func() {
					a.configField(c, "memory", a.t("conf.memory"), a.t("wslconf.memoryHint"), "wsl2", "memory", &a.WSLConfigText, &a.WSLConfigErr)
					a.configField(c, "processors", a.t("conf.cpu"), a.t("wslconf.cpuHint"), "wsl2", "processors", &a.WSLConfigText, &a.WSLConfigErr)
					a.configField(c, "swap", a.t("conf.swap"), a.t("wslconf.swapHint"), "wsl2", "swap", &a.WSLConfigText, &a.WSLConfigErr)
					a.configField(c, "vmIdleTimeout", a.t("wslconf.vmIdleTimeout"), a.t("wslconf.vmIdleHint"), "wsl2", "vmIdleTimeout", &a.WSLConfigText, &a.WSLConfigErr)
				})
				a.configField(c, "swapFile", a.t("wslconf.swapFile"), a.t("wslconf.swapFileHint"), "wsl2", "swapFile", &a.WSLConfigText, &a.WSLConfigErr)
			})
		})
	})

	// 2. 网络
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroupLabel(c, a.t("wslconf.groupNetwork"))
		settingGroup(c).Children(func() {
			a.configNetworkMode(c)
			insetSeparator(c)
			a.configGlobalBool(c, "localhost-fwd", a.t("wslconf.localhostFwd"), a.t("wslconf.localhostHint"), "wsl2", "localhostForwarding", true)
			insetSeparator(c)
			a.configGlobalBool(c, "dns-tunneling", a.t("wslconf.dnsTunneling"), a.t("wslconf.dnsHint"), "wsl2", "dnsTunneling", true)
			insetSeparator(c)
			a.configGlobalBool(c, "firewall", a.t("wslconf.firewall"), a.t("wslconf.firewallHint"), "wsl2", "firewall", true)
			insetSeparator(c)
			a.configGlobalBool(c, "auto-proxy", a.t("wslconf.autoProxy"), a.t("wslconf.autoProxyHint"), "wsl2", "autoProxy", true)
		})
	})

	// 3. 系统与虚拟化
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroupLabel(c, a.t("wslconf.groupSystem"))
		settingGroup(c).Children(func() {
			a.configGlobalBool(c, "gui-apps", a.t("wslconf.guiApps"), a.t("wslconf.guiAppsHint"), "wsl2", "guiApplications", true)
			insetSeparator(c)
			a.configGlobalBool(c, "nested-virt", a.t("wslconf.nestedVirt"), a.t("wslconf.nestedHint"), "wsl2", "nestedVirtualization", true)
			insetSeparator(c)
			a.configGlobalBool(c, "page-reporting", a.t("wslconf.pageReporting"), a.t("wslconf.pageRepHint"), "wsl2", "pageReporting", true)
			insetSeparator(c)
			ui.Column(c).FillWidth().Padding(14).Gap(14).Children(func() {
				a.configField(c, "kernel", a.t("wslconf.kernel"), a.t("wslconf.kernelHint"), "wsl2", "kernel", &a.WSLConfigText, &a.WSLConfigErr)
				a.configField(c, "kernelCommandLine", a.t("wslconf.kernelCmd"), a.t("wslconf.kernelCmdHint"), "wsl2", "kernelCommandLine", &a.WSLConfigText, &a.WSLConfigErr)
			})
		})
	})

	// 4. 实验性功能
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroupLabel(c, a.t("wslconf.groupExp"))
		settingGroup(c).Children(func() {
			a.configAutoMemoryReclaim(c)
			insetSeparator(c)
			a.configGlobalBool(c, "sparse-vhd", a.t("wslconf.sparseVhd"), a.t("wslconf.sparseHint"), "experimental", "sparseVhd", false)
		})
	})
}

func (a *App) configBool(c *ui.Context, label, hint, section, key string) {
	doc, e := config.Parse([]byte(a.ConfText))
	if e != nil {
		return
	}
	value, _ := doc.Get(section, key)
	enabled := value == "true"
	before := enabled
	settingRow(c, label, hint, func() {
		ternSwitch(c, "conf-"+section+"-"+key, label, &enabled)
	})
	if enabled != before {
		next := "false"
		if enabled {
			next = "true"
		}
		text, e := config.UpdateField(a.ConfText, section, key, next)
		if e != nil {
			a.ConfErr = e.Error()
		} else {
			a.ConfText = text
		}
	}
}
