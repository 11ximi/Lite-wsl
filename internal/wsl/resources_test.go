package wsl

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"lite-wsl/internal/platform"
)

const validResourcePayload = "MemTotal:       8388608 kB\nMemAvailable:   6291456 kB\n__DISK__\n" +
	"Filesystem      Size  Used Avail Use% Mounted on\n/dev/sdc        256G   18G  238G   8% /\n" +
	"__LOAD__\n0.12 0.08 0.04 1/100 123\n"

func newResourceClient(replies ...platform.Result) (*Client, *fakeRunner) {
	f := &fakeRunner{replies: replies}
	c := New(f)
	c.probed, c.idSupported = true, false // 固定能力探测结果，避免多一次 --help 调用
	return c, f
}

// 只为运行中的发行版执行 Linux 命令；停止态一次都不启动。
// 运行状态复用 List 已校正过的结果，BatchResources 不再重复启动 wsl.exe 查询运行列表。
func TestBatchResourcesOnlyQueriesRunning(t *testing.T) {
	c, f := newResourceClient(ok(validResourcePayload))
	ds := []Distro{
		{Name: "Ubuntu", State: Running},
		{Name: "Debian", State: Stopped},
	}
	res, note := c.BatchResources(context.Background(), ds)
	if note != "" {
		t.Fatalf("note=%q", note)
	}
	if _, ok := res["Ubuntu"]; !ok {
		t.Fatal("缺少运行中发行版资源")
	}
	if _, ok := res["Debian"]; ok {
		t.Fatal("为停止态发行版返回了资源")
	}
	if len(f.calls) != 1 {
		t.Fatalf("调用次数=%d，期望只有 1 次采样且不重复查运行列表", len(f.calls))
	}
	for _, call := range f.calls {
		args := strings.Join(call.Args, " ")
		if strings.Contains(args, "--running") {
			t.Fatalf("BatchResources 不应重复查询运行列表: %s", args)
		}
		if strings.Contains(args, "Debian") {
			t.Fatalf("对停止态发行版发起了命令: %v", call.Args)
		}
	}
}

// 单个发行版失败只影响自己，其他发行版仍返回结果。
func TestBatchResourcesIsolatesPerDistroErrors(t *testing.T) {
	c, _ := newResourceClient(
		ok("这不是资源输出"),
		ok(validResourcePayload),
	)
	ds := []Distro{{Name: "Ubuntu", State: Running}, {Name: "Debian", State: Running}}
	res, note := c.BatchResources(context.Background(), ds)
	if _, ok := res["Debian"]; !ok {
		t.Fatal("正常发行版被其他发行版的错误阻断")
	}
	if _, ok := res["Ubuntu"]; ok {
		t.Fatal("格式错误的输出被当成结果")
	}
	if !strings.Contains(note, "Ubuntu") || !strings.Contains(note, "格式无效") {
		t.Fatalf("note=%q", note)
	}
	if strings.Contains(note, "Debian") {
		t.Fatalf("把正常发行版也写进了错误: %q", note)
	}
}

// 同一批里重复的发行版名只采样一次。
func TestBatchResourcesDedupesNames(t *testing.T) {
	c, f := newResourceClient(ok(validResourcePayload), ok(validResourcePayload))
	ds := []Distro{{Name: "Ubuntu", State: Running}, {Name: "Ubuntu", State: Running}}
	if _, note := c.BatchResources(context.Background(), ds); note != "" {
		t.Fatal(note)
	}
	if len(f.calls) != 1 {
		t.Fatalf("对同一发行版重复采样: %d 次调用", len(f.calls))
	}
}

// 取消不是发行版故障：停止继续采样并把已取得的资源保留下来，
// 也不把 context canceled 写进资源提示。
type cancelingRunner struct {
	cancel context.CancelFunc
	calls  atomic.Int32
}

