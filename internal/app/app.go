package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/backups"
	"lite-wsl/internal/config"
	"lite-wsl/internal/i18n"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

func New(b Backend, store *settings.Store, acts *actions.Service, tm *tasks.Manager) *App {
	a := &App{Backend: b, Store: store, Actions: acts, Tasks: tm, Page: "distros", ListIndex: -1, Resources: map[string]wsl.Resources{}, DistroConf: map[string]string{}}
	// 默认停在发行版工作台的资源页，第一轮轮询就需要资源采样。
	a.samplingResources.Store(true)
	a.Settings = settings.Defaults()
	if store != nil {
		v, e := store.Load()
		a.Settings = v
		if e != nil {
			a.Toast = e.Error()
		}
	}
	a.applySettingsFields()
	if store != nil {
		a.BackupStore = backups.NewStore(filepath.Join(filepath.Dir(store.Path), "backups.json"))
		a.LoadBackupHistory()
	}
	if tm != nil {
		tm.OnChange = func() { a.invalidate() }
		tm.OnComplete = func(task tasks.Task) {
			if a.Dispatch != nil {
				a.Dispatch(func() {
					if task.Kind == "manage" && task.State == tasks.Succeeded {
						a.LoadDetails()
					}
					if task.Kind == "export" && task.State == tasks.Succeeded {
						a.LoadBackupHistory()
					}
					a.notifyTask(task)
				})
			}
			if a.RequestRefresh != nil {
				a.RequestRefresh()
			}
		}
	}
	return a
}

func (a *App) applySettingsFields() {
	a.Settings.Theme = theme.Normalize(a.Settings.Theme)
	a.Lang, a.ThemeSetting = a.Settings.Language, a.Settings.Theme
	if a.Lang == "en" {
		a.LangIdx = 1
	} else {
		a.LangIdx = 0
	}
	a.ThemeIdx = themeIndex(a.ThemeSetting)
	a.SettingsPoll = strconv.Itoa(a.Settings.PollSeconds)
	a.AccentDraft = a.Settings.AccentColor
	a.FontDraft = a.Settings.FontFamily
}

func (a *App) t(text string, args ...any) string { return i18n.TFor(a.Lang, text, args...) }
func (a *App) tc(text, ctx string, args ...any) string {
	return i18n.TCFor(a.Lang, text, ctx, args...)
}
func (a *App) revisionSignal() *ui.Signal[uint64] {
	if a.revision == nil {
		a.revision = ui.NewSignal[uint64](0)
	}
	return a.revision
}

// NotifyChanged lets the window host (package main) request a UI refresh.
func (a *App) NotifyChanged() { a.invalidate() }

func (a *App) setPost(fn func(func())) {
	a.postMu.Lock()
	a.Post = fn
	a.postMu.Unlock()
}

func (a *App) getPost() func(func()) {
	a.postMu.RLock()
	fn := a.Post
	a.postMu.RUnlock()
	return fn
}

func (a *App) invalidate() {
	apply := func() {
		a.revisionSignal().Update(func(v uint64) uint64 { return v + 1 })
		if a.Invalidate != nil {
			a.invalidateNow()
		}
	}
	// Native UI signals live on the window's main thread. A real window
	// dispatches invalidations there; testers use Context.Post to reach the next frame.
	if a.Dispatch != nil {
		a.Dispatch(apply)
		return
	}
	if post := a.getPost(); post != nil {
		post(apply)
		return
	}
	// A detached task has no view to wake; its state is visible on the next
	// mount. Writing the reactive graph from that goroutine is unsafe.
}
func (a *App) invalidateNow() { a.Invalidate() }

// async 在真实应用中把工作放到 goroutine，并在主线程应用结果；测试同步执行。
func async[T any](a *App, work func(context.Context) (T, error), apply func(T, error)) {
	if a.Dispatch == nil {
		v, e := work(a.taskContext())
		apply(v, e)
		return
	}
	go func() {
		v, e := work(a.taskContext())
		a.Dispatch(func() { apply(v, e); a.invalidate() })
	}()
}

