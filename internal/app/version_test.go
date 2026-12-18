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
