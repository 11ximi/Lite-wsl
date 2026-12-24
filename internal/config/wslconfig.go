package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/11ximi/lite-kit/atomicfile"
)

func WSLConfigPath(home string) string { return filepath.Join(home, ".wslconfig") }

// MaxConfigBytes 是单份配置的上限：.wslconfig 与 wsl.conf 都远小于该值。
const MaxConfigBytes = 1 << 20

func LoadFile(path string) (*Document, bool, error) {
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		d, _ := Parse(nil)
		return d, false, nil
	}
	if e != nil {
		return nil, false, fmt.Errorf("读取 %s: %w", path, e)
	}
	if len(b) > MaxConfigBytes {
		return nil, false, fmt.Errorf("%s: 配置超过 1 MiB，拒绝载入", path)
	}
	d, e := Parse(b)
	if e != nil {
		return nil, false, fmt.Errorf("%s: %w", path, e)
	}
	return d, true, nil
}

// SaveFile 先备份已有文件，再以临时文件原子替换；权限保持仅当前用户可读写。
func SaveFile(path string, d *Document) (string, error) { return saveFile(path, d, nil) }

func saveFile(path string, d *Document, precheck func() error) (string, error) {
	if d == nil {
		return "", errors.New("配置为空")
	}
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return "", e
	}
	content := d.Bytes()
	if len(content) > MaxConfigBytes {
		return "", errors.New("配置超过 1 MiB")
	}
	backup := ""
	if old, e := os.ReadFile(path); e == nil {
		backup = fmt.Sprintf("%s.bak-%d", path, time.Now().UnixNano())
		if e := os.WriteFile(backup, old, 0600); e != nil {
			return "", fmt.Errorf("备份失败: %w", e)
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return "", e
	}
	// 任何一步失败都移除本次备份，不留下与写入结果不一致的备份文件。
	discard := func() {
		if backup != "" {
			_ = os.Remove(backup)
		}
	}
	if e := atomicfile.WriteFileWith(path, content, atomicfile.Options{
		DirPerm:  0o700,
		FilePerm: 0o600,
		Rename: func(src, dst string) error {
			// 冲突校验放到 rename 之前：临时文件已就绪，窗口尽可能小。
			if precheck != nil {
				if err := precheck(); err != nil {
					return err
				}
			}
			return os.Rename(src, dst)
		},
	}); e != nil {
		discard()
		return "", e
	}
	return backup, nil
}

func SaveFileChecked(path string, doc *Document, original []byte, existed bool) (string, error) {
	verify := func() error {
		current, e := os.ReadFile(path)
		if e != nil && !errors.Is(e, os.ErrNotExist) {
			return e
		}
		if (e == nil) != existed || !bytes.Equal(current, original) {
			return errors.New("配置已被外部修改，请重新读取后合并")
		}
		return nil
	}
	// 读写前后各比对一次：载入时的原文与落盘前的实际内容都必须一致。
	if e := verify(); e != nil {
		return "", e
	}
	return saveFile(path, doc, verify)
}
