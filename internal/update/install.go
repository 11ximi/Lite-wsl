package update

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"lite-wsl/internal/platform"
)

func psLiteral(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// installScript waits for this app to exit without terminating any process, then runs the
// NSIS installer silently into the existing directory and relaunches the updated program.
// Both manual and automatic update flows use this one-click handoff; no wizard pages.
func installScript(pkg Package, executable string, pid int) string {
	installAction := `  $result = Start-Process -FilePath $installer -ArgumentList @('/S', ('/D=' + $target)) -PassThru -Wait
  if ($result.ExitCode -ne 0) { throw ('Installer exited with code ' + $result.ExitCode) }
  $updated = Join-Path $target 'lite-wsl.exe'
  if (-not (Test-Path -LiteralPath $updated -PathType Leaf)) { throw 'Updated Lite WSL executable is missing.' }
  Start-Process -FilePath $updated -WorkingDirectory $target
  Remove-Item -LiteralPath $installer -Force`
	return fmt.Sprintf(`$ErrorActionPreference = 'Stop'
$installer = %s
$app = %s
$target = %s
$expected = %s
try {
  $parent = Get-Process -Id %d -ErrorAction SilentlyContinue
  if ($null -ne $parent) {
    if (-not [string]::Equals($parent.Path, $app, [StringComparison]::OrdinalIgnoreCase)) { throw 'Update parent process changed.' }
    if (-not $parent.WaitForExit(120000)) { throw 'Lite WSL did not exit. Run the downloaded installer after exiting it.' }
  }
  if ((Get-FileHash -LiteralPath $installer -Algorithm SHA256).Hash.ToLowerInvariant() -ne $expected) { throw 'Installer SHA-256 mismatch.' }
%s
} catch {
  $_.Exception.Message | Out-File -LiteralPath ($installer + '.error.txt') -Encoding utf8
  Add-Type -AssemblyName System.Windows.Forms
  [System.Windows.Forms.MessageBox]::Show($_.Exception.Message, 'Lite WSL update') | Out-Null
  exit 1
}
`, psLiteral(pkg.Path), psLiteral(executable), psLiteral(filepath.Dir(executable)), psLiteral(pkg.SHA256), pid, installAction)
}

func encodedCommand(s string) string {
	units := utf16.Encode([]rune(s))
	b := make([]byte, len(units)*2)
	for i, u := range units {
		binary.LittleEndian.PutUint16(b[2*i:], u)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// Install starts only the waiting helper. The caller quits through its existing lifecycle
// after this succeeds; a launch failure leaves the current application running.
func Install(ctx context.Context, runner platform.Runner, pkg Package) error {
	if err := pkg.Verify(); err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	_, err = runner.Run(ctx, platform.Request{
		Program:  filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
		Args:     []string{"-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-EncodedCommand", encodedCommand(installScript(pkg, executable, os.Getpid()))},
		Detached: true,
	})
	return err
}
