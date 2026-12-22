package app

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func resourceInsightsApp(t *testing.T) *App {
	t.Helper()
	a := previewApp(t)
	a.Distros = []wsl.Distro{
		{Name: "Ubuntu", State: wsl.Running, Version: 2, Default: true},
		{Name: "Debian", State: wsl.Stopped, Version: 2},
	}
	a.Select("Ubuntu")
	a.DetailOpen = true
	mem := "MemTotal: 8388608 kB\nMemAvailable: 6291456 kB"
	disk := "Filesystem Size Used Avail Use% Mounted on\n/dev/sdc 256G 18G 238G 8% /"
	a.ApplyResources(map[string]wsl.Resources{
		"Ubuntu": {
			Memory: mem, Disk: disk, Load: "0.12 0.08 0.04 1/120 2048", SampledAt: 1_000_000_000,
			VMCPUTicks: 4000, CPUCores: 4, CPUCoreTicks: []uint64{1000, 1000, 1000, 1000},
			DistroCPUTicks: 1000, DistroRSSBytes: 700 << 20, UptimeSeconds: 7198,
			Processes: []wsl.ProcessInfo{
				{PID: 101, Name: "render", CPUTicks: 100, RSSBytes: 300 << 20},
				{PID: 102, Name: "worker", CPUTicks: 50, RSSBytes: 300 << 20},
				{PID: 103, Name: "legacy", CPUTicks: 20, RSSBytes: 100 << 20},
			},
			HasProcesses: true, NetRxBytes: 1000, NetTxBytes: 500, HasNet: true,
		},
	}, "")
	a.ApplyResources(map[string]wsl.Resources{
		"Ubuntu": {
			Memory: mem, Disk: disk, Load: "0.12 0.08 0.04 1/120 2048", SampledAt: 3_000_000_000,
			VMCPUTicks: 8000, CPUCores: 4, CPUCoreTicks: []uint64{1500, 2000, 2100, 1000},
			DistroCPUTicks: 1700, DistroRSSBytes: 700 << 20, UptimeSeconds: 7200,
			Processes: []wsl.ProcessInfo{
				{PID: 101, Name: "render", CPUTicks: 240, RSSBytes: 400 << 20},
				{PID: 102, Name: "worker", CPUTicks: 90, RSSBytes: 200 << 20},
				{PID: 104, Name: "newcomer", CPUTicks: 500, RSSBytes: 100 << 20},
			},
			HasProcesses: true, NetRxBytes: 5000, NetTxBytes: 1500, HasNet: true,
		},
	}, "")
	return a
}

func processByPID(procs []resourceProcessSample, pid int) (resourceProcessSample, bool) {
	for _, p := range procs {
		if p.PID == pid {
			return p, true
		}
	}
	return resourceProcessSample{}, false
}

func TestResourceHistoryComputesCoreAndProcessUsage(t *testing.T) {
	a := resourceInsightsApp(t)
	h := a.ResourceHistory["Ubuntu"]
	if h == nil {
		t.Fatal("missing history")
	}
	last := h.Last
	if last.UptimeSeconds != 7200 {
		t.Fatalf("uptime=%d", last.UptimeSeconds)
	}
	wantCores := []float32{50, 100, 100, 0}
	if len(last.CorePct) != len(wantCores) {
		t.Fatalf("core pct=%v", last.CorePct)
	}
	for i, want := range wantCores {
		if last.CorePct[i] < want-0.1 || last.CorePct[i] > want+0.1 {
			t.Fatalf("core %d pct=%.2f want %.2f", i, last.CorePct[i], want)
		}
	}
	render, ok := processByPID(last.Processes, 101)
	if !ok || render.CPUPct < 13.9 || render.CPUPct > 14.1 {
		t.Fatalf("render=%+v", render)
	}
	if render.MemPct < 57.0 || render.MemPct > 57.2 || render.RSSBytes != 400<<20 {
		t.Fatalf("render memory=%+v", render)
	}
	worker, _ := processByPID(last.Processes, 102)
	if worker.CPUPct < 3.9 || worker.CPUPct > 4.1 {
		t.Fatalf("worker=%+v", worker)
	}
	newcomer, _ := processByPID(last.Processes, 104)
	if newcomer.CPUPct != 0 {
		t.Fatalf("new process must establish baseline first: %+v", newcomer)
	}
	if top := topCPUProcesses(last.Processes, 2); len(top) != 2 || top[0].Name != "render" || top[1].Name != "worker" {
		t.Fatalf("top cpu=%+v", top)
	}
	if top := topMemoryProcesses(last.Processes, 2); len(top) != 2 || top[0].Name != "render" || top[1].Name != "worker" {
		t.Fatalf("top mem=%+v", top)
	}
	if got := strings.Join(strings.Fields(a.t("mon.netRate")), " "); !strings.Contains(got, "下行") || strings.Contains(got, "收") {
		t.Fatalf("network wording still old: %q", got)
	}
	if a.t("mon.sharedNic") != "mon.sharedNic (需要添加词条)" || a.t("mon.sharedNicShort") != "mon.sharedNicShort (需要添加词条)" {
		t.Fatal("共享网卡词条不应继续存在")
	}
}

