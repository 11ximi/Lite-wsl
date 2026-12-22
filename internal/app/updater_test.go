package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"lite-wsl/internal/platform"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

type fakeUpdateSource struct {
	enabled    bool
	checkErr   error
	candidate  *updateCandidate
	checks     int
	installs   int
	installErr error
	install    func(context.Context, func(int64, int64)) error
}

func (f *fakeUpdateSource) Enabled() bool { return f.enabled }

func (f *fakeUpdateSource) Check(context.Context) (*updateCandidate, error) {
	f.checks++
	if f.checkErr != nil {
		return nil, f.checkErr
	}
	return f.candidate, nil
}

func (f *fakeUpdateSource) installCandidate(version string) *updateCandidate {
	return &updateCandidate{
		Version: version,
		Notes:   "- signed release notes",
		PageURL: "https://github.com/11ximi/Lite-wsl/releases/tag/v" + version,
		Install: func(ctx context.Context, progress func(int64, int64)) error {
			f.installs++
			if progress != nil {
				progress(512, 1024)
			}
			if f.install != nil {
				return f.install(ctx, progress)
			}
			return f.installErr
		},
	}
}

type installRunner struct {
	reqs []platform.Request
	fail error
}

func (r *installRunner) Run(_ context.Context, req platform.Request) (platform.Result, error) {
	r.reqs = append(r.reqs, req)
	return platform.Result{}, r.fail
}

func TestAutoUpdaterOfficialCheckInstallAndRelaunch(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	src := &fakeUpdateSource{enabled: true}
	src.candidate = src.installCandidate("0.4.0")
	runner := &installRunner{}
	u := newAutoUpdater(a, src, runner, "0.3.12", "amd64")
	a.Updates = u

	u.Check()
	if !a.Update.Available || a.Update.Version != "0.4.0" || a.Update.Notes != "- signed release notes" || a.Update.PageURL == "" {
		t.Fatalf("official check state missing: %+v", a.Update)
	}
	if a.Update.Kind != "" || src.installs != 0 {
		t.Fatalf("manual check must not install automatically: %+v installs=%d", a.Update, src.installs)
	}

	u.Download()
	if src.installs != 1 || a.Update.Kind != "ready" || a.Update.Error != "" {
		t.Fatalf("signed official install failed: %+v installs=%d", a.Update, src.installs)
	}
	relaunched, quit := false, false
	a.OnRelaunchConfirmed = func() { relaunched = true }
	a.OnQuitConfirmed = func() { quit = true }
	u.Install(false)
	if !relaunched || quit {
		t.Fatalf("manual update should relaunch via MyGo Relaunch: relaunch=%v quit=%v", relaunched, quit)
	}
	if len(runner.reqs) != 0 {
		t.Fatalf("official update must not launch the old PowerShell/NSIS helper: %+v", runner.reqs)
	}

	u.Close()
	before := src.checks
	u.Check()
	u.CheckAuto()
	if src.checks != before || src.installs != 1 {
		t.Fatal("closed updater resumed work")
	}
}

