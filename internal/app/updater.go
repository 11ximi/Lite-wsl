package app

import (
	"context"
	"net/url"
	"strings"
	"sync"

	kitupdater "github.com/11ximi/lite-kit/updater"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/platform"
)

const Version = "0.6.1"

// CurrentVersion 优先读取 MyGo 生产构建注入的版本号，开发运行回退到 Version 常量。
func CurrentVersion() string {
	if v := strings.TrimSpace(mygo.App.Version()); v != "" {
		return v
	}
	return Version
}

// 检查更新覆盖元数据请求与重试；下载与安装由官方 MyGo 更新器执行并验签。
const (
	updateCheckTimeout   = kitupdater.DefaultCheckTimeout
	updateInstallTimeout = kitupdater.DefaultInstallTimeout
)

// updateCandidate 是官方 MyGo 更新器返回的已签名新版本句柄。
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

type kitProviderAdapter struct {
	src updateProvider
}

func (p kitProviderAdapter) Enabled() bool {
	return p.src != nil && p.src.Enabled()
}

func (p kitProviderAdapter) RolledBack() string {
	if _, ok := p.src.(mygoUpdates); ok {
		return mygo.Updater.RolledBack()
	}
	return ""
}

func (p kitProviderAdapter) Check(ctx context.Context) (*kitupdater.Candidate, error) {
	if p.src == nil {
		return nil, nil
	}
	cand, err := p.src.Check(ctx)
	if err != nil || cand == nil {
		return nil, err
	}
	return &kitupdater.Candidate{
		Version: cand.Version,
		Notes:   cand.Notes,
		PageURL: cand.PageURL,
		Install: cand.Install,
	}, nil
}

// AutoUpdater bridges github.com/11ximi/lite-kit/updater to the retained UI.
type AutoUpdater struct {
	app         *App
	source      updateProvider
	runner      platform.Runner
	version     string
	arch        string
	ctrl        *kitupdater.Controller
	mu          sync.Mutex
	automatic   bool
	autoInstall bool
	checked     bool
	active      bool
}

func NewAutoUpdater(a *App, runner platform.Runner, version, arch string) *AutoUpdater {
	return newAutoUpdater(a, mygoUpdates{}, runner, version, arch)
}

func newAutoUpdater(a *App, source updateProvider, runner platform.Runner, version, arch string) *AutoUpdater {
	u := &AutoUpdater{
		app:         a,
		source:      source,
		runner:      runner,
		version:     version,
		arch:        arch,
		automatic:   a.Settings.AutoCheckUpdates,
		autoInstall: a.Settings.AutoInstallUpdates,
		active:      true,
	}
	runAsync := func(fn func()) {
		if a.Dispatch == nil {
			fn()
			return
		}
		go fn()
	}
	throttle := kitupdater.DefaultProgressThrottle
	if a.Dispatch == nil {
		throttle = -1
	}
	u.ctrl = kitupdater.New(kitupdater.Options{
		Provider:              kitProviderAdapter{src: source},
		AutoCheck:             u.automatic,
		AutoInstall:           u.autoInstall,
		CheckTimeout:          updateCheckTimeout,
		InstallTimeout:        updateInstallTimeout,
		ProgressThrottle:      throttle,
		Dispatch:              a.Dispatch,
		RunAsync:              runAsync,
		IsBusy:                func() bool { return a.Tasks != nil && a.Tasks.BusyAny() },
		DeferDownloadWhenBusy: true,
		OnChange:              u.applySnapshot,
		OnFound: func(s kitupdater.Snapshot) {
			a.notifyUpdate(s.Version)
		},
		OnRelaunch: func() {
			a.Update.Stage = a.t("Restarting to apply the update…")
			a.Update.Error = ""
			a.invalidate()
			if a.OnRelaunchConfirmed != nil {
				a.OnRelaunchConfirmed()
				return
			}
			if a.OnQuitConfirmed != nil {
				a.OnQuitConfirmed()
			}
		},
	})
	return u
}

