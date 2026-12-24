package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
	"lite-wsl/internal/wsl"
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

// configField 在输入期间只保存草稿，失焦后才校验并写回文档。
func (a *App) configField(key, label, hint, section, name string, text *string, errText *string) {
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
	local := value
	d := design()
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Text(label).Style(s.FontSize(metaSize), s.FontWeight(500), s.TextColor(d.Text2))
		localSignal := pageSignal(a, &local)
		inp := ui.TextInputBase(localSignal).Key(key).Label(label).Placeholder(hint)
		inp.Style(s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.Background(glassFieldBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2), s.FontSize(bodySize), s.Focused(s.BorderColor(d.Accent)))
		inp.OnChange(func() { a.configDrafts()[draftKey] = localSignal.Get() })
		inp.OnFocus(func(focused bool) {
			if focused {
				a.configFocus()[draftKey] = true
				return
			}
			if !a.configFocus()[draftKey] {
				return
			}
			delete(a.configFocus(), draftKey)
			val, ok := a.configDrafts()[draftKey]
			if !ok {
				return
			}
			if strings.TrimSpace(val) == "" {
				delete(a.ConfigDrafts, draftKey)
				*errText = ""
				a.invalidate()
				return
			}
			if a.commitConfigField(text, errText, section, name, val) {
				delete(a.ConfigDrafts, draftKey)
			}
			a.invalidate()
		})
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
		}
	})
}

var networkingModes = []string{"nat", "mirrored", "bridged", "virtioproxy", "consomme", "none"}

func (a *App) configDropdownRow(key, label, hint, section, name, currentLabel string, options []struct{ value, label string }) {
	values := make([]string, len(options))
	names := map[string]string{}
	for i, opt := range options {
		values[i] = opt.value
		names[opt.value] = opt.label
	}
	current := ""
	for _, opt := range options {
		if opt.label == currentLabel {
			current = opt.value
			break
		}
	}
	sig := ui.NewSignal(current)
	apply := func() {
		next := sig.Get()
		var updated string
		var err error
		if next == "" {
			updated, err = config.DeleteField(a.WSLConfigText, section, name)
		} else {
			updated, err = config.UpdateField(a.WSLConfigText, section, name, next)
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
		a.invalidate()
	}
	settingRow(label, hint, func() {
		ui.SelectNamed(sig, values, func(v string) string {
			if names[v] != "" {
				return names[v]
			}
			return v
		}).OnChange(apply).Key(key).Label(label).Style(s.MinWidth(132), s.Height(controlHeight))
	})
}

func (a *App) configNetworkMode() {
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
	var hint string
	switch value {
	case "nat":
		hint = a.t("Default: isolated virtual NIC with NAT; best general compatibility.")
	case "mirrored":
		hint = a.t("Mirrors Windows network interfaces and IP; supports IPv6, VPN, and LAN access (Win11 22H2+).")
	case "bridged":
		hint = a.t("Bridges to a physical NIC (deprecated in newer WSL; requires Hyper-V switch setup).")
	case "virtioproxy":
		hint = a.t("Forwards traffic through a virtio proxy; useful in restricted or corporate networks.")
	case "consomme":
		hint = a.t("User-mode networking stack (experimental); does not rely on Hyper-V virtual switches.")
	case "none":
		hint = a.t("Disables networking; only the local loopback (lo) interface remains.")
	default:
		hint = a.t("mirrored/bridged require matching Windows and Store WSL support; bridged is deprecated in newer WSL. Advanced text preserves unknown options. Restart WSL explicitly to apply.")
	}
	a.configDropdownRow("wsl-networking-mode", a.t("Networking mode"), hint, "wsl2", "networkingMode", value, opts)
}

func (a *App) configAutoMemoryReclaim() {
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		a.WSLConfigErr = e.Error()
		return
	}
	value, _ := doc.Get("experimental", "autoMemoryReclaim")
	currentLabel := a.t("Default (unset)")
	if value != "" {
		currentLabel = value
	}
	opts := []struct{ value, label string }{{"", a.t("Default (unset)")}, {"disabled", "disabled"}, {"gradual", "gradual"}, {"dropcache", "dropcache"}}
	var hint string
	switch value {
	case "":
		hint = a.t("Follows the current WSL version default policy.")
	case "disabled":
		hint = a.t("Disabled: allocated memory stays in the VM until WSL shuts down.")
	case "gradual":
		hint = a.t("Gradual (recommended): slowly releases cached memory after ~5 min idle.")
	case "dropcache":
		hint = a.t("Drop cache: immediately frees cached memory when idle; lowest RAM usage, slower warm-up.")
	default:
		hint = a.t("Automatically reclaim cached memory when idle (experimental).")
	}
	a.configDropdownRow("wsl-auto-reclaim", a.t("Auto memory reclaim"), hint, "experimental", "autoMemoryReclaim", currentLabel, opts)
}