func TestAutoUpdaterRejectsUnsignedOrBrokenInstallAndSurfacesErrors(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	src := &fakeUpdateSource{enabled: true}
	src.candidate = src.installCandidate("0.4.0")
	u := newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	u.Check()
	relaunched := false
	a.OnRelaunchConfirmed = func() { relaunched = true }

	src.installErr = errors.New("the update is not signed with the app's key")
	u.Download()
	if a.Update.Kind != "" || a.Update.Error == "" || !strings.Contains(a.Update.Error, "更新失败") || !strings.Contains(a.Update.Error, "signed with the app's key") || relaunched {
		t.Fatalf("unsigned/broken update was not rejected cleanly: %+v relaunch=%v", a.Update, relaunched)
	}
	if src.installs != 1 {
		t.Fatalf("official installer attempts=%d", src.installs)
	}
	// 失败后保留候选，可原地重试；成功后进入可重启状态。
	src.installErr = nil
	u.Download()
	if a.Update.Kind != "ready" || a.Update.Error != "" || src.installs != 2 {
		t.Fatalf("retry after failure did not recover: %+v installs=%d", a.Update, src.installs)
	}

	// 检查失败只在手动检查时显示；后台静默检查保持安静。
	src.checkErr = errors.New("offline")
	a.Update = UpdateInfo{}
	u.Close()
	u = newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	u.Check()
	if !a.Update.Checked || !strings.Contains(a.Update.Error, "检查更新失败") {
		t.Fatalf("manual check failure hidden: %+v", a.Update)
	}
	a.Update = UpdateInfo{}
	u = newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Settings.AutoCheckUpdates = true
	u.automatic = true
	u.CheckAuto()
	if a.Update.Error != "" || a.Update.Checking {
		t.Fatalf("silent auto check failure should stay quiet: %+v", a.Update)
	}
}

func TestAutoUpdaterDisabledAndInvalidReleasePage(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	src := &fakeUpdateSource{enabled: false}
	u := newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	u.Check()
	if a.Update.Error == "" || !strings.Contains(a.Update.Error, "不支持自动更新") || src.checks != 0 {
		t.Fatalf("disabled updater not reported cleanly: %+v checks=%d", a.Update, src.checks)
	}

	runner := &installRunner{}
	u = newAutoUpdater(a, &fakeUpdateSource{enabled: true}, runner, "0.3.12", "amd64")
	a.Update = UpdateInfo{PageURL: "https://github.com/11ximi/Lite-wsl/releases/tag/v0.4.0"}
	u.OpenPage("javascript:alert(1)")
	if len(runner.reqs) != 0 {
		t.Fatal("opened unsafe URL")
	}
	u.OpenPage(a.Update.PageURL)
	if len(runner.reqs) != 1 {
		t.Fatalf("verified release page was not opened: %+v", runner.reqs)
	}
}

func TestAutoUpdaterAutomaticChainInstallsAndRelaunches(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Settings.AutoInstallUpdates = true
	src := &fakeUpdateSource{enabled: true}
	src.candidate = src.installCandidate("0.4.0")
	u := newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	relaunched := false
	a.OnRelaunchConfirmed = func() { relaunched = true }
	u.CheckAuto()
	u.CheckAuto()
	if !relaunched || src.checks != 1 || src.installs != 1 || a.Update.Kind != "ready" || a.Update.Error != "" || !a.Update.Auto {
		t.Fatalf("automatic signed update chain failed: relaunch=%v checks=%d installs=%d update=%+v", relaunched, src.checks, src.installs, a.Update)
	}
}

