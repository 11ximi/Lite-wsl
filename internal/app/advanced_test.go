package app

import (
	"context"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/actions"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type advancedFake struct{ *fakeBackend }

func (f advancedFake) Capabilities(context.Context) (wsl.Capabilities, error) {
	return wsl.Capabilities{Move: true, Resize: true, Compact: true, DefaultUser: true, Convert: true}, nil
}
func (f advancedFake) Details(context.Context, wsl.Distro) (wsl.DetailInfo, error) {
	return wsl.DetailInfo{ID: "fake-guid", Path: "D:\\WSL\\Ubuntu", VHDKnown: true, VHDBytes: 4096, VHDCapacity: 8 << 30, VHDCapacityKnown: true, DiskUsage: wsl.DiskUsage{UsedBytes: 2 << 30, AvailableBytes: 6 << 30, TotalBytes: 8 << 30, Known: true}, WSLVersion: "WSL mock"}, nil
}
func (f advancedFake) SystemInfo(context.Context, wsl.Distro) (string, error) {
	return "NAME=Mock Linux", nil
}
func (f advancedFake) Manage(_ context.Context, d wsl.Distro, op, value string) error {
	f.record("manage:"+op, d.Name, value)
	return nil
}
func TestDiskAnalysisAndCompactWorkflow(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped, Version: 2}}}
	a, _ := newTestApp(t, fb)
	a.Backend = advancedFake{fb}
	a.Select("Ubuntu")
	a.DetailOpen = true
	a.DetailTab = 2
	tt := ui.NewTester(a.View, 1200, 840)
	tt.Frame()
	if !tt.HasText("Linux 已用 2.00 GiB / 8.00 GiB") || !tt.HasText("VHDX 文件 4 KiB") {
		t.Fatalf("磁盘分析信息缺失: %v", texts(tt))
	}
	click(t, tt, "一键压缩")
	if a.Confirm == nil || a.Confirm.Kind != "manage" || a.Confirm.Input != "compact" {
		t.Fatalf("压缩未进入确认: %+v", a.Confirm)
	}
	click(t, tt, "确认")
	waitTask(t, a, tasks.Succeeded)
	if got := fb.callsOf("manage:compact"); len(got) != 1 {
		t.Fatalf("compact calls=%+v", got)
	}
}

func TestManagementWorkflowAndFilePicker(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped, Version: 2}}}
	a, _ := newTestApp(t, fb)
	a.Backend = advancedFake{fb}
	a.Select("Ubuntu")
	a.DetailOpen = true
	tt := ui.NewTester(a.View, 1200, 840)
	a.DetailCaps.Resize = true
	a.DetailInfo.VHDKnown = true
	a.DetailInfo.VHDBytes = 4096
	a.invalidate()
	tt.Frame()
	click(t, tt, "管理")
	click(t, tt, "扩容…")
	tt.Frame()
	click(t, tt, "256GB")
	tt.Frame()
	click(t, tt, "确认")
	if a.Confirm == nil || len(fb.callsOf("manage:")) != 0 {
		t.Fatal("确认前执行了管理操作")
	}
	click(t, tt, "确认")
	waitTask(t, a, tasks.Succeeded)
	if got := fb.callsOf("manage:resize"); len(got) != 1 || got[0].detail != "256GB" {
		t.Fatalf("%+v", got)
	}
	a.Page = "backup"
	a.BackupTab = 0
	a.ImportName = "New"
	parent := t.TempDir()
	a.ChoosePath = func(kind string, apply func(string, error)) {
		if kind != "new-directory" {
			t.Errorf("kind=%s", kind)
		}
		apply(parent, nil)
	}
	a.invalidate()
	tt.Frame()
	click(t, tt, "选择父目录…")
	if a.ImportDir != filepath.Join(parent, "New") {
		t.Fatal(a.ImportDir)
	}
}
func TestActionEditAndScopeFiltering(t *testing.T) {
	a := previewApp(t)
	list := []actions.Action{{ID: "one", Name: "Ubuntu命令", Command: "true", Scope: "specific", Distros: []string{"Ubuntu"}}, {ID: "two", Name: "Debian命令", Command: "true", Scope: "specific", Distros: []string{"Debian"}}}
	if e := a.Actions.Save(list); e != nil {
		t.Fatal(e)
	}
	a.Select("Ubuntu")
	a.Page = "actions"
	tt := ui.NewTester(a.View, 1200, 1000)
	if tt.HasText("Debian命令") {
		t.Fatal("范围外动作仍显示")
	}
	click(t, tt, "编辑 Ubuntu命令")
	a.ActionDraft.Command = "printf changed"
	a.invalidate()
	tt.Frame()
	click(t, tt, "保存动作")
	if got := a.Actions.List(); len(got) != 2 || got[0].Command != "printf changed" {
		t.Fatalf("编辑未保存: %+v", got)
	}
	click(t, tt, "删除 Ubuntu命令")
	if a.Confirm == nil || a.Confirm.Kind != "actiondelete" {
		t.Fatal("删除动作未进入确认")
	}
	click(t, tt, "取消")
	if len(a.Actions.List()) != 2 {
		t.Fatal("取消后动作被删除")
	}
	click(t, tt, "删除 Ubuntu命令")
	click(t, tt, "确认删除")
	if got := a.Actions.List(); len(got) != 1 || got[0].ID != "two" {
		t.Fatalf("确认后未删除: %+v", got)
	}
}
func TestKeyboardListAndMenuEsc(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 1200, 840)
	click(t, tt, "Ubuntu")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.Selected != "Ubuntu-Work" {
		t.Fatalf("方向键未按状态分组选择下一行: %s", a.Selected)
	}
	a.DetailCaps.Resize = true
	a.DetailInfo.VHDKnown = true
	a.DetailInfo.VHDBytes = 4096
	a.invalidate()
	tt.Frame()
	click(t, tt, "管理")
	click(t, tt, "扩容…")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.ManageModalOp != "" {
		t.Fatal("Esc 未关闭管理参数弹窗")
	}
	if strings.Contains(texts(tt), "常用容量") {
		t.Fatal("Esc 后管理弹窗仍残留")
	}
}

func TestGlobalConfigConflictAndClearConfirmation(t *testing.T) {
	a := previewApp(t)
	path := filepath.Join(t.TempDir(), ".wslconfig")
	a.WSLConfigPath = path
	if e := os.WriteFile(path, []byte("[wsl2]\nmemory=4GB"), 0600); e != nil {
		t.Fatal(e)
	}
	a.LoadWSLConfig()
	a.WSLConfigText = ""
	a.SaveWSLConfig()
	if a.Confirm == nil || a.Confirm.Kind != "clearglobal" {
		t.Fatal("清空全局配置缺少确认")
	}
	a.Confirm = nil
	a.WSLConfigText = "[wsl2]\nmemory=8GB"
	os.WriteFile(path, []byte("# external\n[wsl2]\nmemory=16GB"), 0600)
	a.SaveWSLConfig()
	if !strings.Contains(a.WSLConfigErr, "外部修改") {
		t.Fatal(a.WSLConfigErr)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "16GB") {
		t.Fatal("覆盖了外部更改")
	}
}
