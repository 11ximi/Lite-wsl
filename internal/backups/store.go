package backups

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const MaxHistory = 200

// Entry 是一次成功导出的归档清单记录，用于备份历史和导入前/按需校验。
type Entry struct {
	ID        string `json:"id"`
	Distro    string `json:"distro"`
	DistroID  string `json:"distroId,omitempty"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	CreatedAt string `json:"createdAt"`
}

// Store 以原子写入保存备份历史 JSON；不触碰归档文件本身。
type Store struct {
	Path string
	mu   sync.Mutex
}

func NewStore(path string) *Store { return &Store{Path: path} }

func validEntry(e Entry) bool {
	if strings.TrimSpace(e.Path) == "" || e.Size < 0 || len(e.SHA256) != sha256.Size*2 {
		return false
	}
	if _, err := hex.DecodeString(e.SHA256); err != nil {
		return false
	}
	return true
}

func (s *Store) loadLocked() ([]Entry, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []Entry
	if err := json.Unmarshal(b, &entries); err != nil {
		return nil, fmt.Errorf("备份历史文件损坏: %w", err)
	}
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if validEntry(e) {
			out = append(out, e)
		}
	}
	return out, nil
}

func (s *Store) saveLocked(entries []Entry) error {
	if len(entries) > MaxHistory {
		entries = entries[len(entries)-MaxHistory:]
	}
	if dir := filepath.Dir(s.Path); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(s.Path), ".backups-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}

func (s *Store) Load() ([]Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

func (s *Store) Save(entries []Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(entries)
}

// Add 追加一条清单记录并限制历史上限；同一路径的新记录保留最新一条。
func (s *Store) Add(e Entry) error {
	if !validEntry(e) {
		return errors.New("备份清单记录无效")
	}
	if e.ID == "" {
		e.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	if e.CreatedAt == "" {
		e.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := s.loadLocked()
	if err != nil {
		return err
	}
	path := filepath.Clean(e.Path)
	filtered := entries[:0]
	for _, old := range entries {
		if strings.EqualFold(filepath.Clean(old.Path), path) {
			continue
		}
		filtered = append(filtered, old)
	}
	filtered = append(filtered, e)
	return s.saveLocked(filtered)
}

// FindByPath 返回与 path 匹配的最近一条备份清单记录（Windows 路径不区分大小写）。
func FindByPath(entries []Entry, path string) (Entry, bool) {
	path = filepath.Clean(path)
	for i := len(entries) - 1; i >= 0; i-- {
		if strings.EqualFold(filepath.Clean(entries[i].Path), path) {
			return entries[i], true
		}
	}
	return Entry{}, false
}

// HashFile 流式计算归档大小与 SHA-256，不修改源文件。
func HashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", 0, err
	}
	if !st.Mode().IsRegular() {
		return "", 0, errors.New("归档不是普通文件")
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// Describe 计算导出文件的清单信息，不信任任何调用方传入的大小或校验值。
func Describe(path, distro, distroID string) (Entry, error) {
	sum, size, err := HashFile(path)
	if err != nil {
		return Entry{}, err
	}
	clean := filepath.Clean(path)
	return Entry{
		ID:        fmt.Sprintf("%s-%d", sum[:12], time.Now().UnixNano()),
		Distro:    distro,
		DistroID:  distroID,
		Path:      clean,
		Size:      size,
		SHA256:    sum,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}, nil
}
