package backups

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDescribeAddLoadAndFindByPath(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "ubuntu.tar")
	if err := os.WriteFile(archive, []byte("archive-content"), 0600); err != nil {
		t.Fatal(err)
	}
	entry, err := Describe(archive, "Ubuntu", "id-1")
	if err != nil {
		t.Fatal(err)
	}
	if entry.Size != int64(len("archive-content")) || len(entry.SHA256) != 64 || entry.Distro != "Ubuntu" {
		t.Fatalf("entry=%+v", entry)
	}
	store := NewStore(filepath.Join(dir, "backups.json"))
	if err := store.Add(entry); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil || len(loaded) != 1 || loaded[0].SHA256 != entry.SHA256 {
		t.Fatalf("loaded=%+v err=%v", loaded, err)
	}
	if got, ok := FindByPath(loaded, strings.ToUpper(archive)); !ok || got.ID != entry.ID {
		t.Fatalf("find=%+v ok=%v", got, ok)
	}
	// 同路径再次导出只保留最新记录。
	if err := os.WriteFile(archive, []byte("new-archive"), 0600); err != nil {
		t.Fatal(err)
	}
	entry2, err := Describe(archive, "Ubuntu", "id-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Add(entry2); err != nil {
		t.Fatal(err)
	}
	loaded, _ = store.Load()
	if len(loaded) != 1 || loaded[0].SHA256 != entry2.SHA256 {
		t.Fatalf("latest not replaced: %+v", loaded)
	}
}

func TestHistoryLimitAndInvalidEntries(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(filepath.Join(dir, "backups.json"))
	for i := 0; i < MaxHistory+5; i++ {
		path := filepath.Join(dir, "a"+string(rune('a'+i%26))+".tar")
		e := Entry{ID: string(rune('A' + i%26)), Distro: "Ubuntu", Path: path, Size: 1, SHA256: strings.Repeat("a", 64)}
		if err := store.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) > MaxHistory {
		t.Fatalf("history not limited: %d", len(loaded))
	}
	if err := store.Add(Entry{Path: "x", SHA256: "bad"}); err == nil {
		t.Fatal("invalid entry accepted")
	}
	if err := os.WriteFile(store.Path, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(); err == nil {
		t.Fatal("corrupt history should report error")
	}
}

func TestHashFileRejectsDirectory(t *testing.T) {
	if _, _, err := HashFile(t.TempDir()); err == nil {
		t.Fatal("directory accepted as archive")
	}
}
