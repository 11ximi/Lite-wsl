package app

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"lite-wsl/internal/platform"
	"lite-wsl/internal/update"
)

const Version = "0.3.12"

// 检查更新串行经过最新版跳转、SHA256SUMS 与安装包 HEAD；给慢速代理链路留足重试预算。
const updateCheckTimeout = 90 * time.Second

// AutoUpdater bridges the network/package package to the UI thread. Operations never overlap;
// results commit only while the controller is active and belong to the same generation.
type AutoUpdater struct {
	app         *App
	client      *update.Client
	runner      platform.Runner
	mu          sync.Mutex
	op          string
	gen         uint64
	active      bool
	automatic   bool
	autoInstall bool
	checked     bool
}

func NewAutoUpdater(a *App, runner platform.Runner, version, arch string) *AutoUpdater {
	base, _ := os.UserCacheDir()
	cache := filepath.Join(base, "Lite WSL", "updates")
	return &AutoUpdater{
		app: a, client: update.New(version, arch, cache), runner: runner,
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
	return u.client.Current, u.client.Arch, u.automatic, u.autoInstall
}

func (u *AutoUpdater) SetAutomatic(enabled bool) error {
	u.mu.Lock()
	u.automatic = enabled
	u.mu.Unlock()
	u.app.Settings.AutoCheckUpdates = enabled
	return nil
}

// SetAutoInstall enables the check → download → verify → silent install → relaunch chain.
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

func (u *AutoUpdater) finish(gen uint64) {
	u.mu.Lock()
	if u.gen == gen && u.op != "" {
		u.op = ""
	}
	u.mu.Unlock()
}

func (u *AutoUpdater) current(gen uint64, op string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.active && u.gen == gen && u.op == op
}

// beginAutomatic continues an available update without further clicks when auto-install is on.
func (u *AutoUpdater) beginAutomatic() {
	if !u.autoInstallEnabled() {
		return
	}
	a := u.app
	if !a.Update.Available {
		return
	}
	switch a.Update.Kind {
	case "":
		u.Download()
	case "ready", "waiting":
		a.Update.Auto = true
		u.tryAutoInstall()
	}
}

// tryAutoInstall runs on the UI thread. Long WSL tasks defer installation so automatic
// updates never race an import, export or clone; ResumeAuto retries after task completion.
func (u *AutoUpdater) tryAutoInstall() {
	a := u.app
	if !u.active || !u.autoInstallEnabled() || !a.Update.Available {
		return
	}
	if a.Update.Kind != "ready" && a.Update.Kind != "waiting" {
		return
	}
	a.Update.Auto = true
	if a.Tasks != nil && a.Tasks.BusyAny() {
		if a.Update.Kind != "waiting" {
			a.Update.Kind = "waiting"
			a.Update.Stage = a.t("update.waiting")
			a.invalidate()
		}
		return
	}
	a.Update.Kind = "ready"
	a.Update.Stage = a.t("update.installing")
	u.Install(true)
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
	if !u.start("check") {
		return
	}
	u.mu.Lock()
	gen := u.gen
	u.mu.Unlock()
	a := u.app
	if silent {
		a.Update = UpdateInfo{}
	} else {
		a.Update = UpdateInfo{Checking: true}
	}
	a.invalidate()
	async(a, func(ctx context.Context) (*update.Release, error) {
		ctx, cancel := context.WithTimeout(ctx, updateCheckTimeout)
		defer cancel()
		return u.client.Check(ctx)
	}, func(rel *update.Release, err error) {
		u.finish(gen)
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
		a.Update = UpdateInfo{Available: true, Checked: true, Release: rel, Version: rel.Version, Notes: rel.Notes, PageURL: rel.PageURL}
		a.notifyUpdate(rel)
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
	info := a.Update
	if !info.Available || a.Update.Kind != "" || info.Release == nil {
		u.finish(gen)
		return
	}
	rel := *info.Release
	a.Update.Auto = false
	a.Update.Kind, a.Update.Stage, a.Update.Error = "downloading", a.t("update.downloading"), ""
	a.Update.Downloaded, a.Update.Total = 0, rel.Size
	a.invalidate()
	report := func(done, total int64, attempt int) {
		apply := func() {
			if !u.current(gen, "download") || a.Update.Kind != "downloading" {
				return
			}
			a.Update.Downloaded, a.Update.Total = done, total
			switch {
			case attempt > 1 && done == 0:
				a.Update.Stage = a.t("update.downloadRetry", attempt, update.DownloadAttempts)
			case total > 0:
				a.Update.Stage = a.t("update.downloadingBytes", formatBytesIEC(uint64(done)), formatBytesIEC(uint64(total)))
			}
			a.invalidate()
		}
		if a.Dispatch != nil {
			a.Dispatch(apply)
		} else {
			apply()
		}
	}
	async(a, func(ctx context.Context) (update.Package, error) {
		return u.client.DownloadWithProgress(ctx, rel, report)
	}, func(pkg update.Package, err error) {
		u.finish(gen)
		if err != nil {
			a.Update.Kind, a.Update.Stage, a.Update.Auto = "", "", false
			a.Update.Downloaded, a.Update.Total = 0, 0
			a.Update.Error = a.t("update.downloadFailed", err.Error())
			return
		}
		a.Update.Downloaded, a.Update.Total = 0, 0
		a.Update.Kind, a.Update.Stage, a.Update.Package = "ready", a.t("update.ready"), pkg
		u.beginAutomatic()
	})
}

// Install starts the detached helper that runs NSIS silently and relaunches the updated
// program. Manual and automatic flows share the same one-click handoff without wizard pages.
func (u *AutoUpdater) Install(automatic bool) {
	if !u.start("install") {
		return
	}
	u.mu.Lock()
	gen := u.gen
	u.mu.Unlock()
	a := u.app
	pkg := a.Update.Package
	if a.Update.Kind != "ready" && a.Update.Kind != "waiting" {
		u.finish(gen)
		return
	}
	a.Update.Auto = automatic
	a.Update.Kind = "ready"
	a.Update.Stage = a.t("update.installing")
	async(a, func(ctx context.Context) (bool, error) { return true, update.Install(ctx, u.runner, pkg) },
		func(_ bool, err error) {
			u.finish(gen)
			if err != nil {
				a.Update.Kind, a.Update.Stage, a.Update.Error = "installFailed", a.t("update.installFailed"), err.Error()
				return
			}
			if a.OnQuitConfirmed != nil {
				a.OnQuitConfirmed()
			}
		})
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

// Close invalidates submissions from late network results.
func (u *AutoUpdater) Close() {
	u.mu.Lock()
	u.active = false
	u.gen++
	u.mu.Unlock()
}

var _ UpdateBridge = (*AutoUpdater)(nil)
