package app

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func readVersionFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func goModRequires(t *testing.T, source string) map[string]string {
	t.Helper()
	requirements := map[string]string{}
	inBlock := false
	for _, actual := range strings.Split(source, "\n") {
		line := strings.TrimSpace(strings.SplitN(actual, "//", 2)[0])
		switch {
		case line == "":
			continue
		case line == "require (":
			inBlock = true
			continue
		case inBlock && line == ")":
			inBlock = false
			continue
		}
		fields := strings.Fields(line)
		if inBlock && len(fields) == 2 {
			requirements[fields[0]] = fields[1]
			continue
		}
		if len(fields) == 3 && fields[0] == "require" {
			requirements[fields[1]] = fields[2]
		}
	}
	if len(requirements) == 0 {
		t.Fatal("go.mod has no requirements")
	}
	return requirements
}

// TestMyGoVersionPinsStayInSync keeps the module, the pinned build CLI and the
// developer-facing version references on the same MyGo release.
func TestMyGoVersionPinsStayInSync(t *testing.T) {
	mod := goModRequires(t, readVersionFixture(t, "go.mod"))
	version := mod["github.com/egoist/mygo"]
	if !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?$`).MatchString(version) {
		t.Fatalf("go.mod pins invalid MyGo version %q", version)
	}

	cliPin := regexp.MustCompile(`github\.com/egoist/mygo/cmd/mygo@([^\s]+)`)
	for _, name := range []string{"scripts/build-windows.sh", "scripts/build-release-windows.ps1"} {
		source := readVersionFixture(t, name)
		pins := cliPin.FindAllStringSubmatch(source, -1)
		if len(pins) != 1 {
			t.Fatalf("%s must pin exactly one MyGo build CLI, found %d", name, len(pins))
		}
		if pins[0][1] != version {
			t.Fatalf("%s runs mygo@%s, but go.mod pins %s", name, pins[0][1], version)
		}
		if !strings.Contains(source, "mygo_nowebview") {
			t.Fatalf("%s must keep the mygo_nowebview native-UI tag", name)
		}
		if !regexp.MustCompile(`CGO_ENABLED\s*=\s*"?0"?`).MatchString(source) {
			t.Fatalf("%s must keep CGO_ENABLED=0", name)
		}
		if !strings.Contains(source, "-skip-installer") {
			t.Fatalf("%s must let MyGo produce the unpacked app for the project installers", name)
		}
	}
	if !strings.Contains(readVersionFixture(t, "scripts/build-windows.sh"), "windows/amd64") ||
		!strings.Contains(readVersionFixture(t, "scripts/build-release-windows.ps1"), `windows/$arch`) {
		t.Fatal("Windows build scripts no longer target MyGo's windows/<arch> platforms")
	}

	for _, name := range []string{"README.md", "AGENTS.md", "NOTICE", "docs/MIGRATION.md"} {
		if !strings.Contains(readVersionFixture(t, name), version) {
			t.Fatalf("%s does not mention MyGo %s", name, version)
		}
	}
}

// TestThirdPartyNoticesTrackGoModules prevents stale notices when a dependency
// or the pinned MyGo toolchain moves.
func TestThirdPartyNoticesTrackGoModules(t *testing.T) {
	requirements := goModRequires(t, readVersionFixture(t, "go.mod"))
	notices := readVersionFixture(t, "THIRD_PARTY_NOTICES.txt")

	listed := map[string]string{}
	headers := regexp.MustCompile(`(?m)^((?:github\.com|golang\.org)/[^\s]+) (v[^\s]+)$`)
	for _, match := range headers.FindAllStringSubmatch(notices, -1) {
		path := match[1]
		if previous, exists := listed[path]; exists && previous != match[2] {
			t.Fatalf("THIRD_PARTY_NOTICES.txt lists %s at both %s and %s", path, previous, match[2])
		}
		listed[path] = match[2]
	}
	for path, version := range requirements {
		if listed[path] != version {
			t.Fatalf("THIRD_PARTY_NOTICES.txt lists %s %q, go.mod requires %s", path, listed[path], version)
		}
	}
	for path, version := range listed {
		if requirements[path] != version {
			t.Fatalf("THIRD_PARTY_NOTICES.txt lists %s %s, which go.mod does not require", path, version)
		}
	}

	mygoVersion := requirements["github.com/egoist/mygo"]
	shaderSource := "github.com/egoist/mygo/tree/" + mygoVersion + "/internal/shader"
	if !strings.Contains(notices, shaderSource) {
		t.Fatalf("THIRD_PARTY_NOTICES.txt does not name the bundled shader source %s", shaderSource)
	}
}
