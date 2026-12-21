package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type memoryTransport struct{ files map[string][]byte }

func (m memoryTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.String() == releasePageURL {
		return &http.Response{
			StatusCode: http.StatusFound, Status: "302 Found",
			Header: http.Header{"Location": []string{"https://github.com/" + repository + "/releases/tag/v0.2.3"}},
			Body:   io.NopCloser(strings.NewReader("")), Request: r,
		}, nil
	}
	body, ok := m.files[r.URL.String()]
	if !ok {
		return &http.Response{StatusCode: 404, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader("missing")), Request: r}, nil
	}
	respBody := io.NopCloser(strings.NewReader(string(body)))
	if r.Method == http.MethodHead {
		respBody = http.NoBody
	}
	return &http.Response{StatusCode: 200, Status: "200 OK", ContentLength: int64(len(body)), Body: respBody, Request: r}, nil
}

func fixture(t *testing.T, arch, payload string) (*Client, string, string) {
	t.Helper()
	h := sha256.Sum256([]byte(payload))
	sum := hex.EncodeToString(h[:])
	name := "LiteWSL-Setup-0.2.3.exe"
	if arch == "arm64" {
		name = "LiteWSL-Setup-0.2.3-arm64.exe"
	}
	base := releaseDownloadBase + "v0.2.3/"
	page := "https://github.com/" + repository + "/releases/tag/v0.2.3"
	c := New("0.2.2", arch, t.TempDir())
	c.HTTP.Transport = memoryTransport{files: map[string][]byte{
		page:                    []byte("<html>release</html>"),
		base + name:             []byte(payload),
		base + "SHA256SUMS.txt": []byte(sum + "  " + name + "\n"),
	}}
	return c, sum, name
}

func TestStableReleaseChecksArchitectureChecksumAndDownload(t *testing.T) {
	c, sum, name := fixture(t, "amd64", "installer-payload")
	r, err := c.Check(context.Background())
	if err != nil || r == nil || r.Version != "0.2.3" || r.SHA256 != sum || r.Name != name {
		t.Fatalf("release=%+v err=%v", r, err)
	}
	pkg, err := c.Download(context.Background(), *r)
	if err != nil {
		t.Fatal(err)
	}
	if err := pkg.Verify(); err != nil {
		t.Fatal(err)
	}
	if pkg.Size != int64(len("installer-payload")) {
		t.Fatalf("size=%d", pkg.Size)
	}
	data, _ := os.ReadFile(pkg.Path)
	if string(data) != "installer-payload" {
		t.Fatal("payload mismatch")
	}
	if err := os.WriteFile(pkg.Path, []byte("tampered-installer"), 0600); err != nil {
		t.Fatal(err)
	}
	if pkg.Verify() == nil {
		t.Fatal("tampered installer accepted")
	}
}

func TestRejectsPreviewsOlderVersionsWrongArchAndBadChecksums(t *testing.T) {
	if ok, err := newer("0.2.2", "0.2.2"); err != nil || ok {
		t.Fatal("equal considered new")
	}
	if ok, err := newer("0.2.10", "0.2.9"); err != nil || !ok {
		t.Fatal(err)
	}
	for _, bad := range []string{"v0.2.3-beta.1", "v01.2.3", "0.2.3.1", "v1.2.3;whoami"} {
		if _, err := version(bad); err == nil {
			t.Fatalf("accepted insecure version %q", bad)
		}
	}
	c, _, _ := fixture(t, "arm64", "payload")
	r, err := c.Check(context.Background())
	if err != nil || r == nil || !strings.Contains(r.Name, "arm64") {
		t.Fatalf("%+v %v", r, err)
	}
	c.Arch = "386"
	if _, err := c.Check(context.Background()); err == nil {
		t.Fatal("missing architecture manifest accepted")
	}
	c, sum, _ := fixture(t, "amd64", "payload")
	r, _ = c.Check(context.Background())
	tamper, _ := hex.DecodeString(sum)
	tamper[0] ^= 1
	r.SHA256 = hex.EncodeToString(tamper)
	if _, err := c.Download(context.Background(), *r); err == nil {
		t.Fatal("wrong checksum accepted")
	}
	entries, _ := os.ReadDir(c.CacheDir)
	if len(entries) != 0 {
		t.Fatalf("failed download left staging files: %v", entries)
	}
}

