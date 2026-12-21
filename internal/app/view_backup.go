package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func (a *App) viewBackup(c *ui.Context) {
	d := design(c)
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		pageHeader(c, a.t("page.backup"), a.t("desc.backup"), nil)
		a.viewBackupTabs(c)
		panel(c).Gap(14).Children(func() {
			switch a.BackupTab {
			case 0:
				sectionHeading(c, a.t("backup.importTitle"), a.t("backup.importHint"), "")
				ui.Text(c, a.t("backup.importNew")).FontSize(metaSize).TextColor(d.Text3)
				separator(c)
				field(c, "import-name", a.t("backup.name"), a.t("backup.nameHint"), &a.ImportName)
				a.pathField(c, "import-dir", "import-directory", a.t("backup.dir"), a.t("backup.dirHint"), &a.ImportDir, "new-directory")
				a.pathField(c, "import-archive", "import-file", a.t("backup.archive"), a.t("backup.archiveHint"), &a.ImportArchive, "open-tar")
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					actionButton(c.Key("backup-verify-archive"), a.t("backup.verifyArchive"), "check", secondary).Disabled(a.ArchiveVerifying || strings.TrimSpace(a.ImportArchive) == "").OnClick(func() {
						a.VerifyArchive(a.ImportArchive)
						a.invalidate()
					})
					if a.ArchiveVerifying && a.archiveVerifyMatches(a.ImportArchive) {
						ui.Icon(c, icons["refresh"]).FontSize(iconSm).TextColor(d.Accent).Shrink(0)
						ui.Text(c, a.t("backup.verifying")).FontSize(metaSize).TextColor(d.Text3).SingleLine()
					}
				})
				if a.archiveVerifyMatches(a.ImportArchive) {
					notice(c, a.ArchiveVerifyErr, true)
					notice(c, a.ArchiveVerifyMsg, false)
				}
			case 1:
				sectionHeading(c, a.t("backup.exportTitle"), a.t("backup.exportHint"), "")
				a.viewBackupTarget(c)
				a.pathField(c, "export-path", "export-file", a.t("backup.archive"), a.t("backup.archiveHint"), &a.ExportPath, "save-tar")
			case 2:
				sectionHeading(c, a.t("backup.cloneTitle"), a.t("backup.cloneHint"), "")
				a.viewBackupTarget(c)
				field(c, "clone-name", a.t("backup.name"), a.t("backup.nameHint"), &a.CloneName)
				a.pathField(c, "clone-dir", "clone-directory", a.t("backup.dir"), a.t("backup.dirHint"), &a.CloneDir, "new-directory")
			}
			notice(c, a.BackupErr, true)
			notice(c, a.BackupMsg, false)
			separator(c)
			ui.Row(c).Justify(ui.End).Children(func() {
				switch a.BackupTab {
				case 0:
					actionButton(c, a.t("backup.import"), "install", primary).OnClick(func() { a.DoImport(); a.invalidate() })
				case 1:
					actionButton(c, a.t("backup.export"), "backup", primary).Disabled(!a.backupTargetAvailable()).OnClick(func() { a.DoExport(); a.invalidate() })
				case 2:
					actionButton(c, a.t("backup.clone"), "distros", primary).Disabled(!a.backupTargetAvailable()).OnClick(func() { a.DoClone(); a.invalidate() })
				}
			})
		})
		ui.Text(c, a.t("task.cancelHint")).FontSize(captionSize).TextColor(d.Text3).Padding(0, 4)
		a.viewBackupHistory(c)
	})
}

func (a *App) viewBackupHistory(c *ui.Context) {
	if len(a.BackupHistory) == 0 && a.BackupHistoryErr == "" {
		return
	}
	d := design(c)
	panel(c).Gap(10).Children(func() {
		sectionHeading(c, a.t("backup.historyTitle"), a.t("backup.historyHint"), "")
		if a.BackupHistoryErr != "" {
			notice(c, a.BackupHistoryErr, true)
		}
		shown := 0
		for i := len(a.BackupHistory) - 1; i >= 0 && shown < 8; i-- {
			e := a.BackupHistory[i]
			shown++
			ui.Column(c.Key("backup-history-"+e.ID)).FillWidth().Gap(4).Padding(8, 10).Radius(rowRadius).
				Background(d.WellBg).Children(func() {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(26, 26).Radius(chipRadius).Background(d.AccentSoft).Center().Shrink(0).Children(func() {
						ui.Icon(c, icons["backup"]).FontSize(iconSm).TextColor(d.Accent)
					})
					ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
						ui.Text(c, fmt.Sprintf("%s · %s", e.Distro, formatBytesIEC(uint64(max(e.Size, 0))))).FontSize(metaSize).TextColor(d.Text2).SingleLine()
						ui.Text(c, filepath.Base(e.Path)+" · "+e.CreatedAt+" · "+shortHash(e.SHA256)).Font(monoFont).
							FontSize(captionSize).TextColor(d.Text3).SingleLine().Tooltip(e.Path + "\nSHA-256 " + e.SHA256)
					})
					actionButton(c.Key("backup-history-verify-"+e.ID), a.t("backup.verifyArchive"), "check", ghost).Disabled(a.ArchiveVerifying).OnClick(func() {
						a.VerifyArchive(e.Path)
						a.invalidate()
					})
				})
				if a.archiveVerifyMatches(e.Path) {
					notice(c, a.ArchiveVerifyErr, true)
					notice(c, a.ArchiveVerifyMsg, false)
				}
			})
		}
		if len(a.BackupHistory) == 0 {
			ui.Text(c, a.t("backup.historyEmpty")).FontSize(metaSize).TextColor(d.Text3)
		}
	})
}

