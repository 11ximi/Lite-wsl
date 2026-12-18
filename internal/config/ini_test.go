package config

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoundTripPreservesUnknownAndComments(t *testing.T) {
	src := "# 顶部注释\r\n[wsl2]\r\nmemory=4GB # 保留 # 行内\r\nunknown.key = keep\r\n\r\n[boot]\r\ncommand=old\r\n"
	d, e := Parse([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	if v, _ := d.Get("wsl2", "memory"); v != "4GB" {
		t.Fatalf("memory=%q", v)
	}
	if e := d.Set("wsl2", "memory", "8GB"); e != nil {
		t.Fatal(e)
	}
	if e := d.Set("boot", "command", ""); e == nil {
		t.Fatal("空值应被拒绝")
	}
	if e := d.Set("boot", "systemd", "true"); e != nil {
		t.Fatal(e)
	}
	out := string(d.Bytes())
	for _, want := range []string{"# 顶部注释", "unknown.key = keep", "memory = 8GB # 保留 # 行内", "systemd = true", "\r\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("缺少 %q:\n%s", want, out)
		}
	}
	d2, _ := Parse(d.Bytes())
	if v, _ := d2.Get("boot", "systemd"); v != "true" {
		t.Fatalf("roundtrip %q", v)
	}
	if bytes.Contains(d.Bytes(), []byte("\n\n\n")) {
		t.Fatal("空行被破坏")
	}
	if e := d.Set("wsl2", "bad\nkey", "x"); e == nil {
		t.Fatal("键注入应被拒绝")
	}
}
func TestMissingSectionAndEmpty(t *testing.T) {
	d, _ := Parse(nil)
	if e := d.Set("wsl2", "swap", "0"); e != nil {
		t.Fatal(e)
	}
	if string(d.Bytes()) != "[wsl2]\nswap = 0\n" {
		t.Fatalf("%q", d.Bytes())
	}
	if _, ok := d.Get("wsl2", "none"); ok {
		t.Fatal("不存在的键")
	}
}

func TestExactRoundtripAndStructuredPreservation(t *testing.T) {
	for _, text := range []string{"\ufeff[wsl2]\r\nunknown=keep ; 原注释", "[boot]\nsystemd=true"} {
		doc, e := Parse([]byte(text))
		if e != nil {
			t.Fatal(e)
		}
		if string(doc.Bytes()) != text {
			t.Fatalf("原文被改变: %q", doc.Bytes())
		}
	}
	text := "; 用户设置\r\n[wsl2]\r\nmemory=4GB ; 保留\r\nunknown=42\r\n"
	updated, e := UpdateField(text, "wsl2", "memory", "8GB")
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(updated, "; 保留") || !strings.Contains(updated, "unknown=42") || !strings.Contains(updated, "\r\n") {
		t.Fatal(updated)
	}
	if _, e := UpdateField(text, "wsl2", "processors", "0"); e == nil {
		t.Fatal("无效 CPU 被接受")
	}
	if _, e := UpdateField(text, "wsl2", "networkingMode", "mirrored\n[boot]"); e == nil {
		t.Fatal("注入被接受")
	}
}

func TestMixedNewlinesPreserved(t *testing.T) {
	text := "\ufeff# first\r\n[wsl2]\nmemory=4GB ; 注释\r\nunknown=x\n[last]\r\nkey=value"
	d, e := Parse([]byte(text))
	if e != nil {
		t.Fatal(e)
	}
	if string(d.Bytes()) != text {
		t.Fatal("混合换行往返被改变")
	}
	d.Set("wsl2", "memory", "8GB")
	expected := strings.Replace(text, "memory=4GB ; 注释", "memory = 8GB ; 注释", 1)
	if string(d.Bytes()) != expected {
		t.Fatalf("%q", d.Bytes())
	}
	d.Set("wsl2", "processors", "4")
	if !strings.Contains(string(d.Bytes()), "unknown=x\n") {
		t.Fatal("未知行换行被改写")
	}
	if e := d.Set("bad\n[boot]", "x", "y"); e == nil {
		t.Fatal("节注入未拒绝")
	}
}

func TestCaseInsensitiveLookupKeepsOriginalSpelling(t *testing.T) {
	src := "[WSL2]\r\nMemory=4GB ; 保留注释\r\nUnknown.Key=keep\r\n"
	d, e := Parse([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	if v, ok := d.Get("wsl2", "memory"); !ok || v != "4GB" {
		t.Fatalf("大小写不敏感读取失败: %q %v", v, ok)
	}
	if e := d.Set("wsl2", "memory", "8GB"); e != nil {
		t.Fatal(e)
	}
	out := string(d.Bytes())
	// 必须就地改这一行，而不是追加一个新的 [wsl2] 节。
	if strings.Count(out, "[WSL2]") != 1 || strings.Contains(out, "[wsl2]") {
		t.Fatalf("节被复制或改写:\n%s", out)
	}
	want := "[WSL2]\r\nMemory = 8GB ; 保留注释\r\nUnknown.Key=keep\r\n"
	if out != want {
		t.Fatalf("%q", out)
	}
	if v, _ := d.Get("WSL2", "MEMORY"); v != "8GB" {
		t.Fatalf("%q", v)
	}
}

func TestSectionHeaderWithInlineComment(t *testing.T) {
	src := "[wsl2] ; 全局\r\nmemory=4GB\r\n[boot] # 启动\r\nsystemd=true\r\n"
	d, e := Parse([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	if v, ok := d.Get("wsl2", "memory"); !ok || v != "4GB" {
		t.Fatalf("%q %v", v, ok)
	}
	if v, ok := d.Get("boot", "systemd"); !ok || v != "true" {
		t.Fatalf("%q %v", v, ok)
	}
	if e := d.Set("boot", "systemd", "false"); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(d.Bytes()), "[boot] # 启动\r\nsystemd = false\r\n") {
		t.Fatalf("%q", d.Bytes())
	}
	// 值里带方括号不能被当成节标题。
	d2, _ := Parse([]byte("[boot]\ncommand=echo [ok]\n"))
	if v, _ := d2.Get("boot", "command"); v != "echo [ok]" {
		t.Fatalf("%q", v)
	}
	if e := d2.Set("boot", "systemd", "true"); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(d2.Bytes()), "systemd = true") {
		t.Fatalf("%q", d2.Bytes())
	}
}

func TestSetInsertsIntoMatchingSectionOnly(t *testing.T) {
	src := "[a]\r\nk=1\r\n\r\n[b]\r\nk=2\r\n\r\n[c]\r\nk=3\r\n"
	d, _ := Parse([]byte(src))
	if e := d.Set("b", "k", "9"); e != nil {
		t.Fatal(e)
	}
	if e := d.Set("b", "new", "x"); e != nil {
		t.Fatal(e)
	}
	if e := d.Set("d", "first", "1"); e != nil {
		t.Fatal(e)
	}
	out := string(d.Bytes())
	if strings.Count(out, "k = 9") != 1 || !strings.Contains(out, "[a]") || !strings.Contains(out, "k=1") || !strings.Contains(out, "k=3") {
		t.Fatalf("改到了其他节:\n%s", out)
	}
	for _, want := range []string{"[b]\r\nk = 9\r\nnew = x\r\n\r\n[c]", "[d]\r\nfirst = 1\r\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("缺少 %q:\n%s", want, out)
		}
	}
	if e := d.Set("", "x", "1"); e == nil {
		t.Fatal("空节名应被拒绝")
	}
}

// TestStructuredFieldTypingKeepsUnit 模拟界面逐字符输入：中间态必须被拒绝且不写入文档，
// 只有完整值才落盘，避免 “16GB” 被写成 “16”。
func TestStructuredFieldTypingKeepsUnit(t *testing.T) {
	text := "[wsl2]\r\nmemory=4GB\r\nunknown=keep\r\n"
	typed := ""
	for _, ch := range "16GB" {
		typed += string(ch)
		e := ValidateField("wsl2", "memory", typed)
		if typed == "16GB" {
			if e != nil {
				t.Fatalf("完整值应通过: %v", e)
			}
			continue
		}
		if e == nil {
			t.Fatalf("中间态 %q 不应通过校验", typed)
		}
		// 中间态下文档必须保持原文（这与界面“校验失败不提交”的约定一致）。
		if updated, e := UpdateField(text, "wsl2", "memory", typed); e == nil || updated != "" {
			t.Fatalf("非法态写入了文档: %q", updated)
		}
	}
	updated, e := UpdateField(text, "wsl2", "memory", "16GB")
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(updated, "memory = 16GB") || !strings.Contains(updated, "unknown=keep") {
		t.Fatalf("%q", updated)
	}
	for _, bad := range []string{"16", "16G", "16 GB", "GB", "-1GB"} {
		if ValidateField("wsl2", "memory", bad) == nil {
			t.Fatalf("%q 应被拒绝", bad)
		}
	}
	for _, good := range []string{"0", "8GB", "512MB", "2TB", "1024B"} {
		if e := ValidateField("wsl2", "memory", good); e != nil {
			t.Fatalf("%q 应被接受: %v", good, e)
		}
	}
	if ValidateField("wsl2", "swap", "0") != nil || ValidateField("wsl2", "swap", "2GB") != nil {
		t.Fatal("swap 的合法值被拒绝")
	}
}

func TestNetworkingModeIncludesBridgedAndAtomicApply(t *testing.T) {
	for _, mode := range []string{"nat", "mirrored", "bridged", "virtioproxy", "consomme", "none"} {
		if e := ValidateField("wsl2", "networkingMode", mode); e != nil {
			t.Fatalf("%q: %v", mode, e)
		}
	}
	if e := ValidateField("wsl2", "networkingMode", "bridge"); e == nil || !strings.Contains(e.Error(), "bridged") {
		t.Fatalf("未知网络模式应列出可选值: %v", e)
	}
	text := "[wsl2]\nmemory=4GB\nnetworkingMode=nat\n"
	// 一次校验 + 一次写回；任一字段非法则整体不写。
	if _, e := UpdateFields(text, []Field{{Section: "wsl2", Key: "memory", Value: "8GB"}, {Section: "wsl2", Key: "networkingMode", Value: "bogus"}}); e == nil {
		t.Fatal("含非法字段的批量更新应失败")
	}
	updated, e := UpdateFields(text, []Field{{Section: "wsl2", Key: "memory", Value: "8GB"}, {Section: "wsl2", Key: "networkingMode", Value: "bridged"}})
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(updated, "memory = 8GB") || !strings.Contains(updated, "networkingMode = bridged") {
		t.Fatalf("%q", updated)
	}
}

func TestExtendedWSLConfigFieldsAndDeleteField(t *testing.T) {
	src := "\ufeff# header\r\n[wsl2]\r\nmemory = 4GB\r\ncustomKey = keep\r\n"
	updated, err := UpdateFields(src, []Field{
		{Section: "wsl2", Key: "swapFile", Value: `C:\\wsl\\swap.vhdx`},
		{Section: "wsl2", Key: "kernel", Value: `C:\\wsl\\bzImage`},
		{Section: "wsl2", Key: "kernelCommandLine", Value: "sysctl.vm.max_map_count=262144"},
		{Section: "wsl2", Key: "vmIdleTimeout", Value: "-1"},
		{Section: "wsl2", Key: "localhostForwarding", Value: "true"},
		{Section: "wsl2", Key: "dnsTunneling", Value: "true"},
		{Section: "wsl2", Key: "firewall", Value: "false"},
		{Section: "wsl2", Key: "autoProxy", Value: "true"},
		{Section: "wsl2", Key: "guiApplications", Value: "true"},
		{Section: "wsl2", Key: "nestedVirtualization", Value: "false"},
		{Section: "wsl2", Key: "pageReporting", Value: "true"},
		{Section: "experimental", Key: "autoMemoryReclaim", Value: "gradual"},
		{Section: "experimental", Key: "sparseVhd", Value: "true"},
	})
	if err != nil {
		t.Fatalf("合法扩展字段更新失败: %v", err)
	}
	for _, want := range []string{"\ufeff# header\r\n", "customKey = keep", "vmIdleTimeout = -1", "autoMemoryReclaim = gradual", "sparseVhd = true"} {
		if !strings.Contains(updated, want) {
			t.Fatalf("缺少 %q:\n%s", want, updated)
		}
	}

	// 非法值应全部拒绝。
	for _, bad := range []Field{
		{Section: "wsl2", Key: "vmIdleTimeout", Value: "-2"},
		{Section: "wsl2", Key: "vmIdleTimeout", Value: "abc"},
		{Section: "experimental", Key: "autoMemoryReclaim", Value: "aggressive"},
		{Section: "wsl2", Key: "dnsTunneling", Value: "yes"},
		{Section: "wsl2", Key: "kernel", Value: "bad\nline"},
	} {
		if err := ValidateField(bad.Section, bad.Key, bad.Value); err == nil {
			t.Fatalf("非法字段被接受: %+v", bad)
		}
	}

	// DeleteField 仅移除目标键，保留其余注释、未知键与 BOM。
	deleted, err := DeleteField(updated, "experimental", "autoMemoryReclaim")
	if err != nil {
		t.Fatalf("DeleteField 失败: %v", err)
	}
	if strings.Contains(deleted, "autoMemoryReclaim") {
		t.Fatalf("目标键未被删除:\n%s", deleted)
	}
	if !strings.Contains(deleted, "\ufeff# header\r\n") || !strings.Contains(deleted, "customKey = keep") || !strings.Contains(deleted, "sparseVhd = true") {
		t.Fatalf("删除时误伤其他内容:\n%s", deleted)
	}
}
