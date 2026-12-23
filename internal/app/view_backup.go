package app

import (
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func (a *App) viewBackup() {
	beginPageSignals(a)
	d := design()
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(a.t("page.backup"), a.t("desc.backup"), nil)
		ui.Dynamic(func() { _ = a.revisionSignal().Get(); a.viewBackupBody(d) })
		ui.Text(a.t("task.cancelHint")).Style(s.FontSize(captionSize), s.TextColor(d.Text3), s.Padding(0, 4))
		ui.Dynamic(func() { _ = a.revisionSignal().Get(); a.viewBackupHistory() })
	})
}

func (a *App) viewBackupBody(d designTokens) {
	a.viewBackupTabs()
	panel().Style(s.Gap(14)).Children(func() {
		switch a.BackupTab {
		case 0:
			sectionHeading(a.t("backup.importTitle"), a.t("backup.importHint"), "")
			ui.Text(a.t("backup.importNew")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
			separator()
			field("import-name", a.t("backup.name"), a.t("backup.nameHint"), &a.ImportName)
			a.pathField("import-dir", "import-directory", a.t("backup.dir"), a.t("backup.dirHint"), &a.ImportDir, "new-directory")
			a.pathField("import-archive", "import-file", a.t("backup.archive"), a.t("backup.archiveHint"), &a.ImportArchive, "open-tar")
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				actionButton(a.t("backup.verifyArchive"), "check", secondary).Disabled(a.ArchiveVerifying || strings.TrimSpace(a.ImportArchive) == "").OnClick(func() {
					a.VerifyArchive(a.ImportArchive)
					a.invalidate()
				})
				if a.ArchiveVerifying && a.archiveVerifyMatches(a.ImportArchive) {
					ui.Icon(iconSVG("refresh")).Style(s.FontSize(iconSm), s.TextColor(d.Accent), s.NoShrink(true))
					ui.Text(a.t("backup.verifying")).Style(s.FontSize(metaSize), s.TextColor(d.Text3), s.SingleLine(true))
				}
			})
			if a.archiveVerifyMatches(a.ImportArchive) {
				notice(a.ArchiveVerifyErr, true)
				notice(a.ArchiveVerifyMsg, false)
			}
		case 1:
			sectionHeading(a.t("backup.exportTitle"), a.t("backup.exportHint"), "")
			a.viewBackupTarget()
			a.pathField("export-path", "export-file", a.t("backup.archive"), a.t("backup.archiveHint"), &a.ExportPath, "save-tar")
		case 2:
			sectionHeading(a.t("backup.cloneTitle"), a.t("backup.cloneHint"), "")
			a.viewBackupTarget()
			field("clone-name", a.t("backup.name"), a.t("backup.nameHint"), &a.CloneName)
			a.pathField("clone-dir", "clone-directory", a.t("backup.dir"), a.t("backup.dirHint"), &a.CloneDir, "new-directory")
		}
		notice(a.BackupErr, true)
		notice(a.BackupMsg, false)
		separator()
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			switch a.BackupTab {
			case 0:
				actionButton(a.t("backup.import"), "install", primary).OnClick(func() { a.DoImport(); a.invalidate() })
			case 1:
				actionButton(a.t("backup.export"), "backup", primary).Disabled(!a.backupTargetAvailable()).OnClick(func() { a.DoExport(); a.invalidate() })
			case 2:
				actionButton(a.t("backup.clone"), "distros", primary).Disabled(!a.backupTargetAvailable()).OnClick(func() { a.DoClone(); a.invalidate() })
			}
		})
	})
}

