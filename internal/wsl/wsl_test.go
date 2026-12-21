package wsl

import (
	"context"
	"encoding/binary"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"os"
	"os/exec"
	"path/filepath"

	"lite-wsl/internal/platform"
)

type fakeRunner struct {
	mu      sync.Mutex
	calls   []platform.Request
	replies []platform.Result
	errs    []error
	wait    bool
}

func (f *fakeRunner) Run(ctx context.Context, r platform.Request) (platform.Result, error) {
	f.mu.Lock()
	f.calls = append(f.calls, r)
	i := len(f.calls) - 1
	var rep platform.Result
	var err error
	if i < len(f.replies) {
		rep = f.replies[i]
	}
	if i < len(f.errs) {
		err = f.errs[i]
	}
	wait := f.wait
	f.mu.Unlock()
	if wait {
		select {
		case <-ctx.Done():
			return platform.Result{ExitCode: -1}, ctx.Err()
		}
	}
	return rep, err
}
func (f *fakeRunner) last() platform.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[len(f.calls)-1]
}
func ok(s string) platform.Result { return platform.Result{Stdout: []byte(s)} }
func utf16le(s string) []byte {
	b := []byte{0xff, 0xfe}
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return b
}

func TestDecodeUTF16Chinese(t *testing.T) {
	raw := utf16le("  名称  状态  版本\r\n* Ubuntu  运行中  2\r\n")
	if got := Decode(raw); !strings.Contains(got, "运行中") || strings.ContainsRune(got, '\ufeff') {
		t.Fatalf("got %q", got)
	}
	if got := Decode([]byte("\xef\xbb\xbfUbuntu")); got != "Ubuntu" {
		t.Fatalf("bom %q", got)
	}
	if got := Decode([]byte("中文")); got != "中文" {
		t.Fatalf("utf8 %q", got)
	}
}

func TestParseVerboseLocalizedAndSpaces(t *testing.T) {
	out := "  NAME                   STATE           VERSION\r\n* My Ubuntu 24.04        Running         2\r\n  docker-desktop         Stopped         2\r\n  legacy                 Installing      1\r\n"
	ds := ParseVerbose(out)
	if len(ds) != 3 {
		t.Fatalf("got %+v", ds)
	}
	if ds[0].Name != "My Ubuntu 24.04" || !ds[0].Default || ds[0].State != Running {
		t.Fatalf("first %+v", ds[0])
	}
	if ds[2].State != Transition {
		t.Fatalf("transition %+v", ds[2])
	}
	if got := Names("\r\n  Ubuntu  \r\n\r\n"); len(got) != 1 || got[0] != "Ubuntu" {
		t.Fatalf("names %q", got)
	}
	if got := ParseOnline("NAME  FRIENDLY NAME\r\nUbuntu  Ubuntu 24.04\r\n"); len(got) != 1 || got[0].Name != "Ubuntu" {
		t.Fatalf("online %+v", got)
	}
}

func TestListMergeRegistryAndEmpty(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{platform.Result{Stdout: utf16le("Ubuntu\r\n")}, ok("* Ubuntu  Running  2\r\n"), ok("Ubuntu\r\n")}}
	c := New(f)
	c.Registry = func() ([]platform.Registration, error) {
		return []platform.Registration{{Name: "Ubuntu", ID: "{guid}", Path: `C:\x`}}, nil
	}
	ds, e := c.List(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if len(ds) != 1 || ds[0].ID != "{guid}" || ds[0].State != Running || !ds[0].Default {
		t.Fatalf("%+v", ds[0])
	}
	f2 := &fakeRunner{replies: []platform.Result{ok("")}}
	c2 := New(f2)
	empty, e := c2.List(context.Background())
	if e != nil || len(empty) != 0 {
		t.Fatalf("%v %+v", e, empty)
	}
}

