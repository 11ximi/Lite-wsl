package wsl

import (
	"context"
	"errors"
	"lite-wsl/internal/platform"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const allHelp = "--distribution-id --manage --move --resize --compact --set-default-user --set-version --format"

func stoppedList(version string) []platform.Result {
	return []platform.Result{ok("Ubuntu\n"), ok("* Ubuntu Stopped " + version + "\n"), ok("")}
}
func TestProbeAcceptsActualNonzeroHelp(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{{Stdout: []byte(allHelp), ExitCode: 255}}, errs: []error{errors.New("exit status 255")}}
	c := New(f)
	caps, e := c.Probe(context.Background())
	if e != nil || !caps.Move || !caps.Resize || !caps.Compact || !caps.Convert || !caps.DistributionID {
		t.Fatalf("%+v %v", caps, e)
	}
}
func TestParseDiskUsage(t *testing.T) {
	got := parseDiskUsage("Filesystem 1B-blocks Used Available Use% Mounted on\n/dev/sdc 10737418240 3221225472 7516192768 30% /")
	if !got.Known || got.TotalBytes != 10737418240 || got.UsedBytes != 3221225472 || got.AvailableBytes != 7516192768 {
		t.Fatalf("disk usage=%+v", got)
	}
	if got := parseDiskUsage("broken output"); got.Known {
		t.Fatalf("invalid disk usage accepted: %+v", got)
	}
}

func TestManagementContracts(t *testing.T) {
	for _, tc := range []struct{ op, value, flag string }{{"resize", "256GB", "--resize"}, {"compact", "", "--compact"}, {"user", "alice", "--set-default-user"}, {"version", "1", "--set-version"}} {
		t.Run(tc.op, func(t *testing.T) {
			replies := []platform.Result{ok(allHelp)}
			replies = append(replies, stoppedList("2")...)
			replies = append(replies, ok(""))
			if tc.op == "version" {
				replies = append(replies, stoppedList("1")...)
			}
			f := &fakeRunner{replies: replies}
			c := New(f)
			if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, tc.op, tc.value); e != nil {
				t.Fatal(e)
			}
			found := false
			for _, r := range f.calls {
				if strings.Contains(strings.Join(r.Args, "|"), tc.flag) {
					found = true
					if tc.value != "" && r.Args[len(r.Args)-1] != tc.value {
						t.Fatalf("%q", r.Args)
					}
				}
			}
			if !found {
				t.Fatal("没有执行管理命令")
			}
		})
	}
}
func TestMoveChecksPathAndVerifiesRegistry(t *testing.T) {
	target := filepath.Join(t.TempDir(), "Moved")
	replies := []platform.Result{ok(allHelp)}
	replies = append(replies, stoppedList("2")...)
	replies = append(replies, ok(""))
	replies = append(replies, stoppedList("2")...)
	f := &fakeRunner{replies: replies}
	c := New(f)
	n := 0
	c.Registry = func() ([]platform.Registration, error) {
		n++
		path := "old"
		if n > 1 {
			path = target
		}
		return []platform.Registration{{Name: "Ubuntu", ID: "id", Path: path}}, nil
	}
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu", ID: "id"}, "move", target); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(target); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("模拟测试不应创建真实安装目录")
	}
}
func TestManagementRejectsUnsupportedAndRunningResize(t *testing.T) {
	c := New(&fakeRunner{replies: []platform.Result{ok("--list --help")}})
	if c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "resize", "1TB") == nil {
		t.Fatal("不支持选项仍执行")
	}
	if c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "compact", "") == nil {
		t.Fatal("不支持 compact 仍执行")
	}
	f := &fakeRunner{replies: []platform.Result{ok(allHelp), ok("Ubuntu\nOther\n"), ok("Ubuntu Stopped 2\nOther Running 2\n"), ok("Other\n")}}
	c = New(f)
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "resize", "128GB"); e == nil || !strings.Contains(e.Error(), "关闭所有") {
		t.Fatalf("%v", e)
	}
	for _, r := range f.calls {
		if len(r.Args) > 0 && r.Args[0] == "--manage" {
			t.Fatal("尚有运行发行版时执行扩容")
		}
	}
	// compact 要求目标发行版停止，不自动 shutdown；运行中拒绝且不执行命令。
	f = &fakeRunner{replies: []platform.Result{ok(allHelp), ok("Ubuntu\n"), ok("* Ubuntu Running 2\n"), ok("Ubuntu\n")}}
	c = New(f)
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "compact", ""); e == nil || !strings.Contains(e.Error(), "停止") {
		t.Fatalf("%v", e)
	}
	for _, r := range f.calls {
		if len(r.Args) > 0 && r.Args[0] == "--manage" {
			t.Fatal("运行中发行版仍执行 compact")
		}
	}
}
func TestDetailsReadsDiskUsageOnlyWhenRunning(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{
		ok("WSL version: 3.0.5"),
		ok("Filesystem 1B-blocks Used Available Use% Mounted on\n/dev/sdc 10737418240 3221225472 7516192768 30% /\n"),
	}}
	c := New(f)
	c.probed = true
	c.idSupported = true
	c.caps = Capabilities{DistributionID: true}
	info, e := c.Details(context.Background(), Distro{Name: "Ubuntu", ID: "id", Path: t.TempDir(), State: Running})
	if e != nil || !info.DiskUsage.Known || info.DiskUsage.UsedBytes != 3221225472 || info.DiskUsage.TotalBytes != 10737418240 {
		t.Fatalf("disk usage=%+v err=%v", info.DiskUsage, e)
	}
	if len(f.calls) != 2 || !strings.Contains(strings.Join(f.calls[1].Args, " "), "--exec df -B1 /") {
		t.Fatalf("running distro should query df read-only: %+v", f.calls)
	}
}