func (a *App) viewBackupHistory() {
	if len(a.BackupHistory) == 0 && a.BackupHistoryErr == "" {
		return
	}
	d := design()
	panel().Style(s.Gap(10)).Children(func() {
		sectionHeading(a.t("backup.historyTitle"), a.t("backup.historyHint"), "")
		if a.BackupHistoryErr != "" {
			notice(a.BackupHistoryErr, true)
		}
		shown := 0
		for i := len(a.BackupHistory) - 1; i >= 0 && shown < 8; i-- {
			e := a.BackupHistory[i]
			shown++
			ui.Column().Key("backup-history-"+e.ID).Style(s.Width(s.Fill), s.Gap(4), s.Padding(8, 10), s.Radius(rowRadius), s.Background(d.WellBg)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(26), s.Height(26), s.Radius(chipRadius), s.Background(d.AccentSoft), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
						ui.Icon(iconSVG("backup")).Style(s.FontSize(iconSm), s.TextColor(d.Accent))
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
						ui.Textf("%s · %s", e.Distro, formatBytesIEC(uint64(max(e.Size, 0)))).Style(s.FontSize(metaSize), s.TextColor(d.Text2), s.SingleLine(true))
						ui.Text(filepath.Base(e.Path)+" · "+e.CreatedAt+" · "+shortHash(e.SHA256)).Style(s.Font(monoFont), s.FontSize(captionSize), s.TextColor(d.Text3), s.SingleLine(true)).Tooltip(e.Path + "\nSHA-256 " + e.SHA256)
					})
					actionButton(a.t("backup.verifyArchive"), "check", ghost).Disabled(a.ArchiveVerifying).OnClick(func() {
						a.VerifyArchive(e.Path)
						a.invalidate()
					})
				})
				if a.archiveVerifyMatches(e.Path) {
					notice(a.ArchiveVerifyErr, true)
					notice(a.ArchiveVerifyMsg, false)
				}
			})
		}
		if len(a.BackupHistory) == 0 {
			ui.Text(a.t("backup.historyEmpty")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
		}
	})
}

func (a *App) pathField(fieldKey, pickerKey, label, hint string, value *string, kind string) {
	d := design()
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Text(label).Style(s.FontSize(metaSize), s.FontWeight(500), s.TextColor(d.Text2))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.TextInput(pageSignal(a, value)).Key(fieldKey).Label(label).Style(s.Grow(1), s.MinWidth(0), s.Height(controlHeight), s.Padding(0, 10), s.Radius(controlRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.FontSize(bodySize))
			a.pathPicker(pickerKey, value, kind)
		})
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(captionSize), s.TextColor(d.Text3))
		}
	})
}

func (a *App) backupDistro() (wsl.Distro, bool) {
	if a.BackupTarget == "" {
		return a.SelectedDistro()
	}
	for _, d := range a.Distros {
		if identity(d) == a.BackupTarget {
			return d, true
		}
	}
	return wsl.Distro{}, false
}

func (a *App) backupTargetAvailable() bool { _, ok := a.backupDistro(); return ok }

func (a *App) viewBackupTabs() {
	a.BackupTab = max(0, min(2, a.BackupTab))
	seg := ui.Segmented(pageChoiceSignal(a, &a.BackupTab), a.t("backup.importTab"), a.t("backup.exportTab"), a.t("backup.cloneTab"))
	seg.Key("backup-tabs").Label(a.t("page.backup")).Style(s.Width(s.Fill), s.Height(38))
}

func (a *App) viewBackupTarget() {
	d := design()
	target, ok := a.backupDistro()
	value := a.BackupTarget
	if ok {
		value = identity(target)
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(a.t("backup.target")).Style(s.FontSize(metaSize), s.FontWeight(500), s.TextColor(d.Text2))
		if len(a.Distros) == 0 {
			ui.Text(a.t("backup.noDistros")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
			return
		}
		options := make([]string, 0, len(a.Distros))
		names := map[string]string{}
		for _, distro := range a.Distros {
			id := identity(distro)
			options = append(options, id)
			names[id] = distro.Name
		}
		sig := ui.NewSignal(value)
		sel := ui.SelectNamed(sig, options, func(id string) string {
			if name := names[id]; name != "" {
				return name
			}
			return id
		})
		sel.Key("backup-target").OnChange(func() { a.BackupTarget = sig.Get(); a.BackupErr, a.BackupMsg = "", ""; a.invalidate() }).Label(a.t("backup.target")).Style(s.Width(s.Fill), s.Height(36), s.Padding(0, 12), s.Radius(controlRadius), s.Background(d.FieldBg), s.BorderWidth(1), s.BorderColor(d.Line2))
	})
}