func (a *App) Refresh() {
	if a.RequestRefresh != nil {
		a.RequestRefresh()
		return
	}
	async(a, a.Backend.List, func(ds []wsl.Distro, e error) {
		if e != nil {
			a.ListErr = e.Error()
			a.Distros = nil
			a.Selected = ""
			return
		}
		a.ListErr = ""
		a.Distros = ds
		if a.Selected != "" {
			found := false
			for _, d := range ds {
				if d.Name == a.Selected {
					found = true
				}
			}
			if !found {
				a.Selected = ""
			}
		}
	})
}

func (a *App) RefreshOnline() {
	async(a, a.Backend.Online, func(list []wsl.Online, e error) {
		if e != nil {
			a.OnlineErr = e.Error()
			a.Online = nil
			return
		}
		a.OnlineErr = ""
		a.Online = list
	})
}

func (a *App) Select(name string) {
	if a.Selected == name {
		return
	}
	a.ResourceModal = ""
	a.Selected = name
	a.ConfTarget = name
	a.ConfLoaded = false
	a.ConfBusy = false
	a.ConfGeneration++
	a.ConfOriginal = ""
	a.ConfIdentity = ""
	a.ConfText = ""
	a.ConfMsg = ""
	a.ConfErr = ""
	a.LoadDetails()
	if a.Page == "distros" && a.DetailTab == 1 && a.ConfigSubTab == 1 {
		if d, ok := a.SelectedDistro(); ok {
			a.EnsureDistroConfigLoaded(d)
		}
	}
}

func (a *App) SelectedDistro() (wsl.Distro, bool) {
	for _, d := range a.Distros {
		if d.Name == a.Selected {
			return d, true
		}
	}
	return wsl.Distro{}, false
}

func (a *App) AskLifecycle(op string, d wsl.Distro) {
	switch op {
	case "stop":
		a.Confirm = &Confirm{Kind: "stop", Distro: d}
		a.invalidate()
	case "restart":
		a.Confirm = &Confirm{Kind: "restart", Distro: d}
		a.invalidate()
	case "shutdown":
		a.Confirm = &Confirm{Kind: "shutdown"}
		a.invalidate()
	case "unregister":
		a.Confirm = &Confirm{Kind: "unregister", Distro: d}
		a.invalidate()
	default:
		a.runLifecycle(op, d)
	}
}

func (a *App) runLifecycle(op string, d wsl.Distro) {
	// 注销可能删除整个文件系统，属于长任务：进入任务系统以获得活动记录与退出保护。
	if op == "unregister" {
		if _, e := a.Tasks.Submit(a.taskContext(), "unregister:"+identity(d), "unregister", a.t("Unregister")+" "+d.Name, func(ctx context.Context, stage func(string)) error {
			stage("注销发行版")
			return a.Backend.Lifecycle(ctx, op, d)
		}); e != nil {
			a.Toast = e.Error()
		}
		a.invalidate()
		return
	}
	async(a, func(ctx context.Context) (bool, error) { return true, a.Backend.Lifecycle(ctx, op, d) }, func(_ bool, e error) {
		if e != nil {
			a.Toast = e.Error()
			return
		}
		a.Toast = ""
		a.Refresh()
	})
}

