package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func TestCommandPaletteOpensFiltersNavigatesAndRuns(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})

	// 点击顶栏命令栏触发胶囊打开命令栏。
	click(t, tt, "命令栏")
	tt.Frame()
	if !a.CommandPaletteOpen {
		t.Fatal("点击顶栏命令栏未打开命令面板")
	}
	if !tt.Focused("搜索发行版、页面或命令…") {
		t.Fatal("命令面板未自动聚焦输入框")
	}

	// 输入过滤并按 Enter 切换发行版。
	tt.Type("Debian")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.CommandPaletteOpen || a.Selected != "Debian" || a.Page != "distros" {
		t.Fatalf("命令栏执行切换失败: open=%v selected=%s page=%s", a.CommandPaletteOpen, a.Selected, a.Page)
	}

	// 再次 Ctrl+K 打开，直接跳转 .wslconfig 文件编辑器。
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Type("wslconfig")
	tt.Frame()
	click(t, tt, "直接编辑 .wslconfig 文件")
	tt.Frame()
	if a.CommandPaletteOpen || !a.WSLConfigEditorOpen {
		t.Fatalf("命令栏未打开 .wslconfig 文件编辑器: palette=%v editor=%v", a.CommandPaletteOpen, a.WSLConfigEditorOpen)
	}

	// Esc 仅关闭最顶层编辑器。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.WSLConfigEditorOpen {
		t.Fatal("Esc 未关闭 .wslconfig 文件编辑器")
	}
}

func TestWSLConfigDualEditingRoundTripAndSharedDraft(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".wslconfig")
	initial := "\ufeff# 用户注释\r\n[wsl2]\r\nmemory = 4GB\r\nprocessors = 2\r\nunknownKeep = true\r\n"
	if err := os.WriteFile(cfgPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	a := previewApp(t)
	a.WSLConfigPath = cfgPath
	a.LoadWSLConfig()
	a.Page = "settings"
	a.SettingsTab = 1

	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})

	// 在图形表单中留下一条尚未失焦的合法草稿，直接点击「直接编辑文件」。
	a.configDrafts()["field:memory"] = "8GB"
	if !a.wslConfigDirty() {
		t.Fatal("未提交的合法表单草稿应标记为脏")
	}
	click(t, tt, "直接编辑文件")
	tt.Frame()
	if !a.WSLConfigEditorOpen {
		t.Fatal("点击直接编辑文件未打开编辑器")
	}
	if !strings.Contains(a.WSLConfigText, "memory = 8GB") {
		t.Fatalf("切换至直接编辑时未刷新合法表单草稿:\n%s", a.WSLConfigText)
	}

	// 在原始文本中追加注释并修改 processors，随后返回图形设置。
	a.WSLConfigText = strings.Replace(a.WSLConfigText, "processors = 2", "processors = 8", 1) + "# 尾部注释\r\n"
	click(t, tt, "返回图形设置")
	tt.Frame()
	if a.WSLConfigEditorOpen {
		t.Fatal("点击返回图形设置未关闭编辑器")
	}
	if !a.wslConfigDirty() {
		t.Fatal("返回图形设置后丢失了未保存草稿状态")
	}
	if got, _ := a.WSLConfig.Get("wsl2", "processors"); got != "8" {
		t.Fatalf("共享 config.Document 未同步原始文本修改: got=%q", got)
	}

	// 保存并核对磁盘内容与备份文件。
	click(t, tt, "保存 .wslconfig")
	tt.Frame()
	if a.WSLConfigErr != "" {
		t.Fatalf("保存失败: %s", a.WSLConfigErr)
	}
	if a.wslConfigDirty() {
		t.Fatal("保存后不应仍标记为未保存")
	}
	saved, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\ufeff# 用户注释\r\n", "memory = 8GB", "processors = 8", "unknownKeep = true", "# 尾部注释\r\n"} {
		if !strings.Contains(string(saved), want) {
			t.Fatalf("保存结果缺少 %q:\n%s", want, saved)
		}
	}
	matches, _ := filepath.Glob(cfgPath + ".bak-*")
	if len(matches) != 1 {
		t.Fatalf("应生成 1 份备份文件，实际 %v", matches)
	}
}

