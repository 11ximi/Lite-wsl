package app

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

func TestWorkbenchGroupsAndConfigSelection(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 1200, 840)
	click(t, tt, "运行中环境")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Ubuntu-Work"); ok {
		t.Fatal("折叠运行组后目录仍有运行行")
	}
	click(t, tt, "搜索发行版")
	tt.Type("Ubuntu-Work")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Ubuntu-Work"); !ok {
		t.Fatal("搜索应展示折叠组内的匹配目标")
	}
	click(t, tt, "清空搜索")
	click(t, tt, "运行中环境")
	click(t, tt, "Ubuntu")
	click(t, tt, "配置")
	click(t, tt, "发行版配置 (wsl.conf)")
	click(t, tt, "读取 wsl.conf")
	if !a.ConfLoaded {
		t.Fatal("运行中发行版配置未成功读取")
	}
	save, ok := tt.Access("保存 wsl.conf")
	if !ok || save.Disabled {
		t.Fatal("读取成功后配置保存仍被禁用")
	}
	click(t, tt, "Debian")
	save, ok = tt.Access("保存 wsl.conf")
	if !ok || !save.Disabled || a.ConfLoaded || a.Selected != "Debian" {
		t.Fatal("切换目标后不应允许保存旧发行版的配置")
	}
}

func TestWorkbenchLongNameKeepsStatusBarInBounds(t *testing.T) {
	for _, width := range []int{800, 1000, 1200} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a := previewApp(t)
			a.Lang = "en"
			a.Distros[0].Name = strings.Repeat("Development-Workspace-", 5)
			tt := ui.NewTester(a.View, width, 600)
			for _, node := range tt.AccessAll() {
				if node.Bounds.Y >= 572 && node.Bounds.W > 0 && node.Bounds.X+node.Bounds.W > float32(width) {
					t.Fatalf("长名称挤出状态栏: %s %+v", node.Name, node.Bounds)
				}
			}
		})
	}
}

func TestExportWorkbenchStates(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("设置 LITE_WSL_PREVIEW_DIR 导出状态预览")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, scene := range []string{"confirm", "settings", "settings-appearance", "settings-tools", "settings-bottom", "management", "empty", "loading", "error", "task-running", "task-failed", "system-info", "install", "backup"} {
		for _, width := range []int{800, 1220} {
			t.Run(fmt.Sprintf("%s-%d", scene, width), func(t *testing.T) {
				a := previewApp(t)
				a.SetThemeID("dark")
				a.DetailOpen = true
				a.Select("Ubuntu")
				switch scene {
				case "confirm":
					a.AskLifecycle("unregister", a.Distros[0])
				case "settings", "settings-bottom", "settings-appearance", "settings-tools", "install", "backup":
					a.OpenSettings()
					if scene == "settings-appearance" {
						a.SettingsTab = 2
					}
					if scene == "settings-tools" {
						a.SettingsTab = 3
					}
					if scene == "install" || scene == "backup" {
						a.CloseSettings()
						a.Page = scene
						if scene == "install" {
							a.Online = []wsl.Online{{Name: "Ubuntu-24.04", Description: "Ubuntu 24.04 LTS"}, {Name: "Debian", Description: "Debian GNU/Linux"}}
						}
					}
				case "management":
					a.DetailTab = 2
				case "empty":
					a.Distros = nil
				case "loading":
					a.Distros = nil
					a.Loading = true
				case "error":
					a.ListErr = "模拟错误：权限不足 (0x80070005)"
				case "task-running":
					ctx, cancel := context.WithCancel(context.Background())
					defer cancel()
					a.Tasks.Submit(ctx, "preview", "import", "导入 Ubuntu-Dev（模拟）", func(ctx context.Context, stage func(string)) error {
						stage("正在导入 rootfs.tar")
						<-ctx.Done()
						return ctx.Err()
					})
					waitTask(t, a, tasks.Running)
				case "task-failed":
					a.Tasks.Submit(context.Background(), "preview", "export", "导出 Ubuntu（模拟）", func(context.Context, func(string)) error {
						return fmt.Errorf("磁盘空间不足：模拟错误原文")
					})
					waitTask(t, a, tasks.Failed)
					a.Page = "activity"
				case "system-info":
					a.SystemInfoOpen = true
				}
				height := 800
				if width == 800 {
					height = 600
				}
				tt := ui.NewTesterWith(a.View, width, height, ui.TesterOptions{Dark: true})
				tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
				if scene == "settings-bottom" {
					a.SettingsPoll = "9"
					tt.Frame()
					tt.Scroll(float32(width)*0.65, float32(height)*0.5, 0, 3000)
					tt.Frame()
					last, ok := tt.Access("资源轮询秒数")
					save, saved := tt.Access("保存设置")
					if !ok || !saved || last.Bounds.Y < 0 || last.Bounds.Y+last.Bounds.H > save.Bounds.Y {
						t.Fatalf("滚动后轮询设置行被保存条遮挡: last=%+v save=%+v", last.Bounds, save.Bounds)
					}
				}
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("state-%s-%dx%d.png", scene, width, height)))
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				if err := png.Encode(f, tt.Image()); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestWorkbenchUnknownStateIsNotStopped(t *testing.T) {
	a := previewApp(t)
	a.Distros = append(a.Distros, wsl.Distro{Name: "Transition", State: wsl.Transition})
	rows := a.directoryRows()
	for _, row := range rows {
		if row.key == "group-stopped" && row.count != 1 {
			t.Fatalf("非停止状态不应计入已停止: %d", row.count)
		}
	}
}
