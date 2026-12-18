package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"lite-wsl/internal/platform"
	"lite-wsl/internal/update"
	"lite-wsl/internal/wsl"
)

type updateTransport struct {
	payload  string
	checksum string
}

func (t updateTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body := ""
	switch {
	case strings.HasSuffix(r.URL.Path, "/releases/latest"):
		body = `{"tag_name":"v0.2.3","body":"release notes","assets":[{"name":"LiteWSL-Setup-0.2.3.exe","browser_download_url":"https://github.com/11ximi/Lite-wsl/releases/download/v0.2.3/LiteWSL-Setup-0.2.3.exe","size":` + "16" + `},{"name":"SHA256SUMS.txt","browser_download_url":"https://github.com/11ximi/Lite-wsl/releases/download/v0.2.3/SHA256SUMS.txt","size":80}]}`
	case strings.HasSuffix(r.URL.Path, "SHA256SUMS.txt"):
		body = t.checksum + "  LiteWSL-Setup-0.2.3.exe\n"
	case strings.HasSuffix(r.URL.Path, ".exe"):
		body = t.payload
	default:
		return &http.Response{StatusCode: 404, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader("missing"))}, nil
	}
	return &http.Response{StatusCode: 200, Status: "200 OK", ContentLength: int64(len(body)), Body: io.NopCloser(strings.NewReader(body))}, nil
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
	if !a.Update.Available || a.Update.Version != "0.2.3" || a.Update.Notes != "release notes" {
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
	u.Install()
	if !quit || len(runner.reqs) != 1 || !runner.reqs[0].Detached {
		t.Fatalf("quit=%v reqs=%+v err=%s", quit, runner.reqs, a.Update.Error)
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
	u.Install()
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
