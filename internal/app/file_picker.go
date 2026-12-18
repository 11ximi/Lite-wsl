package app

import (
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"strings"
)

// ChoosePath 由原生入口注入；测试使用返回临时目录的模拟选择器。
func (a *App) pathPicker(c *ui.Context, key string, value *string, kind string) {
	label := a.t("file.selectFile")
	if kind == "open-config" {
		label = a.t("file.selectConfig")
	}
	if kind == "new-directory" || kind == "directory" {
		label = a.t("file.selectParent")
	}
	if strings.HasPrefix(kind, "save") {
		label = a.t("file.selectOutput")
	}
	actionButton(c.Key(key), label, "folder", secondary).Disabled(a.ChoosePath == nil).OnClick(func() {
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