func (a *App) ConfirmRun() {
	c := a.Confirm
	if c == nil {
		return
	}
	if c.Kind == "unregister" && strings.TrimSpace(c.Input) != c.Distro.Name {
		c.Err = a.t("Name does not match; nothing was unregistered")
		return
	}
	if c.Kind == "restartwsl" && a.Tasks != nil && a.Tasks.BusyAny() {
		c.Err = a.t("A task is still running. Wait for it to finish or cancel it before restarting WSL.")
		return
	}
	a.Confirm = nil
	switch c.Kind {
	case "stop", "restart":
		a.runLifecycle(c.Kind, c.Distro)
	case "shutdown":
		a.runLifecycle("shutdown", wsl.Distro{})
	case "restartwsl":
		a.restartWSL()
	case "unregister":
		a.runLifecycle("unregister", c.Distro)
	case "actiondelete":
		a.DeleteAction(c.Input)
		if a.EditingActionID == c.Input {
			a.ActionEditorOpen = false
			a.EditingActionID = ""
		}
	case "readconf":
		a.doReadConf(c.Distro)
	case "writeconf", "clearconf":
		a.writeConfVersion(c.Distro, c.Text, c.Original, c.Identity)
	case "action":
		a.runActionConfirmed(c)
	case "clearglobal":
		if c.Input == a.WSLConfigPath && c.Original == a.WSLConfigOriginal {
			a.WSLConfigText = ""
			a.clearWSLConfigDrafts()
			a.WSLConfigErr = ""
			if doc, e := config.Parse(nil); e == nil {
				a.WSLConfig = doc
			}
			a.saveWSLConfig(true)
		} else {
			a.WSLConfigErr = "配置目标已变化，请重新读取"
		}
	case "discardwslconfig":
		if c.Input != "" {
			a.WSLConfigPath = c.Input
			a.WSLConfig = nil
		}
		a.LoadWSLConfig()
	case "reloadwslconfig":
		a.LoadWSLConfig()
	case "manage":
		a.runManagement(c.Distro, c.Input, c.Text)
	case "taskcancel":
		if e := a.Tasks.Cancel(c.Input); e != nil {
			a.Toast = e.Error()
		} else {
			a.Toast = a.t("Cancel only stops the UI wait; it does not roll back or stop the WSL job.")
		}
	case "quit":
		if a.OnQuitConfirmed != nil {
			a.OnQuitConfirmed()
		}
	}
}

func (a *App) Launch(kind string, d wsl.Distro, cmd string) {
	async(a, func(ctx context.Context) (bool, error) { return true, a.Backend.Launch(ctx, kind, d, cmd) }, func(_ bool, e error) {
		if e != nil {
			a.Toast = e.Error()
		}
	})
}

func creationKey(name string) string { return "create:" + strings.ToLower(strings.TrimSpace(name)) }

// UpdateWSL 在任务系统中执行 wsl --update，失败原文由任务记录展示，不自动终止发行版。
func (a *App) UpdateWSL() {
	if a.Tasks == nil {
		return
	}
	if _, e := a.Tasks.Submit(a.taskContext(), "wsl-update", "wsl-update", a.t("Upgrade WSL"), func(ctx context.Context, stage func(string)) error {
		stage(a.t("Upgrading WSL…"))
		return a.Backend.UpdateWSL(ctx)
	}); e != nil {
		a.Toast = e.Error()
	}
	a.invalidate()
}

func (a *App) Install(name string) {
	if _, e := a.Tasks.Submit(a.taskContext(), creationKey(name), "install", a.t("Install")+" "+name, func(ctx context.Context, stage func(string)) error {
		stage("下载并安装")
		return a.Backend.Install(ctx, name)
	}); e != nil {
		a.Toast = e.Error()
	}
	a.invalidate()
}

