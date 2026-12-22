//go:build frame_probe

// 帧探针：仅在 -tags frame_probe 构建时编译，用于在真实 Windows 窗口上测量帧间隔。
// 默认发行构建不包含此文件，运行时没有任何额外开销或环境变量。
package main

import (
	"encoding/json"
	"os"
	"sort"
	"time"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/app"
)

type frameProbe struct {
	frames    int
	limit     int
	done      bool
	last      time.Time
	intervals []time.Duration
	costs     []time.Duration
	path      string
	vibrancy  bool
	width     float32
	height    float32
	reduce    bool
}

func (p *frameProbe) view(a *app.App) func() {
	return func() {
		c := ui.Current()
		size := c.Size().Peek()
		p.width, p.height = size.Width, size.Height
		p.vibrancy = c.Vibrancy().Peek()
		p.reduce = ui.Untrack(func() bool { return c.Preferences().ReduceMotion })
		start := time.Now()
		a.View()
		p.costs = append(p.costs, time.Since(start))
		// The retained view mounts once. OnFrame asks the display for frames
		// and records their cadence without rebuilding the element tree.
		ui.OnFrame(func(f ui.Frame) bool {
			if p.done {
				return false
			}
			if !p.last.IsZero() {
				p.intervals = append(p.intervals, f.Now.Sub(p.last))
			}
			p.last = f.Now
			p.frames++
			if p.frames < p.limit {
				return true
			}
			p.done = true
			p.write()
			return false
		})
	}
}

func countOver(values []time.Duration, limit time.Duration) int {
	n := 0
	for _, v := range values {
		if v > limit {
			n++
		}
	}
	return n
}

func percentile(values []time.Duration, q float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]time.Duration(nil), values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	idx := int(q * float64(len(sorted)-1))
	return float64(sorted[idx].Microseconds()) / 1000
}

func (p *frameProbe) write() {
	fps := 0.0
	if len(p.intervals) > 0 {
		total := time.Duration(0)
		for _, d := range p.intervals {
			total += d
		}
		fps = float64(len(p.intervals)) / total.Seconds()
	}
	out := map[string]any{
		"frames":                  p.frames,
		"fps":                     fps,
		"interval_p50_ms":         percentile(p.intervals, 0.50),
		"interval_p95_ms":         percentile(p.intervals, 0.95),
		"interval_max_ms":         percentile(p.intervals, 1),
		"cost_p50_ms":             percentile(p.costs, 0.50),
		"cost_p95_ms":             percentile(p.costs, 0.95),
		"cost_min_ms":             percentile(p.costs, 0),
		"cost_max_ms":             percentile(p.costs, 1),
		"cost_samples_over_100us": countOver(p.costs, 100*time.Microsecond),
		"vibrancy":                p.vibrancy,
		"width_dip":               p.width,
		"height_dip":              p.height,
		"reduce_motion":           p.reduce,
	}
	encoded, _ := json.MarshalIndent(out, "", "  ")
	_ = os.WriteFile(p.path, append(encoded, '\n'), 0o600)
}

func frameProbeContent(a *app.App, path string, frames int) func() {
	return (&frameProbe{limit: frames, path: path}).view(a)
}