func (r *cancelingRunner) Run(ctx context.Context, _ platform.Request) (platform.Result, error) {
	if r.calls.Add(1) == 1 {
		// 第一个发行版成功返回，同时取消上下文，模拟中途停止。
		r.cancel()
		return platform.Result{Stdout: []byte(validResourcePayload)}, nil
	}
	return platform.Result{ExitCode: -1}, ctx.Err()
}

func TestBatchResourcesStopsOnCancelWithoutNoise(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := &cancelingRunner{cancel: cancel}
	c := New(r)
	c.probed = true
	ds := []Distro{{Name: "Ubuntu", State: Running}, {Name: "Debian", State: Running}}
	res, note := c.BatchResources(ctx, ds)
	if note != "" {
		t.Fatalf("取消被当成发行版错误: %q", note)
	}
	if _, ok := res["Ubuntu"]; !ok {
		t.Fatalf("取消后丢弃了已取得的资源: %+v", res)
	}
	if _, ok := res["Debian"]; ok {
		t.Fatalf("取消后仍返回后续发行版资源: %+v", res)
	}
	if got := r.calls.Load(); got != 1 {
		t.Fatalf("取消后仍继续采样: %d 次调用", got)
	}
}

// 单发行版采样：先核对运行列表，再执行一次只读查询；字段含义不被混淆。
func TestResourcesRunningPayloadLabels(t *testing.T) {
	c, f := newResourceClient(ok("Ubuntu\r\n"), ok(validResourcePayload))
	res, err := c.Resources(context.Background(), Distro{Name: "Ubuntu", State: Running})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 2 {
		t.Fatalf("调用次数=%d", len(f.calls))
	}
	if !strings.Contains(res.Memory, "MemTotal:") || !strings.Contains(res.Memory, "MemAvailable:") {
		t.Fatalf("memory=%q", res.Memory)
	}
	if !strings.HasPrefix(res.Disk, "Filesystem") || !strings.Contains(res.Disk, "/dev/sdc") {
		t.Fatalf("disk 应保留 df 原始行: %q", res.Disk)
	}
	if res.Load != "0.12 0.08 0.04 1/100 123" {
		t.Fatalf("load 应为 /proc/loadavg: %q", res.Load)
	}
}

