package app

import (
	"context"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/update"
	"lite-wsl/internal/wsl"
)

func TestTrayMenuReflectsDistrosAndActions(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "Ubuntu", State: wsl.Running, Default: true},
		{Name: "Debian", State: wsl.Stopped},
	}}
	a, _ := newTestApp(t, fb)
	shown, refreshed, quit := false, false, false
	menu := a.BuildTrayMenu(func() { shown = true }, func() { refreshed = true }, func() { quit = true })
	items := menu.Items()
	if len(items) == 0 || items[0].Label != a.t("tray.show") || items[1].Label != a.t("tray.terminal") {
		t.Fatalf("tray top-level items unexpected: %+v", items)
	}
	items[0].Click(items[0], nil)
	items[2].Click(items[2], nil)
	items[len(items)-1].Click(items[len(items)-1], nil)
	if !shown || !refreshed || !quit {
		t.Fatalf("show=%v refresh=%v quit=%v", shown, refreshed, quit)
	}
	// 选中为空时默认发行版用于顶部终端入口。
	items[1].Click(items[1], nil)
	if calls := fb.callsOf("launch:terminal"); len(calls) != 1 || calls[0].target != "Ubuntu" {
		t.Fatalf("default terminal launch: %+v", calls)
	}
	var group *mygo.MenuItem
	for _, item := range items {
		if item.Label == a.t("tray.distros") {
			group = item
			break
		}
	}
	if group == nil || len(group.Submenu) != 2 {
		t.Fatalf("missing distro submenu: %+v", group)
	}
	if group.Submenu[0].Label != "Ubuntu" || group.Submenu[1].Label != "Debian" {
		t.Fatalf("distro order changed: %+v", group.Submenu)
	}
	ubuntuOps := group.Submenu[0].Submenu
	if !hasMenuItem(ubuntuOps, a.t("tray.stopDistro")) || hasMenuItem(ubuntuOps, a.t("tray.startDistro")) {
		t.Fatalf("running distro actions wrong: %+v", ubuntuOps)
	}
	debianOps := group.Submenu[1].Submenu
	if !hasMenuItem(debianOps, a.t("tray.startDistro")) || hasMenuItem(debianOps, a.t("tray.stopDistro")) {
		t.Fatalf("stopped distro actions wrong: %+v", debianOps)
	}
	// Stop requires confirmation; start runs the lifecycle action.
	findMenuItem(ubuntuOps, a.t("tray.stopDistro")).Click(nil, nil)
	if a.Confirm == nil || a.Confirm.Kind != "stop" || a.Confirm.Distro.Name != "Ubuntu" {
		t.Fatalf("stop did not open confirmation: %+v", a.Confirm)
	}
	a.Confirm = nil
	findMenuItem(debianOps, a.t("tray.startDistro")).Click(nil, nil)
	if calls := fb.callsOf("lifecycle:start"); len(calls) != 1 || calls[0].target != "Debian" {
		t.Fatalf("start action not invoked: %+v", calls)
	}
	if !strings.Contains(a.trayToolTip(), "2") {
		t.Fatalf("tooltip missing running count: %q", a.trayToolTip())
	}
	// Empty list exposes a disabled placeholder instead of a dead submenu.
	a.Distros = nil
	menu = a.BuildTrayMenu(func() {}, func() {}, func() {})
	foundEmpty := false
	for _, item := range menu.Items() {
		if item.Label == a.t("tray.noDistros") && item.Disabled {
			foundEmpty = true
		}
	}
	if !foundEmpty {
		t.Fatal("empty distro placeholder missing")
	}
}

// 测试只用到 Label/Submenu/Click/Disabled，避免额外导入 mygo 类型别名。
func hasMenuItem(items []*mygo.MenuItem, label string) bool { return findMenuItem(items, label) != nil }

func findMenuItem(items []*mygo.MenuItem, label string) *mygo.MenuItem {
	for _, item := range items {
		if item.Label == label {
			return item
		}
	}
	return nil
}