func TestAutoUpdaterAutomaticInstallWaitsForTasksBeforeDownload(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Settings.AutoInstallUpdates = true
	src := &fakeUpdateSource{enabled: true}
	src.candidate = src.installCandidate("0.4.0")
	u := newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := a.Tasks.Submit(ctx, "slow-import", "import", "slow import", func(ctx context.Context, _ func(string)) error {
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	relaunched := false
	a.OnRelaunchConfirmed = func() { relaunched = true }
	u.Check()
	if src.installs != 0 || relaunched {
		t.Fatalf("update raced running task: installs=%d relaunch=%v update=%+v", src.installs, relaunched, a.Update)
	}
	cancel()
	waitTask(t, a, tasks.Canceled)
	u.ResumeAuto()
	if !relaunched || src.installs != 1 || a.Update.Error != "" {
		t.Fatalf("update did not resume after tasks finished: relaunch=%v installs=%d update=%+v", relaunched, src.installs, a.Update)
	}
}

func TestAutoUpdaterAutomaticInstallWaitsForTasksBeforeRelaunch(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Settings.AutoInstallUpdates = true
	src := &fakeUpdateSource{enabled: true}
	src.candidate = src.installCandidate("0.4.0")
	var cancel context.CancelFunc
	src.install = func(context.Context, func(int64, int64)) error {
		ctx, c := context.WithCancel(context.Background())
		cancel = c
		_, err := a.Tasks.Submit(ctx, "late-task", "import", "late import", func(ctx context.Context, _ func(string)) error {
			<-ctx.Done()
			return ctx.Err()
		})
		return err
	}
	u := newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	relaunched := false
	a.OnRelaunchConfirmed = func() { relaunched = true }
	u.Check()
	if a.Update.Kind != "waiting" || !a.Update.Auto || relaunched || src.installs != 1 || !strings.Contains(a.Update.Stage, "任务") {
		t.Fatalf("installed update did not wait for running task: relaunch=%v update=%+v", relaunched, a.Update)
	}
	cancel()
	waitTask(t, a, tasks.Canceled)
	u.ResumeAuto()
	if !relaunched || a.Update.Error != "" {
		t.Fatalf("waiting update did not relaunch after task: relaunch=%v update=%+v", relaunched, a.Update)
	}
}

func TestAutoUpdaterEnablingAutomaticInstallOnFoundUpdateStartsChain(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	src := &fakeUpdateSource{enabled: true}
	src.candidate = src.installCandidate("0.4.0")
	u := newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	relaunched := false
	a.OnRelaunchConfirmed = func() { relaunched = true }
	u.Check()
	if !a.Update.Available || a.Update.Kind != "" || relaunched || src.installs != 0 {
		t.Fatalf("manual mode should not install automatically: %+v installs=%d relaunch=%v", a.Update, src.installs, relaunched)
	}
	if err := u.SetAutoInstall(true); err != nil {
		t.Fatal(err)
	}
	if !relaunched || !a.Update.Auto || a.Update.Error != "" || src.installs != 1 {
		t.Fatalf("enabling auto install did not start chain: relaunch=%v installs=%d update=%+v", relaunched, src.installs, a.Update)
	}
}

func TestAutoUpdaterManualInstallRefusesRunningTasks(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	src := &fakeUpdateSource{enabled: true}
	src.candidate = src.installCandidate("0.4.0")
	u := newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	relaunched := false
	a.OnRelaunchConfirmed = func() { relaunched = true }
	u.Check()
	u.Download()
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := a.Tasks.Submit(ctx, "busy", "import", "busy import", func(ctx context.Context, _ func(string)) error {
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	u.Install(false)
	if relaunched || a.Update.Kind != "ready" || !strings.Contains(a.Update.Error, "任务") {
		t.Fatalf("manual restart ignored running task: relaunch=%v update=%+v", relaunched, a.Update)
	}
	cancel()
	waitTask(t, a, tasks.Canceled)
	u.Install(false)
	if !relaunched || a.Update.Error != "" {
		t.Fatalf("manual restart did not proceed after task ended: relaunch=%v update=%+v", relaunched, a.Update)
	}
}

func TestAutoUpdaterManualCheckReportsUpToDateAndSilentCheckStaysQuiet(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	src := &fakeUpdateSource{enabled: true}
	u := newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Updates = u
	u.Check()
	if a.Update.Available || a.Update.Error != "" || !a.Update.Checked || !a.Update.UpToDate || a.Update.Checking {
		t.Fatalf("manual up-to-date state missing: %+v", a.Update)
	}
	a.Update = UpdateInfo{}
	u.Close()
	u = newAutoUpdater(a, src, &installRunner{}, "0.3.12", "amd64")
	a.Settings.AutoCheckUpdates = true
	u.automatic = true
	u.CheckAuto()
	if a.Update.UpToDate || a.Update.Checked || a.Update.Error != "" {
		t.Fatalf("silent check should stay quiet: %+v", a.Update)
	}
}

func TestUpdateCheckTimeoutAllowsSlowGitHubHandshake(t *testing.T) {
	if updateCheckTimeout < 90*time.Second {
		t.Fatalf("update check timeout too short: %s", updateCheckTimeout)
	}
}
