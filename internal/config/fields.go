package config

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var configSize = regexp.MustCompile(`(?i)^[0-9]+(B|KB|MB|GB|TB)$`)
var configUser = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,30}[$]?$`)

// networkingModes 与 WSL 的 wsl2.networkingMode 取值一致（含 bridged，需在 WSL 侧另行配置交换机/网卡）。
var networkingModes = map[string]bool{
	"nat":         true,
	"mirrored":    true,
	"bridged":     true,
	"virtioproxy": true,
	"consomme":    true,
	"none":        true,
}

var autoMemoryReclaimModes = map[string]bool{
	"disabled":  true,
	"gradual":   true,
	"dropcache": true,
}

// Field 是一次结构化字段更新。
type Field struct {
	Section, Key, Value string
}

// ValidateField 只校验，不触碰文档内容。界面可以在失焦/显式应用时先调用它，
// 避免把逐字符输入产生的中间态（如 “16” 而不是 “16GB”）写进配置。
func ValidateField(section, key, value string) error {
	if strings.ContainsAny(value, "\r\n\x00") {
		return errors.New("字段不能包含换行或 NUL")
	}
	value = strings.TrimSpace(value)
	switch section + "." + key {
	case "wsl2.memory", "wsl2.swap":
		if value == "0" {
			break
		}
		if !configSize.MatchString(value) {
			return errors.New("容量需要整数与单位，例如 8GB；纯数字会被 WSL 当成字节")
		}
	case "wsl2.processors":
		n, e := strconv.Atoi(value)
		if e != nil || n < 1 || n > 1024 {
			return errors.New("CPU 数量应为 1–1024 的整数")
		}
	case "wsl2.networkingMode":
		if !networkingModes[value] {
			return errors.New("网络模式应为 nat / mirrored / bridged / virtioproxy / consomme / none")
		}
	case "wsl2.swapFile", "wsl2.kernel", "wsl2.kernelCommandLine":
		if value == "" {
			return errors.New("路径或参数不能为空")
		}
	case "wsl2.vmIdleTimeout":
		n, e := strconv.Atoi(value)
		if e != nil || n < -1 {
			return errors.New("空闲超时应为 -1（不自动关闭）或非负整数毫秒")
		}
	case "experimental.autoMemoryReclaim":
		if !autoMemoryReclaimModes[value] {
			return errors.New("自动内存回收应为 disabled / gradual / dropcache")
		}
	case "wsl2.localhostForwarding", "wsl2.guiApplications", "wsl2.nestedVirtualization",
		"wsl2.pageReporting", "wsl2.dnsTunneling", "wsl2.firewall", "wsl2.autoProxy",
		"experimental.sparseVhd",
		"boot.systemd", "interop.enabled", "interop.appendWindowsPath", "automount.enabled":
		if value != "true" && value != "false" {
			return errors.New("布尔字段应为 true 或 false")
		}
	case "user.default":
		if !configUser.MatchString(value) {
			return errors.New("Linux 用户名无效")
		}
	default:
		return errors.New("不支持的结构化字段")
	}
	return nil
}

// UpdateField 仅用于明确支持的结构化字段，高级文本仍保留未知键。
func UpdateField(text, section, key, value string) (string, error) {
	return UpdateFields(text, []Field{{Section: section, Key: key, Value: value}})
}

// DeleteField 从文档中移除指定键，保留其余注释、未知键、BOM 与换行风格。
func DeleteField(text, section, key string) (string, error) {
	if e := validKey(section); e != nil {
		return "", e
	}
	if e := validKey(key); e != nil {
		return "", e
	}
	doc, e := Parse([]byte(text))
	if e != nil {
		return "", e
	}
	doc.Delete(section, key)
	return string(doc.Bytes()), nil
}

// UpdateFields 原子地应用多个结构化字段：任一字段非法就整体不写，返回原文。
// 界面的“显式应用/保存”应走这里，一次校验 + 一次写回。
func UpdateFields(text string, fields []Field) (string, error) {
	if len(fields) == 0 {
		return text, nil
	}
	for _, f := range fields {
		if e := ValidateField(f.Section, f.Key, f.Value); e != nil {
			return "", fmt.Errorf("%s.%s: %w", f.Section, f.Key, e)
		}
	}
	doc, e := Parse([]byte(text))
	if e != nil {
		return "", e
	}
	for _, f := range fields {
		if e := doc.Set(f.Section, f.Key, strings.TrimSpace(f.Value)); e != nil {
			return "", e
		}
	}
	return string(doc.Bytes()), nil
}