func TestNotificationsRespectSettingAndDeduplicateUpdates(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	var got [][2]string
	a.Notify = func(title, body string) { got = append(got, [2]string{title, body}) }
	a.Tasks.OnComplete(tasks.Task{Kind: "export", State: tasks.Succeeded, Title: "导出 Ubuntu"})
	if len(got) != 0 {
		t.Fatalf("nil dispatch should not emit notification in tests: %+v", got)
	}
	a.Dispatch = func(f func()) { f() }
	a.Settings.Notifications = true
	a.Tasks.OnComplete(tasks.Task{Kind: "export", State: tasks.Succeeded, Title: "导出 Ubuntu"})
	a.Tasks.OnComplete(tasks.Task{Kind: "import", State: tasks.Failed, Title: "导入 Ubuntu", Err: "磁盘已满"})
	if len(got) != 2 || !strings.Contains(got[0][0], "任务完成") || !strings.Contains(got[1][1], "磁盘已满") {
		t.Fatalf("notifications wrong: %+v", got)
	}
	a.notifyUpdate(&update.Release{Version: "9.9.9"})
	a.notifyUpdate(&update.Release{Version: "9.9.9"})
	if len(got) != 3 || !strings.Contains(got[2][0], "9.9.9") {
		t.Fatalf("update notification wrong/not deduped: %+v", got)
	}
	a.Settings.Notifications = false
	a.Tasks.OnComplete(tasks.Task{Kind: "export", State: tasks.Succeeded, Title: "关闭通知"})
	if len(got) != 3 {
		t.Fatalf("notifications not disabled: %+v", got)
	}
	if !settings.Defaults().Notifications {
		t.Fatal("notifications should default on")
	}
}

func TestDiagnosticReportAndCopy(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "Ubuntu", State: wsl.Running, Default: true},
		{Name: "Debian", State: wsl.Stopped},
	}}
	a, _ := newTestApp(t, fb)
	a.DetailInfo.WSLVersion = "WSL 版本: 2.3.24.0\n内核版本: 6.6.87.2\nWindows 版本: 10.0.26100"
	a.WSLConfigPath = filepath.Join(t.TempDir(), ".wslconfig")
	a.WSLConfigText = "[wsl2]\nmemory = 8GB\n"
	a.WSLConfigErr = ""
	a.ConfLoaded = true
	a.Update = UpdateInfo{Available: true, Version: "0.4.0"}
	if _, err := a.Tasks.Submit(a.taskContext(), "failing-key", "import", "导入测试", func(ctx context.Context, stage func(string)) error {
		return errors.New("模拟失败")
	}); err != nil {
		t.Fatal(err)
	}
	waitTask(t, a, tasks.Failed)
	rows, report := a.diagnosticReport()
	if len(rows) == 0 || !strings.Contains(report, "2.3.24.0") || !strings.Contains(report, "6.6.87.2") || !strings.Contains(report, "10.0.26100") || !strings.Contains(report, "模拟失败") || !strings.Contains(report, "0.4.0") {
		t.Fatalf("report missing expected diagnostics:\n%s", report)
	}
	var copied string
	a.CopyText = func(text string) { copied = text }
	a.SettingsTab = 4
	a.OpenSettings()
	a.SettingsTab = 4
	tt := ui.NewTesterWith(a.View, 1220, 1000, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if !tt.HasText(a.t("diag.title")) {
		t.Fatal("diagnostics section not rendered")
	}
	click(t, tt, a.t("diag.copy"))
	if !strings.Contains(copied, "模拟失败") || a.Toast == "" {
		t.Fatalf("copy failed: %q toast=%q", copied, a.Toast)
	}
}

