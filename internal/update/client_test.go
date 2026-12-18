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
)

type memoryTransport struct{ files map[string][]byte }

func (m memoryTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := m.files[r.URL.String()]
	if !ok {
		return &http.Response{StatusCode: 404, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader("missing")), Request: r}, nil
	}
	return &http.Response{StatusCode: 200, Status: "200 OK", ContentLength: int64(len(body)), Body: io.NopCloser(strings.NewReader(string(body))), Request: r}, nil
}

func fixture(t *testing.T, arch, payload string) (*Client, string, string) {
	t.Helper()
	h := sha256.Sum256([]byte(payload))
	sum := hex.EncodeToString(h[:])
	name := "LiteWSL-Setup-0.2.3.exe"
	if arch == "arm64" {
		name = "LiteWSL-Setup-0.2.3-arm64.exe"
	}
	base := "https://github.com/" + repository + "/releases/download/v0.2.3/"
	meta := `{"tag_name":"v0.2.3","body":"Notes","assets":[{"name":"` + name + `","browser_download_url":"` + base + name + `","size":` + itoa(len(payload)) + `},{"name":"SHA256SUMS.txt","browser_download_url":"` + base + `SHA256SUMS.txt","size":80}]}`
	c := New("0.2.2", arch, t.TempDir())
	c.HTTP.Transport = memoryTransport{files: map[string][]byte{
		latestURL: []byte(meta), base + name: []byte(payload), base + "SHA256SUMS.txt": []byte(sum + "  " + name + "\n"),
	}}
	return c, sum, name
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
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
