package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// BenchmarkWorkbenchFrame measures the software cost of one full-view layout and
// paint at the shipping window size. It bounds content work per frame; native
// glass compositing and the GPU present are not part of this number.
func BenchmarkWorkbenchFrame(b *testing.B) {
	a := previewApp(&testing.T{})
	a.Select("Ubuntu")
	a.DetailOpen = true
	tt := ui.NewTester(a.View, 1220, 800)
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
