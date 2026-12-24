package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/config"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

type call struct{ op, target, detail string }

type fakeBackend struct {
	mu         sync.Mutex
	distros    []wsl.Distro
	online     []wsl.Online
	calls      []call
	importErr  error
	onInstall  func(context.Context) error
	resources  map[string]wsl.Resources
	exportFile bool
}

func (f *fakeBackend) List(context.Context) ([]wsl.Distro, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]wsl.Distro(nil), f.distros...), nil
}
func (f *fakeBackend) Online(context.Context) ([]wsl.Online, error) { return f.online, nil }
func (f *fakeBackend) record(op, target, detail string) {
	f.mu.Lock()
	f.calls = append(f.calls, call{op, target, detail})
	f.mu.Unlock()
}
func (f *fakeBackend) Lifecycle(ctx context.Context, op string, d wsl.Distro) error {
	f.record("lifecycle:"+op, d.Name, "")
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.distros {
		if f.distros[i].Name != d.Name {
			continue
		}
		switch op {
		case "stop":
			f.distros[i].State = wsl.Stopped
		case "start":
			f.distros[i].State = wsl.Running
		case "unregister":
			f.distros = append(f.distros[:i], f.distros[i+1:]...)
		}
	}
	return nil
}
func (f *fakeBackend) Launch(ctx context.Context, kind string, d wsl.Distro, cmd string) error {
	f.record("launch:"+kind, d.Name, cmd)
	return nil
}
func (f *fakeBackend) Install(ctx context.Context, name string) error {
	f.record("install", name, "")
	if f.onInstall != nil {
		return f.onInstall(ctx)
	}
	return nil
}
func (f *fakeBackend) Import(ctx context.Context, name, dir, archive string) error {
	f.record("import", name, dir+"|"+archive)
	return f.importErr
}
func (f *fakeBackend) Export(ctx context.Context, d wsl.Distro, path string) error {
	f.record("export", d.Name, path)
	if f.exportFile {
		return os.WriteFile(path, []byte("fake-export-archive"), 0600)
	}
	return nil
}
func (f *fakeBackend) Clone(ctx context.Context, d wsl.Distro, name, dir string) error {
	f.record("clone", name, dir)
	return nil
}
func (f *fakeBackend) Resources(ctx context.Context, d wsl.Distro) (wsl.Resources, error) {
	f.record("resources", d.Name, "")
	return f.resources[d.Name], nil
}
func (f *fakeBackend) ReadDistroConfig(ctx context.Context, d wsl.Distro) (string, error) {
	f.record("readconf", d.Name, "")
	return "[boot]\nsystemd = true\n", nil
}
func (f *fakeBackend) WriteDistroConfig(ctx context.Context, d wsl.Distro, text string) (string, error) {
	f.record("writeconf", d.Name, text)
	return "/etc/wsl.conf.bak-1", nil
}
func (f *fakeBackend) UpdateWSL(ctx context.Context) error {
	f.record("updatewsl", "", "")
	return nil
}
func (f *fakeBackend) RunAction(ctx context.Context, a actions.Action, d wsl.Distro) (string, error) {
	f.record("action:"+a.ID, d.Name, "")
	return "", nil
}
func (f *fakeBackend) callsOf(prefix string) []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []call
	for _, c := range f.calls {
		if strings.HasPrefix(c.op, prefix) {
			out = append(out, c)
		}
	}
	return out
}

func newTestApp(t *testing.T, fb *fakeBackend) (*App, *settings.Store) {
	t.Helper()
	dir := t.TempDir()
	store := settings.NewStore(dir)
	acts := actions.NewService(filepath.Join(dir, "actions.json"))
	a := New(fb, store, acts, tasks.NewManager())
	a.WSLConfigPath = filepath.Join(dir, ".wslconfig")
	a.Demo = true
	a.Refresh()
	return a, store
}

func texts(tt *ui.Tester) string { return strings.Join(tt.Texts(), "\n") }

func waitTask(t *testing.T, a *App, state tasks.State) tasks.Task {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		for _, v := range a.Tasks.Snapshot() {
			if v.State == state {
				return v
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("任务未达到 %s: %+v", state, a.Tasks.Snapshot())
	return tasks.Task{}
}

func TestDistroListSearchAndLanguage(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2, Default: true}, {Name: "Debian", State: wsl.Stopped, Version: 2}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1280, 900)
	if !tt.HasText("Ubuntu") || !tt.HasText("Debian") {
		t.Fatalf("列表未渲染: %s", texts(tt))
	}
	click(t, tt, "搜索发行版")
	tt.Type("Deb")
	tt.Frame()
	if !tt.HasText("Debian") || tt.HasText("Ubuntu") {
		t.Fatalf("搜索未过滤: %s", texts(tt))
	}
	click(t, tt, "设置")
	click(t, tt, "English")
	tt.Frame()
	if !tt.HasText("Distributions") || a.Lang != "en" {
		t.Fatalf("语言切换失败: %s", texts(tt))
	}
}

