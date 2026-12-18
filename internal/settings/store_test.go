package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultsCorruptionAndAtomicSave(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	v, e := s.Load()
	if e != nil || v.Language != "zh" || v.PollSeconds != 2 {
		t.Fatalf("%v %+v", e, v)
	}
	v.Language = "en"
	v.Theme = "dark"
	v.PollSeconds = 9
	if e := s.Save(v); e != nil {
		t.Fatal(e)
	}
	got, _ := s.Load()
	if got != v {
		t.Fatalf("%+v", got)
	}
	if e := os.WriteFile(s.Path, []byte("{broken"), 0600); e != nil {
		t.Fatal(e)
	}
	got, e = s.Load()
	if e == nil || !strings.Contains(e.Error(), "已备份") {
		t.Fatalf("%v", e)
	}
	if got.Language != "zh" {
		t.Fatalf("损坏设置应回退默认: %+v", got)
	}
	files, _ := filepath.Glob(s.Path + ".corrupt-*")
	if len(files) != 1 {
		t.Fatalf("备份缺失 %v", files)
	}
	bad := Defaults()
	bad.PollSeconds = 1
	if s.Save(bad) == nil {
		t.Fatal("非法设置应被拒绝")
	}
}

func TestAutoCheckDefaultsOnAndPersistsExplicitOff(t *testing.T) {
	s := NewStore(t.TempDir())
	if err := os.WriteFile(s.Path, []byte(`{"language":"en","theme":"dark","closeToTray":true,"terminalCommand":"auto","pollSeconds":5}`), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := s.Load()
	if err != nil || !v.AutoCheckUpdates || v.AutoInstallUpdates {
		t.Fatalf("legacy settings should keep automatic checks on and auto install off: %+v %v", v, err)
	}
	v.AutoCheckUpdates = false
	v.AutoInstallUpdates = true
	if err := s.Save(v); err != nil {
		t.Fatal(err)
	}
	v, err = s.Load()
	if err != nil || v.AutoCheckUpdates || !v.AutoInstallUpdates {
		t.Fatalf("automatic install preference did not round-trip: %+v %v", v, err)
	}
}
