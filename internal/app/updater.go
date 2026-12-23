package app

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/platform"
)

const Version = "0.4.12"

// 检查更新覆盖元数据请求与重试；下载与安装由官方 MyGo 更新器执行并验签。
const (
	updateCheckTimeout   = 90 * time.Second
	updateInstallTimeout = 30 * time.Minute
)

// updateCandidate 是官方 MyGo 更新器返回的已签名新版本句柄。
// Install 会下载、校验 Ed25519 签名并替换应用文件；网络与界面层只通过这里中转。
type updateCandidate struct {
	Version, Notes, PageURL string
	Install                 func(context.Context, func(downloaded, total int64)) error
}

// updateProvider 抽象 mygo.Updater，便于在不访问真实更新源的情况下做 UI 回归测试。
type updateProvider interface {
	Enabled() bool
	Check(context.Context) (*updateCandidate, error)
}

type mygoUpdates struct{}

func (mygoUpdates) Enabled() bool { return mygo.Updater.Enabled() }

func (mygoUpdates) Check(ctx context.Context) (*updateCandidate, error) {
	up, err := mygo.Updater.Check(ctx)
	if err != nil || up == nil {
		return nil, err
	}
	version := strings.TrimPrefix(strings.TrimSpace(up.Version), "v")
	if version == "" {
		return nil, nil
	}
	return &updateCandidate{
		Version: version,
		Notes:   up.Notes,
		PageURL: "https://github.com/11ximi/lite-wsl/releases/tag/v" + url.PathEscape(version),
		Install: up.Install,
	}, nil
}

// AutoUpdater bridges the official MyGo updater to the retained UI. Operations never
// overlap; results commit only while the controller is active and belong to the same generation.
type AutoUpdater struct {
	app         *App
	source      updateProvider
	runner      platform.Runner
	version     string
	arch        string
	mu          sync.Mutex
	op          string
	gen         uint64
	active      bool
	automatic   bool
	autoInstall bool
	checked     bool
	pending     *updateCandidate
}

func NewAutoUpdater(a *App, runner platform.Runner, version, arch string) *AutoUpdater {
	return newAutoUpdater(a, mygoUpdates{}, runner, version, arch)
}

func newAutoUpdater(a *App, source updateProvider, runner platform.Runner, version, arch string) *AutoUpdater {
	return &AutoUpdater{
		app: a, source: source, runner: runner, version: version, arch: arch,
		automatic: a.Settings.AutoCheckUpdates, autoInstall: a.Settings.AutoInstallUpdates,
		active: true,
	}
}

func (u *AutoUpdater) Interfaces() (string, string, bool, bool) {
	if u == nil {
		return "", "", false, false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.version, u.arch, u.automatic, u.autoInstall
}

func (u *AutoUpdater) SetAutomatic(enabled bool) error {
	u.mu.Lock()
	u.automatic = enabled
	u.mu.Unlock()
	u.app.Settings.AutoCheckUpdates = enabled
	return nil
}

// SetAutoInstall enables the check -> signed download/install -> relaunch chain.
// Enabling it with an update already found starts the remaining steps immediately.
func (u *AutoUpdater) SetAutoInstall(enabled bool) error {
	u.mu.Lock()
	u.autoInstall = enabled
	u.mu.Unlock()
	a := u.app
	a.Settings.AutoInstallUpdates = enabled
	if enabled {
		u.beginAutomatic()
	} else if a.Update.Kind == "waiting" {
		a.Update.Kind, a.Update.Auto, a.Update.Stage = "ready", false, a.t("update.ready")
	} else if a.Update.Auto {
		a.Update.Auto = false
	}
	a.invalidate()
	return nil
}

func (u *AutoUpdater) autoInstallEnabled() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.autoInstall
}

func (u *AutoUpdater) start(op string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if !u.active || u.op != "" {
		return false
	}
	u.op = op
	u.gen++
	return true
}

// finish clears the active operation and reports whether its result still belongs to
// the current controller generation; late results after Close are discarded.
func (u *AutoUpdater) finish(gen uint64) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if !u.active || u.gen != gen {
		return false
	}
	if u.op != "" {
		u.op = ""
	}
	return true
}

func (u *AutoUpdater) current(gen uint64, op string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.active && u.gen == gen && u.op == op
}

func (u *AutoUpdater) setPending(c *updateCandidate) {
	u.mu.Lock()
	u.pending = c
	u.mu.Unlock()
}