func TestIsAbsPathAcceptsWindowsForms(t *testing.T) {
	for _, p := range []string{"/tmp/a.json", `D:\Backups\a.json`, "D:/Backups/a.json", "D:/", `\\server\share\a.json`, "//server/share/a.json"} {
		if !isAbsPath(p) {
			t.Errorf("应接受绝对路径 %q", p)
		}
	}
	for _, p := range []string{"", "relative.json", `C:relative.json`, `D:relative.json`} {
		if isAbsPath(p) {
			t.Errorf("不应接受相对路径 %q", p)
		}
	}
}

func TestStatusBarCancelTargetsRunningTask(t *testing.T) {
	list := []tasks.Task{
		{ID: "long", State: tasks.Running, Title: "导入"},
		{ID: "quick", State: tasks.Succeeded, Title: "刷新"},
	}
	got, ok := firstActiveTask(list)
	if !ok || got.ID != "long" {
		t.Fatalf("取消目标应指向运行中任务，实际 %+v", got)
	}
	if _, ok := firstActiveTask(list[1:]); ok {
		t.Fatal("没有运行中任务时不应返回取消目标")
	}
}

func TestConfigFieldDraftOnlyCommitsValidValue(t *testing.T) {
	text := "[wsl2]\nmemory=8GB\n"
	var errText string
	if commitConfigField(&text, &errText, "wsl2", "memory", "16") {
		t.Fatal("缺少单位的中间态不应写入")
	}
	if errText == "" || !strings.Contains(text, "memory=8GB") && !strings.Contains(text, "memory = 8GB") {
		t.Fatalf("非法输入改动了文档或未报错: %q / %q", text, errText)
	}
	if !commitConfigField(&text, &errText, "wsl2", "memory", "16GB") {
		t.Fatalf("合法值未写入: %q", errText)
	}
	if !strings.Contains(text, "memory=16GB") && !strings.Contains(text, "memory = 16GB") || errText != "" {
		t.Fatalf("合法值写入失败: %q / %q", text, errText)
	}
}

func TestNetworkModeDropdownOffersBridged(t *testing.T) {
	a := previewApp(t)
	doc, e := config.Parse([]byte("[wsl2]\nnetworkingMode=bridged\n"))
	if e != nil {
		t.Fatal(e)
	}
	a.WSLConfig = doc
	a.WSLConfigText = string(doc.Bytes())
	a.Page = "settings"
	a.SettingsTab = 1
	tt := ui.NewTester(a.View, 1280, 1400)
	if !tt.HasText("bridged") {
		t.Fatalf("网络模式下拉未显示 bridged: %s", texts(tt))
	}
	click(t, tt, "bridged")
	if !tt.HasText("mirrored") {
		t.Fatal("网络模式菜单未展开")
	}
	click(t, tt, "mirrored")
	if !strings.Contains(a.WSLConfigText, "networkingMode=mirrored") && !strings.Contains(a.WSLConfigText, "networkingMode = mirrored") {
		t.Fatalf("选择后未写回: %q", a.WSLConfigText)
	}
}

func TestNoticeTruncatesLongOutput(t *testing.T) {
	long := strings.Repeat("a", noticeDisplayLimit+100)
	got := truncateNotice(long)
	if len(got) <= noticeDisplayLimit || !strings.Contains(got, "仅显示前 8 KiB") {
		t.Fatalf("超长输出未截断: %d", len(got))
	}
	if strings.Count(got, "a") != noticeDisplayLimit {
		t.Fatalf("截断长度错误: %d", strings.Count(got, "a"))
	}
	// 截断点落在多字节字符中间时，不能产生非法 UTF-8。
	cn := strings.Repeat("中", noticeDisplayLimit)
	got = truncateNotice(cn)
	if !utf8.ValidString(got) {
		t.Fatal("截断后不是合法 UTF-8")
	}
}

func TestUnregisterRequiresExactNameAndCancel(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped, Version: 2}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1280, 1100)
	click(t, tt, "Ubuntu")
	click(t, tt, "管理")
	click(t, tt, "注销")
	if a.Confirm == nil || a.Confirm.Kind != "unregister" {
		t.Fatal("未进入注销确认")
	}
	click(t, tt, "确认注销")
	if len(fb.callsOf("lifecycle:unregister")) != 0 {
		t.Fatal("未输入名称就执行了注销")
	}
	if !tt.HasText("名称不匹配，未执行注销") {
		t.Fatalf("缺少不匹配提示: %s", texts(tt))
	}
	click(t, tt, "取消")
	if a.Confirm != nil {
		t.Fatal("取消后仍有确认框")
	}
	if len(fb.callsOf("lifecycle:unregister")) != 0 {
		t.Fatal("取消后执行了注销")
	}
	click(t, tt, "管理")
	click(t, tt, "注销")
	click(t, tt, "输入发行版名称")
	tt.Type("Ubuntu")
	click(t, tt, "确认注销")
	tk := waitTask(t, a, tasks.Succeeded)
	if tk.Kind != "unregister" {
		t.Fatalf("注销应进入任务系统，实际 kind=%q", tk.Kind)
	}
	if got := fb.callsOf("lifecycle:unregister"); len(got) != 1 || got[0].target != "Ubuntu" {
		t.Fatalf("注销未执行: %+v", got)
	}
}