func (a *App) DoImport() {
	name, dir, archive := strings.TrimSpace(a.ImportName), strings.TrimSpace(a.ImportDir), strings.TrimSpace(a.ImportArchive)
	a.BackupMsg, a.BackupErr = "", ""
	if name == "" || dir == "" || archive == "" {
		a.BackupErr = a.t("Fill in name, directory and archive")
		return
	}
	history := append([]backups.Entry(nil), a.BackupHistory...)
	manifest, hasManifest := backups.FindByPath(history, archive)
	stageImport := a.t("Verify and import")
	stageVerify := a.t("Verifying archive…")
	verifyFailed := a.t("Archive verification failed: %s")
	mismatch := a.t("Checksum mismatch: manifest %s / %s, file %s / %s", formatBytesIEC(uint64(max(manifest.Size, 0))), shortHash(manifest.SHA256), "{size}", "{hash}")
	if _, e := a.Tasks.Submit(a.taskContext(), creationKey(name), "import", a.t("Import tar")+" "+name, func(ctx context.Context, stage func(string)) error {
		stage(stageImport)
		if hasManifest {
			stage(stageVerify)
			sum, size, err := backups.HashFile(archive)
			if err != nil {
				return fmt.Errorf("%s: %w", verifyFailed, err)
			}
			if size != manifest.Size || !strings.EqualFold(sum, manifest.SHA256) {
				return errors.New(strings.ReplaceAll(strings.ReplaceAll(mismatch, "{size}", formatBytesIEC(uint64(max(size, 0)))), "{hash}", shortHash(sum)))
			}
		}
		return a.Backend.Import(ctx, name, dir, archive)
	}); e != nil {
		a.BackupErr = e.Error()
	}
	a.invalidate()
}

func (a *App) DoExport() {
	d, ok := a.backupDistro()
	if !ok || strings.TrimSpace(a.ExportPath) == "" {
		a.BackupErr = a.t("Select a distribution and an absolute archive path")
		return
	}
	path := strings.TrimSpace(a.ExportPath)
	a.BackupMsg, a.BackupErr = "", ""
	store := a.BackupStore
	stageExport := a.t("Exporting to tar")
	stageHash := a.t("Hashing archive")
	manifestFailed := a.t("Export finished, but recording its manifest failed")
	if _, e := a.Tasks.Submit(a.taskContext(), "export:"+d.Name, "export", a.t("Export tar")+" "+d.Name, func(ctx context.Context, stage func(string)) error {
		stage(stageExport)
		if err := a.Backend.Export(ctx, d, path); err != nil {
			return err
		}
		if store == nil {
			return nil
		}
		stage(stageHash)
		entry, err := backups.Describe(path, d.Name, d.ID)
		if err != nil {
			return fmt.Errorf("%s: %w", manifestFailed, err)
		}
		if err := store.Add(entry); err != nil {
			return fmt.Errorf("%s: %w", manifestFailed, err)
		}
		return nil
	}); e != nil {
		a.BackupErr = e.Error()
	}
	a.invalidate()
}

func (a *App) DoClone() {
	d, ok := a.backupDistro()
	if !ok || strings.TrimSpace(a.CloneName) == "" || strings.TrimSpace(a.CloneDir) == "" {
		a.BackupErr = a.t("Select a distribution, a new name and a directory")
		return
	}
	name, dir := strings.TrimSpace(a.CloneName), strings.TrimSpace(a.CloneDir)
	a.BackupMsg, a.BackupErr = "", ""
	if _, e := a.Tasks.Submit(a.taskContext(), creationKey(name), "clone", a.t("Clone")+" "+d.Name, func(ctx context.Context, stage func(string)) error {
		stage("导出临时 tar")
		return a.Backend.Clone(ctx, d, name, dir)
	}); e != nil {
		a.BackupErr = e.Error()
	}
	a.invalidate()
}

// EnsureDistroConfigLoaded 在运行中的发行版配置页自动读取 /etc/wsl.conf；绝不隐式启动停止态。
func (a *App) EnsureDistroConfigLoaded(d wsl.Distro) {
	if d.State != wsl.Running || a.ConfBusy {
		return
	}
	if a.ConfLoaded && a.ConfIdentity == identity(d) {
		return
	}
	a.doReadConf(d)
}

func (a *App) ReadConf() {
	d, ok := a.SelectedDistro()
	if !ok {
		a.ConfErr = "请先选择发行版"
		return
	}
	a.ConfErr, a.ConfMsg = "", ""
	if d.State != wsl.Running {
		a.Confirm = &Confirm{Kind: "readconf", Distro: d}
		a.invalidate()
		return
	}
	a.doReadConf(d)
}