func (u *AutoUpdater) applySnapshot(s kitupdater.Snapshot) {
	a := u.app
	switch s.State {
	case kitupdater.StateUnsupported:
		if s.Manual || u.source == nil || !u.source.Enabled() {
			a.Update = UpdateInfo{Checked: true, Error: a.t("Automatic updates are unavailable in this build (missing update source or install directory is not writable).")}
		}
	case kitupdater.StateChecking:
		if s.Manual {
			a.Update = UpdateInfo{Checking: true}
		} else {
			a.Update = UpdateInfo{}
		}
	case kitupdater.StateIdle:
		a.Update = UpdateInfo{}
	case kitupdater.StateUpToDate:
		a.Update = UpdateInfo{Checked: true, UpToDate: true}
	case kitupdater.StateAvailable:
		a.Update = UpdateInfo{
			Available: true,
			Checked:   true,
			Auto:      s.Auto,
			Version:   s.Version,
			Notes:     s.Notes,
			PageURL:   s.PageURL,
		}
	case kitupdater.StateDownloading:
		a.Update.Available = true
		a.Update.Version = s.Version
		a.Update.Auto = s.Auto
		a.Update.Kind = "downloading"
		a.Update.Error = ""
		a.Update.Downloaded = s.Downloaded
		a.Update.Total = s.Total
		if s.Total > 0 {
			a.Update.Stage = a.t("%s / %s", formatBytesIEC(uint64(s.Downloaded)), formatBytesIEC(uint64(s.Total)))
		} else {
			a.Update.Stage = a.t("Downloading…")
		}
		a.updateProgressSignal().Set(updateProgressRatio(s.Downloaded, s.Total))
		a.updateStageSignal().Set(a.Update.Stage)
		if s.Downloaded > 0 {
			return // 进度更新只写信号，不触发整页 invalidate
		}
	case kitupdater.StateReady:
		a.Update.Available = true
		a.Update.Version = s.Version
		a.Update.Auto = s.Auto
		a.Update.Kind = "ready"
		a.Update.Stage = a.t("Update installed; applies after restart.")
		a.Update.Error = ""
		a.Update.Downloaded, a.Update.Total = 0, 0
		a.updateProgressSignal().Set(1)
		a.updateStageSignal().Set(a.Update.Stage)
	case kitupdater.StateWaiting:
		a.Update.Available = true
		a.Update.Version = s.Version
		a.Update.Auto = true
		a.Update.Kind = "waiting"
		a.Update.Stage = a.t("A task is running; the update restarts when it finishes.")
		a.Update.Error = ""
		a.updateStageSignal().Set(a.Update.Stage)
	case kitupdater.StateError:
		if s.Version != "" {
			// 下载/安装失败保留候选，允许原地重试。
			a.Update.Available = true
			a.Update.Version = s.Version
			a.Update.Kind = ""
			a.Update.Stage = ""
			a.Update.Auto = false
			a.Update.Downloaded, a.Update.Total = 0, 0
			a.Update.Error = a.t("Update failed: %s. Current app unchanged; retry or open the release page.", s.Err.Error())
			a.updateProgressSignal().Set(-1)
			a.updateStageSignal().Set("")
		} else {
			a.Update = UpdateInfo{Checked: true, Error: a.t("Update check failed: %s", s.Err.Error())}
		}
	}
	a.invalidate()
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
	u.ctrl.SetAutoCheck(enabled)
	return nil
}

func (u *AutoUpdater) SetAutoInstall(enabled bool) error {
	u.mu.Lock()
	u.autoInstall = enabled
	u.mu.Unlock()
	u.app.Settings.AutoInstallUpdates = enabled
	u.ctrl.SetAutoInstall(enabled)
	return nil
}

func (u *AutoUpdater) Check() { u.check(false) }

func (u *AutoUpdater) CheckAuto() { u.check(true) }

func (u *AutoUpdater) check(auto bool) {
	u.mu.Lock()
	if !u.active {
		u.mu.Unlock()
		return
	}
	if auto && (u.checked || !u.automatic) {
		u.mu.Unlock()
		return
	}
	if auto {
		u.checked = true
	}
	u.mu.Unlock()

	if u.source == nil || !u.source.Enabled() {
		if !auto {
			u.app.Update = UpdateInfo{Checked: true, Error: u.app.t("Automatic updates are unavailable in this build (missing update source or install directory is not writable).")}
			u.app.invalidate()
		}
		return
	}
	u.ctrl.Check(!auto)
}

func (u *AutoUpdater) Download() {
	a := u.app
	if !a.Update.Available || a.Update.Kind != "" {
		return
	}
	snap := u.ctrl.Snapshot()
	if snap.State != kitupdater.StateAvailable && snap.State != kitupdater.StateError {
		a.Update.Error = a.t("Update failed: %s. Current app unchanged; retry or open the release page.", a.t("Automatic updates are unavailable in this build (missing update source or install directory is not writable)."))
		a.invalidate()
		return
	}
	u.ctrl.Download()
}

func (u *AutoUpdater) Install(automatic bool) {
	a := u.app
	if a.Update.Kind != "ready" && a.Update.Kind != "waiting" {
		return
	}
	if !automatic && a.Tasks != nil && a.Tasks.BusyAny() {
		a.Update.Error = a.t("A task is running. Wait for it to finish or cancel it before restarting to update.")
		a.invalidate()
		return
	}
	u.ctrl.Install(automatic)
}

func (u *AutoUpdater) ResumeAuto() {
	if u == nil {
		return
	}
	u.ctrl.ResumeAuto()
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

func updateProgressRatio(done, total int64) float64 {
	if total <= 0 {
		return -1
	}
	r := float64(done) / float64(total)
	if r < 0 {
		r = 0
	}
	if r > 1 {
		r = 1
	}
	return r
}

func (a *App) updateProgressSignal() *ui.Signal[float64] {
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

func (u *AutoUpdater) Close() {
	u.mu.Lock()
	u.active = false
	u.mu.Unlock()
	u.ctrl.Close()
}

var _ UpdateBridge = (*AutoUpdater)(nil)