func TestShutdownConfirmAndStopConfirm(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1280, 1100)
	click(t, tt, "关闭 WSL")
	if a.Confirm == nil || a.Confirm.Kind != "shutdown" {
		t.Fatal("缺少全局关闭确认")
	}
	if !tt.HasText("未保存的工作会丢失") {
		t.Fatalf("缺少影响说明: %s", texts(tt))
	}
	click(t, tt, "取消")
	if len(fb.callsOf("lifecycle:shutdown")) != 0 {
		t.Fatal("取消后仍关闭 WSL")
	}
	click(t, tt, "Ubuntu")
	click(t, tt, "停止 Ubuntu")
	click(t, tt, "确认")
	if got := fb.callsOf("lifecycle:stop"); len(got) != 1 {
		t.Fatalf("停止未执行: %+v", got)
	}
}

func TestTaskFailureShownAndImportValidation(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped, Version: 2}}, importErr: errors.New("磁盘已满")}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1280, 1100)
	click(t, tt, "导入 / 导出")
	click(t, tt, "导入 tar")
	tt.Frame()
	if !strings.Contains(a.BackupErr, "请填写") {
		t.Fatalf("空输入未校验: %q", a.BackupErr)
	}
	a.ImportName, a.ImportDir, a.ImportArchive = "New", "/tmp/new", "/tmp/rootfs.tar"
	a.invalidate()
	tt.Frame()
	click(t, tt, "导入 tar")
	waitTask(t, a, tasks.Failed)
	a.Page = "activity"
	a.invalidate()
	tt.Frame()
	if !strings.Contains(texts(tt), "磁盘已满") {
		t.Fatalf("任务错误未展示: %s", texts(tt))
	}
	if !strings.Contains(texts(tt), "取消只停止界面等待") {
		t.Fatal("缺少取消语义说明")
	}
}

func TestOnlineInstallWiring(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{}, online: []wsl.Online{{Name: "Ubuntu-24.04", Description: "Ubuntu 24.04 LTS"}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1280, 1000)
	click(t, tt, "在线安装")
	click(t, tt, "获取在线列表")
	tt.Frame()
	if !tt.HasText("Ubuntu-24.04") {
		t.Fatalf("在线列表未显示: %s", texts(tt))
	}
	installBtn, ok := tt.AccessByRole(ui.RoleButton, "安装 Ubuntu-24.04")
	if !ok {
		t.Fatal("安装按钮缺少含发行版名称的可访问标签")
	}
	if installBtn.Bounds.W > 90 {
		t.Fatalf("安装按钮仍显示发行版名称而过宽: %+v", installBtn.Bounds)
	}
	click(t, tt, "安装 Ubuntu-24.04")
	waitTask(t, a, tasks.Succeeded)
	if got := fb.callsOf("install"); len(got) != 1 || got[0].target != "Ubuntu-24.04" {
		t.Fatalf("安装未接线: %+v", got)
	}
}

func TestSettingsSaveAndBilingualPersist(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{}}
	a, store := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1280, 1500)
	click(t, tt, "设置")
	// 开关点击即刻保存，无需再点保存按钮。
	if sw, ok := tt.AccessByRole(ui.RoleSwitch, a.t("Close window to tray")); ok {
		tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
		tt.Frame()
	} else {
		t.Fatal("缺少关闭到托盘开关")
	}
	a.SettingsPoll = "7"
	a.invalidate()
	tt.Frame()
	click(t, tt, a.t("Apply")+" "+a.t("Resource poll seconds"))
	got, e := store.Load()
	if e != nil {
		t.Fatal(e)
	}
	if got.PollSeconds != 7 || got.CloseToTray {
		t.Fatalf("设置未持久化: %+v", got)
	}
	a.SettingsPoll = "x"
	a.invalidate()
	tt.Frame()
	click(t, tt, a.t("Apply")+" "+a.t("Resource poll seconds"))
	if !tt.HasText("轮询秒数必须是整数") {
		t.Fatalf("非法设置未提示: %s", texts(tt))
	}
}

