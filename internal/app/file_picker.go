package app

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

// pageSignal connects a native widget to the authoritative business draft.
// A mounted widget keeps its focus while typing; structural changes rebuild
// the view from the business fields through the app revision signal.
func beginPageSignals(*App) {}

func pageSignal[T comparable](a *App, value *T) *ui.Signal[T] {
	signal := ui.NewSignal(*value)
	ui.Watch(signal.Get, func(next, _ T) {
		if *value != next {
			*value = next
		}
	})
	ui.Watch(a.revisionSignal().Get, func(_, _ uint64) {
		if next := *value; signal.Peek() != next {
			signal.Set(next)
		}
	})
	return signal
}

// pageWatch ignores Watch's first apply, which compares against T's zero value.
// Initialization must not look like a user edit and trigger a render loop.
func pageWatch[T comparable](sig *ui.Signal[T], apply func(next, prev T)) {
	ready := false
	ui.Watch(sig.Get, func(next, prev T) {
		if !ready {
			ready = true
			return
		}
		apply(next, prev)
	})
}

func pageChoiceSignal[T comparable](a *App, value *T) *ui.Signal[T] {
	signal := pageSignal(a, value)
	pageWatch(signal, func(next, _ T) { a.invalidate() })
	return signal
}

// ChoosePath 由原生入口注入；测试使用返回临时目录的模拟选择器。
func (a *App) pathPicker(key string, value *string, kind string) {
	label := a.t("Choose archive…")
	if kind == "open-config" {
		label = a.t("Choose configuration file…")
	}
	if kind == "new-directory" || kind == "directory" {
		label = a.t("Choose parent folder…")
	}
	if strings.HasPrefix(kind, "save") {
		label = a.t("Choose output…")
	}
	actionButton(label, "folder", secondary).Key(key).Disabled(a.ChoosePath == nil).OnClick(func() {
		if a.ChoosePath == nil {
			return
		}
		a.ChoosePath(kind, func(path string, e error) {
			if e != nil {
				a.Toast = e.Error()
				return
			}
			if path == "" {
				return
			}
			if kind == "new-directory" {
				name := a.ImportName
				if strings.HasPrefix(key, "clone") {
					name = a.CloneName
				}
				if strings.HasPrefix(key, "manage") {
					name = a.Selected
				}
				if name == "" {
					name = "WSL-Environment"
				}
				path = filepath.Join(path, name)
			}
			if key == "global-config" {
				a.RequestSwitchWSLConfigPath(path)
				a.invalidate()
				return
			}
			*value = path
			a.invalidate()
		})
	})
}