func (a *App) configGlobalBool(key, label, hint, section, name string, defaultOn bool) {
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		return
	}
	raw, exists := doc.Get(section, name)
	enabled := defaultOn
	if exists {
		enabled = strings.EqualFold(strings.TrimSpace(raw), "true")
	}
	settingRow(label, hint, func() {
		sig := ui.NewSignal(enabled)
		apply := func() {
			val := "false"
			if sig.Get() {
				val = "true"
			}
			a.commitConfigField(&a.WSLConfigText, &a.WSLConfigErr, section, name, val)
			a.invalidate()
		}
		// 与设置页一致：开关只显示轨道并贴右对齐，label 作为无障碍名称保留。
		ui.Switch(sig, "").Label(label).Key("wsl-" + key).OnChange(apply)
	})
}

func (a *App) viewStructuredDistro() {
	d := design()
	if !a.ConfLoaded {
		if x, ok := a.SelectedDistro(); ok && x.State != wsl.Running {
			notice(a.t("The distribution is stopped. Reading and saving require confirmation before starting it."), false)
		} else if a.ConfBusy {
			notice(a.t("Reading /etc/wsl.conf automatically…"), false)
		} else {
			notice(a.t("Read configuration before editing or saving."), false)
		}
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(14), s.Radius(rowRadius), s.Background(d.SubtleFill)).Children(func() {
		ui.Text(a.t("Empty fields preserve existing settings. Use advanced text to delete keys.")).Style(s.FontSize(metaSize), s.TextColor(d.Muted), s.LineHeight(1.35))
		x, ok := a.SelectedDistro()
		if ok && x.Version != 1 {
			a.configBool("systemd", a.t("true / false; WSL 2 with systemd-capable Store WSL (0.67.6+)."), "boot", "systemd")
		}
		a.configField("default-user", a.t("Set default user"), a.t("User must already exist. Applies after restarting the distribution."), "user", "default", &a.ConfText, &a.ConfErr)
		a.configBool(a.t("Windows interoperability"), a.t("Allow launching Windows executables (e.g. explorer.exe, code) directly from Linux."), "interop", "enabled")
	})
}

