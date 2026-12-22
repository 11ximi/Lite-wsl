package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

// TestSettingsSwitchesAlignRightWithoutDuplicateLabels 守护设置页控件列：
// 开关不再重复渲染与左侧标题相同的可见文字，所有开关与按钮贴右对齐；
// 升级 WSL 归入「运行偏好」卡片，位于「软件更新」之前。
func TestSettingsSwitchesAlignRightWithoutDuplicateLabels(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Updates = &fakeUpdates{automatic: true}
	a.OpenSettings()
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	var rights []float32
	for _, name := range []string{"关闭窗口时最小化到托盘", "桌面通知", "自动检查更新", "自动下载、安装并重启"} {
		node, ok := tt.AccessByRole(ui.RoleSwitch, name)
		if !ok {
			t.Fatalf("缺少开关 %q", name)
		}
		// 开关只渲染轨道（36 DIP）；带可见标签时会把重复文字一起撑宽。
		if node.Bounds.W > 44 {
			t.Fatalf("开关仍带可见标签文字: %s %+v", name, node.Bounds)
		}
		rights = append(rights, node.Bounds.X+node.Bounds.W)
	}
	for _, name := range []string{"检查并升级", "检查更新"} {
		node, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("缺少按钮 %q", name)
		}
		rights = append(rights, node.Bounds.X+node.Bounds.W)
	}
	for i := 1; i < len(rights); i++ {
		if d := rights[i] - rights[0]; d < -1 || d > 1 {
			t.Fatalf("设置页右侧控件未右对齐: %v", rights)
		}
	}
	all := texts(tt)
	pos := func(s string) int {
		for i := 0; i+len(s) <= len(all); i++ {
			if all[i:i+len(s)] == s {
				return i
			}
		}
		return -1
	}
	behavior, wsl, updates := pos(a.t("settings.behavior")), pos(a.t("wslUpdate.title")), pos(a.t("update.title"))
	if behavior < 0 || wsl <= behavior || updates <= wsl {
		t.Fatalf("升级 WSL 应归入运行偏好与软件更新之间: behavior=%d wsl=%d updates=%d", behavior, wsl, updates)
	}
}

// TestUpdateDownloadShowsProgressAndSignalsRefresh 守护更新下载进度卡：
// 下载阶段显示阶段文字、百分比与进度条；进度回调只更新绑定信号即可刷新；
// 总长度未知时显示不确定进度；就绪阶段显示完成说明与重启按钮。
func TestUpdateDownloadShowsProgressAndSignalsRefresh(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Updates = &fakeUpdates{automatic: true}
	stage := a.t("update.downloadingBytes", "1.0 MiB", "4.0 MiB")
	a.Update = UpdateInfo{Available: true, Version: "0.4.2", Kind: "downloading", Stage: stage, Downloaded: 1 << 20, Total: 4 << 20}
	a.SettingsQuery = a.t("update.title")
	a.OpenSettings()
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if !tt.HasText(stage) || !tt.HasText("25%") {
		t.Fatalf("下载进度描述或百分比缺失: %s", texts(tt))
	}
	bar, ok := tt.AccessByRole(ui.RoleProgress, a.t("update.progressLabel"))
	if !ok || bar.Bounds.W <= 0 {
		t.Fatal("缺少下载进度条")
	}
	next := a.t("update.downloadingBytes", "2.0 MiB", "4.0 MiB")
	a.updateProgressSignal().Set(0.5)
	a.updateStageSignal().Set(next)
	tt.Frame()
	if !tt.HasText("50%") || !tt.HasText(next) || tt.HasText(stage) {
		t.Fatalf("进度信号更新未刷新界面: %s", texts(tt))
	}
	a.Update = UpdateInfo{Available: true, Version: "0.4.2", Kind: "downloading", Stage: a.t("update.downloading")}
	a.invalidate()
	tt.Frame()
	if tt.HasText("50%") || tt.HasText("25%") {
		t.Fatalf("总长度未知时不应显示百分比: %s", texts(tt))
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, a.t("update.progressLabel")); !ok {
		t.Fatal("总长度未知时应保留不确定进度条")
	}
	a.Update = UpdateInfo{Available: true, Version: "0.4.2", Kind: "ready", Stage: a.t("update.ready")}
	a.invalidate()
	tt.Frame()
	if !tt.HasText(a.t("update.ready")) {
		t.Fatalf("就绪阶段缺少说明: %s", texts(tt))
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, a.t("update.progressLabel")); ok {
		t.Fatal("就绪阶段不应显示进度条")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.t("update.installRestart")); !ok {
		t.Fatal("就绪阶段缺少重启并更新按钮")
	}
}
