package app

import (
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/update"
)

// notifyTask emits a desktop notification for completed tasks when enabled.
// It must run on the UI thread.
func (a *App) notifyTask(task tasks.Task) {
	if !a.Settings.Notifications || a.Notify == nil {
		return
	}
	title := ""
	body := task.Title
	switch task.State {
	case tasks.Failed:
		title = a.t("notify.taskFailed")
		if task.Err != "" {
			body += ": " + task.Err
		}
	case tasks.Succeeded:
		title = a.t("notify.taskDone")
	default:
		return
	}
	a.Notify(title, body)
}

func (a *App) notifyUpdate(rel *update.Release) {
	if rel == nil || !a.Settings.Notifications || a.Notify == nil || a.NotifiedVersion == rel.Version {
		return
	}
	a.NotifiedVersion = rel.Version
	a.Notify(a.t("notify.updateTitle", rel.Version), a.t("notify.updateBody"))
}