func (a *App) doReadConf(d wsl.Distro) {
	a.clearDistroConfigDrafts()
	a.ConfGeneration++
	gen := a.ConfGeneration
	a.ConfBusy = true
	a.ConfLoaded = false
	async(a, func(ctx context.Context) (string, error) { return a.Backend.ReadDistroConfig(ctx, d) }, func(text string, e error) {
		current, ok := a.SelectedDistro()
		if gen != a.ConfGeneration || !ok || identity(current) != identity(d) {
			return
		}
		a.ConfBusy = false
		if e != nil {
			a.ConfErr = e.Error()
			return
		}
		if _, e = config.Parse([]byte(text)); e != nil {
			a.ConfErr = e.Error()
			return
		}
		a.ConfTarget = d.Name
		a.ConfText = text
		a.ConfOriginal = text
		a.ConfIdentity = identity(d)
		a.ConfLoaded = true
		a.ConfErr = ""
	})
}
func (a *App) WriteConf() {
	d, ok := a.SelectedDistro()
	if !ok || !a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(d) {
		a.ConfErr = "请先成功读取当前发行版的配置"
		return
	}
	if a.ConfErr != "" {
		return
	}
	if _, e := config.Parse([]byte(a.ConfText)); e != nil {
		a.ConfErr = e.Error()
		return
	}
	if strings.TrimSpace(a.ConfText) == "" {
		a.Confirm = &Confirm{Kind: "clearconf", Distro: d, Text: a.ConfText, Original: a.ConfOriginal, Identity: a.ConfIdentity}
		a.invalidate()
		return
	}
	if d.State != wsl.Running {
		a.Confirm = &Confirm{Kind: "writeconf", Distro: d, Text: a.ConfText, Original: a.ConfOriginal, Identity: a.ConfIdentity}
		a.invalidate()
		return
	}
	a.doWriteConf(d)
}
func (a *App) doWriteConf(d wsl.Distro) {
	a.writeConfVersion(d, a.ConfText, a.ConfOriginal, a.ConfIdentity)
}
func (a *App) writeConfVersion(d wsl.Distro, text, original, id string) {
	if !a.ConfLoaded || identity(d) != id {
		a.ConfErr = "配置目标已变化，请重新读取"
		return
	}
	a.ConfBusy = true
	gen := a.ConfGeneration
	async(a, func(ctx context.Context) (string, error) {
		current, e := a.Backend.ReadDistroConfig(ctx, d)
		if e != nil {
			return "", e
		}
		if current != original {
			return "", fmt.Errorf("配置已被外部修改，请重新读取后合并")
		}
		if checked, ok := a.Backend.(interface {
			WriteDistroConfigChecked(context.Context, wsl.Distro, string, string) (string, error)
		}); ok {
			return checked.WriteDistroConfigChecked(ctx, d, text, original)
		}
		return a.Backend.WriteDistroConfig(ctx, d, text)
	}, func(backup string, e error) {
		if gen != a.ConfGeneration {
			return
		}
		a.ConfBusy = false
		if e != nil {
			a.ConfLoaded = false
			a.ConfErr = e.Error()
			return
		}
		a.ConfOriginal = text
		a.ConfMsg = a.t("Saved. Configuration usually applies after wsl --shutdown and a restart; this app does not shut down WSL automatically.") + " " + a.t("Backup: %s", backup)
		a.ConfErr = ""
	})
}

// persistSettings 立即把当前常规设置写入磁盘并通知运行期回调（用于所有点击即生效的设置项）。
func (a *App) persistSettings(applyStartup bool) error {
	a.Settings.Language = a.Lang
	if a.Updates != nil {
		a.Settings.AutoCheckUpdates = a.autoUpdateEnabled()
		a.Settings.AutoInstallUpdates = a.autoInstallEnabled()
	}
	if e := a.Settings.Validate(); e != nil {
		a.SettingsErr = e.Error()
		return e
	}
	if applyStartup && a.StartupApply != nil {
		if e := a.StartupApply(a.Settings.LaunchAtStartup, a.Settings.StartMinimized); e != nil {
			a.SettingsErr = e.Error()
			return e
		}
	}
	if a.Store != nil {
		if e := a.Store.Save(a.Settings); e != nil {
			a.SettingsErr = e.Error()
			return e
		}
	}
	a.SettingsErr = ""
	a.SettingsMsg = a.t("Settings saved")
	a.ApplyTheme()
	if a.RuntimeApply != nil {
		a.RuntimeApply(a.Settings)
	}
	return nil
}