func TestListErrorsClassified(t *testing.T) {
	cases := []struct {
		res  platform.Result
		err  error
		want string
	}{
		{platform.Result{Stderr: []byte("访问被拒绝 0x80070005"), ExitCode: 5}, nil, "权限不足"},
		{platform.Result{Stderr: []byte("WSL 功能未启用 0x8007019e"), ExitCode: 1}, nil, "WSL 功能未启用"},
		{platform.Result{}, &exec.Error{Name: "wsl.exe", Err: exec.ErrNotFound}, "未安装 WSL"},
	}
	for _, tc := range cases {
		c := New(&fakeRunner{replies: []platform.Result{tc.res}, errs: []error{tc.err}})
		_, e := c.List(context.Background())
		if e == nil || !strings.Contains(e.Error(), tc.want) {
			t.Errorf("%s: %v", tc.want, e)
		}
	}
}

func TestTimeout(t *testing.T) {
	c := New(&fakeRunner{wait: true})
	c.Timeout = 40 * time.Millisecond
	_, e := c.List(context.Background())
	if e == nil || !strings.Contains(e.Error(), "查询超时") {
		t.Fatalf("%v", e)
	}
}

func TestDistributionIDFallbackAndBoundaries(t *testing.T) {
	d := Distro{Name: "My Distro", ID: "{id}"}
	f := &fakeRunner{replies: []platform.Result{ok("用法: wsl --help")}}
	c := New(f)
	if _, e := c.Exec(context.Background(), d, false, nil, "uname"); e != nil {
		t.Fatal(e)
	}
	got := f.calls[len(f.calls)-1].Args
	if strings.Join(got, " ") != "-d My Distro --exec uname" {
		t.Fatalf("%q", got)
	}
	f2 := &fakeRunner{replies: []platform.Result{ok("--distribution-id --list"), ok("")}}
	c2 := New(f2)
	if _, e := c2.Exec(context.Background(), d, true, []byte("x"), "echo", "a b"); e != nil {
		t.Fatal(e)
	}
	got = f2.calls[len(f2.calls)-1].Args
	if strings.Join(got, "|") != "--distribution-id|{id}|-u|root|--exec|echo|a b" {
		t.Fatalf("%q", got)
	}
	if _, e := c2.Exec(context.Background(), Distro{Name: "bad\nname"}, false, nil, "sh"); e == nil {
		t.Fatal("换行名称应被拒绝")
	}
	if _, e := c2.Exec(context.Background(), Distro{Name: "-x"}, false, nil, "sh"); e == nil {
		t.Fatal("短横线开头应被拒绝")
	}
}

func TestLargeOutputAndImportValidation(t *testing.T) {
	big := strings.Repeat("x", 2<<20)
	f := &fakeRunner{replies: []platform.Result{ok(big)}}
	c := New(f)
	c.probed, c.idSupported = true, true
	c.Registry = func() ([]platform.Registration, error) { return nil, nil }
	out, e := c.Exec(context.Background(), Distro{Name: "Ubuntu"}, false, nil, "cat")
	if e != nil || len(out) != len(big) {
		t.Fatalf("%v %d", e, len(out))
	}
	if e := c.Import(context.Background(), "Ubuntu", "relative/dir", "/tmp/x.tar"); e == nil {
		t.Fatal("相对路径应被拒绝")
	}
}

func TestResourcesNeverStartsStopped(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{ok("Other\r\n")}}
	c := New(f)
	if _, e := c.Resources(context.Background(), Distro{Name: "Ubuntu"}); e == nil || !strings.Contains(e.Error(), "未运行") {
		t.Fatalf("%v", e)
	}
	if len(f.calls) != 1 {
		t.Fatalf("对已停止发行版发起了额外命令: %d", len(f.calls))
	}
}

