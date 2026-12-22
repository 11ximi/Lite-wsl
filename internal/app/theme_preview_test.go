package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
)

// 主题预览由真实 App.View 渲染，不使用截图或 HTML 伪造。
func TestExportThemePreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("设置 LITE_WSL_PREVIEW_DIR 可导出主题预览")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	fixture := func(t *testing.T) *App {
		a := previewApp(t)
		a.Page = "distros"
		a.Select("Ubuntu")
		a.DetailOpen = true
		return a
	}
	for _, id := range theme.Classic {
		for _, size := range [][2]int{{1200, 840}} {
			t.Run(id, func(t *testing.T) {
				a := fixture(t)
				a.SetThemeID(id)
				name := fmt.Sprintf("theme-%s-%dx%d", id, size[0], size[1])
				tt := ui.NewTesterWith(a.View, float32(size[0]), float32(size[1]), ui.TesterOptions{Dark: true})
				tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
				f, err := os.Create(filepath.Join(dir, name+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if err = png.Encode(f, tt.Image()); err != nil {
					f.Close()
					t.Fatal(err)
				}
				if err = f.Close(); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
	t.Run("one-dark-pro-narrow", func(t *testing.T) {
		a := previewApp(t)
		a.Page = "distros"
		a.SetThemeID("one-dark-pro")
		tt := ui.NewTesterWith(a.View, 800, 600, ui.TesterOptions{Dark: true})
		tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
		f, err := os.Create(filepath.Join(dir, "theme-one-dark-pro-800x600.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("settings-picker", func(t *testing.T) {
		a := fixture(t)
		a.Page = "settings"
		tt := ui.NewTesterWith(a.View, 1200, 1000, ui.TesterOptions{Dark: true})
		tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
		f, err := os.Create(filepath.Join(dir, "settings-themes-1200x1000.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	})
}
