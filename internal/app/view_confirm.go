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
					title := a.t("confirm.title")
					switch cf.Kind {
					case "unregister":
						title = a.t("confirm.unregister.title")
					case "actiondelete":
						title = a.t("actions.deleteTitle")
					case "discardwslconfig", "reloadwslconfig":
						title = a.t("wslconf.discardTitle")
					case "restartwsl":
						title = a.t("confirm.restartWsl.title")
					case "manage":
						if cf.Input == "compact" {
							title = a.t("manage.compact")
						}
					}
					ui.Text(title).Style(s.FontSize(sectionSize), s.FontWeight(600))
					ui.Text(a.t("confirm.caution")).Style(s.FontSize(metaSize), s.TextColor(d.Text3))
				})
			})
			body := func(text string) {
				ui.Text(text).Style(s.FontSize(bodySize), s.TextColor(d.Text2), s.LineHeight(1.5))
			}
			switch cf.Kind {
			case "unregister":
				body(a.t("confirm.unregister.body", cf.Distro.Name))
				field("unregister-name", a.t("confirm.nameField"), "", &cf.Input)
			case "shutdown":
				body(a.t("confirm.shutdown.body"))
			case "stop":
				body(a.t("confirm.stop.body", cf.Distro.Name))
			case "restart":
				body(a.t("confirm.restart.body", cf.Distro.Name))
			case "readconf":
				body(a.t("settings.confirmStartRead", cf.Distro.Name))
			case "manage":
				if cf.Input == "compact" {
					body(a.t("manage.compactConfirm", cf.Distro.Name))
				} else {
					body(a.t("manage.confirm", cf.Distro.Name, cf.Input, cf.Text))
				}
			case "clearglobal":
				body(a.t("conf.clearGlobal"))
			case "clearconf":
				body(a.t("conf.clearConfirm"))
			case "writeconf":
				body(a.t("settings.confirmStartWrite", cf.Distro.Name))
			case "action":
				for _, x := range a.Actions.List() {
					if x.ID == cf.Input {
						body(a.t("actions.confirmRun", cf.Distro.Name, x.Name))
					}
				}
			case "actiondelete":
				body(a.t("actions.deleteBody", cf.Text))
			case "taskcancel":
				if task, ok := a.Tasks.Task(cf.Input); ok {
					body(a.t("confirm.cancelTask", task.Title))
				}
			case "quit":
				body(a.t("quit.busy"))
			case "discardwslconfig", "reloadwslconfig":
				body(a.t("wslconf.discardBody"))
			case "restartwsl":
				body(a.t("confirm.restartWsl.body", a.confirmDistroList(cf.Names)))
			}
			ui.Dynamic(func() {
				_ = a.revisionSignal().Get()
				notice(cf.Err, true)
			})
			separator()
			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				cancelLabel := a.t("common.cancel")
				if cf.Kind == "restartwsl" {
					cancelLabel = a.t("confirm.restartWsl.later")
				}
				actionButton(cancelLabel, "", secondary).OnClick(func() { a.Confirm = nil; a.invalidate() })
				label := a.t("common.confirm")
				if cf.Kind == "unregister" {
					label = a.t("confirm.unregister.action")
				} else if cf.Kind == "actiondelete" {
					label = a.t("actions.deleteConfirm")
				} else if cf.Kind == "discardwslconfig" || cf.Kind == "reloadwslconfig" {
					label = a.t("wslconf.discardAction")
				} else if cf.Kind == "restartwsl" {
					label = a.t("confirm.restartWsl.now")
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
