package app

import (
	"fmt"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) viewConfirm() {
	rev := a.revisionSignal()
	open := ui.NewSignal(true)
	ui.Watch(func() bool { return open.Get() }, func(isOpen, _ bool) {
		// 对话框被遮罩/Esc 关闭时清空当前确认，即使期间已被新的确认替换。
		if !isOpen && a.Confirm != nil {
			a.Confirm = nil
			a.invalidate()
		}
	})
	ui.DialogBase(open, func(backdrop, p ui.Element) {
		d := design()
		backdrop.Style(s.Background(d.ModalBackdrop), backdropTransition())

		shadows := []s.BoxShadow{{X: 0, Y: 16, Blur: 44, Spread: -6, Color: s.RGBA(0, 0, 0, 0.45)}}
		if d.Dark {
			shadows = append(shadows, s.BoxShadow{X: 0, Y: 1, Blur: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true})
		}
		p.Key("confirmation").Material(glass.Blur{Radius: 24}).Style(
			s.Width(440), s.MaxWidth(s.Percent(90)), s.Padding(20, 22), s.Gap(14), s.Radius(dialogRadius),
			s.Background(modalGlassBg(d)), s.BorderWidth(1), s.BorderColor(d.Line2), s.Shadow(shadows[0], shadows[1:]...),
			modalTransition(),
		)
		// 对话框内容在打开期间保持挂载；Confirm 被新的确认替换时（如任务进行中从托盘请求退出）
		// 必须按目标重建内容，否则展示旧确认文案却执行新确认。
		ui.DynamicOn(func() string {
			rev.Get()
			cf := a.Confirm
			if cf == nil {
				return ""
			}
			// unregister 的 Input 是用户输入文本，不进入 key，避免输入时重建输入框。
			key := cf.Kind + "|" + cf.Distro.Name + "|" + cf.Distro.ID + "|" + cf.Distro.Path
			if cf.Kind != "unregister" {
				key += "|" + cf.Input + "|" + cf.Text + "|" + fmt.Sprint(cf.Names)
			}
			return key
		}, func(key string) {
			cf := a.Confirm
			if key == "" || cf == nil {
				return
			}
			danger := isDangerConfirm(cf.Kind)

			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				iconBg, iconFg, iconName := d.AccentSoft, d.Accent, "info"
				if danger {
					iconBg, iconFg, iconName = d.DangerSoft, d.Danger, "alert"
				}
				ui.Box().Style(s.Width(36), s.Height(36), s.Radius(rowRadius), s.Background(iconBg),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					ui.Icon(iconSVG(iconName)).Style(s.FontSize(iconLg), s.TextColor(iconFg))
				})
				ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
					title := a.t("Confirm this action")
					switch cf.Kind {
					case "unregister":
						title = a.t("Unregister distribution")
					case "actiondelete":
						title = a.t("Delete action")
					case "discardwslconfig", "reloadwslconfig":
						title = a.t("Discard unsaved .wslconfig changes?")
					case "restartwsl":
						title = a.t("WSL may need a restart")
					case "manage":
						if cf.Input == "compact" {
							title = a.t("Compact and reclaim space")
						}
					}
					ui.Text(title).Style(s.FontSize(sectionSize), s.FontWeight(600))
					ui.Text(a.t("Save your work before continuing.")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
				})
			})
			body := func(text string) {
				ui.Text(text).Style(s.FontSize(bodySize), s.TextColor(d.Text2), s.LineHeight(1.5))
			}
			switch cf.Kind {
			case "unregister":
				body(a.t("This permanently deletes the filesystem of %s. Type the distribution name to confirm:", cf.Distro.Name))
				field("unregister-name", a.t("Type the distribution name"), "", &cf.Input)
			case "shutdown":
				body(a.t("This stops every running distribution and its processes; unsaved work is lost. Shut down WSL?"))
			case "stop":
				body(a.t("Stopping %s terminates all its processes; unsaved work is lost.", cf.Distro.Name))
			case "restart":
				body(a.t("Restarting %s terminates all its processes.", cf.Distro.Name))
			case "readconf":
				body(a.t("Reading wsl.conf of a stopped distribution starts it. Start %s?", cf.Distro.Name))
			case "manage":
				if cf.Input == "compact" {
					body(a.t("Compact %s's VHDX and try to return unused space to Windows. The distro must be stopped and this may take several minutes. Confirm that important data is backed up.", cf.Distro.Name))
				} else {
					body(a.t("Run %s / %s with value %s? This may take time. Failures do not unregister or roll back. Back up first.", cf.Distro.Name, cf.Input, cf.Text))
				}
			case "clearglobal":
				body(a.t("Clear .wslconfig? A backup will be created; WSL will not restart automatically."))
			case "clearconf":
				body(a.t("Clear all of wsl.conf? A backup will be made before saving."))
			case "writeconf":
				body(a.t("Writing wsl.conf starts the stopped distribution %s. Continue?", cf.Distro.Name))
			case "action":
				for _, x := range a.Actions.List() {
					if x.ID == cf.Input {
						body(a.t("Run %[2]s on %[1]s?", cf.Distro.Name, x.Name))
					}
				}
			case "actiondelete":
				body(a.t("This removes %s from the action library and cannot be undone.", cf.Text))
			case "taskcancel":
				if task, ok := a.Tasks.Task(cf.Input); ok {
					body(a.t("Canceling only stops this app's wait; the WSL job may continue and is not rolled back. Cancel %s?", task.Title))
				}
			case "quit":
				body(a.t("Tasks are still running. Quitting releases this app's polling and background resources but does not stop WSL jobs. Quit anyway?"))
			case "discardwslconfig", "reloadwslconfig":
				body(a.t("You have unsaved changes in .wslconfig. Continuing will discard them and reload the file."))
			case "restartwsl":
				body(a.t("Resource sampling keeps failing; WSL may be failing or unresponsive. Restarting now shuts down WSL and stops running distributions: %s. Unsaved work may be lost, and those distributions will not be started automatically.", a.confirmDistroList(cf.Names)))
			}
			ui.Dynamic(func() {
				_ = a.revisionSignal().Get()
				notice(cf.Err, true)
			})
			separator()
			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				cancelLabel := a.t("Cancel")
				if cf.Kind == "restartwsl" {
					cancelLabel = a.t("I'll restart later")
				}
				actionButton(cancelLabel, "", secondary).OnClick(func() { a.Confirm = nil; a.invalidate() })
				label := a.t("Confirm")
				if cf.Kind == "unregister" {
					label = a.t("Unregister now")
				} else if cf.Kind == "actiondelete" {
					label = a.tc("Delete", "confirm")
				} else if cf.Kind == "discardwslconfig" || cf.Kind == "reloadwslconfig" {
					label = a.t("Discard & reload")
				} else if cf.Kind == "restartwsl" {
					label = a.t("Restart WSL now")
				}
				kind := primary
				if danger {
					kind = dangerSolid
				}
				actionButton(label, "", kind).OnClick(func() { a.ConfirmRun(); a.invalidate() })
			})
		})
	})
}