func TestWSLConfigInvalidDraftBlocksEditorSwitch(t *testing.T) {
	a := previewApp(t)
	a.WSLConfigPath = filepath.Join(t.TempDir(), ".wslconfig")
	a.LoadWSLConfig()
	a.WSLConfigText = "[wsl2]\nmemory = 4GB\n"
	a.WSLConfigOriginal = a.WSLConfigText
	a.syncWSLConfigDoc()

	a.configDrafts()["field:memory"] = "16" // 缺少单位
	a.OpenWSLConfigEditor()
	if a.WSLConfigEditorOpen {
		t.Fatal("存在非法表单草稿时不应静默切换至直接编辑")
	}
	if a.WSLConfigErr == "" {
		t.Fatal("非法草稿未给出错误提示")
	}
	if !strings.Contains(a.WSLConfigText, "memory = 4GB") {
		t.Fatalf("非法草稿污染了原始文档:\n%s", a.WSLConfigText)
	}
}

func TestWSLConfigExternalConflictAndDirtyGuards(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".wslconfig")
	otherPath := filepath.Join(dir, "other.wslconfig")
	if err := os.WriteFile(cfgPath, []byte("[wsl2]\nmemory = 4GB\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(otherPath, []byte("[wsl2]\nmemory = 12GB\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	a := previewApp(t)
	a.WSLConfigPath = cfgPath
	a.LoadWSLConfig()
	a.WSLConfigText = "[wsl2]\nmemory = 8GB\n"
	a.syncWSLConfigDoc()

	// 1. 外部修改冲突检测。
	if err := os.WriteFile(cfgPath, []byte("[wsl2]\nmemory = 6GB\n# external\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.SaveWSLConfig()
	if a.WSLConfigErr == "" || !strings.Contains(a.WSLConfigErr, "外部修改") {
		t.Fatalf("外部修改未被拒绝: %q", a.WSLConfigErr)
	}
	if matches, _ := filepath.Glob(cfgPath + ".bak-*"); len(matches) != 0 {
		t.Fatalf("被拒绝的保存不应留下备份: %v", matches)
	}

	// 2. 脏草稿重新读取与切换目标文件需确认。
	a.RequestReloadWSLConfig()
	if a.Confirm == nil || a.Confirm.Kind != "reloadwslconfig" {
		t.Fatalf("未保存时重新读取未提示确认: %+v", a.Confirm)
	}
	a.Confirm = nil

	a.RequestSwitchWSLConfigPath(otherPath)
	if a.Confirm == nil || a.Confirm.Kind != "discardwslconfig" || a.Confirm.Input != otherPath {
		t.Fatalf("未保存时切换文件未提示确认: %+v", a.Confirm)
	}
	if a.WSLConfigPath != cfgPath {
		t.Fatal("确认前不应改变当前路径")
	}
	a.ConfirmRun()
	if a.WSLConfigPath != otherPath || !strings.Contains(a.WSLConfigText, "memory = 12GB") {
		t.Fatalf("确认后未切换并加载新文件: path=%s text=%q", a.WSLConfigPath, a.WSLConfigText)
	}

	// 3. 清空需确认。
	a.RequestClearWSLConfig()
	if a.Confirm == nil || a.Confirm.Kind != "clearglobal" {
		t.Fatalf("清空 .wslconfig 未提示确认: %+v", a.Confirm)
	}
	a.ConfirmRun()
	if a.WSLConfigErr != "" || strings.TrimSpace(a.WSLConfigText) != "" {
		t.Fatalf("确认清空失败: err=%q text=%q", a.WSLConfigErr, a.WSLConfigText)
	}
}

func TestCollapsedSidebarHoverFlyoutAndEsc(t *testing.T) {
	a := previewApp(t)
	a.SidebarCollapsed = true
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})

	tt.MoveTo(ui.Point{X: 2, Y: 200})
	tt.Frame()
	if !a.SidebarHoverOpen {
		t.Fatal("悬停窗口左缘未滑出折叠侧边栏")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.SidebarHoverOpen {
		t.Fatalf("Esc 未收起悬停侧边栏: dismissed=%v", a.SidebarHoverDismissed)
	}
	tt.MoveTo(ui.Point{X: 400, Y: 200})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 2, Y: 200})
	tt.Frame()
	if !a.SidebarHoverOpen {
		t.Fatal("移出左缘后再次悬停未重新滑出侧边栏")
	}
}

