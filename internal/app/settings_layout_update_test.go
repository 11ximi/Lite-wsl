package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
	"lite-wsl/internal/wsl"
)

// TestSettingsSwitchesAlignRightWithoutDuplicateLabels 守护设置页布局与控件列：
// 开关不重复渲染可见标签文字，开关与按钮贴右对齐；常规页所有设置项平铺在同一卡片。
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
	if node, ok := tt.AccessByRole(ui.RoleButton, a.t("Check & upgrade")); !ok {
		t.Fatalf("缺少按钮 %q", a.t("Check & upgrade"))
	} else {
		rights = append(rights, node.Bounds.X+node.Bounds.W)
	}
	// 常规页新增开机自启与静默启动后版本检查行位于滚动区域下方：滚动到底部再校验其右对齐。
	tt.Scroll(ui.Point{X: 900, Y: 400}, 0, 600)
	tt.Frame()
	if node, ok := tt.AccessByRole(ui.RoleButton, a.t("Check for updates")); !ok {
		t.Fatalf("缺少按钮 %q", a.t("Check for updates"))
	} else if node.Bounds.W == 0 {
		t.Fatalf("滚动到底部后检查更新按钮仍未布局: %+v", node.Bounds)
	} else {
		rights = append(rights, node.Bounds.X+node.Bounds.W)
	}
	for i := 1; i < len(rights); i++ {
		if d := rights[i] - rights[0]; d < -1 || d > 1 {
			t.Fatalf("设置页右侧控件未右对齐: %v", rights)
		}
	}
	// 常规页所有设置项平铺在同一个卡片内：不再渲染「运行偏好 / 软件更新」分组标题，
	// 语言、偏好、升级 WSL 与软件更新按顺序排列。
	if tt.HasText(a.t("Workspace preferences")) || tt.HasText(a.t("Software updates")) {
		t.Fatalf("常规页不应再拆出分组标题: %s", texts(tt))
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
	order := []string{a.t("Language"), a.t("Close window to tray"), a.t("Upgrade WSL"), a.t("Automatic checks"), a.t("Check for updates")}
	last := -1
	for _, label := range order {
		p := pos(label)
		if p < 0 || p <= last {
			t.Fatalf("常规页设置项顺序或存在性异常: %q pos=%d prev=%d in %s", label, p, last, all)
		}
		last = p
	}
}

// TestUpdateDownloadShowsProgressAndSignalsRefresh 守护更新下载进度卡：
// 下载阶段显示阶段文字、百分比与进度条；进度回调只更新绑定信号即可刷新；
// 总长度未知时显示不确定进度；就绪阶段显示完成说明与重启按钮。
func TestUpdateDownloadShowsProgressAndSignalsRefresh(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Updates = &fakeUpdates{automatic: true}
	stage := a.t("%s / %s", "1.0 MiB", "4.0 MiB")
	a.Update = UpdateInfo{Available: true, Version: "0.4.2", Kind: "downloading", Stage: stage, Downloaded: 1 << 20, Total: 4 << 20}
	a.SettingsQuery = a.t("Software updates")
	a.OpenSettings()
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if !tt.HasText(stage) || !tt.HasText("25%") {
		t.Fatalf("下载进度描述或百分比缺失: %s", texts(tt))
	}
	// 下载中不再在下方重复一行「发现新版本 x」（标题栏入口按钮不计入文本节点）。
	countText := func(label string) int {
		n := 0
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleText && node.Name == label {
				n++
			}
		}
		return n
	}
	availableLabel := a.t("New version available") + " 0.4.2"
	if countText(availableLabel) != 0 {
		t.Fatalf("下载阶段不应重复显示发现新版本行: %d", countText(availableLabel))
	}
	bar, ok := tt.AccessByRole(ui.RoleProgress, a.t("Update download progress"))
	if !ok || bar.Bounds.W <= 0 {
		t.Fatal("缺少下载进度条")
	}
	// 进度条内联在版本检查行（与「检查更新」按钮同排），无需向下滚动。
	checkBtn, ok := tt.AccessByRole(ui.RoleButton, a.t("Check for updates"))
	if !ok {
		t.Fatal("缺少检查更新按钮")
	}
	if bar.Bounds.Y < checkBtn.Bounds.Y-8 || bar.Bounds.Y > checkBtn.Bounds.Y+checkBtn.Bounds.H+8 || bar.Bounds.X+bar.Bounds.W > checkBtn.Bounds.X+1 {
		t.Fatalf("下载进度未内联到版本检查行: bar=%+v check=%+v", bar.Bounds, checkBtn.Bounds)
	}
	next := a.t("%s / %s", "2.0 MiB", "4.0 MiB")
	a.updateProgressSignal().Set(0.5)
	a.updateStageSignal().Set(next)
	tt.Frame()
	if !tt.HasText("50%") || !tt.HasText(next) || tt.HasText(stage) {
		t.Fatalf("进度信号更新未刷新界面: %s", texts(tt))
	}
	a.Update = UpdateInfo{Available: true, Version: "0.4.2", Kind: "downloading", Stage: a.t("Downloading…")}
	a.invalidate()
	tt.Frame()
	if tt.HasText("50%") || tt.HasText("25%") {
		t.Fatalf("总长度未知时不应显示百分比: %s", texts(tt))
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, a.t("Update download progress")); !ok {
		t.Fatal("总长度未知时应保留不确定进度条")
	}
	a.Update = UpdateInfo{Available: true, Version: "0.4.2", Kind: "ready", Stage: a.t("Update installed; applies after restart.")}
	a.invalidate()
	tt.Frame()
	if !tt.HasText(a.t("Update installed; applies after restart.")) {
		t.Fatalf("就绪阶段缺少说明: %s", texts(tt))
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, a.t("Update download progress")); ok {
		t.Fatal("就绪阶段不应显示进度条")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.t("Restart & update")); !ok {
		t.Fatal("就绪阶段缺少重启并更新按钮")
	}
	if countText(availableLabel) != 0 {
		t.Fatalf("就绪阶段不应重复显示发现新版本行: %d", countText(availableLabel))
	}
	// 刚发现更新（未下载）时「发现新版本 x」只在版本检查行出现一次，下方仅保留操作按钮。
	a.Update = UpdateInfo{Available: true, Version: "0.4.2"}
	a.invalidate()
	tt.Frame()
	if countText(availableLabel) != 1 {
		t.Fatalf("发现新版本提示应只出现一次，实际 %d: %s", countText(availableLabel), texts(tt))
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.t("Download & install")); !ok {
		t.Fatal("发现新版本后缺少下载并安装按钮")
	}
}