func (u *AutoUpdater) candidate() *updateCandidate {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.pending
}

// beginAutomatic continues an available update without further clicks when auto-install is on.
func (u *AutoUpdater) beginAutomatic() {
	a := u.app
	if !u.autoInstallEnabled() || !a.Update.Available {
		return
	}
	switch a.Update.Kind {
	case "":
		a.Update.Auto = true
		if a.Tasks != nil && a.Tasks.BusyAny() {
			return
		}
		u.Download()
	case "ready", "waiting":
		a.Update.Auto = true
		u.tryAutoInstall()
	}
}

// tryAutoInstall runs on the UI thread. Long WSL tasks defer the signed download/install
// and relaunch so automatic updates never race an import, export or clone.
func (u *AutoUpdater) tryAutoInstall() {
	a := u.app
	if !u.active || !u.autoInstallEnabled() || !a.Update.Available {
		return
	}
	a.Update.Auto = true
	if a.Tasks != nil && a.Tasks.BusyAny() {
		if a.Update.Kind == "ready" {
			a.Update.Kind = "waiting"
			a.Update.Stage = a.t("update.waiting")
			a.invalidate()
		}
		return
	}
	switch a.Update.Kind {
	case "":
		u.Download()
	case "ready", "waiting":
		u.Install(true)
	}
}

// ResumeAuto may be called from a task-completion goroutine; committed state stays on the UI thread.
func (u *AutoUpdater) ResumeAuto() {
	if u == nil {
		return
	}
	if u.app.Dispatch != nil {
		u.app.Dispatch(u.tryAutoInstall)
	} else {
		u.tryAutoInstall()
	}
}

// Check auto=true runs only once and skips failures without opening UI. Manual checks report them.
func (u *AutoUpdater) Check() { u.check(false) }

// CheckAuto runs once after startup when the saved setting permits it.
func (u *AutoUpdater) CheckAuto() { u.check(true) }

func (u *AutoUpdater) check(auto bool) {
	silent := auto
	u.mu.Lock()
	if silent && (u.checked || !u.automatic) {
		u.mu.Unlock()
		return
	}
	if silent {
		u.checked = true
	}
	u.mu.Unlock()
	src := u.source
	a := u.app
	if src == nil || !src.Enabled() {
		if !silent {
			a.Update = UpdateInfo{Checked: true, Error: a.t("update.unavailable")}
			a.invalidate()
		}
		return
	}
	if !u.start("check") {
		return
	}
	u.mu.Lock()
	gen := u.gen
	u.pending = nil
	u.mu.Unlock()
	if silent {
		a.Update = UpdateInfo{}
	} else {
		a.Update = UpdateInfo{Checking: true}
	}
	a.invalidate()
	async(a, func(ctx context.Context) (*updateCandidate, error) {
		ctx, cancel := context.WithTimeout(ctx, updateCheckTimeout)
		defer cancel()
		return src.Check(ctx)
	}, func(rel *updateCandidate, err error) {
		if !u.finish(gen) {
			return
		}
		if err != nil {
			if !silent {
				a.Update = UpdateInfo{Checked: true, Error: a.t("update.checkFailed", err.Error())}
			}
			return
		}
		if rel == nil {
			if !silent {
				a.Update = UpdateInfo{Checked: true, UpToDate: true}
			}
			return
		}
		u.setPending(rel)
		a.Update = UpdateInfo{Available: true, Checked: true, Version: rel.Version, Notes: rel.Notes, PageURL: rel.PageURL}
		a.notifyUpdate(rel.Version)
		u.beginAutomatic()
	})
}