func TestRedirectMustStayOnReleaseHost(t *testing.T) {
	policy := New("0.2.2", "amd64", "").HTTP.CheckRedirect
	via := func(h string) []*http.Request {
		old := &url.URL{Scheme: "https", Host: "github.com"}
		next := &url.URL{Scheme: "https", Host: h}
		return []*http.Request{{URL: old}, {URL: next}}
	}
	for _, host := range []string{"github.com", "release-assets.githubusercontent.com"} {
		if err := policy(via(host)[1], via(host)); err != nil {
			t.Fatal(err)
		}
	}
	for _, host := range []string{"evil.example", "github.com.evil.example", "127.0.0.1"} {
		if policy(via(host)[1], via(host)) == nil {
			t.Fatalf("redirect to %s accepted", host)
		}
	}
}

// Compile-time check that path traversal is not accepted as the staged filename.
func TestInvalidPackageNames(t *testing.T) {
	c := New("0.2.2", "amd64", t.TempDir())
	if _, err := c.Download(context.Background(), Release{Tag: "v1.0.0", URL: "https://github.com/" + repository + "/releases/download/v1.0.0/bad.exe", Name: "../bad.exe", Size: 1, SHA256: strings.Repeat("a", 64)}); err == nil {
		t.Fatal("path traversal accepted")
	}
}

type flakyTransport struct {
	base      memoryTransport
	failCount int
	calls     int
}

func (f *flakyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if strings.HasSuffix(r.URL.Path, ".exe") {
		f.calls++
		if f.calls <= f.failCount {
			return nil, io.ErrUnexpectedEOF
		}
	}
	return f.base.RoundTrip(r)
}

type progressEvent struct {
	done, total int64
	attempt     int
}