func TestCPUAndMemoryModalsShowProcessesAndTaskManager(t *testing.T) {
	a := resourceInsightsApp(t)
	fb := a.Backend.(*fakeBackend)
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	cpuBtn, ok := tt.AccessByRole(ui.RoleButton, a.t("mon.cpu"))
	if !ok {
		t.Fatal("CPU card is not clickable")
	}
	tt.ClickAt(ui.Point{X: cpuBtn.Bounds.X + cpuBtn.Bounds.W/2, Y: cpuBtn.Bounds.Y + cpuBtn.Bounds.H/2})
	tt.Frame()
	if a.ResourceModal != "cpu" {
		t.Fatalf("modal=%q", a.ResourceModal)
	}
	for _, want := range []string{"CPU 详情", "render", "14.0%", "负载 0.12 0.08 0.04", "4 个逻辑核心", "已运行 2 小时 0 分钟"} {
		if !tt.HasText(want) {
			t.Fatalf("CPU modal missing %q: %s", want, texts(tt))
		}
	}
	click(t, tt, a.t("mon.taskManager"))
	if got := fb.callsOf("launch:taskmgr"); len(got) != 1 || got[0].target != "Ubuntu" {
		t.Fatalf("task manager launch=%+v", got)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.ResourceModal != "" {
		t.Fatal("Esc did not close resource modal")
	}
	memBtn, ok := tt.AccessByRole(ui.RoleButton, a.t("mon.memory"))
	if !ok {
		t.Fatal("memory card is not clickable")
	}
	tt.ClickAt(ui.Point{X: memBtn.Bounds.X + memBtn.Bounds.W/2, Y: memBtn.Bounds.Y + memBtn.Bounds.H/2})
	tt.Frame()
	if a.ResourceModal != "memory" {
		t.Fatalf("modal=%q", a.ResourceModal)
	}
	for _, want := range []string{"内存详情", "render", "400 MiB", "57.1%", "总共 8.00 GiB"} {
		if !tt.HasText(want) {
			t.Fatalf("memory modal missing %q: %s", want, texts(tt))
		}
	}
}

func TestStoppedResourceMonitorShowsBannerMutedCardsAndDoesNotAutoStart(t *testing.T) {
	a := previewApp(t)
	a.Select("Debian")
	a.DetailOpen = true
	fb := a.Backend.(*fakeBackend)
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	for _, want := range []string{"发行版未运行", "Debian 当前已停止", "未运行"} {
		if !tt.HasText(want) {
			t.Fatalf("stopped overview missing %q", want)
		}
	}
	if calls := fb.callsOf("lifecycle:start"); len(calls) != 0 {
		t.Fatalf("stopped distro was auto-started: %+v", calls)
	}
	cpuBtn, ok := tt.AccessByRole(ui.RoleButton, a.t("mon.cpu"))
	if !ok {
		t.Fatal("stopped CPU card missing")
	}
	tt.ClickAt(ui.Point{X: cpuBtn.Bounds.X + cpuBtn.Bounds.W/2, Y: cpuBtn.Bounds.Y + cpuBtn.Bounds.H/2})
	tt.Frame()
	if a.ResourceModal != "cpu" || !tt.HasText("Debian 当前已停止") {
		t.Fatal("stopped detail modal should repeat the not-running reminder")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.t("mon.taskManager")); ok {
		t.Fatal("stopped modal should not offer task manager")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.ResourceModal != "" {
		t.Fatal("Esc did not close stopped modal")
	}
	if calls := fb.callsOf("lifecycle:start"); len(calls) != 0 {
		t.Fatalf("opening stopped details started distro: %+v", calls)
	}
	click(t, tt, a.t("mon.startDistro"))
	if calls := fb.callsOf("lifecycle:start"); len(calls) != 1 {
		t.Fatalf("start button did not start distro: %+v", calls)
	}
}

func TestDistroConfigAutoLoadsForRunningOnly(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2}, {Name: "Debian", State: wsl.Stopped, Version: 2}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1200, 900)
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	click(t, tt, "Ubuntu")
	click(t, tt, "配置")
	click(t, tt, a.t("conf.tabDistro"))
	if !a.ConfLoaded || len(fb.callsOf("readconf")) != 1 {
		t.Fatalf("running distro config not auto-loaded: loaded=%v calls=%+v", a.ConfLoaded, fb.callsOf("readconf"))
	}
	// Switching to a stopped distro must not start it or read its config automatically.
	click(t, tt, "Debian")
	if a.ConfLoaded || len(fb.callsOf("readconf")) != 1 || len(fb.callsOf("lifecycle:start")) != 0 {
		t.Fatalf("stopped distro auto-read/started: loaded=%v calls=%+v", a.ConfLoaded, fb.callsOf("readconf"))
	}
	if !tt.HasText("发行版未运行，无法自动读取") {
		t.Fatal("stopped config hint missing")
	}
	click(t, tt, "读取 wsl.conf")
	if a.Confirm == nil || a.Confirm.Kind != "readconf" || len(fb.callsOf("readconf")) != 1 {
		t.Fatal("reading stopped config must ask before starting")
	}
}

func TestResourceInsightsPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set LITE_WSL_PREVIEW_DIR to export previews")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	render := func(name string, a *App, dark bool) {
		tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: dark})
		tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
		tt.Frame()
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for _, dark := range []bool{false, true} {
		suffix := map[bool]string{false: "light", true: "dark"}[dark]
		a := resourceInsightsApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		render("resource-overview-"+suffix, a, dark)
		a = resourceInsightsApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		a.ResourceModal = "cpu"
		render("resource-cpu-"+suffix, a, dark)
		a = resourceInsightsApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		a.ResourceModal = "memory"
		render("resource-memory-"+suffix, a, dark)
		a = previewApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		a.Select("Debian")
		a.DetailOpen = true
		render("resource-stopped-"+suffix, a, dark)
		a = previewApp(t)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		a.Select("Ubuntu")
		a.DetailOpen = true
		a.DetailTab = 1
		a.ConfigSubTab = 1
		a.doReadConf(a.Distros[0])
		render("config-distro-"+suffix, a, dark)
	}
}

func TestRemovedDistroHistoryIsPruned(t *testing.T) {
	a := previewApp(t)
	a.Distros = []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2}}
	a.ApplyResources(map[string]wsl.Resources{"Ubuntu": {Memory: "MemTotal: 1024 kB\nMemAvailable: 512 kB", SampledAt: 1}}, "")
	if _, ok := a.ResourceHistory["Ubuntu"]; !ok {
		t.Fatal("history not created")
	}
	a.Distros = []wsl.Distro{{Name: "Debian", State: wsl.Stopped, Version: 2}}
	a.ApplyResources(map[string]wsl.Resources{}, "")
	if _, ok := a.ResourceHistory["Ubuntu"]; ok {
		t.Fatal("removed distro history was not pruned")
	}
}