func TestLaunchStrategies(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{ok("")}}
	c := New(f)
	c.probed, c.idSupported = true, true
	d := Distro{Name: "My Distro", ID: "{id}"}
	if e := c.Launch(context.Background(), "terminal", d, ""); e != nil {
		t.Fatal(e)
	}
	req := f.last()
	if req.Program != "wsl.exe" || !req.Detached || !req.Visible {
		t.Fatalf("%+v", req)
	}
	c.TerminalCommand = "wt"
	if e := c.Launch(context.Background(), "terminal", d, "echo hi"); e != nil {
		t.Fatal(e)
	}
	req = f.last()
	if req.Program != "wt.exe" || strings.Join(req.Args, " ") != "wsl.exe --distribution-id {id} --cd ~ --exec sh -lc echo hi" {
		t.Fatalf("%q", req.Args)
	}
	c.TerminalCommand = "cmd"
	_ = c.Launch(context.Background(), "terminal", d, "")
	if req = f.last(); req.Program != "wsl.exe" || !req.Visible {
		t.Fatalf("%+v", req)
	}
	c.TerminalCommand = "alacritty -e $WSL -d $DISTRO_NAME"
	_ = c.Launch(context.Background(), "terminal", d, "")
	req = f.last()
	if req.Program != "alacritty" || req.Args[0] != "-e" || req.Args[1] != "wsl.exe" || req.Args[3] != "My Distro" {
		t.Fatalf("%+v", req)
	}
	_ = c.Launch(context.Background(), "explorer", d, "")
	req = f.last()
	if req.Program != "explorer.exe" || req.Args[0] != `\\wsl.localhost\My Distro\` {
		t.Fatalf("%q", req.Args)
	}
	_ = c.Launch(context.Background(), "taskmgr", d, "")
	req = f.last()
	if req.Program != "taskmgr.exe" || len(req.Args) != 0 || !req.Detached || !req.Visible {
		t.Fatalf("Task Manager launch: %+v", req)
	}
	c.IDEPath = "code-insiders"
	if e := c.Launch(context.Background(), "ide", d, ""); e != nil {
		t.Fatal(e)
	}
	req = f.last()
	if req.Program != "wsl.exe" || req.Args[len(req.Args)-1] != "code-insiders" || req.Args[len(req.Args)-2] != ideLauncher || req.Args[len(req.Args)-3] != "-lc" {
		t.Fatalf("%q", req.Args)
	}
	if !req.Detached || req.Visible {
		t.Fatalf("IDE 必须 detached 且不弹控制台: %+v", req)
	}
}

func TestProbeRequiresRealHelpShape(t *testing.T) {
	for _, text := range []string{"wsl: 无法识别参数 --x", "--help"} {
		c := New(&fakeRunner{replies: []platform.Result{ok(text)}})
		if _, e := c.Probe(context.Background()); e == nil {
			t.Fatalf("%q 被当成帮助文本", text)
		}
	}
	// 真实帮助：UTF-16LE、非零退出码、本地化文本，仍必须识别。
	c := New(&fakeRunner{replies: []platform.Result{{Stdout: utf16le("用法: wsl.exe [参数]\r\n--manage <Distro> --move <位置>\r\n--export <Distro> <文件名>\r\n--format <格式>\r\n"), ExitCode: 255}}})
	caps, e := c.Probe(context.Background())
	if e != nil || !caps.Move || !caps.Format || caps.Resize {
		t.Fatalf("%+v %v", caps, e)
	}
	if _, e := c.Probe(context.Background()); e != nil {
		t.Fatalf("能力结果应被缓存: %v", e)
	}
	c = New(&fakeRunner{errs: []error{&exec.Error{Name: "wsl.exe", Err: exec.ErrNotFound}}})
	if _, e := c.Probe(context.Background()); e == nil || !strings.Contains(e.Error(), "未安装 WSL") {
		t.Fatalf("%v", e)
	}
}

func TestListKeepsWorkingWhenRunningQueryFails(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{ok("Ubuntu\n"), ok("* Ubuntu Stopped 2\n"), {ExitCode: 1, Stderr: []byte("服务异常")}}}
	c := New(f)
	ds, e := c.List(context.Background())
	if e != nil || len(ds) != 1 || ds[0].State != Stopped {
		t.Fatalf("%+v %v", ds, e)
	}
}

func TestExecArgumentBoundaries(t *testing.T) {
	c := New(&fakeRunner{replies: []platform.Result{ok("--list --help")}})
	if _, e := c.Exec(context.Background(), Distro{Name: "Ubuntu"}, false, nil); e == nil {
		t.Fatal("空命令应被拒绝")
	}
	if _, e := c.Exec(context.Background(), Distro{Name: "Ubuntu"}, false, nil, "sh\x00-c"); e == nil {
		t.Fatal("NUL 参数应被拒绝")
	}
}

func TestCancelIsClassified(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := New(&fakeRunner{errs: []error{context.Canceled}})
	_, e := c.List(ctx)
	if e == nil || !strings.Contains(e.Error(), "已取消") {
		t.Fatalf("%v", e)
	}
}

func TestLaunchTemplateQuoting(t *testing.T) {
	d := Distro{Name: "My Distro", ID: "{id}"}
	f := &fakeRunner{replies: []platform.Result{ok("")}}
	c := New(f)
	c.TerminalCommand = `"C:\Program Files\WezTerm\wezterm.exe" -e $WSL -d "$DISTRO_NAME"`
	if e := c.Launch(context.Background(), "terminal", d, ""); e != nil {
		t.Fatal(e)
	}
	req := f.last()
	if req.Program != `C:\Program Files\WezTerm\wezterm.exe` || req.Args[0] != "-e" || req.Args[1] != "wsl.exe" || req.Args[3] != "My Distro" {
		t.Fatalf("%+v", req)
	}
	c.TerminalCommand = `alacritty -e "unclosed`
	if e := c.Launch(context.Background(), "terminal", d, ""); e == nil {
		t.Fatal("未闭合引号应被拒绝")
	}
	c.TerminalCommand = "cmd"
	// IDE 路径不再拼进 shell 文本，而是作为 $0 单独传入：含空格/单引号的路径原样到达。
	for _, ide := range []string{`C:\Program Files\Microsoft VS Code\Code.exe`, `C:\Users\O'Brien\Code.exe`} {
		c.IDEPath = ide
		if e := c.Launch(context.Background(), "ide", d, ""); e != nil {
			t.Fatal(e)
		}
		req := f.last()
		if !req.Detached || req.Visible || req.Program != "wsl.exe" {
			t.Fatalf("%+v", req)
		}
		if got := req.Args[len(req.Args)-1]; got != ide {
			t.Fatalf("IDE 路径被改写: %q", got)
		}
		if got := req.Args[len(req.Args)-2]; got != ideLauncher {
			t.Fatalf("脚本被改写: %q", got)
		}
		for i, arg := range req.Args {
			if i < len(req.Args)-1 && strings.Contains(arg, ide) {
				t.Fatal("IDE 路径被拼进了别的参数")
			}
		}
	}
	c.IDEPath = "code\nrm -rf /"
	if e := c.Launch(context.Background(), "ide", d, ""); e == nil {
		t.Fatal("含换行的 IDE 命令应被拒绝")
	}
}

