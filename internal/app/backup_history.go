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
		a.ArchiveVerifyErr = a.t("backup.verifyNeedPath")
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
			a.ArchiveVerifyErr = a.t("backup.verifyFailed", err.Error())
			return
		}
		if entry, ok := backups.FindByPath(entries, path); ok {
			if entry.Size != r.size || !strings.EqualFold(entry.SHA256, r.sum) {
				a.ArchiveVerifyErr = a.t("backup.verifyMismatch", formatBytesIEC(uint64(max(entry.Size, 0))), shortHash(entry.SHA256), formatBytesIEC(uint64(max(r.size, 0))), shortHash(r.sum))
				return
			}
			a.ArchiveVerifyMsg = a.t("backup.verifyOk", formatBytesIEC(uint64(r.size)), shortHash(r.sum))
			return
		}
		a.ArchiveVerifyMsg = a.t("backup.verifyNew", formatBytesIEC(uint64(r.size)), shortHash(r.sum))
	})
}

func shortHash(s string) string {
	if len(s) > 16 {
		return s[:16] + "…"
	}
	return s
}