func (a *App) viewStructuredGlobal() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		settingGroupLabel(a.t("Memory & processor"))
		settingGroup().Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(14)).Children(func() {
				ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(16)).Children(func() {
					a.configField("memory", a.t("Memory limit"), a.t("e.g. 8GB. Shared memory cap across WSL 2 distros; defaults to ~50% of host RAM."), "wsl2", "memory", &a.WSLConfigText, &a.WSLConfigErr)
					a.configField("processors", a.t("Processor limit"), a.t("1–1024. Logical CPU cores assigned to WSL 2; defaults to all host cores."), "wsl2", "processors", &a.WSLConfigText, &a.WSLConfigErr)
					a.configField("swap", a.t("Swap size"), a.t("e.g. 0 or 4GB. Virtual swap size; 0 disables swap; defaults to ~25% of host RAM."), "wsl2", "swap", &a.WSLConfigText, &a.WSLConfigErr)
					a.configField("vmIdleTimeout", a.t("VM idle timeout (ms)"), a.t("Milliseconds before shutting down an idle VM. Default 60000; -1 disables."), "wsl2", "vmIdleTimeout", &a.WSLConfigText, &a.WSLConfigErr)
				})
				a.configField("swapFile", a.t("Swap file path"), a.t("Leave empty for WSL default. Escape backslashes in Windows paths."), "wsl2", "swapFile", &a.WSLConfigText, &a.WSLConfigErr)
			})
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		settingGroupLabel(a.t("Networking"))
		settingGroup().Children(func() {
			a.configNetworkMode()
			insetSeparator()
			a.configGlobalBool("localhost-fwd", a.t("Localhost forwarding"), a.t("Allow accessing WSL 2 ports via localhost."), "wsl2", "localhostForwarding", true)
			insetSeparator()
			a.configGlobalBool("dns-tunneling", a.t("DNS tunneling"), a.t("Proxy DNS requests through WSL for better VPN/proxy compatibility."), "wsl2", "dnsTunneling", true)
			insetSeparator()
			a.configGlobalBool("firewall", a.t("Windows Firewall integration"), a.t("Allow Windows Firewall rules to filter WSL network traffic."), "wsl2", "firewall", true)
			insetSeparator()
			a.configGlobalBool("auto-proxy", a.t("Auto proxy"), a.t("Automatically mirror Windows HTTP proxy settings into WSL."), "wsl2", "autoProxy", true)
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		settingGroupLabel(a.t("System & virtualization"))
		settingGroup().Children(func() {
			a.configGlobalBool("gui-apps", a.t("GUI applications (WSLg)"), a.t("Enable running Linux GUI apps on Windows."), "wsl2", "guiApplications", true)
			insetSeparator()
			a.configGlobalBool("nested-virt", a.t("Nested virtualization"), a.t("Allow running nested VMs (e.g. KVM) inside WSL 2."), "wsl2", "nestedVirtualization", true)
			insetSeparator()
			a.configGlobalBool("page-reporting", a.t("Page reporting"), a.t("Allow Windows to reclaim unused memory from the WSL 2 VM."), "wsl2", "pageReporting", true)
			insetSeparator()
			ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(14)).Children(func() {
				a.configField("kernel", a.t("Custom kernel path"), a.t("Optional Windows path to a custom Linux kernel (escape backslashes). Leave empty for default."), "wsl2", "kernel", &a.WSLConfigText, &a.WSLConfigErr)
				a.configField("kernelCommandLine", a.t("Kernel command line"), a.t("Optional extra arguments appended to the kernel command line."), "wsl2", "kernelCommandLine", &a.WSLConfigText, &a.WSLConfigErr)
			})
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		settingGroupLabel(a.t("Experimental"))
		settingGroup().Children(func() {
			a.configAutoMemoryReclaim()
			insetSeparator()
			a.configGlobalBool("sparse-vhd", a.t("Sparse VHD"), a.t("Enable sparse VHD for newly created distributions to reclaim disk space."), "experimental", "sparseVhd", false)
		})
	})
}

func (a *App) configBool(label, hint, section, key string) {
	doc, e := config.Parse([]byte(a.ConfText))
	if e != nil {
		return
	}
	value, _ := doc.Get(section, key)
	enabled := value == "true"
	settingRow(label, hint, func() {
		sig := ui.NewSignal(enabled)
		apply := func() {
			v := "false"
			if sig.Get() {
				v = "true"
			}
			if text, e := config.UpdateField(a.ConfText, section, key, v); e != nil {
				a.ConfErr = e.Error()
			} else {
				a.ConfText = text
				a.ConfErr = ""
			}
			a.invalidate()
		}
		// 与设置页一致：开关只显示轨道并贴右对齐，label 作为无障碍名称保留。
		ui.Switch(sig, "").Label(label).Key("conf-" + section + "-" + key).OnChange(apply)
	})
}