// applyStartupSetting 立即把开机自启与静默启动写入系统并持久化；写入失败时回滚内存值。
func (a *App) applyStartupSetting(enabled, silent bool) error {
	if !enabled {
		silent = false
	}
	prevEnabled, prevSilent := a.Settings.LaunchAtStartup, a.Settings.StartMinimized
	a.Settings.LaunchAtStartup = enabled
	a.Settings.StartMinimized = silent
	if err := a.persistSettings(true); err != nil {
		a.Settings.LaunchAtStartup = prevEnabled
		a.Settings.StartMinimized = prevSilent
		return err
	}
	return nil
}

func (a *App) SaveSettings() {
	n, e := strconv.Atoi(strings.TrimSpace(a.SettingsPoll))
	if e != nil {
		a.SettingsErr = a.t("Poll seconds must be an integer")
		return
	}
	prevPoll := a.Settings.PollSeconds
	a.Settings.PollSeconds = n
	if err := a.persistSettings(true); err != nil {
		a.Settings.PollSeconds = prevPoll
	}
}

// wslConfigDirty 判断 .wslconfig 在图形表单或直接文本中是否存在未保存改动。
func (a *App) wslConfigDirty() bool {
	if a.WSLConfig == nil {
		return false
	}
	if a.WSLConfigText != a.WSLConfigOriginal {
		return true
	}
	return a.hasPendingWSLConfigDraft()
}

// syncWSLConfigDoc 将当前 WSLConfigText 解析回共享的 config.Document；
// 超过 1 MiB 或含 NUL 时保留原文与错误提示，不静默丢弃草稿。
func (a *App) syncWSLConfigDoc() bool {
	if len(a.WSLConfigText) > config.MaxConfigBytes {
		a.WSLConfigErr = "配置超过 1 MiB，拒绝保存"
		return false
	}
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		a.WSLConfigErr = e.Error()
		return false
	}
	a.WSLConfig = doc
	a.WSLConfigErr = ""
	return true
}

// OpenWSLConfigEditor 先提交尚未失焦的合法表单草稿，再平滑展开 .wslconfig 原始文本编辑层。
// 若表单中存在非法草稿，保持当前错误提示并拒绝切换，避免静默覆盖。
func (a *App) OpenWSLConfigEditor() {
	if a.WSLConfig == nil && a.WSLConfigPath != "" {
		a.LoadWSLConfig()
	}
	if !a.flushWSLConfigDrafts() {
		return
	}
	a.WSLConfigEditorOpen = true
	a.WSLConfigCaretTop = true
	a.FocusWSLConfigEditor = true
	a.SidebarHoverOpen = false
}

// CloseWSLConfigEditor 收起原始文本编辑层并保留所有未保存草稿供图形表单继续使用。
func (a *App) CloseWSLConfigEditor() {
	if a.WSLConfig != nil {
		if a.syncWSLConfigDoc() {
			a.clearWSLConfigDrafts()
		}
	}
	a.WSLConfigEditorOpen = false
}

// RequestReloadWSLConfig 在存在未保存改动时先提示确认，再重新读取 .wslconfig。
func (a *App) RequestReloadWSLConfig() {
	if a.wslConfigDirty() {
		a.Confirm = &Confirm{Kind: "reloadwslconfig"}
		a.invalidate()
		return
	}
	a.LoadWSLConfig()
}