// TestWSLConfigSwitchesMatchSettingsStyle 守护 .wslconfig 结构化表单的开关样式：
// 与设置页一致，开关不渲染重复可见标签，只显示轨道并统一贴右对齐。
func TestWSLConfigSwitchesMatchSettingsStyle(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Version: 2, Default: true}}}
	a, _ := newTestApp(t, fb)
	doc, err := config.Parse([]byte("[wsl2]\nnetworkingMode = mirrored\nlocalhostForwarding = true\ndnsTunneling = true\nfirewall = true\nautoProxy = true\n[experimental]\nautoMemoryReclaim = gradual\n"))
	if err != nil {
		t.Fatal(err)
	}
	a.WSLConfig = doc
	a.WSLConfigText = string(doc.Bytes())
	a.WSLConfigOriginal = a.WSLConfigText
	a.Page = "settings"
	a.SettingsTab = 1
	// 足够高的窗口让整页结构化表单都进入布局（未滚动区域不产生真实 bounds）。
	tt := ui.NewTesterWith(a.View, 1220, 1800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	var rights []float32
	count := 0
	for _, node := range tt.AccessAll() {
		if node.Role != ui.RoleSwitch || node.Name == "" || node.Bounds.W <= 0 {
			continue
		}
		count++
		if node.Bounds.W > 44 {
			t.Fatalf("配置表单开关仍带可见标签文字: %s %+v", node.Name, node.Bounds)
		}
		rights = append(rights, node.Bounds.X+node.Bounds.W)
	}
	if count < 4 {
		t.Fatalf("配置表单开关数量异常: %d", count)
	}
	for i := 1; i < len(rights); i++ {
		if d := rights[i] - rights[0]; d < -1 || d > 1 {
			t.Fatalf("配置表单开关未右对齐: %v", rights)
		}
	}
	// 网络模式下拉应与开关贴同一右缘。
	found := false
	for _, node := range tt.AccessAll() {
		if node.Name == a.t("Networking mode") && node.Bounds.W > 60 && node.Role != ui.RoleText {
			found = true
			if d := node.Bounds.X + node.Bounds.W - rights[0]; d < -1 || d > 1 {
				t.Fatalf("网络模式下拉与开关未对齐: combo=%+v switches=%v", node.Bounds, rights)
			}
		}
	}
	if !found {
		t.Fatal("未找到网络模式下拉控件")
	}
}