func TestDownloadRetriesInterruptedTransferAndReportsRealProgress(t *testing.T) {
	c, _, _ := fixture(t, "amd64", "installer-payload")
	c.RetryDelay = 0
	r, err := c.Check(context.Background())
	if err != nil || r == nil {
		t.Fatalf("release=%+v err=%v", r, err)
	}
	transport := &flakyTransport{base: c.HTTP.Transport.(memoryTransport), failCount: 2}
	c.HTTP.Transport = transport
	var events []progressEvent
	pkg, err := c.DownloadWithProgress(context.Background(), *r, func(done, total int64, attempt int) {
		events = append(events, progressEvent{done, total, attempt})
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := pkg.Verify(); err != nil {
		t.Fatal(err)
	}
	if transport.calls != 3 {
		t.Fatalf("expected 3 download attempts, got %d", transport.calls)
	}
	wantAttempts := []int{1, 2, 3}
	seen := map[int]bool{}
	for _, ev := range events {
		if ev.total != int64(len("installer-payload")) {
			t.Fatalf("progress total=%d", ev.total)
		}
		if ev.attempt < 1 || ev.attempt > 3 {
			t.Fatalf("invalid attempt: %+v", ev)
		}
		seen[ev.attempt] = true
		if ev.done < 0 || ev.done > ev.total {
			t.Fatalf("invalid bytes: %+v", ev)
		}
	}
	for _, a := range wantAttempts {
		if !seen[a] {
			t.Fatalf("attempt %d emitted no progress: %+v", a, events)
		}
	}
	if events[len(events)-1].done != int64(len("installer-payload")) || events[len(events)-1].attempt != 3 {
		t.Fatalf("missing final progress event: %+v", events)
	}
	entries, _ := os.ReadDir(c.CacheDir)
	if len(entries) != 1 {
		t.Fatalf("retry left staging directories: %v", entries)
	}
}

func TestDownloadStopsAfterThreeInterruptedAttempts(t *testing.T) {
	c, _, _ := fixture(t, "amd64", "installer-payload")
	c.RetryDelay = 0
	r, err := c.Check(context.Background())
	if err != nil || r == nil {
		t.Fatal(err)
	}
	transport := &flakyTransport{base: c.HTTP.Transport.(memoryTransport), failCount: 99}
	c.HTTP.Transport = transport
	if _, err := c.Download(context.Background(), *r); err == nil || !strings.Contains(err.Error(), "after 3 attempts") {
		t.Fatalf("unexpected error: %v", err)
	}
	if transport.calls != 3 {
		t.Fatalf("calls=%d", transport.calls)
	}
	entries, _ := os.ReadDir(c.CacheDir)
	if len(entries) != 0 {
		t.Fatalf("failed attempts left staging directories: %v", entries)
	}
}

func TestChecksumMismatchIsNotRetried(t *testing.T) {
	c, sum, _ := fixture(t, "amd64", "installer-payload")
	c.RetryDelay = 0
	r, err := c.Check(context.Background())
	if err != nil || r == nil {
		t.Fatal(err)
	}
	tampered, _ := hex.DecodeString(sum)
	tampered[0] ^= 1
	r.SHA256 = hex.EncodeToString(tampered)
	transport := &flakyTransport{base: c.HTTP.Transport.(memoryTransport)}
	c.HTTP.Transport = transport
	if _, err := c.DownloadWithProgress(context.Background(), *r, func(int64, int64, int) {}); err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("unexpected error: %v", err)
	}
	if transport.calls != 1 {
		t.Fatalf("checksum mismatch was retried: calls=%d", transport.calls)
	}
	entries, _ := os.ReadDir(c.CacheDir)
	if len(entries) != 0 {
		t.Fatalf("checksum failure left staging files: %v", entries)
	}
}

type flakyMetadataTransport struct {
	base      memoryTransport
	failCount int
	calls     int
}

func (f *flakyMetadataTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if strings.HasSuffix(r.URL.Path, "/releases/latest") {
		f.calls++
		if f.calls <= f.failCount {
			return nil, io.ErrUnexpectedEOF
		}
	}
	return f.base.RoundTrip(r)
}

func TestCheckRetriesTransientMetadataEOF(t *testing.T) {
	c, _, _ := fixture(t, "amd64", "installer-payload")
	c.RetryDelay = 0
	transport := &flakyMetadataTransport{base: c.HTTP.Transport.(memoryTransport), failCount: 2}
	c.HTTP.Transport = transport
	r, err := c.Check(context.Background())
	if err != nil || r == nil || r.Version != "0.2.3" {
		t.Fatalf("release=%+v err=%v", r, err)
	}
	if transport.calls != 3 {
		t.Fatalf("metadata attempts=%d", transport.calls)
	}
}

func TestCheckStopsAfterThreeMetadataFailures(t *testing.T) {
	c, _, _ := fixture(t, "amd64", "installer-payload")
	c.RetryDelay = 0
	transport := &flakyMetadataTransport{base: c.HTTP.Transport.(memoryTransport), failCount: 99}
	c.HTTP.Transport = transport
	if _, err := c.Check(context.Background()); err == nil || !strings.Contains(err.Error(), "after 3 attempts") {
		t.Fatalf("unexpected error: %v", err)
	}
	if transport.calls != 3 {
		t.Fatalf("metadata attempts=%d", transport.calls)
	}
}

func TestClientTimeoutsTolerateSlowReleaseHosts(t *testing.T) {
	c := New("0.3.3", "amd64", t.TempDir())
	tr, ok := c.HTTP.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("unexpected transport %T", c.HTTP.Transport)
	}
	if tr.TLSHandshakeTimeout < 30*time.Second || tr.ResponseHeaderTimeout < 30*time.Second {
		t.Fatalf("metadata timeouts too short: tls=%s header=%s", tr.TLSHandshakeTimeout, tr.ResponseHeaderTimeout)
	}
}