func TestWSLConfigTemplatePreviewApplyAndSave(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	path := filepath.Join(t.TempDir(), ".wslconfig")
	original := "\ufeff# keep me\r\n[wsl2]\r\nmemory = 2GB ; old comment\r\nunknownKey = keep\r\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a.WSLConfigPath = path
	a.LoadWSLConfig()
	if a.WSLConfigErr != "" || a.WSLConfigText != original {
		t.Fatalf("load failed: %q err=%q", a.WSLConfigText, a.WSLConfigErr)
	}
	a.PreviewWSLConfigTemplate("network")
	p := a.activeTemplatePreview()
	if p == nil || len(p.Changes) == 0 {
		t.Fatalf("template preview missing: %+v err=%q", p, a.WSLConfigErr)
	}
	if !strings.Contains(p.NewText, "# keep me\r\n") || !strings.Contains(p.NewText, "unknownKey = keep") ||
		!strings.Contains(p.NewText, "networkingMode = mirrored") || !strings.Contains(p.NewText, "memory = 2GB ; old comment") {
		t.Fatalf("preview did not preserve existing content:\n%s", p.NewText)
	}
	// Preview alone must not modify disk or the shared draft.
	if a.WSLConfigText != original || a.wslConfigDirty() {
		t.Fatal("preview changed draft state")
	}
	if b, _ := os.ReadFile(path); string(b) != original {
		t.Fatal("preview wrote config to disk")
	}
	a.ApplyWSLConfigTemplate()
	if a.WSLTemplatePreview != nil || a.WSLConfig == nil || !strings.Contains(a.WSLConfigText, "networkingMode = mirrored") {
		t.Fatalf("apply failed: err=%q text=%q", a.WSLConfigErr, a.WSLConfigText)
	}
	if !a.wslConfigDirty() {
		t.Fatal("applied template should mark config dirty")
	}
	if b, _ := os.ReadFile(path); string(b) != original {
		t.Fatal("apply wrote config to disk without save")
	}
	a.SaveWSLConfig()
	if a.WSLConfigErr != "" {
		t.Fatalf("save failed: %s", a.WSLConfigErr)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), "networkingMode = mirrored") || !strings.Contains(string(saved), "# keep me") || !strings.Contains(string(saved), "unknownKey = keep") {
		t.Fatalf("saved config lost content:\n%s", saved)
	}
	if !strings.HasPrefix(string(saved), "\ufeff") || !strings.Contains(string(saved), "\r\n") {
		t.Fatal("saved config lost BOM or CRLF style")
	}
	backups, _ := filepath.Glob(path + ".bak-*")
	if len(backups) == 0 {
		t.Fatal("save did not create backup")
	}
}