func (u *AutoUpdater) Download() {
	if !u.start("download") {
		return
	}
	u.mu.Lock()
	gen := u.gen
	u.mu.Unlock()
	a := u.app
	if !a.Update.Available || a.Update.Kind != "" {
		u.finish(gen)
		return
	}
	rel := u.candidate()
	if rel == nil || rel.Install == nil {
		u.finish(gen)
		a.Update.Error = a.t("update.downloadFailed", a.t("update.unavailable"))
		return
	}
	a.Update.Auto = false
	a.Update.Kind, a.Update.Stage, a.Update.Error = "downloading", a.t("update.downloading"), ""
	a.Update.Downloaded, a.Update.Total = 0, 0
	a.updateProgressSignal().Set(-1)
	a.updateStageSignal().Set(a.Update.Stage)
	a.invalidate()
	report := func(done, total int64) {
		apply := func() {
			if !u.current(gen, "download") || a.Update.Kind != "downloading" {
				return
			}
			a.Update.Downloaded, a.Update.Total = done, total
			if total > 0 {
				a.Update.Stage = a.t("update.downloadingBytes", formatBytesIEC(uint64(done)), formatBytesIEC(uint64(total)))
			} else {
				a.Update.Stage = a.t("update.downloading")
			}
			// 进度只写绑定信号：逐字节重建整个设置页会打断输入与滚动，进度条本身由 ProgressBar 绑定刷新。
			a.updateProgressSignal().Set(updateProgressRatio(done, total))
			a.updateStageSignal().Set(a.Update.Stage)
		}
		if a.Dispatch != nil {
			a.Dispatch(apply)
		} else {
			apply()
		}
	}
	async(a, func(ctx context.Context) (bool, error) {
		ctx, cancel := context.WithTimeout(ctx, updateInstallTimeout)
		defer cancel()
		return true, rel.Install(ctx, report)
	}, func(_ bool, err error) {
		if !u.finish(gen) {
			return
		}
		if err != nil {
			a.Update.Kind, a.Update.Stage, a.Update.Auto = "", "", false
			a.Update.Downloaded, a.Update.Total = 0, 0
			a.Update.Error = a.t("update.downloadFailed", err.Error())
			a.updateProgressSignal().Set(-1)
			a.updateStageSignal().Set("")
			return
		}
		a.Update.Downloaded, a.Update.Total = 0, 0
		a.Update.Kind, a.Update.Stage = "ready", a.t("update.ready")
		a.updateProgressSignal().Set(1)
		a.updateStageSignal().Set(a.Update.Stage)
		u.beginAutomatic()
	})
}

// Install restarts into the already verified and installed version. Manual requests refuse
// to interrupt running long tasks; automatic requests wait for them to finish.
func (u *AutoUpdater) Install(automatic bool) {
	a := u.app
	if a.Update.Kind != "ready" && a.Update.Kind != "waiting" {
		return
	}
	if a.Tasks != nil && a.Tasks.BusyAny() {
		if automatic {
			a.Update.Auto = true
			a.Update.Kind = "waiting"
			a.Update.Stage = a.t("update.waiting")
		} else {
			a.Update.Error = a.t("update.busy")
		}
		a.invalidate()
		return
	}
	a.Update.Auto = automatic
	a.Update.Kind = "ready"
	a.Update.Stage = a.t("update.installing")
	a.Update.Error = ""
	a.invalidate()
	if a.OnRelaunchConfirmed != nil {
		a.OnRelaunchConfirmed()
		return
	}
	if a.OnQuitConfirmed != nil {
		a.OnQuitConfirmed()
	}
}

func (u *AutoUpdater) OpenPage(address string) {
	a := u.app
	if a.Update.PageURL == "" || address != a.Update.PageURL {
		return
	}
	async(a, func(ctx context.Context) (bool, error) {
		return true, platform.OpenURL(ctx, u.runner, address)
	}, func(_ bool, err error) {
		if err != nil {
			a.Update.Error = err.Error()
		}
	})
}

// updateProgressRatio 把已下载字节换算为 0..1；总长度未知时返回负值，让 ProgressBar 显示不确定进度。
func updateProgressRatio(done, total int64) float32 {
	if total <= 0 {
		return -1
	}
	r := float32(done) / float32(total)
	if r < 0 {
		r = 0
	}
	if r > 1 {
		r = 1
	}
	return r
}

// updateProgressSignal 与 updateStageSignal 让下载进度与阶段文字只驱动更新卡片内的绑定，
// 不在每次字节回调时重建整个设置页。
func (a *App) updateProgressSignal() *ui.Signal[float32] {
	if a.updateProgress == nil {
		a.updateProgress = ui.NewSignal(updateProgressRatio(a.Update.Downloaded, a.Update.Total))
	}
	return a.updateProgress
}

func (a *App) updateStageSignal() *ui.Signal[string] {
	if a.updateStage == nil {
		a.updateStage = ui.NewSignal(a.Update.Stage)
	}
	return a.updateStage
}

// Close invalidates submissions from late network results.
func (u *AutoUpdater) Close() {
	u.mu.Lock()
	u.active = false
	u.gen++
	u.pending = nil
	u.mu.Unlock()
}

var _ UpdateBridge = (*AutoUpdater)(nil)
