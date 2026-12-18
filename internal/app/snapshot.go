package app

import (
	"context"
	"lite-wsl/internal/wsl"
	"reflect"
)

type Snapshot struct {
	Distros   []wsl.Distro
	Resources map[string]wsl.Resources
	Note      string
}

func FetchSnapshot(ctx context.Context, b Backend) (Snapshot, error) {
	ds, e := b.List(ctx)
	if e != nil {
		return Snapshot{}, e
	}
	var resources map[string]wsl.Resources
	var note string
	if batch, ok := b.(interface {
		BatchResources(context.Context, []wsl.Distro) (map[string]wsl.Resources, string)
	}); ok {
		resources, note = batch.BatchResources(ctx, ds)
	} else {
		resources, note = FetchResources(ctx, b, ds)
	}
	return Snapshot{ds, resources, note}, ctx.Err()
}

// ApplySnapshot 同时更新发行版、默认项和资源，结果未变化时不要求重绘。
func (a *App) ApplySnapshot(s Snapshot) bool {
	if reflect.DeepEqual(a.Distros, s.Distros) && reflect.DeepEqual(a.Resources, s.Resources) && a.ResourceNote == s.Note && a.ListErr == "" {
		return false
	}
	previous, _ := a.SelectedDistro()
	a.Loading = false
	a.Distros = s.Distros
	a.Resources = s.Resources
	a.recordResourceHistory()
	a.RebuildResourceLabels()
	a.ResourceNote = s.Note
	a.ListErr = ""
	a.validateSelection()
	if current, ok := a.SelectedDistro(); ok && identity(previous) != identity(current) {
		a.LoadDetails()
	}
	if a.Page == "distros" && a.DetailTab == 1 && a.ConfigSubTab == 1 {
		if current, ok := a.SelectedDistro(); ok {
			a.EnsureDistroConfigLoaded(current)
		}
	}
	return true
}
func (a *App) validateSelection() {
	if a.Selected == "" {
		return
	}
	d, ok := a.SelectedDistro()
	if !ok || a.ConfIdentity != "" && a.ConfIdentity != identity(d) {
		a.Selected = ""
		a.ResourceModal = ""
		a.ConfLoaded = false
		a.DetailOpen = false
	}
}
func identity(d wsl.Distro) string { return d.Name + "\x00" + d.ID + "\x00" + d.Path }
