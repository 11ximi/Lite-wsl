package app

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

type galleryScene struct {
	name    string
	w, h    int
	scale   float32
	reduced bool
	apply   func(*App)
}

// LITE_WSL_GALLERY_DIR renders the shipping views at real device scales so a
// Windows run can inspect 100%/125%/150% text metrics and reduced-motion frames.
func TestGalleryAtDeviceScales(t *testing.T) {
	dir := os.Getenv("LITE_WSL_GALLERY_DIR")
	if dir == "" {
		t.Skip("set LITE_WSL_GALLERY_DIR to render device-scale evidence")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	scenes := []galleryScene{
		{name: "home", w: 1220, h: 800},
		{name: "install", w: 1220, h: 800, apply: func(a *App) {
			a.Page = "install"
			a.Online = []wsl.Online{
				{Name: "Ubuntu-24.04", Description: "Ubuntu 24.04 LTS"},
				{Name: "Debian", Description: "Debian GNU/Linux"},
			}
		}},
		{name: "activity", w: 1000, h: 700, apply: func(a *App) {
			a.Page = "activity"
			ready := make(chan struct{})
			_, _ = a.Tasks.Submit(context.Background(), "gallery", "import", "Ubuntu-24.04", func(ctx context.Context, stage func(string)) error {
				stage("校验并导入")
				close(ready)
				<-ctx.Done()
				return ctx.Err()
			})
			<-ready
			a.Tasks.SetBytes("gallery", 96<<20, 341<<20)
		}},
		{name: "settings", w: 1000, h: 700, apply: func(a *App) { a.Page = "settings" }},
		{name: "settings-global", w: 1000, h: 700, apply: func(a *App) { a.Page = "settings"; a.SettingsTab = 1 }},
		{name: "install-960", w: 960, h: 640, apply: func(a *App) {
			a.Page = "install"
			a.Online = []wsl.Online{{Name: "Ubuntu-24.04", Description: "Ubuntu 24.04 LTS"}}
		}},
		{name: "settings-960", w: 960, h: 640, apply: func(a *App) { a.Page = "settings" }},
	}
	for _, scene := range scenes {
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			for _, cfg := range []struct{ theme, lang string }{{"dark", "zh"}, {"light", "en"}} {
				for _, reduced := range []bool{false, true} {
					if reduced && scale != 1.5 {
						continue
					}
					name := fmt.Sprintf("%s-%s-%s-%gx%s", scene.name, cfg.theme, cfg.lang, scale, map[bool]string{false: "motion", true: "reduced"}[reduced])
					t.Run(name, func(t *testing.T) {
						a := previewApp(t)
						a.Lang = cfg.lang
						a.SetThemeID(cfg.theme)
						if scene.apply != nil {
							scene.apply(a)
						}
						opts := ui.TesterOptions{Dark: theme.IsDark(cfg.theme, false), Preferences: ui.Preferences{ReduceMotion: reduced}}
						tt := ui.NewTesterWith(a.View, float32(scene.w), float32(scene.h), opts)
						tt.SetScale(scale)
						tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
						tt.Frame()
						path := filepath.Join(dir, name+".png")
						f, err := os.Create(path)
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
	}
}
