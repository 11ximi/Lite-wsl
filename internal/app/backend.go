package app

import (
	"context"
	"fmt"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/config"
	"lite-wsl/internal/wsl"
)

// Backend 是界面唯一的数据入口；界面不拼接任何 wsl.exe 参数。
type Backend interface {
	List(context.Context) ([]wsl.Distro, error)
	Online(context.Context) ([]wsl.Online, error)
	Lifecycle(context.Context, string, wsl.Distro) error
	Launch(context.Context, string, wsl.Distro, string) error
	Install(context.Context, string) error
	Import(context.Context, string, string, string) error
	Export(context.Context, wsl.Distro, string) error
	Clone(context.Context, wsl.Distro, string, string) error
	Resources(context.Context, wsl.Distro) (wsl.Resources, error)
	ReadDistroConfig(context.Context, wsl.Distro) (string, error)
	WriteDistroConfig(context.Context, wsl.Distro, string) (string, error)
	RunAction(context.Context, actions.Action, wsl.Distro) (string, error)
	UpdateWSL(context.Context) error
}

type Real struct{ Client *wsl.Client }

func (r Real) List(ctx context.Context) ([]wsl.Distro, error)   { return r.Client.List(ctx) }
func (r Real) Online(ctx context.Context) ([]wsl.Online, error) { return r.Client.Online(ctx) }
func (r Real) UpdateWSL(ctx context.Context) error              { return r.Client.UpdateWSL(ctx) }
func (r Real) Lifecycle(ctx context.Context, op string, d wsl.Distro) error {
	return r.Client.Lifecycle(ctx, op, d)
}
func (r Real) Launch(ctx context.Context, kind string, d wsl.Distro, cmd string) error {
	return r.Client.Launch(ctx, kind, d, cmd)
}
func (r Real) Install(ctx context.Context, name string) error { return r.Client.Install(ctx, name) }
func (r Real) Import(ctx context.Context, name, dir, archive string) error {
	return r.Client.Import(ctx, name, dir, archive)
}
func (r Real) Export(ctx context.Context, d wsl.Distro, path string) error {
	return r.Client.Export(ctx, d, path)
}
func (r Real) Clone(ctx context.Context, d wsl.Distro, name, dir string) error {
	return r.Client.Clone(ctx, d, name, dir)
}
func (r Real) Resources(ctx context.Context, d wsl.Distro) (wsl.Resources, error) {
	return r.Client.Resources(ctx, d)
}
func (r Real) ReadDistroConfig(ctx context.Context, d wsl.Distro) (string, error) {
	return config.ReadDistroText(ctx, r.Client, d)
}
func (r Real) WriteDistroConfig(ctx context.Context, d wsl.Distro, text string) (string, error) {
	doc, e := config.Parse([]byte(text))
	if e != nil {
		return "", e
	}
	return config.WriteDistroConfig(ctx, r.Client, d, doc)
}
func (r Real) RunAction(ctx context.Context, a actions.Action, d wsl.Distro) (string, error) {
	ds, e := r.Client.List(ctx)
	if e != nil {
		return "", e
	}
	for _, actual := range ds {
		if actual.Name == d.Name && (d.ID == "" || actual.ID == d.ID) {
			return actions.Run(ctx, r.Client, a, actual)
		}
	}
	return "", fmt.Errorf("目标发行版身份已变化")
}

func (r Real) WriteDistroConfigChecked(ctx context.Context, d wsl.Distro, text, original string) (string, error) {
	return config.WriteDistroChecked(ctx, r.Client, d, text, original)
}

type AdvancedBackend interface {
	Capabilities(context.Context) (wsl.Capabilities, error)
	Details(context.Context, wsl.Distro) (wsl.DetailInfo, error)
	SystemInfo(context.Context, wsl.Distro) (string, error)
	Manage(context.Context, wsl.Distro, string, string) error
}

func (r Real) Capabilities(ctx context.Context) (wsl.Capabilities, error) { return r.Client.Probe(ctx) }
func (r Real) Details(ctx context.Context, d wsl.Distro) (wsl.DetailInfo, error) {
	return r.Client.Details(ctx, d)
}
func (r Real) SystemInfo(ctx context.Context, d wsl.Distro) (string, error) {
	return r.Client.SystemInfo(ctx, d)
}
func (r Real) Manage(ctx context.Context, d wsl.Distro, op, value string) error {
	return r.Client.Manage(ctx, d, op, value)
}

func (r Real) BatchResources(ctx context.Context, ds []wsl.Distro) (map[string]wsl.Resources, string) {
	return r.Client.BatchResources(ctx, ds)
}

func (r Real) ValidateImportTarget(ctx context.Context, name, dir string) error {
	return r.Client.ValidateImportTarget(ctx, name, dir)
}