// RequestSwitchWSLConfigPath 在切换目标 .wslconfig 文件前检查未保存改动。
func (a *App) RequestSwitchWSLConfigPath(path string) {
	if path == "" || path == a.WSLConfigPath {
		return
	}
	if a.wslConfigDirty() {
		a.Confirm = &Confirm{Kind: "discardwslconfig", Input: path}
		a.invalidate()
		return
	}
	a.WSLConfigPath = path
	a.WSLConfig = nil
	a.LoadWSLConfig()
}

// RequestClearWSLConfig 触发清空 .wslconfig 的确认弹窗。
func (a *App) RequestClearWSLConfig() {
	if a.WSLConfig == nil {
		return
	}
	a.Confirm = &Confirm{Kind: "clearglobal", Input: a.WSLConfigPath, Original: a.WSLConfigOriginal}
	a.invalidate()
}

func (a *App) SaveWSLConfig() { a.saveWSLConfig(false) }
func (a *App) saveWSLConfig(allowClear bool) {
	if !allowClear && !a.flushWSLConfigDrafts() {
		return
	}
	if a.WSLConfigErr != "" {
		return
	}
	if !allowClear && strings.TrimSpace(a.WSLConfigText) == "" && strings.TrimSpace(a.WSLConfigOriginal) != "" {
		a.Confirm = &Confirm{Kind: "clearglobal", Input: a.WSLConfigPath, Original: a.WSLConfigOriginal}
		a.invalidate()
		return
	}
	if a.WSLConfig == nil {
		a.WSLConfigErr = "尚未加载 .wslconfig"
		return
	}
	if len(a.WSLConfigText) > config.MaxConfigBytes {
		a.WSLConfigErr = "配置超过 1 MiB，拒绝保存"
		return
	}
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		a.WSLConfigErr = e.Error()
		return
	}
	path := a.WSLConfigPath
	if path == "" {
		a.WSLConfigErr = "配置路径为空"
		return
	}
	text := string(doc.Bytes())
	original, existed := a.WSLConfigOriginal, a.WSLConfigExists
	async(a, func(context.Context) (string, error) {
		return config.SaveFileChecked(path, doc, []byte(original), existed)
	}, func(backup string, e error) {
		if e != nil {
			a.WSLConfigErr = e.Error()
			return
		}
		if a.WSLConfigPath != path {
			return
		}
		a.WSLConfig = doc
		a.WSLConfigText = text
		a.WSLConfigOriginal = text
		a.WSLConfigExists = true
		a.clearWSLConfigDrafts()
		a.WSLConfigErr = ""
		a.WSLConfigMsg = a.t("Saved. Configuration usually applies after wsl --shutdown and a restart; this app does not shut down WSL automatically.")
		if backup != "" {
			a.WSLConfigMsg += " · " + a.t("Backup: %s", backup)
		}
	})
}

func (a *App) LoadWSLConfig() {
	if a.WSLConfigPath == "" {
		a.WSLConfigErr = "配置路径为空"
		return
	}
	a.clearWSLConfigDrafts()
	path := a.WSLConfigPath
	type loaded struct {
		doc    *config.Document
		exists bool
	}
	async(a, func(context.Context) (loaded, error) {
		doc, exists, e := config.LoadFile(path)
		return loaded{doc, exists}, e
	}, func(v loaded, e error) {
		if a.WSLConfigPath != path {
			return
		}
		if e != nil {
			a.WSLConfigErr = e.Error()
			return
		}
		a.WSLConfig = v.doc
		a.WSLConfigText = string(v.doc.Bytes())
		a.WSLConfigOriginal = a.WSLConfigText
		a.WSLConfigExists = v.exists
		a.WSLConfigErr = ""
		if !v.exists {
			a.WSLConfigMsg = "文件不存在，保存后创建"
		} else {
			a.WSLConfigMsg = ""
		}
	})
}