func TestWSLConfigTemplateHeadlessUI(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	path := filepath.Join(t.TempDir(), ".wslconfig")
	if err := os.WriteFile(path, []byte("[wsl2]\nmemory = 4GB\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.WSLConfigPath = path
	a.LoadWSLConfig()
	a.OpenSettings()
	a.SettingsTab = 1
	tt := ui.NewTesterWith(a.View, 1220, 1000, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if !tt.HasText(a.t("template.title")) {
		t.Fatal("template panel not rendered")
	}
	click(t, tt, a.t("template.network"))
	tt.Frame()
	if !tt.HasText(a.t("template.apply")) || !tt.HasText("networkingMode") {
		t.Fatal("template diff preview not rendered")
	}
	click(t, tt, a.t("template.apply"))
	tt.Frame()
	if a.activeTemplatePreview() != nil || !strings.Contains(a.WSLConfigText, "networkingMode = mirrored") {
		t.Fatal("template apply via UI failed")
	}
	if b, _ := os.ReadFile(path); strings.Contains(string(b), "mirrored") {
		t.Fatal("UI template apply wrote disk before save")
	}
}

func TestBackupHistoryAndArchiveVerification(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped}}, exportFile: true}
	a, _ := newTestApp(t, fb)
	archive := filepath.Join(t.TempDir(), "ubuntu-backup.tar")
	a.ExportPath = archive
	a.Select("Ubuntu")
	a.DoExport()
	waitTask(t, a, tasks.Succeeded)
	a.LoadBackupHistory()
	if len(a.BackupHistory) != 1 || a.BackupHistory[0].Path != archive || a.BackupHistory[0].Size == 0 {
		t.Fatalf("backup history not recorded: %+v err=%q", a.BackupHistory, a.BackupHistoryErr)
	}
	if sum := a.BackupHistory[0].SHA256; len(sum) != 64 {
		t.Fatalf("missing sha256: %+v", a.BackupHistory[0])
	}
	a.VerifyArchive(archive)
	if a.ArchiveVerifying || a.ArchiveVerifyErr != "" || !strings.Contains(a.ArchiveVerifyMsg, "校验通过") {
		t.Fatalf("verify ok failed: msg=%q err=%q", a.ArchiveVerifyMsg, a.ArchiveVerifyErr)
	}
	// Render history and trigger verification from its row.
	a.Page = "backup"
	a.BackupTab = 1
	a.ArchiveVerifyMsg = ""
	a.ArchiveVerifyErr = ""
	a.ArchiveVerifyPath = ""
	tt := ui.NewTesterWith(a.View, 1100, 1000, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()
	if !tt.HasText(a.t("backup.historyTitle")) || !tt.HasText("ubuntu-backup.tar") {
		t.Fatal("backup history UI not rendered")
	}
	var verify *ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == a.t("backup.verifyArchive") && node.Bounds.W > 0 {
			n := node
			verify = &n
		}
	}
	if verify == nil {
		t.Fatal("history verify button missing")
	}
	tt.ClickAt(verify.Bounds.X+verify.Bounds.W/2, verify.Bounds.Y+verify.Bounds.H/2)
	tt.Frame()
	if !strings.Contains(a.ArchiveVerifyMsg, "校验通过") {
		t.Fatalf("UI verify failed: %q / %q", a.ArchiveVerifyMsg, a.ArchiveVerifyErr)
	}
	// Tampering with the file must be detected on the next verification.
	if err := os.WriteFile(archive, []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	a.VerifyArchive(archive)
	if a.ArchiveVerifyErr == "" || !strings.Contains(a.ArchiveVerifyErr, "不匹配") {
		t.Fatalf("tamper not detected: msg=%q err=%q", a.ArchiveVerifyMsg, a.ArchiveVerifyErr)
	}
	// Importing a tampered archive that has a manifest entry is refused before Backend.Import.
	a.ImportName = "Tampered"
	a.ImportDir = filepath.Join(t.TempDir(), "Tampered")
	a.ImportArchive = archive
	a.DoImport()
	waitTask(t, a, tasks.Failed)
	if calls := fb.callsOf("import"); len(calls) != 0 {
		t.Fatalf("tampered archive reached backend: %+v", calls)
	}
	a.VerifyArchive("")
	if a.ArchiveVerifyErr == "" {
		t.Fatal("empty path should show error")
	}
}

func TestExtensionPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set LITE_WSL_PREVIEW_DIR to export previews")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	render := func(name string, a *App, dark bool, w, h int) {
		tt := ui.NewTesterWith(a.View, w, h, ui.TesterOptions{Dark: dark})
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
		// Diagnostics page.
		fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running, Default: true}, {Name: "Debian", State: wsl.Stopped}}}
		a, _ := newTestApp(t, fb)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		a.Select("Ubuntu")
		a.DetailInfo.WSLVersion = "WSL 版本: 2.3.24.0\n内核版本: 6.6.87.2\nWindows 版本: 10.0.26100"
		a.WSLConfigPath = filepath.Join(t.TempDir(), ".wslconfig")
		a.WSLConfigText = "[wsl2]\nmemory = 8GB\n"
		a.ConfLoaded = true
		a.Update = UpdateInfo{Available: true, Version: "0.4.0"}
		a.OpenSettings()
		a.SettingsTab = 4
		render("diagnostics-"+suffix, a, dark, 1220, 900)

		// Template preview in WSL config settings.
		a, _ = newTestApp(t, fb)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		cfg := filepath.Join(t.TempDir(), ".wslconfig")
		if err := os.WriteFile(cfg, []byte("# personal settings\n[wsl2]\nmemory = 4GB\n"), 0600); err != nil {
			t.Fatal(err)
		}
		a.WSLConfigPath = cfg
		a.LoadWSLConfig()
		a.PreviewWSLConfigTemplate("network")
		a.OpenSettings()
		a.SettingsTab = 1
		render("settings-templates-"+suffix, a, dark, 1220, 1000)

		// Backup history with a manifest entry.
		fb2 := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped}}, exportFile: true}
		a, _ = newTestApp(t, fb2)
		a.SetThemeID(map[bool]string{false: "light", true: "one-dark-pro"}[dark])
		archive := filepath.Join(t.TempDir(), "ubuntu-backup.tar")
		a.ExportPath = archive
		a.Select("Ubuntu")
		a.DoExport()
		waitTask(t, a, tasks.Succeeded)
		a.LoadBackupHistory()
		a.Page = "backup"
		a.BackupTab = 1
		render("backup-history-"+suffix, a, dark, 1220, 900)
	}
}
