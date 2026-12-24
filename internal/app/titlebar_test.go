package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestApplicationTitleBarLayout(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width         float32
		bar           ui.TitleBar
		height, right float32
	}{
		{"Windows 标准按钮", 1200, ui.TitleBar{Height: 36, Right: 138}, 36, 138},
		{"旧 32px 系统读数取 36px 最小高度", 1200, ui.TitleBar{Height: 32, Right: 138}, 36, 138},
		{"更高标题栏", 1200, ui.TitleBar{Height: 48, Right: 180}, 48, 180},
		{"Linux/headless 零占用", 1200, ui.TitleBar{}, 36, 0},
		{"负值防御", 800, ui.TitleBar{Height: -1, Right: -10}, 36, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := applicationTitleBarLayout(tc.width, tc.bar)
			if l.Height != tc.height || l.RightPadding != tc.right {
				t.Fatalf("布局=%+v", l)
			}
		})
	}
}

func TestTitleBarBrandAndNativeButtonReservation(t *testing.T) {
	for _, width := range []int{800, 1200} {
		for _, dark := range []bool{false, true} {
			for _, lang := range []string{"zh", "en"} {
				a := previewApp(t)
				a.Lang = lang
				tt := ui.NewTesterWith(a.View, float32(width), 800, ui.TesterOptions{Dark: dark})
				tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})

				// 检查无任何节点侵入右上角 Windows 原生三键安全区。
				nativeLeft := float32(width) - 138
				for _, node := range tt.AccessAll() {
					if node.Role == ui.RoleButton && node.Bounds.Y < applicationTitleBarHeight && node.Bounds.X+node.Bounds.W > nativeLeft {
						t.Fatalf("按钮侵入原生窗口按钮安全区: %s %+v", node.Name, node.Bounds)
					}
				}
				drag, ok := tt.AccessByRole(ui.RoleGroup, a.t("Application title bar drag area"))
				if !ok || drag.Bounds.X+drag.Bounds.W > nativeLeft || drag.Bounds.Y < 0 || drag.Bounds.Y+drag.Bounds.H > applicationTitleBarHeight {
					t.Fatalf("拖动区越界或侵占原生按钮区: %+v", drag.Bounds)
				}
				cmd, ok := tt.AccessNamed(a.t("Command palette"))
				if !ok || cmd.Bounds.Y < 0 || cmd.Bounds.Y+cmd.Bounds.H > applicationTitleBarHeight || cmd.Bounds.X+cmd.Bounds.W > nativeLeft {
					t.Fatalf("命令栏入口位置异常：%v %+v", ok, cmd.Bounds)
				}
				if width >= 900 && cmd.Bounds.W < 180 {
					t.Fatalf("宽窗应显示居中命令栏胶囊，实际宽度=%.1f", cmd.Bounds.W)
				}
				if width < 900 && cmd.Bounds.W >= 100 {
					t.Fatalf("窄窗应回退为紧凑搜索图标按钮，实际宽度=%.1f", cmd.Bounds.W)
				}
				// 全局入口集成在标题栏内，同时避开原生窗口三键；宽窗且侧栏展开时不重复展示侧栏已有入口。
				keys := []string{"Refresh", "Settings"}
				if float32(width) < workbenchBreakpoint {
					keys = append(keys, "Import distribution", "Install distribution")
				}
				for _, key := range keys {
					label := a.t(key)
					node, ok := tt.AccessNamed(label)
					if !ok {
						t.Fatalf("缺少控制顶栏按钮 %s", label)
					}
					if node.Bounds.Y < 0 || node.Bounds.Y+node.Bounds.H > applicationTitleBarHeight || node.Bounds.X+node.Bounds.W > nativeLeft {
						t.Fatalf("控制顶栏按钮位置异常：%s %+v", label, node.Bounds)
					}
				}
			}
		}
	}
}
