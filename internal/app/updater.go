package app

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"lite-wsl/internal/platform"
	"lite-wsl/internal/update"
)

const Version = "0.2.3"

// AutoUpdater bridges the network/package package to the UI thread. Operations never overlap;
// results commit only while the controller is active and belong to the same generation.
type AutoUpdater struct {
	app       *App
	client    *update.Client
	runner    platform.Runner
	mu        sync.Mutex
	op        string
	gen       uint64
	active    bool
	automatic bool
	checked   bool
}

func NewAutoUpdater(a *App, runner platform.Runner, version, arch string) *AutoUpdater {
	base, _ := os.UserCacheDir()
	cache := filepath.Join(base, "Lite WSL", "updates")
	return &AutoUpdater{app: a, client: update.New(version, arch, cache), runner: runner, automatic: a.Settings.AutoCheckUpdates,
		active: true}
}

func (u *AutoUpdater) Interfaces() (string, string, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u == nil {
		return "", "", false
	}
	return u.client.Current, u.client.Arch, u.automatic
}

func (u *AutoUpdater) SetAutomatic(enabled bool) error {
	u.mu.Lock()
	u.automatic = enabled
	u.mu.Unlock()
	u.app.Settings.AutoCheckUpdates = enabled
	return nil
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
	u.app.Update = UpdateInfo{}
	u.app.invalidate()
	a := u.app
	async(a, func(ctx context.Context) (*update.Release, error) {
		return u.client.Check(ctx)
	}, func(rel *update.Release, err error) {
		u.finish(gen)
		if err != nil {
			if !silent {
				a.Update.Error = a.t("update.checkFailed", err.Error())
			}
			return
		}
		if rel == nil {
			return
		}
		a.Update = UpdateInfo{Available: true, Release: rel, Version: rel.Version, Notes: rel.Notes, PageURL: rel.PageURL}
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
	a.Update.Kind, a.Update.Stage, a.Update.Error = "downloading", a.t("update.downloading"), ""
	u.app.invalidate()
	async(a, func(ctx context.Context) (update.Package, error) { return u.client.Download(ctx, rel) },
		func(pkg update.Package, err error) {
			u.finish(gen)
			if err != nil {
				a.Update.Kind, a.Update.Stage, a.Update.Error = "", "", err.Error()
				return
			}
			a.Update.Kind, a.Update.Stage, a.Update.Package = "ready", a.t("update.ready"), pkg
		})
}

func (u *AutoUpdater) Install() {
	if !u.start("install") {
		return
	}
	u.mu.Lock()
	gen := u.gen
	u.mu.Unlock()
	a := u.app
	pkg := a.Update.Package
	if a.Update.Kind != "ready" {
		u.finish(gen)
		return
	}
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