func TestUnregisterVerifiesIdentityAndShutdownNeedsNoName(t *testing.T) {
	f := &fakeRunner{replies: listReplies("* Ubuntu Stopped 2", "")}
	c := New(f)
	c.Registry = func() ([]platform.Registration, error) {
		return []platform.Registration{{Name: "Ubuntu", ID: "{new}"}}, nil
	}
	if e := c.Lifecycle(context.Background(), "unregister", Distro{Name: "Ubuntu", ID: "{old}"}); e == nil || !strings.Contains(e.Error(), "身份已变化") {
		t.Fatalf("%v", e)
	}
	for _, r := range f.calls {
		if len(r.Args) > 0 && r.Args[0] == "--unregister" {
			t.Fatal("身份不符时仍注销")
		}
	}
	f = &fakeRunner{replies: []platform.Result{ok("")}}
	c = New(f)
	if e := c.Lifecycle(context.Background(), "shutdown", Distro{}); e != nil {
		t.Fatal(e)
	}
	if got := strings.Join(f.last().Args, " "); got != "--shutdown" {
		t.Fatalf("%q", got)
	}
	if e := c.Lifecycle(context.Background(), "stop", Distro{Name: "-bad"}); e == nil {
		t.Fatal("非法名称应被拒绝")
	}
}