func TestDetailsVHDAndOSDoesNotStartStopped(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "ext4.vhdx"), []byte("fake-vhd"), 0600); e != nil {
		t.Fatal(e)
	}
	c := New(&fakeRunner{replies: []platform.Result{ok("WSL version: 3.0.5")}})
	info, e := c.Details(context.Background(), Distro{Name: "Ubuntu", ID: "id", Path: dir})
	if e != nil || !info.VHDKnown || info.VHDBytes != 8 {
		t.Fatalf("%+v %v", info, e)
	}
	f := &fakeRunner{replies: stoppedList("2")}
	c = New(f)
	if _, e := c.SystemInfo(context.Background(), Distro{Name: "Ubuntu"}); e == nil {
		t.Fatal("不应启动停止态查询系统")
	}
	if len(f.calls) != 3 {
		t.Fatal("额外执行了 Linux 命令")
	}
}

type helpGate struct{ entered, release chan struct{} }

func (g *helpGate) Run(context.Context, platform.Request) (platform.Result, error) {
	close(g.entered)
	<-g.release
	return ok(allHelp), nil
}
func TestLauncherSettingsDoNotWaitForHelpIO(t *testing.T) {
	g := &helpGate{make(chan struct{}), make(chan struct{})}
	c := New(g)
	finished := make(chan struct{})
	go func() { c.Probe(context.Background()); close(finished) }()
	<-g.entered
	configured := make(chan struct{})
	go func() { c.ConfigureLaunchers("wt", "code"); close(configured) }()
	select {
	case <-configured:
	case <-time.After(time.Second):
		close(g.release)
		t.Fatal("应用设置被后台帮助 IO 锁阻塞")
	}
	close(g.release)
	<-finished
}

// --- 加固后的契约测试 ---

func listReplies(verbose string, running string) []platform.Result {
	return []platform.Result{ok("Ubuntu\n"), ok(verbose), ok(running)}
}

func managementCalls(f *fakeRunner) []string {
	var out []string
	for _, r := range f.calls {
		if len(r.Args) > 0 && (r.Args[0] == "--manage" || r.Args[0] == "--set-version") {
			out = append(out, strings.Join(r.Args, " "))
		}
	}
	return out
}

func TestMoveRejectsNestedTargetAndWSL1(t *testing.T) {
	base := t.TempDir()
	source := filepath.Join(base, "Ubuntu")
	registry := func() ([]platform.Registration, error) {
		return []platform.Registration{{Name: "Ubuntu", ID: "id", Path: source}}, nil
	}
	replies := append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Stopped 2", "")...)
	f := &fakeRunner{replies: replies}
	c := New(f)
	c.Registry = registry
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu", ID: "id"}, "move", filepath.Join(source, "inner")); e == nil || !strings.Contains(e.Error(), "内部") {
		t.Fatalf("%v", e)
	}
	if calls := managementCalls(f); len(calls) != 0 {
		t.Fatalf("拒绝了仍执行: %v", calls)
	}

	replies = append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Stopped 1", "")...)
	c = New(&fakeRunner{replies: replies})
	c.Registry = registry
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu", ID: "id"}, "move", filepath.Join(base, "moved")); e == nil || !strings.Contains(e.Error(), "WSL 2") {
		t.Fatalf("%v", e)
	}
}

