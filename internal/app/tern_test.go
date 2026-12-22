package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

func TestTernSettingsModalShortcutsSearchAndSwitch(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})

	// Ctrl+, 打开居中悬浮毛玻璃双栏设置弹窗。
	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Frame()
	if !a.SettingsOpen {
		t.Fatal("Ctrl+, 未打开悬浮设置弹窗")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); !ok {
		t.Fatal("悬浮设置应以无障碍 Dialog 呈现")
	}
	if err := tt.Click("刷新"); err == nil {
		t.Fatal("悬浮设置弹窗未阻隔背景点击")
	}

	// 实时搜索设置过滤。
	click(t, tt, "搜索设置…")
	tt.Type("托盘")
	tt.Frame()
	if !tt.HasText("关闭窗口时最小化到托盘") || tt.HasText("经典主题") {
		t.Fatalf("设置搜索未过滤: %s", texts(tt))
	}

	// 物理胶囊开关切换。
	before := a.Settings.CloseToTray
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "关闭窗口时最小化到托盘")
	if !ok {
		t.Fatal("未找到 Tern 胶囊开关")
	}
	tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	tt.Frame()
	if a.Settings.CloseToTray == before {
		t.Fatal("Tern 胶囊开关未切换 CloseToTray")
	}

	click(t, tt, "清空搜索")
	click(t, tt, "外观")
	click(t, tt, "Nord")
	if a.Settings.Theme != "nord" {
		t.Fatalf("色点主题卡切换失败: %s", a.Settings.Theme)
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.SettingsOpen {
		t.Fatal("Esc 未关闭悬浮设置弹窗")
	}
}

func TestWorkbenchResourceMonitorShowsFourChartsAndSwitches(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTesterWith(a.View, 1220, 800, ui.TesterOptions{Dark: true})
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	click(t, tt, "Ubuntu")
	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
		t.Fatal("宽窗发行版工作区不应阻隔目录")
	}
	for _, label := range []string{"CPU", "内存", "磁盘", "网络"} {
		if !tt.HasText(label) {
			t.Fatalf("资源监视缺少 %s 卡片", label)
		}
	}
	if tt.HasText("环境信息") || tt.HasText("fastfetch") {
		t.Fatal("资源监视不应再显示环境信息或 fastfetch")
	}
	click(t, tt, "Debian")
	if a.Selected != "Debian" {
		t.Fatal("资源监视下无法直接切换发行版")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
		t.Fatal("切换发行版不应打开模态框")
	}
}

func TestExportTernPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_TERN_PREVIEW_DIR")
	if dir == "" {
		t.Skip("设置 LITE_WSL_TERN_PREVIEW_DIR 导出预览图")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, sc := range []struct {
		name, themeID string
		detail, modal bool
		width, height int
	}{
		{"wslui-home-dark", "dark", false, false, 1220, 800},
		{"wslui-detail-fastfetch-dark", "dark", true, false, 1220, 800},
		{"wslui-settings-modal-dark", "dark", false, true, 1220, 800},
		{"wslui-home-light", "light", false, false, 1220, 800},
	} {
		t.Run(sc.name, func(t *testing.T) {
			demo := NewDemo()
			a, _ := newTestApp(t, &fakeBackend{})
			a.Backend = demo
			a.Refresh()
			a.Resources = map[string]wsl.Resources{
				"archlinux": {Memory: "MemTotal:  16777216 kB\nMemAvailable:  13631488 kB", Disk: "Filesystem Size Used Avail Use% Mounted on\n/dev/sdc 1007G 15G 992G 2% /", Load: "0.29 0.37 0.56 1/120 2048"},
				"Ubuntu":    {Memory: "MemTotal:  16777216 kB\nMemAvailable:  12582912 kB", Disk: "Filesystem Size Used Avail Use% Mounted on\n/dev/sdd 256G 69G 187G 27% /", Load: "0.18 0.14 0.10 1/96 1024"},
			}
			a.RebuildResourceLabels()
			a.SetThemeID(sc.themeID)
			a.Select("archlinux")
			a.DetailOpen = sc.detail
			if sc.modal {
				a.OpenSettings()
			}
			tt := ui.NewTesterWith(a.View, float32(sc.width), float32(sc.height), ui.TesterOptions{Dark: theme.IsDark(sc.themeID, false)})
			tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
			f, err := os.Create(filepath.Join(dir, sc.name+".png"))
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

func TestPopoverMenuHoverIsLegible(t *testing.T) {
	a := previewApp(t)
	a.SetThemeID("dark")
	a.DetailTab = 1
	a.ConfigSubTab = 0
	tt := ui.NewTesterWith(a.View, 1200, 1000, ui.TesterOptions{Dark: true})
	click(t, tt, "nat")
	item, ok := tt.AccessNamed("mirrored")
	if !ok {
		t.Fatal("未找到网络模式菜单中的“mirrored”项")
	}
	tt.MoveTo(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
	tt.Frame()
	img := tt.Image()
	sx := int(item.Bounds.X + item.Bounds.W - 8)
	sy := int(item.Bounds.Y + item.Bounds.H/2)
	r, g, b, _ := img.At(sx, sy).RGBA()
	got := s.RGB(uint8(r>>8), uint8(g>>8), uint8(b>>8))
	tok := tokensFor(theme.Dark, true)
	if contrast(tok.OnAccent, got) < 4.5 {
		t.Fatalf("悬停菜单项背景与前景对比度不足: bg=%+v fg=%+v contrast=%.2f", got, tok.OnAccent, contrast(tok.OnAccent, got))
	}
}