func (a *App) AddAction() {
	d := a.ActionDraft
	d.Distros = splitList([]string{a.ActionDistrosText})
	d.ID = strings.TrimSpace(d.ID)
	d.Name = strings.TrimSpace(d.Name)
	d.Command = strings.TrimSpace(d.Command)
	if e := d.Validate(); e != nil {
		a.ActionErr = a.t("Invalid action: %s", e.Error())
		return
	}
	list := a.Actions.List()
	if a.EditingActionID != "" {
		found := false
		for i, x := range list {
			if x.ID == a.EditingActionID {
				list[i] = d
				found = true
				break
			}
		}
		if !found {
			a.ActionErr = "待编辑动作已不存在"
			return
		}
	} else {
		list = append(list, d)
	}
	if e := a.Actions.Save(list); e != nil {
		a.ActionErr = e.Error()
		return
	}
	a.EditingActionID = ""
	a.ActionDraft = actions.Action{Scope: "all"}
	a.ActionErr = ""
	a.ActionMsg = a.t("Settings saved")
}

func splitList(in []string) []string {
	if len(in) == 1 {
		in = strings.Split(in[0], ",")
	}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (a *App) DeleteAction(id string) {
	list := a.Actions.List()
	out := list[:0]
	for _, x := range list {
		if x.ID != id {
			out = append(out, x)
		}
	}
	if e := a.Actions.Save(out); e != nil {
		a.ActionErr = e.Error()
	}
}

func (a *App) RunAction(a1 actions.Action, d wsl.Distro) {
	if a1.Confirm {
		a.Confirm = &Confirm{Kind: "action", Distro: d, Input: a1.ID}
		a.invalidate()
		return
	}
	a.execAction(a1, d)
}

func (a *App) runActionConfirmed(c *Confirm) {
	for _, x := range a.Actions.List() {
		if x.ID == c.Input {
			a.execAction(x, c.Distro)
			return
		}
	}
}

func (a *App) execAction(a1 actions.Action, d wsl.Distro) {
	a.ActionErr, a.ActionMsg = "", ""
	async(a, func(ctx context.Context) (string, error) { return a.Backend.RunAction(ctx, a1, d) }, func(out string, e error) {
		if e != nil {
			a.ActionErr = e.Error()
			return
		}
		if a1.RunInTerminal {
			a.ActionMsg = a.t("Terminal launched; inspect the command result in the terminal.")
		} else if out != "" {
			a.ActionMsg = out
		} else {
			a.ActionMsg = a.t("Completed")
		}
	})
}

func (a *App) SaveActionsExport(path string) {
	path = strings.TrimSpace(path)
	if !isAbsPath(path) {
		a.ActionErr = a.t("Use an absolute path")
		return
	}
	if e := a.Actions.ExportTo(path); e != nil {
		a.ActionErr = e.Error()
	} else {
		a.ActionMsg = a.t("Settings saved")
	}
}

// isAbsPath 同时接受当前平台绝对路径、Windows 盘符与 UNC，便于跨平台测试和 Windows 输入。
func isAbsPath(path string) bool {
	if path == "" {
		return false
	}
	if filepath.IsAbs(path) {
		return true
	}
	if len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/') {
		c := path[0]
		return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
	}
	return strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//")
}

func (a *App) ImportActions(path string) {
	if e := a.Actions.Import(strings.TrimSpace(path)); e != nil {
		a.ActionErr = e.Error()
	} else {
		a.ActionMsg = a.t("Settings saved")
	}
}

func (a *App) SetLanguage(idx int) {
	a.LangIdx = idx
	if idx == 1 {
		a.Lang = "en"
	} else {
		a.Lang = "zh"
	}
	a.Settings.Language = a.Lang
}

// ApplyResources 只更新已运行发行版；无变化时返回 false，避免无谓重绘。
func (a *App) ApplyResources(res map[string]wsl.Resources, note string) bool {
	if resourcesEqual(a.Resources, res) && a.ResourceNote == note && !a.ResourceTimeout {
		return false
	}
	a.Resources = res
	a.recordResourceHistory()
	a.RebuildResourceLabels()
	a.ResourceNote = note
	a.ResourceTimeout = false
	return true
}

func (a *App) taskContext() context.Context {
	if a.Context != nil {
		return a.Context
	}
	return context.Background()
}
