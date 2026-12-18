package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/wsl"
)

// Demo 只用于 --demo 预览；正式运行绝不自动回退到模拟数据。
type Demo struct {
	mu   sync.Mutex
	ds   []wsl.Distro
	tick uint64
}

func NewDemo() *Demo {
	return &Demo{ds: []wsl.Distro{
		{Name: "archlinux", ID: "demo-arch", Path: `D:\linux\archlinux`, State: wsl.Running, Version: 2, Default: true},
		{Name: "Ubuntu", ID: "demo-ubuntu", Path: `D:\linux\ubuntu`, State: wsl.Running, Version: 2},
		{Name: "Debian", ID: "demo-debian", Path: `D:\linux\debian`, State: wsl.Stopped, Version: 2},
	}}
}
func (d *Demo) List(ctx context.Context) ([]wsl.Distro, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]wsl.Distro(nil), d.ds...), nil
}
func (d *Demo) Online(ctx context.Context) ([]wsl.Online, error) {
	return []wsl.Online{{Name: "Ubuntu-24.04", Description: "Ubuntu 24.04 LTS"}, {Name: "Debian", Description: "Debian GNU/Linux"}}, nil
}
func (d *Demo) Lifecycle(ctx context.Context, op string, x wsl.Distro) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if op == "shutdown" {
		for i := range d.ds {
			if d.ds[i].State == wsl.Running {
				d.ds[i].State = wsl.Stopped
			}
		}
		return nil
	}
	for i := range d.ds {
		if d.ds[i].Name != x.Name {
			continue
		}
		switch op {
		case "start":
			d.ds[i].State = wsl.Running
		case "stop":
			d.ds[i].State = wsl.Stopped
		case "restart":
			d.ds[i].State = wsl.Running
		case "default":
			for j := range d.ds {
				d.ds[j].Default = j == i
			}
		case "unregister":
			d.ds = append(d.ds[:i], d.ds[i+1:]...)
			return nil
		default:
			return errors.New("演示模式未实现: " + op)
		}
		return nil
	}
	return errors.New("演示模式中不存在该发行版")
}
func (d *Demo) Launch(ctx context.Context, kind string, x wsl.Distro, cmd string) error { return nil }
func (d *Demo) Install(ctx context.Context, name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ds = append(d.ds, wsl.Distro{Name: name, State: wsl.Stopped, Version: 2})
	return nil
}
func (d *Demo) Import(ctx context.Context, name, dir, archive string) error {
	if name == "" {
		return errors.New("演示模式：名称不能为空")
	}
	return d.Install(ctx, name)
}
func (d *Demo) Export(ctx context.Context, x wsl.Distro, path string) error {
	if path == "" {
		return errors.New("演示模式：路径不能为空")
	}
	return nil
}
func (d *Demo) Clone(ctx context.Context, x wsl.Distro, name, dir string) error {
	if name == "" {
		return errors.New("演示模式：名称不能为空")
	}
	return d.Install(ctx, name)
}
func (d *Demo) Resources(ctx context.Context, x wsl.Distro) (wsl.Resources, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if x.State != wsl.Running {
		return wsl.Resources{}, errors.New("演示模式：未运行")
	}
	d.tick++
	t := d.tick
	rss := uint64(380<<20) + (t%5)*(24<<20)
	cpuDistro := t * 95
	disk := "Filesystem Size Used Avail Use% Mounted on\n/dev/sdc 256G 18G 238G 8% /"
	if x.Name == "archlinux" {
		rss = uint64(210<<20) + (t%4)*(12<<20)
		cpuDistro = t * 35
		disk = "Filesystem Size Used Avail Use% Mounted on\n/dev/sdd 128G 9G 119G 7% /"
	}
	return wsl.Resources{
		Memory:         "MemTotal: 8388608 kB\nMemAvailable: 6291456 kB",
		Disk:           disk,
		Load:           "0.18 0.14 0.10 1/96 1024",
		SampledAt:      time.Now().UnixNano(),
		VMCPUTicks:     t * 1600,
		CPUCores:       8,
		DistroCPUTicks: cpuDistro,
		DistroRSSBytes: rss,
		NetRxBytes:     t * (420 << 10),
		NetTxBytes:     t * (95 << 10),
		HasNet:         true,
	}, nil
}
func (d *Demo) ReadDistroConfig(ctx context.Context, x wsl.Distro) (string, error) {
	return "[boot]\nsystemd = true\n", nil
}
func (d *Demo) WriteDistroConfig(ctx context.Context, x wsl.Distro, text string) (string, error) {
	return "/etc/wsl.conf.bak-demo（演示，未写入）", nil
}
func (d *Demo) RunAction(ctx context.Context, a actions.Action, x wsl.Distro) (string, error) {
	return "演示模式：未执行 " + a.Command, nil
}

func (d *Demo) Capabilities(context.Context) (wsl.Capabilities, error) {
	return wsl.Capabilities{DistributionID: true, Move: true, Resize: true, DefaultUser: true, Convert: true}, nil
}
func (d *Demo) Details(ctx context.Context, x wsl.Distro) (wsl.DetailInfo, error) {
	info := wsl.DetailInfo{
		ID:               x.ID,
		Path:             x.Path,
		VHDBytes:         15 * (1 << 30),
		VHDKnown:         true,
		VHDCapacity:      1024 * (1 << 30),
		VHDCapacityKnown: true,
		WSLVersion:       "WSL 版本: 3.0.5.0\n内核版本: 6.18.58.1-1\nWindows 版本: 10.0.22621.5335",
	}
	return info, nil
}
func (d *Demo) FetchFastfetch(ctx context.Context, x wsl.Distro) (wsl.FastfetchInfo, error) {
	if x.State != wsl.Running {
		return wsl.FastfetchInfo{}, errors.New("演示模式：未运行")
	}
	osName, osID, pkgs := "Ubuntu 24.04.1 LTS x86_64", "ubuntu", "842 (dpkg)"
	if x.Name == "archlinux" {
		osName, osID, pkgs = "Arch Linux x86_64", "arch", "614 (pacman)"
	}
	return wsl.FastfetchInfo{
		User:     "suyu",
		Host:     x.Name,
		OS:       osName,
		OSID:     osID,
		Kernel:   "6.18.58.1-1-microsoft-standard-WSL2",
		Uptime:   "2 hours, 14 mins",
		Shell:    "zsh 5.9",
		CPU:      "AMD Ryzen 7 7840HS (16) @ 5.14 GHz",
		LocalIP:  "172.24.16.42",
		Packages: pkgs,
		Live:     true,
	}, nil
}
func (d *Demo) SystemInfo(context.Context, wsl.Distro) (string, error) {
	return "演示模式 · Linux 系统信息", nil
}
func (d *Demo) Manage(ctx context.Context, x wsl.Distro, op, value string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.ds {
		if d.ds[i].Name == x.Name {
			switch op {
			case "move":
				d.ds[i].Path = value
			case "version":
				if value == "1" {
					d.ds[i].Version = 1
				} else {
					d.ds[i].Version = 2
				}
			}
			return nil
		}
	}
	return errors.New("演示目标不存在")
}
