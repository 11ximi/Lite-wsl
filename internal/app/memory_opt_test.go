package app

import (
	"os"
	"strings"
	"testing"

	"lite-wsl/internal/wsl"
)

func TestHiddenWindowPausesResourceSamplingAndResumesRefresh(t *testing.T) {
	a, _ := newTestApp(t, &fakeBackend{})
	refreshes := 0
	a.RequestRefresh = func() { refreshes++ }

	if !a.NeedsResourceSample() {
		t.Fatal("default visible distros resource tab should sample resources")
	}
	a.SetWindowVisible(false)
	if a.NeedsResourceSample() {
		t.Fatal("hidden window must pause Linux resource sampling")
	}
	if refreshes != 0 {
		t.Fatalf("hiding window must not trigger refresh, got %d", refreshes)
	}
	a.SetWindowVisible(true)
	if !a.NeedsResourceSample() {
		t.Fatal("showing window must resume resource sampling")
	}
	if refreshes != 1 {
		t.Fatalf("resuming visible resource tab should request 1 immediate refresh, got %d", refreshes)
	}
}

func TestSteadyApplySnapshotZeroAllocs(t *testing.T) {
	a := benchmarkApp(50)
	for i := range a.Distros {
		a.Distros[i].State = wsl.Running
	}
	r := map[string]wsl.Resources{}
	for _, d := range a.Distros {
		r[d.Name] = wsl.Resources{
			Memory: "MemTotal: 8388608 kB\nMemAvailable: 6291456 kB",
			Disk:   "Filesystem Size Used Avail Use% Mounted\n/dev/sdc 256G 18G 238G 8% /",
			Load:   "0.12 0.08 0.04 1/100 123",
		}
	}
	snap := Snapshot{Distros: a.Distros, Resources: r}
	a.ApplySnapshot(snap)

	allocs := testing.AllocsPerRun(50, func() {
		if a.ApplySnapshot(snap) {
			t.Fatal("unchanged snapshot should not report change")
		}
	})
	if allocs != 0 {
		t.Fatalf("unchanged ApplySnapshot allocated %.1f allocs/run, want 0", allocs)
	}
}

func TestAppendSampleReusesFixedWindow(t *testing.T) {
	var series []float32
	for i := 0; i < resourceHistoryLimit+30; i++ {
		series = appendSample(series, float32(i))
	}
	if len(series) != resourceHistoryLimit || cap(series) != resourceHistoryLimit {
		t.Fatalf("len=%d cap=%d, want %d", len(series), cap(series), resourceHistoryLimit)
	}
	if series[0] != 30 || series[len(series)-1] != float32(resourceHistoryLimit+29) {
		t.Fatalf("unexpected sliding window endpoints: first=%v last=%v", series[0], series[len(series)-1])
	}
}

func TestNSISBootstrapperAvoidsTasklistAndShellFlush(t *testing.T) {
	raw, err := os.ReadFile("../../installer/lite-wsl.nsi")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	for _, forbidden := range []string{"tasklist.exe", "nsExec::", "SHChangeNotify"} {
		if strings.Contains(src, forbidden) {
			t.Errorf("installer/lite-wsl.nsi must not contain %q", forbidden)
		}
	}
}