func TestDistroConfigConfirmForStoppedAndWrite(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped, Version: 2}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1280, 1200)
	click(t, tt, "Ubuntu")
	click(t, tt, "配置")
	click(t, tt, "发行版配置 (wsl.conf)")
	click(t, tt, "读取 wsl.conf")
	if a.Confirm == nil || a.Confirm.Kind != "readconf" {
		t.Fatal("停止发行版读取前缺少确认")
	}
	if len(fb.callsOf("readconf")) != 0 {
		t.Fatal("确认前已启动/读取")
	}
	click(t, tt, "确认")
	if len(fb.callsOf("readconf")) != 1 {
		t.Fatal("确认后未读取")
	}
	tt.Frame()
	if !strings.Contains(a.ConfText, "systemd") {
		t.Fatalf("配置未加载: %q", a.ConfText)
	}
	a.ConfText = "[interop]\nappendWindowsPath = false\n"
	tt.Frame()
	click(t, tt, "保存 wsl.conf")
	if a.Confirm == nil || a.Confirm.Kind != "writeconf" {
		t.Fatal("停止发行版写入前缺少确认")
	}
	click(t, tt, "确认")
	if len(fb.callsOf("writeconf")) != 1 {
		t.Fatal("写入未执行")
	}
	if !strings.Contains(a.ConfMsg, "不会自动关闭 WSL") {
		t.Fatalf("缺少重启提示: %q", a.ConfMsg)
	}
}

func TestActionsAddRunAndDelete(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2}}}
	a, _ := newTestApp(t, fb)
	tt := ui.NewTester(a.View, 1280, 1700)
	click(t, tt, "自定义动作")
	a.Selected = "Ubuntu"
	click(t, tt, "添加动作")
	a.ActionDraft = actions.Action{ID: "up", Name: "更新", Command: "sudo apt update", Scope: "all", RunInTerminal: true, RequiresSudo: true}
	a.invalidate()
	tt.Frame()
	click(t, tt, "保存动作")
	if len(a.Actions.List()) != 1 {
		t.Fatalf("动作未保存: %q", a.ActionErr)
	}
	click(t, tt, "运行 更新")
	if got := fb.callsOf("action:up"); len(got) != 1 {
		t.Fatalf("动作未执行: %+v", got)
	}
	click(t, tt, "删除 更新")
	click(t, tt, "确认删除")
	if len(a.Actions.List()) != 0 {
		t.Fatal("动作未删除")
	}
}

func TestQuitConfirmWhenBusy(t *testing.T) {
	fb := &fakeBackend{}
	a, _ := newTestApp(t, fb)
	quit := false
	a.OnQuitConfirmed = func() { quit = true }
	prompted := false
	a.OnQuitPrompt = func() { prompted = true }
	release := make(chan struct{})
	a.Tasks.Submit(context.Background(), "busy", "x", "长任务", func(context.Context, func(string)) error { <-release; return nil })
	a.RequestQuit()
	if a.Confirm == nil || a.Confirm.Kind != "quit" {
		t.Fatal("忙碌退出缺少确认")
	}
	if !prompted {
		t.Fatal("忙碌退出未把确认框带到前台")
	}
	if quit {
		t.Fatal("未确认就退出了")
	}
	a.Confirm = nil
	close(release)
	waitTask(t, a, tasks.Succeeded)
	a.RequestQuit()
	if !quit {
		t.Fatal("空闲时退出未执行")
	}
}

type blockImportBackend struct {
	*fakeBackend
	started chan struct{}
}

func (b *blockImportBackend) Import(ctx context.Context, name, dir, archive string) error {
	close(b.started)
	<-ctx.Done()
	return ctx.Err()
}

func TestCancelTaskFromUI(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped, Version: 2}}}
	bb := &blockImportBackend{fakeBackend: fb, started: make(chan struct{})}
	a, _ := newTestApp(t, fb)
	a.Backend = bb
	tt := ui.NewTester(a.View, 1280, 1100)
	a.Page = "backup"
	a.ImportName, a.ImportDir, a.ImportArchive = "New", "/tmp/new", "/tmp/rootfs.tar"
	a.invalidate()
	tt.Frame()
	click(t, tt, "导入 tar")
	select {
	case <-bb.started:
	case <-time.After(2 * time.Second):
		t.Fatal("任务未启动")
	}
	tt.Frame()
	click(t, tt, "取消任务 导入 tar New")
	tt.Frame()
	if a.Confirm == nil || a.Confirm.Kind != "taskcancel" {
		t.Fatal("缺少取消确认")
	}
	click(t, tt, "确认")
	waitTask(t, a, tasks.Canceled)
	tt.Frame()
	if !strings.Contains(texts(tt), "不代表回滚") {
		t.Fatalf("缺少取消语义提示: %s", texts(tt))
	}
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击 %q 失败: %v", label, err)
	}
}