func (a *App) pathField(c *ui.Context, fieldKey, pickerKey, label, hint string, value *string, kind string) {
	d := design(c)
	ui.Column(c).Gap(5).Children(func() {
		ui.Text(c, label).FontSize(metaSize).FontWeight(500).TextColor(d.Text2)
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			input := ui.TextInput(c.Key(fieldKey), value).Label(label).Grow(1).MinWidth(0).Height(controlHeight).
				Padding(0, 10).Radius(controlRadius).Background(d.FieldBg).Border(1, d.Line2).FontSize(bodySize).
				Tooltip(*value)
			if input.Focused() {
				input.Border(1, d.Accent)
			}
			a.pathPicker(c, pickerKey, value, kind)
		})
		if hint != "" {
			ui.Text(c, hint).FontSize(captionSize).TextColor(d.Text3)
		}
	})
}

// backupDistro keeps an explicit source bound to its identity, even if the sidebar changes.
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

func (a *App) backupTargetAvailable() bool {
	_, ok := a.backupDistro()
	return ok
}

func (a *App) viewBackupTabs(c *ui.Context) {
	d := design(c)
	labels := []string{a.t("backup.importTab"), a.t("backup.exportTab"), a.t("backup.cloneTab")}
	seg := ui.SegmentedBase(c.Key("backup-tabs"), &a.BackupTab, len(labels))
	seg.Track.Label(a.t("page.backup")).Height(38).Padding(3).Gap(4).Radius(controlRadius).
		Background(d.WellBg).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			selected := a.BackupTab == i
			item := seg.Segment(i).Label(label).Height(32).MinWidth(90).Padding(0, 16).
				Radius(chipRadius).FontSize(bodySize).Center()
			bg, fg := ui.Transparent, d.Text3
			if selected {
				bg, fg = d.Surface, d.Text
			} else if item.Hovered() {
				bg, fg = d.HoverSurface, d.Text
			}
			item.Background(hoverColor(item, "backup-tab-bg", bg, selected || item.Hovered())).TextColor(fg).
				Children(func() { ui.Text(c, label).SingleLine().FontWeight(500) })
		}
	})
	if seg.Track.Changed() {
		a.BackupErr, a.BackupMsg = "", ""
	}
}

func (a *App) viewBackupTarget(c *ui.Context) {
	d := design(c)
	target, ok := a.backupDistro()
	value := a.BackupTarget
	if ok {
		value = identity(target)
	}
	ui.Column(c).FillWidth().Gap(5).Children(func() {
		ui.Text(c, a.t("backup.target")).FontSize(metaSize).FontWeight(500).TextColor(d.Text2)
		sel := ui.SelectBase(c.Key("backup-target"), &value)
		sel.Trigger.Label(a.t("backup.target")).FillWidth().Height(36).Padding(0, 12).Gap(10).
			Radius(controlRadius).Background(d.FieldBg).Border(1, d.Line2).Disabled(len(a.Distros) == 0).
			Children(func() {
				label := a.t("backup.choose")
				if ok {
					label = target.Name
				}
				ui.Text(c, label).FontSize(bodySize).Grow(1).MinWidth(0).SingleLine().Tooltip(label)
				if ok {
					statusPill(c, target.State, a.stateLabel(string(target.State)))
				}
				ui.Icon(c, icons["chevron-down"]).FontSize(iconSm).TextColor(d.Text3)
			})
		sel.Popup(func(p ui.Element) {
			p.Padding(4).Radius(controlRadius).Background(d.Surface).Border(1, d.Line2)
			for _, distro := range a.Distros {
				item := sel.Item(identity(distro)).Label(distro.Name).Height(34).Padding(0, 10).Gap(10).Radius(chipRadius)
				if item.Highlighted() {
					item.Background(d.AccentSoft).TextColor(d.Text)
				}
				item.Children(func() {
					ui.Text(c, distro.Name).FontSize(bodySize).Grow(1).MinWidth(0).SingleLine().Tooltip(distro.Name)
					statusPill(c, distro.State, a.stateLabel(string(distro.State)))
				})
			}
		})
		if sel.Trigger.Changed() {
			a.BackupTarget = value
			a.BackupErr, a.BackupMsg = "", ""
		}
		if len(a.Distros) == 0 {
			ui.Text(c, a.t("backup.noDistros")).FontSize(metaSize).TextColor(d.Text3)
		}
	})
}
