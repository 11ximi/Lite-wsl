package update

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"lite-wsl/internal/platform"
)

type fakeRunner struct{ req platform.Request }

func (f *fakeRunner) Run(_ context.Context, req platform.Request) (platform.Result, error) {
	f.req = req
	return platform.Result{}, nil
}

func TestInstallHandsOffToInteractiveInstallerViaWaitingHelper(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "LiteWSL-Setup-0.2.3.exe")
	payload := []byte("verified-installer")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(payload)
	pkg := Package{Path: path, SHA256: hex.EncodeToString(h[:]), Size: int64(len(payload))}
	r := &fakeRunner{}
	if err := Install(context.Background(), r, pkg, false); err != nil {
		t.Fatal(err)
	}
	if !r.req.Detached || !strings.HasSuffix(strings.ToLower(r.req.Program), "powershell.exe") {
		t.Fatalf("%+v", r.req)
	}
	var encoded string
	for i, arg := range r.req.Args {
		if arg == "-EncodedCommand" && i+1 < len(r.req.Args) {
			encoded = r.req.Args[i+1]
		}
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	script := strings.TrimSuffix(string(decodeUTF16(raw)), "\x00")
	for _, want := range []string{"Start-Process", "/D=", "WaitForExit", "Get-FileHash", path, pkg.SHA256, "Remove-Item"} {
		if !strings.Contains(script, want) {
			t.Fatalf("helper missing %q: %s", want, script)
		}
	}
	if strings.Contains(script, "@('/S'") || strings.Contains(script, "Updated Lite WSL executable") {
		t.Fatalf("manual install unexpectedly runs silent/restart branch: %s", script)
	}
	if strings.Contains(script, "taskkill") || strings.Contains(script, "Stop-Process") {
		t.Fatal("updater must not terminate applications")
	}
	// Tampering between download and launch must fail before PowerShell is started.
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	other := &fakeRunner{}
	if err := Install(context.Background(), other, pkg, false); err == nil || other.req.Program != "" {
		t.Fatal("tampered installer was handed to OS")
	}
}

func decodeScript(t *testing.T, req platform.Request) string {
	t.Helper()
	var encoded string
	for i, arg := range req.Args {
		if arg == "-EncodedCommand" && i+1 < len(req.Args) {
			encoded = req.Args[i+1]
		}
	}
	if encoded == "" {
		t.Fatal("missing encoded PowerShell")
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(string(decodeUTF16(raw)), "\x00")
}

func TestInstallAutomaticRunsSilentAndRelaunches(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "LiteWSL-Setup-0.2.3.exe")
	payload := []byte("verified-installer")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(payload)
	pkg := Package{Path: path, SHA256: hex.EncodeToString(h[:]), Size: int64(len(payload))}
	r := &fakeRunner{}
	if err := Install(context.Background(), r, pkg, true); err != nil {
		t.Fatal(err)
	}
	if !r.req.Detached {
		t.Fatalf("helper must detach: %+v", r.req)
	}
	script := decodeScript(t, r.req)
	for _, want := range []string{"@('/S', ('/D=' + $target))", "WaitForExit", "Get-FileHash", "Updated Lite WSL executable is missing.", "$updated = Join-Path $target 'lite-wsl.exe'", "Start-Process -FilePath $updated -WorkingDirectory $target", "Remove-Item -LiteralPath $installer -Force"} {
		if !strings.Contains(script, want) {
			t.Fatalf("automatic helper missing %q: %s", want, script)
		}
	}
	if strings.Contains(script, "taskkill") || strings.Contains(script, "Stop-Process") {
		t.Fatal("automatic update must wait for exit instead of terminating processes")
	}
}

func decodeUTF16(b []byte) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[i*2:])
	}
	return string(utf16.Decode(u))
}

func TestPowerShellQuotesSingleQuotes(t *testing.T) {
	if got := psLiteral(`C:\It's\app.exe`); got != `'C:\It''s\app.exe'` {
		t.Fatal(got)
	}
	_ = hex.EncodeToString
}