func TestResourceMonitorTracksIsolatedHistoryAndRates(t *testing.T) {
	a := previewApp(t)
	a.Distros = []wsl.Distro{
		{Name: "Ubuntu", State: wsl.Running, Version: 2},
		{Name: "archlinux", State: wsl.Running, Version: 2},
		{Name: "Debian", State: wsl.Stopped, Version: 2},
	}
	mem := "MemTotal: 8388608 kB\nMemAvailable: 6291456 kB"
	disk := "Filesystem Size Used Avail Use% Mounted on\n/dev/sdc 256G 18G 238G 8% /"

	// 第一次采样：建立基线，CPU/网络速率尚未产出，内存 RSS 立即产出。
	a.ApplyResources(map[string]wsl.Resources{
		"Ubuntu":    {Memory: mem, Disk: disk, SampledAt: 1_000_000_000, VMCPUTicks: 1000, CPUCores: 8, DistroCPUTicks: 100, DistroRSSBytes: 512 << 20, NetRxBytes: 1000, NetTxBytes: 500, HasNet: true},
		"archlinux": {Memory: mem, Disk: disk, SampledAt: 1_000_000_000, VMCPUTicks: 1000, CPUCores: 8, DistroCPUTicks: 20, DistroRSSBytes: 128 << 20, NetRxBytes: 1000, NetTxBytes: 500, HasNet: true},
	}, "")
	if a.ResourceHistory["Ubuntu"].Last.HasCPU || !a.ResourceHistory["Ubuntu"].Last.MemIsolated {
		t.Fatalf("基线采样状态错误: %+v", a.ResourceHistory["Ubuntu"].Last)
	}

	// 第二次采样（2 秒后）：Ubuntu 增加 400/2000 = 20% CPU，archlinux 增加 100/2000 = 5% CPU。
	a.ApplyResources(map[string]wsl.Resources{
		"Ubuntu":    {Memory: mem, Disk: disk, SampledAt: 3_000_000_000, VMCPUTicks: 3000, CPUCores: 8, DistroCPUTicks: 500, DistroRSSBytes: 600 << 20, NetRxBytes: 5000, NetTxBytes: 1500, HasNet: true},
		"archlinux": {Memory: mem, Disk: disk, SampledAt: 3_000_000_000, VMCPUTicks: 3000, CPUCores: 8, DistroCPUTicks: 120, DistroRSSBytes: 140 << 20, NetRxBytes: 5000, NetTxBytes: 1500, HasNet: true},
	}, "")
	u := a.ResourceHistory["Ubuntu"].Last
	ar := a.ResourceHistory["archlinux"].Last
	if !u.HasCPU || u.CPUPct < 19.9 || u.CPUPct > 20.1 {
		t.Fatalf("Ubuntu CPU 隔离计算错误: %+v", u)
	}
	if !ar.HasCPU || ar.CPUPct < 4.9 || ar.CPUPct > 5.1 {
		t.Fatalf("archlinux CPU 隔离计算错误: %+v", ar)
	}
	if !u.HasNetRate || u.NetRxBps < 1999 || u.NetRxBps > 2001 || u.NetTxBps < 499 || u.NetTxBps > 501 {
		t.Fatalf("网络速率计算错误: %+v", u)
	}
}
