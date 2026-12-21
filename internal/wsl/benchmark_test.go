package wsl

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"lite-wsl/internal/platform"
)

func BenchmarkParseVerbose(b *testing.B) {
	var text strings.Builder
	text.WriteString("NAME STATE VERSION\n")
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&text, " Work Distro %03d     Running    2\n", i)
	}
	data := text.String()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = ParseVerbose(data)
	}
}

func BenchmarkNames(b *testing.B) {
	var text strings.Builder
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&text, "Work Distro %03d\r\n", i)
	}
	data := text.String()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = Names(data)
	}
}

func BenchmarkDecodeUTF16(b *testing.B) {
	data := utf16le(strings.Repeat("发行版 Ubuntu 运行中 2\r\n", 200))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = Decode(data)
	}
}

// benchRunner 只按参数返回固定输出，不记录调用，避免 benchmark 自身累积内存。
type benchRunner struct {
	payload platform.Result
	list    platform.Result
}

func (r benchRunner) Run(_ context.Context, req platform.Request) (platform.Result, error) {
	if len(req.Args) > 0 && req.Args[0] == "--list" {
		return r.list, nil
	}
	return r.payload, nil
}

// BenchmarkBatchResources 度量一次完整资源快照的解析/调用开销：
// 每个运行中发行版 1 次采样（200 个发行版中 100 个运行），运行状态复用 List 结果。
func BenchmarkBatchResources(b *testing.B) {
	var list strings.Builder
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&list, "Work Distro %03d\r\n", i)
	}
	ds := make([]Distro, 0, 200)
	for i := 0; i < 200; i++ {
		state := Stopped
		if i < 100 {
			state = Running
		}
		ds = append(ds, Distro{Name: fmt.Sprintf("Work Distro %03d", i), State: state})
	}
	c := New(benchRunner{
		list: platform.Result{Stdout: []byte(list.String())},
		payload: platform.Result{Stdout: []byte("MemTotal:       8388608 kB\nMemAvailable:   6291456 kB\n__DISK__\n" +
			"Filesystem      Size  Used Avail Use% Mounted on\n/dev/sdc        256G   18G  238G   8% /\n" +
			"__LOAD__\n0.12 0.08 0.04 1/100 123\n")},
	})
	c.probed = true
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if got, note := c.BatchResources(context.Background(), ds); len(got) != 100 || note != "" {
			b.Fatalf("len=%d note=%q", len(got), note)
		}
	}
}
