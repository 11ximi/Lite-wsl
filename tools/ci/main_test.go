package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/11ximi/lite-kit/packaging"
)

func TestLoadMetadataMatchesRepoManifest(t *testing.T) {
	root := filepath.Join("..", "..")
	cfg, err := packaging.LoadMetadata(root, func(string) string { return "" }, packaging.MetadataOptions{RequireChangelog: false})
	if err != nil {
		t.Fatalf("LoadMetadata failed: %v", err)
	}
	if cfg.Name != "LiteWsl" || cfg.Slug != "lite-wsl" || cfg.Identifier != "io.lite-wsl.desktop" {
		t.Fatalf("unexpected manifest metadata: %+v", cfg)
	}
	script := packaging.WindowsInstallerScript(cfg, `D:\out\lite-wsl-setup-amd64.exe`, []packaging.InstallerEntry{
		{Path: `C:\stage\LiteWsl.exe`},
	})
	if !strings.Contains(script, `LiteWsl.exe" --setup`) || !strings.Contains(script, `io.lite-wsl.desktop`) {
		t.Fatalf("unexpected installer script:\n%s", script)
	}
	if _, err := os.Stat(filepath.Join(root, "mygo.json")); err != nil {
		t.Fatal(err)
	}
}