func TestMoveFailureKeepsOriginalPathAndPreservesError(t *testing.T) {
	source := filepath.Join(t.TempDir(), "Ubuntu")
	replies := append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Stopped 2", "")...)
	replies = append(replies, platform.Result{ExitCode: 1, Stderr: []byte("0x80070020 进程无法访问文件")})
	replies = append(replies, listReplies("* Ubuntu Stopped 2", "")...)
	f := &fakeRunner{replies: replies}
	c := New(f)
	c.Registry = func() ([]platform.Registration, error) {
		return []platform.Registration{{Name: "Ubuntu", ID: "id", Path: source}}, nil
	}
	target := filepath.Join(filepath.Dir(source), "moved")
	e := c.Manage(context.Background(), Distro{Name: "Ubuntu", ID: "id"}, "move", target)
	if e == nil {
		t.Fatal("移动失败未被报告")
	}
	for _, want := range []string{"原目录未被删除", "0x80070020", source} {
		if !strings.Contains(e.Error(), want) {
			t.Fatalf("缺少 %q:\n%v", want, e)
		}
	}
	if _, statErr := os.Stat(target); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatal("管理操作不应创建目标目录")
	}
	if _, statErr := os.Stat(source); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatal("测试不应创建真实安装目录")
	}
}

func TestMoveConfirmsRegistryPathMismatch(t *testing.T) {
	replies := append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Stopped 2", "")...)
	replies = append(replies, ok(""))
	replies = append(replies, listReplies("* Ubuntu Stopped 2", "")...)
	c := New(&fakeRunner{replies: replies})
	c.Registry = func() ([]platform.Registration, error) {
		return []platform.Registration{{Name: "Ubuntu", ID: "id", Path: `D:\WSL\Ubuntu`}}, nil
	}
	target := filepath.Join(t.TempDir(), "moved")
	e := c.Manage(context.Background(), Distro{Name: "Ubuntu", ID: "id"}, "move", target)
	if e == nil || !strings.Contains(e.Error(), "不一致") || !strings.Contains(e.Error(), "勿删除原目录") {
		t.Fatalf("%v", e)
	}
}

func TestResizeNormalizesUnitsAndRequiresWSL2(t *testing.T) {
	replies := append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Stopped 2", "")...)
	replies = append(replies, ok(""))
	f := &fakeRunner{replies: replies}
	c := New(f)
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "resize", " 256gb "); e != nil {
		t.Fatal(e)
	}
	calls := managementCalls(f)
	if len(calls) != 1 || !strings.HasSuffix(calls[0], "--resize 256GB") {
		t.Fatalf("%v", calls)
	}

	replies = append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Stopped 1", "")...)
	c = New(&fakeRunner{replies: replies})
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "resize", "1TB"); e == nil || !strings.Contains(e.Error(), "WSL 2") {
		t.Fatalf("%v", e)
	}
	for _, bad := range []string{"0GB", "1.5GB", "-5GB", "GB", "1GiB"} {
		c := New(&fakeRunner{replies: []platform.Result{ok(allHelp)}})
		if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "resize", bad); e == nil {
			t.Fatalf("%q 应被拒绝", bad)
		}
	}
}

func TestConvertRequiresStoppedAndVerifiesVersion(t *testing.T) {
	replies := append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Running 2", "Ubuntu\n")...)
	c := New(&fakeRunner{replies: replies})
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "version", "1"); e == nil || !strings.Contains(e.Error(), "停止") {
		t.Fatalf("%v", e)
	}

	replies = append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Stopped 2", "")...)
	replies = append(replies, ok(""))
	replies = append(replies, listReplies("* Ubuntu Stopped 2", "")...)
	c = New(&fakeRunner{replies: replies})
	e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "version", "1")
	if e == nil || !strings.Contains(e.Error(), "未达到目标") {
		t.Fatalf("%v", e)
	}
}

