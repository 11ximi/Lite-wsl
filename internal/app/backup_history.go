package app

import (
	"context"
	"strings"

	"lite-wsl/internal/backups"
)

func (a *App) LoadBackupHistory() {
	a.BackupHistoryLoaded = true
	if a.BackupStore == nil {
		a.BackupHistory = nil
		a.BackupHistoryErr = ""
		return
	}
	entries, err := a.BackupStore.Load()
	if err != nil {
		a.BackupHistoryErr = err.Error()
		return
	}
	a.BackupHistoryErr = ""
	a.BackupHistory = entries
}

func (a *App) archiveVerifyMatches(path string) bool {
	return strings.EqualFold(strings.TrimSpace(a.ArchiveVerifyPath), strings.TrimSpace(path))
}

// VerifyArchive 只读计算归档 SHA-256 与大小，并与备份历史中的最近记录比对。
func (a *App) VerifyArchive(path string) {
	path = strings.TrimSpace(path)
	a.ArchiveVerifyGen++
	gen := a.ArchiveVerifyGen
	a.ArchiveVerifyPath, a.ArchiveVerifyMsg, a.ArchiveVerifyErr = path, "", ""
	if path == "" {
		a.ArchiveVerifyErr = a.t("Enter or choose an archive path first")
		a.ArchiveVerifying = false
		a.invalidate()
		return
	}
	if a.BackupStore != nil && !a.BackupHistoryLoaded {
		a.LoadBackupHistory()
	}
	entries := append([]backups.Entry(nil), a.BackupHistory...)
	a.ArchiveVerifying = true
	a.invalidate()
	type result struct {
		sum  string
		size int64
	}
	async(a, func(ctx context.Context) (result, error) {
		sum, size, err := backups.HashFile(path)
		return result{sum: sum, size: size}, err
	}, func(r result, err error) {
		if gen != a.ArchiveVerifyGen {
			return
		}
		a.ArchiveVerifying = false
		if err != nil {
			a.ArchiveVerifyErr = a.t("Archive verification failed: %s", err.Error())
			return
		}
		if entry, ok := backups.FindByPath(entries, path); ok {
			if entry.Size != r.size || !strings.EqualFold(entry.SHA256, r.sum) {
				a.ArchiveVerifyErr = a.t("Checksum mismatch: manifest %s / %s, file %s / %s", formatBytesIEC(uint64(max(entry.Size, 0))), shortHash(entry.SHA256), formatBytesIEC(uint64(max(r.size, 0))), shortHash(r.sum))
				return
			}
			a.ArchiveVerifyMsg = a.t("Verified: %s · SHA-256 %s (matches backup history)", formatBytesIEC(uint64(r.size)), shortHash(r.sum))
			return
		}
		a.ArchiveVerifyMsg = a.t("File readable: %s · SHA-256 %s (not in backup history)", formatBytesIEC(uint64(r.size)), shortHash(r.sum))
	})
}

func shortHash(s string) string {
	if len(s) > 16 {
		return s[:16] + "…"
	}
	return s
}
