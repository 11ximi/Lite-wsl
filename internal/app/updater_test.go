package app

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"lite-wsl/internal/platform"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/update"
	"lite-wsl/internal/wsl"
)

type updateTransport struct {
	payload  string
	checksum string
}

func (t updateTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body := ""
	header := http.Header{}
	status, statusText := http.StatusOK, "200 OK"
	switch {
	case strings.HasSuffix(r.URL.Path, "/releases/latest"):
		status, statusText = http.StatusFound, "302 Found"
		header.Set("Location", "https://github.com/11ximi/Lite-wsl/releases/tag/v0.2.3")
	case strings.HasSuffix(r.URL.Path, "/releases/tag/v0.2.3"):
		body = "<html></html>"
	case strings.HasSuffix(r.URL.Path, "SHA256SUMS.txt"):
		body = t.checksum + "  LiteWSL-Setup-0.2.3.exe\n"
	case strings.HasSuffix(r.URL.Path, ".exe"):
		body = t.payload
	default:
		return &http.Response{StatusCode: 404, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader("missing")), Request: r}, nil
	}
	respBody := io.NopCloser(strings.NewReader(body))
	if r.Method == http.MethodHead {
		respBody = http.NoBody
	}
	return &http.Response{StatusCode: status, Status: statusText, Header: header, ContentLength: int64(len(body)), Body: respBody, Request: r}, nil
}

type installRunner struct {
	reqs []platform.Request
	fail error
}

func (r *installRunner) Run(_ context.Context, req platform.Request) (platform.Result, error) {
	r.reqs = append(r.reqs, req)
	return platform.Result{}, r.fail
}

func TestAutoUpdaterCheckDownloadVerifyAndHandoff(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	payload := "verified-update!"
	h := sha256.Sum256([]byte(payload))
	runner := &installRunner{}
	u := NewAutoUpdater(a, runner, "0.2.2", "amd64")
	a.Updates = u
	u.client.HTTP.Transport = updateTransport{payload: payload, checksum: hex.EncodeToString(h[:])}
	u.Check()
	if !a.Update.Available || a.Update.Version != "0.2.3" || a.Update.Notes != "" {
		t.Fatalf("%+v", a.Update)
	}
	u.Download()
	if a.Update.Kind != "ready" || a.Update.Stage == "" {
		t.Fatalf("%+v", a.Update)
	}
	pkg := a.Update.Package
	if _, err := os.Stat(pkg.Path); err != nil {
		t.Fatal(err)
	}
	quit := false
	a.OnQuitConfirmed = func() { quit = true }
	u.Install(false)
	if !quit || len(runner.reqs) != 1 || !runner.reqs[0].Detached {
		t.Fatalf("quit=%v reqs=%+v err=%s", quit, runner.reqs, a.Update.Error)
	}
	if script := decodedInstallScript(t, runner.reqs[0]); !strings.Contains(script, "@('/S', ('/D=' + $target))") || !strings.Contains(script, "Start-Process -FilePath $updated") {
		t.Fatalf("manual update should silently install and restart: %s", script)
	}
	// A second click while active already finished should not re-run; a new installation also refuses non-ready.
	u.automatic = false
	u.CheckAuto()
	u.CheckAuto()
	u.Close()
	u.Check()
	if a.Update.Error != "" || !quit {
		t.Fatal("closed updater resumed work or cleared outcome")
	}
}

func TestAutoUpdaterRejectsTamperedPackageAndSurfacesErrors(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	runner := &installRunner{}
	u := NewAutoUpdater(a, runner, "0.2.2", "amd64")
	a.Updates = u
	u.client.HTTP.Transport = updateTransport{payload: "verified-update!", checksum: strings.Repeat("0", 64)}
	u.Check()
	u.Download()
	if a.Update.Kind != "" || a.Update.Error == "" || a.Update.Error == "download failed" {
		t.Fatalf("tampered download not rejected: %+v", a.Update)
	}
	if len(runner.reqs) != 0 {
		t.Fatal("tampered package started helper")
	}
	a.Update.Kind = "ready"
	u.Install(false)
	if a.Update.Kind != "installFailed" || a.Update.Error == "" || len(runner.reqs) != 0 {
		t.Fatal("invalid staged package must fail before launching helper")
	}
	// Automatic checks report failures only in the panel; no crash or unverified release.
	a.Update = UpdateInfo{}
	u.automatic = true
	u.CheckAuto()
}

func TestAutoUpdaterRejectsInvalidReleasePage(t *testing.T) {
	u := NewAutoUpdater(&App{}, &installRunner{}, "0.2.2", "amd64")
	u.automatic = false
	u.OpenPage("javascript:alert(1)")
	if len(u.runner.(*installRunner).reqs) != 0 {
		t.Fatal("opened unsafe URL")
	}
	_ = update.MaxPackageBytes
}

func decodedInstallScript(t *testing.T, req platform.Request) string {
	t.Helper()
	for i, arg := range req.Args {
		if arg == "-EncodedCommand" && i+1 < len(req.Args) {
			raw, err := base64.StdEncoding.DecodeString(req.Args[i+1])
			if err != nil {
				t.Fatal(err)
			}
			units := make([]uint16, len(raw)/2)
			for j := range units {
				units[j] = binary.LittleEndian.Uint16(raw[j*2:])
			}
			return string(utf16.Decode(units))
		}
	}
	t.Fatal("missing encoded PowerShell command")
	return ""
}