func TestParseResourcesExtendedSections(t *testing.T) {
	payload := validResourcePayload +
		"__CPU__\ncpu  1000 100 500 8400 0 0 0 0 0 0\n8\n420\n" +
		"__RSS__\n262144\n" +
		"__NET__\nInter-|   Receive |  Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets\n" +
		"    lo: 999999 10 0 0 0 0 0 0 999999 10 0 0 0 0 0 0\n" +
		"  eth0: 123456 50 0 0 0 0 0 0 654321 40 0 0 0 0 0 0\n"
	res, err := ParseResources(payload, 1_000_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if res.VMCPUTicks != 10000 || res.CPUCores != 8 || res.DistroCPUTicks != 420 {
		t.Fatalf("CPU 解析错误: %+v", res)
	}
	if res.DistroRSSBytes != 262144*1024 {
		t.Fatalf("RSS 解析错误: %d", res.DistroRSSBytes)
	}
	if !res.HasNet || res.NetRxBytes != 123456 || res.NetTxBytes != 654321 {
		t.Fatalf("网络解析应忽略 lo 并读取 eth0: %+v", res)
	}
}

func TestParseResourcesExtendedCoreUptimeAndProcesses(t *testing.T) {
	payload := validResourcePayload +
		"__CPU__\ncpu  1000 100 500 8400 0 0 0 0 0 0\n8\n420\n" +
		"__RSS__\n262144\n" +
		"__NET__\n  eth0: 1000 50 0 0 0 0 0 0 2000 40 0 0 0 0 0 0\n" +
		"__UPTIME__\n5400.75 9000.10\n" +
		"__CORES__\ncpu0 100 0 50 850 0 0 0 0 0 0\ncpu1 200 0 60 840 0 0 0 0 0 0\n" +
		"__PAGESIZE__\n4096\n" +
		"__PROCS__\n123\t50\t128\trender\n124\t12\t64\ttest worker\n"
	res, err := ParseResources(payload, 1_000_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if res.UptimeSeconds != 5400 {
		t.Fatalf("uptime=%d", res.UptimeSeconds)
	}
	// 只累计忙碌 jiffies：cpu0=100+50，cpu1=200+60，idle/iowait 不计入。
	if len(res.CPUCoreTicks) != 2 || res.CPUCoreTicks[0] != 150 || res.CPUCoreTicks[1] != 260 {
		t.Fatalf("cores=%v", res.CPUCoreTicks)
	}
	if !res.HasProcesses || len(res.Processes) != 2 {
		t.Fatalf("processes=%+v", res.Processes)
	}
	if res.Processes[0].PID != 123 || res.Processes[0].Name != "render" || res.Processes[0].CPUTicks != 50 || res.Processes[0].RSSBytes != 128*4096 {
		t.Fatalf("p0=%+v", res.Processes[0])
	}
	if res.Processes[1].Name != "test worker" || res.Processes[1].RSSBytes != 64*4096 {
		t.Fatalf("p1=%+v", res.Processes[1])
	}
	if res.NetRxBytes != 1000 || res.NetTxBytes != 2000 || !res.HasNet {
		t.Fatalf("network=%+v", res)
	}
}

// 资源采样失败时只保留错误首行，不能把完整 /proc/meminfo stdout 拼进周期提示。
func TestBatchResourcesTrimsHugeCommandFailure(t *testing.T) {
	huge := "MemTotal:       12249868 kB\nMemAvailable:   8509808 kB\n" + strings.Repeat("MemFree: 4244884 kB\n", 200)
	c, f := newResourceClient(
		platform.Result{ExitCode: 2, Stdout: []byte(huge)},
	)
	f.errs = []error{errors.New("exit status 2")}
	res, note := c.BatchResources(context.Background(), []Distro{{Name: "Ubuntu", State: Running}})
	if len(res) != 0 {
		t.Fatalf("失败采样不应返回资源: %+v", res)
	}
	if !strings.Contains(note, "资源采样失败") || !strings.Contains(note, "exit=2") {
		t.Fatalf("失败提示缺少关键信息: %q", note)
	}
	if strings.Contains(note, "MemTotal") || len(note) > 320 {
		t.Fatalf("失败提示泄漏完整 stdout 或过长: len=%d %q", len(note), note)
	}
}

// 在 Linux/WSL 开发环境验证真实只读查询语法与解析，不调用 WSL、不修改系统。
func TestResourceQueryReadsLinuxProc(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires /proc")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh unavailable")
	}
	out, err := exec.Command(sh, "-c", resourceQuery).Output()
	if err != nil {
		t.Fatalf("resourceQuery failed: %v", err)
	}
	res, err := ParseResources(string(out), 1)
	if err != nil {
		t.Fatalf("ParseResources: %v", err)
	}
	if !strings.Contains(res.Memory, "MemTotal:") || res.Disk == "" || res.Load == "" || !res.HasProcesses || len(res.Processes) == 0 {
		t.Fatalf("resourceQuery output incomplete: %+v", res)
	}
	if res.Processes[0].PID <= 0 || strings.TrimSpace(res.Processes[0].Name) == "" {
		t.Fatalf("process parse failed: %+v", res.Processes[0])
	}
	if res.CPUCores <= 0 || res.VMCPUTicks == 0 || len(res.CPUCoreTicks) != res.CPUCores {
		t.Fatalf("cpu parse failed: cores=%d vmticks=%d corelen=%d", res.CPUCores, res.VMCPUTicks, len(res.CPUCoreTicks))
	}
	if res.DistroCPUTicks == 0 || res.DistroRSSBytes == 0 || !res.HasNet || res.UptimeSeconds == 0 {
		t.Fatalf("extended sections incomplete: ticks=%d rss=%d net=%v uptime=%d", res.DistroCPUTicks, res.DistroRSSBytes, res.HasNet, res.UptimeSeconds)
	}
}