// TestIDELauncherScriptBehaviour 用临时目录验证 IDE 启动脚本：PATH 里的命令直接用，
// Windows 路径经 wslpath 转换后再 exec，参数固定为家目录。不启动任何真实 IDE。
func TestIDELauncherScriptBehaviour(t *testing.T) {
	shell, e := exec.LookPath("sh")
	if e != nil {
		t.Skip("没有 sh")
	}
	dir := t.TempDir()
	ideScript := filepath.Join(dir, "fake ide.sh") // 路径含空格
	if e := os.WriteFile(ideScript, []byte("#!/bin/sh\nprintf '%s\\n' \"$#\" \"$1\"\n"), 0700); e != nil {
		t.Fatal(e)
	}
	winPath := `C:\Tools\fake ide.sh`
	// 伪 wslpath：只认识上面这个 Windows 路径，其余情况返回非零（模拟 wslpath 失败）。
	wslpath := filepath.Join(dir, "wslpath")
	if e := os.WriteFile(wslpath, []byte("#!/bin/sh\n[ \"$2\" = '"+winPath+"' ] || exit 1\necho '"+ideScript+"'\n"), 0700); e != nil {
		t.Fatal(e)
	}
	plain := filepath.Join(dir, "plain-ide")
	if e := os.WriteFile(plain, []byte("#!/bin/sh\nprintf 'plain:%s\\n' \"$1\"\n"), 0700); e != nil {
		t.Fatal(e)
	}

	run := func(ide string) (string, error) {
		t.Helper()
		// 用非登录 shell 才能用临时 PATH 注入伪 wslpath（-l 会重置 PATH）。
		cmd := exec.Command(shell, "-c", ideLauncher, ide)
		env := make([]string, 0, len(os.Environ())+1)
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(strings.ToUpper(kv), "PATH=") {
				env = append(env, kv)
			}
		}
		cmd.Env = append(env, "PATH="+dir+":"+os.Getenv("PATH"))
		out, e := cmd.CombinedOutput()
		return string(out), e
	}

	home, _ := os.UserHomeDir()
	if got, e := run(winPath); e != nil || strings.TrimSpace(got) != "1\n"+home {
		t.Fatalf("Windows 路径未被转换或参数不是家目录: %v %q", e, got)
	}
	if got, e := run(plain); e != nil || strings.TrimSpace(got) != "plain:"+home {
		t.Fatalf("PATH 中的命令未直接执行: %v %q", e, got)
	}
	// wslpath 失败时保持原命令，交给 PATH 解析，并在找不到时报错而不是静默成功。
	if got, e := run("definitely-missing-ide"); e == nil || !strings.Contains(got, "not found") {
		t.Fatalf("缺失命令应报错: %v %q", e, got)
	}
	if got, e := run(ideScript); e != nil || !strings.Contains(got, "1\n"+home) {
		t.Fatalf("已存在的发行版路径应直接执行: %v %q", e, got)
	}
}

func TestUpdateWSLCallsLongRunningUpdate(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{ok("更新完成\n")}}
	c := New(f)
	if err := c.UpdateWSL(context.Background()); err != nil {
		t.Fatal(err)
	}
	req := f.last()
	if req.Program != "wsl.exe" || len(req.Args) != 2 || req.Args[0] != "--update" || req.Args[1] != "--web-download" {
		t.Fatalf("unexpected update request: %+v", req)
	}
}