func TestDefaultUserRunsWithRunningDistroAndHintsWslConf(t *testing.T) {
	replies := append([]platform.Result{ok(allHelp)}, listReplies("* Ubuntu Running 2", "Ubuntu\n")...)
	replies = append(replies, ok(""))
	f := &fakeRunner{replies: replies}
	c := New(f)
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "user", "alice"); e != nil {
		t.Fatal(e)
	}
	calls := managementCalls(f)
	if len(calls) != 1 || !strings.HasSuffix(calls[0], "--set-default-user alice") {
		t.Fatalf("%v", calls)
	}
	c = New(&fakeRunner{replies: []platform.Result{ok("--set-version --list")}})
	e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "user", "alice")
	if e == nil || !strings.Contains(e.Error(), "wsl.conf") {
		t.Fatalf("不支持时应提示 wsl.conf: %v", e)
	}
	for _, bad := range []string{"Alice", "a b", "root;id", "-x", "用户", strings.Repeat("a", 34)} {
		if linuxUser.MatchString(bad) {
			t.Fatalf("%q 不应通过用户名校验", bad)
		}
	}
}

func TestDetailsDistinguishesCapacityFromFileBytes(t *testing.T) {
	const capacity = 1 << 40
	dir := t.TempDir()
	vhdx := buildVHDX(t, capacity)
	if e := os.Rename(vhdx, filepath.Join(dir, "ext4.vhdx")); e != nil {
		t.Fatal(e)
	}
	// swap.vhdx 更大也不能被当成发行版磁盘。
	if e := os.WriteFile(filepath.Join(dir, "swap.vhdx"), make([]byte, 4096), 0600); e != nil {
		t.Fatal(e)
	}
	f := &fakeRunner{replies: []platform.Result{{ExitCode: 1, Stderr: []byte("WSL 版本查询失败")}}}
	c := New(f)
	info, e := c.Details(context.Background(), Distro{Name: "Ubuntu", ID: "id", Path: dir})
	if e != nil {
		t.Fatalf("版本查询失败不应让详情失败: %v", e)
	}
	if !info.VHDKnown || info.VHDBytes <= 0 || filepath.Base(info.VHDPath) != "ext4.vhdx" {
		t.Fatalf("%+v", info)
	}
	if !info.VHDCapacityKnown || info.VHDCapacity != capacity {
		t.Fatalf("容量 %+v", info)
	}
	if info.VHDBytes >= info.VHDCapacity {
		t.Fatalf("文件字节 %d 应远小于虚拟容量 %d", info.VHDBytes, info.VHDCapacity)
	}
	if info.WSLVersion != "" {
		t.Fatalf("版本查询失败时应留空: %q", info.WSLVersion)
	}
	// 目录不存在时不报错，只是没有 VHD。
	info, e = c.Details(context.Background(), Distro{Name: "Ubuntu", Path: filepath.Join(dir, "missing")})
	if e != nil || info.VHDKnown {
		t.Fatalf("%+v %v", info, e)
	}
}

func TestSystemInfoRejectsIdentityChange(t *testing.T) {
	replies := listReplies("* Ubuntu Running 2", "Ubuntu\n")
	c := New(&fakeRunner{replies: replies})
	c.Registry = func() ([]platform.Registration, error) {
		return []platform.Registration{{Name: "Ubuntu", ID: "{new}", Path: `D:\WSL\Ubuntu`}}, nil
	}
	_, e := c.SystemInfo(context.Background(), Distro{Name: "Ubuntu", ID: "{old}"})
	if e == nil || !strings.Contains(e.Error(), "身份已变化") {
		t.Fatalf("%v", e)
	}
}

func TestMatchDistroPrefersIDAndToleratesMissingRegistry(t *testing.T) {
	ds := []Distro{{Name: "Ubuntu", ID: "{a}"}, {Name: "Debian", ID: "{b}"}}
	if x, e := matchDistro(ds, Distro{Name: "Ubuntu", ID: "{A}"}); e != nil || x.ID != "{a}" {
		t.Fatalf("%+v %v", x, e)
	}
	if x, e := matchDistro([]Distro{{Name: "Ubuntu"}}, Distro{Name: "Ubuntu", ID: "{a}"}); e != nil || x.Name != "Ubuntu" {
		t.Fatalf("注册表不可用时不应误判身份: %+v %v", x, e)
	}
	if _, e := matchDistro(ds, Distro{Name: "Ubuntu", ID: "{c}"}); e == nil || !strings.Contains(e.Error(), "身份已变化") {
		t.Fatalf("%v", e)
	}
	if _, e := matchDistro(ds, Distro{Name: "Arch"}); e == nil || !strings.Contains(e.Error(), "不存在") {
		t.Fatalf("%v", e)
	}
}
