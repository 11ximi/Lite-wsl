package app

import (
	"lite-wsl/internal/tasks"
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
		title = a.t("Task failed")
		if task.Err != "" {
			body += ": " + task.Err
		}
	case tasks.Succeeded:
		title = a.t("Task completed")
	default:
		return
	}
	a.Notify(title, body)
}

func (a *App) notifyUpdate(version string) {
	if version == "" || !a.Settings.Notifications || a.Notify == nil || a.NotifiedVersion == version {
		return
	}
	a.NotifiedVersion = version
	a.Notify(a.t("Update available: %s", version), a.t("Open Settings → Software updates to install."))
}
