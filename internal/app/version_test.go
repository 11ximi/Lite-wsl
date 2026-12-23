package app

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"lite-wsl/internal/i18n"
)

// TestDisplayedVersionMatchesManifest keeps the settings footer, the installer and
// mygo.json from drifting apart, since all three carry the release number.
func TestDisplayedVersionMatchesManifest(t *testing.T) {
	raw, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct{ Version string }
	if err := json.Unmarshal(raw, &manifest); err != nil || manifest.Version == "" {
		t.Fatalf("mygo.json version: %v", err)
	}
	if Version != manifest.Version {
		t.Fatalf("update client version %q != manifest %q", Version, manifest.Version)
	}
	for _, lang := range []string{"zh", "en"} {
		if tag := i18n.T(lang, "settings.versionTag"); !strings.Contains(tag, manifest.Version) {
			t.Fatalf("%s version tag %q does not carry %s", lang, tag, manifest.Version)
		}
	}
	for _, path := range []string{"../../installer/lite-wsl.nsi", "../../scripts/build-installer-nsis.sh"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), manifest.Version) {
			t.Fatalf("%s does not mention %s", path, manifest.Version)
		}
	}
}

// TestWindowsArtifactNamesStayConsistent guards the executable, icon and
// uninstaller names against drifting apart from the manifest and installers.
func TestWindowsArtifactNamesStayConsistent(t *testing.T) {
	raw, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Name      string
		Resources []string
		Windows   struct {
			DisplayName    string
			InstallDirName string
			Icon           string
		}
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Name != "LiteWsl" || manifest.Windows.InstallDirName != "LiteWsl" {
		t.Fatalf("manifest names = %q / %q, want LiteWsl", manifest.Name, manifest.Windows.InstallDirName)
	}
	if manifest.Windows.DisplayName != "Lite WSL" {
		t.Fatalf("Windows display name = %q, want Lite WSL", manifest.Windows.DisplayName)
	}
	if manifest.Windows.Icon != "assets/LiteWsl.ico" {
		t.Fatalf("Windows icon = %q, want assets/LiteWsl.ico", manifest.Windows.Icon)
	}
	if !strings.Contains(strings.Join(manifest.Resources, "\n"), "assets/LiteWsl.ico") {
		t.Fatalf("manifest resources = %q, want assets/LiteWsl.ico", manifest.Resources)
	}
	for path, wants := range map[string][]string{
		"../../installer/lite-wsl.nsi": {
			`!define APP_EXE "LiteWsl.exe"`,
			`!define APP_ICON "LiteWsl.ico"`,
			`!define APP_UNINSTALL "LiteWslUninstall.exe"`,
			`!define LEGACY_APP_EXE "lite-wsl.exe"`,
		},
		"../../installer/lite-wsl.iss": {
			`#define MyAppExeName "LiteWsl.exe"`,
			`SetupIconFile=LiteWsl.ico`,
			`Source: "{#MyAppExeName}"`,
			`Source: "LiteWsl.ico"`,
		},
		"../../scripts/build-windows.sh": {
			`target="$out_dir/LiteWsl.exe"`,
			`mv -f "$task_app_dir/LiteWsl.exe" "$target"`,
		},
		"../../scripts/build-installer-nsis.sh": {
			`dist/candidate/LiteWsl.exe`,
			`dist/candidate/LiteWsl.ico`,
			`installed="$install_dir/LiteWsl.exe"`,
		},
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(string(data), want) {
				t.Errorf("%s does not contain %q", path, want)
			}
		}
	}
}