func TestAutoUpdaterAutomaticChainDownloadsSilentlyAndSetsQuit(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Settings.AutoInstallUpdates = true
	payload := "verified-update!"
	h := sha256.Sum256([]byte(payload))
	runner := &installRunner{}
	u := NewAutoUpdater(a, runner, "0.2.2", "amd64")
	a.Updates = u
	u.client.HTTP.Transport = updateTransport{payload: payload, checksum: hex.EncodeToString(h[:])}
	quit := false
	a.OnQuitConfirmed = func() { quit = true }
	u.Check()
	if !quit || !a.Update.Available || a.Update.Version != "0.2.3" || !a.Update.Auto {
		t.Fatalf("automatic update did not complete handoff: quit=%v update=%+v", quit, a.Update)
	}
	if a.Update.Kind != "ready" || a.Update.Error != "" {
		t.Fatalf("automatic chain ended in unexpected state: %+v", a.Update)
	}
	if len(runner.reqs) != 1 || !runner.reqs[0].Detached {
		t.Fatalf("helper launch incorrect: %+v", runner.reqs)
	}
	script := decodedInstallScript(t, runner.reqs[0])
	if !strings.Contains(script, "@('/S', ('/D=' + $target))") || !strings.Contains(script, "Start-Process -FilePath $updated") {
		t.Fatalf("automatic chain did not use silent install + relaunch: %s", script)
	}
}

func TestAutoUpdaterAutomaticInstallWaitsForRunningTasksThenResumes(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	a.Settings.AutoInstallUpdates = true
	payload := "verified-update!"
	h := sha256.Sum256([]byte(payload))
	runner := &installRunner{}
	u := NewAutoUpdater(a, runner, "0.2.2", "amd64")
	a.Updates = u
	u.client.HTTP.Transport = updateTransport{payload: payload, checksum: hex.EncodeToString(h[:])}
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := a.Tasks.Submit(ctx, "slow-import", "import", "slow import", func(ctx context.Context, _ func(string)) error {
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	quit := false
	a.OnQuitConfirmed = func() { quit = true }
	u.Check()
	if a.Update.Kind != "waiting" || !a.Update.Auto || quit || len(runner.reqs) != 0 {
		t.Fatalf("update did not wait for running task: quit=%v update=%+v reqs=%d", quit, a.Update, len(runner.reqs))
	}
	if !strings.Contains(a.Update.Stage, "任务") {
		t.Fatalf("waiting message missing: %+v", a.Update)
	}
	cancel()
	waitTask(t, a, tasks.Canceled)
	if a.Tasks.BusyAny() || len(runner.reqs) != 0 {
		t.Fatal("fixture task still busy")
	}
	u.ResumeAuto()
	if !quit || len(runner.reqs) != 1 || a.Update.Error != "" {
		t.Fatalf("update did not resume after tasks finished: quit=%v reqs=%d err=%s", quit, len(runner.reqs), a.Update.Error)
	}
}

func TestAutoUpdaterEnablingAutomaticInstallOnFoundUpdateStartsChain(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	payload := "verified-update!"
	h := sha256.Sum256([]byte(payload))
	runner := &installRunner{}
	u := NewAutoUpdater(a, runner, "0.2.2", "amd64")
	a.Updates = u
	u.client.HTTP.Transport = updateTransport{payload: payload, checksum: hex.EncodeToString(h[:])}
	quit := false
	a.OnQuitConfirmed = func() { quit = true }
	u.Check()
	if !a.Update.Available || a.Update.Kind != "" || quit || len(runner.reqs) != 0 {
		t.Fatalf("manual mode should not download automatically: %+v", a.Update)
	}
	if err := u.SetAutoInstall(true); err != nil {
		t.Fatal(err)
	}
	if !quit || !a.Update.Auto || len(runner.reqs) != 1 || a.Update.Error != "" {
		t.Fatalf("enabling auto install did not start chain: quit=%v reqs=%d update=%+v", quit, len(runner.reqs), a.Update)
	}
	script := decodedInstallScript(t, runner.reqs[0])
	if !strings.Contains(script, "@('/S', ('/D=' + $target))") {
		t.Fatal("auto chain did not request silent install")
	}
}

func TestAutoUpdaterManualCheckReportsUpToDateAndSilentCheckStaysQuiet(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	runner := &installRunner{}
	u := NewAutoUpdater(a, runner, "0.2.3", "amd64")
	a.Updates = u
	// Fixture's latest release is v0.2.3, equal to current version.
	u.client.HTTP.Transport = updateTransport{payload: "x", checksum: strings.Repeat("0", 64)}
	u.Check()
	if a.Update.Available || a.Update.Error != "" || !a.Update.Checked || !a.Update.UpToDate || a.Update.Checking {
		t.Fatalf("manual up-to-date state missing: %+v", a.Update)
	}
	if len(runner.reqs) != 0 {
		t.Fatal("up-to-date check launched installer")
	}
	// A silent startup check must not show the manual "up to date" banner.
	a.Update = UpdateInfo{}
	u.checked = false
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
