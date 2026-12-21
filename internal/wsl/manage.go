package wsl

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// DetailInfo 汇总详情页可以“离线”读到的信息：注册表路径、VHD 文件与 WSL 版本。
// 不为了展示详情启动发行版。
type DetailInfo struct {
	ID, Path, VHDPath, WSLVersion string

	// VHDBytes 是 VHD 文件在磁盘上的字节数（stat 大小），不是虚拟容量。
	VHDBytes int64
	VHDKnown bool

	// VHDCapacity 是 VHDX 元数据中的虚拟容量；动态扩展文件通常远大于文件字节数。
	VHDCapacity      int64
	VHDCapacityKnown bool

	// DiskUsage 是运行中发行版根文件系统看到的逻辑磁盘使用量；停止态不隐式启动，因此可能未知。
	DiskUsage DiskUsage
}

// linuxUser 按 Linux 账号上限（32 字符）限制，并禁止以 - 开头，避免被当作选项。
var linuxUser = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,30}[$]?$`)
var resizeValue = regexp.MustCompile(`^[1-9][0-9]*(B|M|MB|G|GB|T|TB)$`)

// Details 只读注册表路径、VHD 元数据与 wsl --version。
// 版本查询失败时不报错：路径与容量仍然可用，能力探测会在别处单独报告版本问题。
func (c *Client) Details(ctx context.Context, d Distro) (DetailInfo, error) {
	info := DetailInfo{ID: d.ID, Path: d.Path}
	if info.Path == "" {
		// 没有路径时尽力从注册表补一次；失败不影响后续（不启动发行版）。
		if x, e := c.Resolve(ctx, d); e == nil {
			info.ID, info.Path = x.ID, x.Path
		}
	}
	if info.Path != "" {
		path, size, found, e := findVHD(info.Path)
		if e != nil {
			return info, e
		}
		if found {
			info.VHDPath, info.VHDBytes, info.VHDKnown = path, size, true
			if capacity, ok := VHDXCapacity(path); ok {
				info.VHDCapacity, info.VHDCapacityKnown = capacity, true
			}
		}
	}
	if text, e := c.call(ctx, false, nil, "--version"); e == nil {
		info.WSLVersion = strings.TrimSpace(text)
	}
	if d.State == Running {
		if text, e := c.Exec(ctx, d, false, nil, "df", "-B1", "/"); e == nil {
			info.DiskUsage = parseDiskUsage(text)
		}
	}
	return info, nil
}

// findVHD 在安装目录里找到真正的发行版 VHD：忽略 swap.vhd(x) 与其他文件，取最大者。
// 目录不存在视为“没有 VHD”，不算错误。
func findVHD(dir string) (string, int64, bool, error) {
	entries, e := os.ReadDir(dir)
	if errors.Is(e, os.ErrNotExist) || errors.Is(e, os.ErrInvalid) {
		return "", 0, false, nil
	}
	if e != nil {
		return "", 0, false, e
	}
	path, size := "", int64(-1)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := strings.ToLower(entry.Name())
		if !strings.HasSuffix(name, ".vhdx") && !strings.HasSuffix(name, ".vhd") {
			continue
		}
		if name == "swap.vhdx" || name == "swap.vhd" {
			continue
		}
		info, e := entry.Info()
		if e != nil || !info.Mode().IsRegular() {
			continue
		}
		if info.Size() > size {
			path, size = filepath.Join(dir, entry.Name()), info.Size()
		}
	}
	if size < 0 {
		return "", 0, false, nil
	}
	return path, size, true, nil
}

// SystemInfo 只在发行版确实处于运行中时读取 /etc/os-release；停止态返回明确错误且不自动启动。
func (c *Client) SystemInfo(ctx context.Context, d Distro) (string, error) {
	ds, e := c.List(ctx)
	if e != nil {
		return "", e
	}
	x, e := matchDistro(ds, d)
	if e != nil {
		return "", e
	}
	if x.State != Running {
		return "", errors.New("发行版未运行；系统信息查询不会自动启动它")
	}
	return c.Exec(ctx, x, false, nil, "cat", "/etc/os-release")
}

// Resolve 返回注册表中与 d 对应的当前条目：优先按 GUID，其次按名称，并在 GUID 不一致时拒绝。
func (c *Client) Resolve(ctx context.Context, d Distro) (Distro, error) {
	ds, e := c.List(ctx)
	if e != nil {
		return Distro{}, e
	}
	return matchDistro(ds, d)
}

// matchDistro 按 GUID 优先、名称后备匹配；同名但 GUID 不同视为目标身份已变化。
func matchDistro(ds []Distro, d Distro) (Distro, error) {
	for _, x := range ds {
		if d.ID != "" && x.ID != "" && strings.EqualFold(x.ID, d.ID) {
			return x, nil
		}
	}
	for _, x := range ds {
		if x.Name != d.Name {
			continue
		}
		if d.ID != "" && x.ID != "" && !strings.EqualFold(x.ID, d.ID) {
			return Distro{}, errors.New("目标身份已变化：同名发行版的 GUID 已不同，请刷新列表")
		}
		return x, nil
	}
	return Distro{}, errors.New("发行版已不存在")
}

// samePath 比较两个安装路径；注册表里的 Windows 路径大小写与结尾分隔符都可能不同，
// 因此不依赖 filepath.Abs（测试在非 Windows 平台运行时会把盘符当成相对路径）。
func samePath(a, b string) bool {
	a = strings.ToLower(strings.TrimRight(filepath.Clean(a), `\/`))
	b = strings.ToLower(strings.TrimRight(filepath.Clean(b), `\/`))
	return a != "" && a == b
}

// nestedIn 判断 target 是否位于 source 内部（大小写不敏感，同时接受 / 与 \ 分隔符）。
func nestedIn(source, target string) bool {
	s := strings.ToLower(strings.TrimRight(filepath.Clean(source), `\/`))
	t := strings.ToLower(strings.TrimRight(filepath.Clean(target), `\/`))
	if s == "" || t == "" {
		return false
	}
	if s == t {
		return true
	}
	return strings.HasPrefix(t, s+`\`) || strings.HasPrefix(t, s+"/")
}

func parseDiskUsage(raw string) DiskUsage {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		fields := strings.Fields(lines[i])
		if len(fields) < 6 || fields[4] == "Use%" {
			continue
		}
		total, e1 := strconv.ParseUint(fields[1], 10, 64)
		used, e2 := strconv.ParseUint(fields[2], 10, 64)
		available, e3 := strconv.ParseUint(fields[3], 10, 64)
		if e1 == nil && e2 == nil && e3 == nil && total >= used {
			return DiskUsage{UsedBytes: used, AvailableBytes: available, TotalBytes: total, Known: true}
		}
	}
	return DiskUsage{}
}

func normalizeResize(value string) (string, error) {
	v := strings.ToUpper(strings.TrimSpace(value))
	if !resizeValue.MatchString(v) {
		return "", errors.New("容量应为正整数与单位（例如 256GB）；不支持小数，可用单位 B/MB/GB/TB")
	}
	return v, nil
}

// Manage 执行 --manage 系列与 --set-version。所有前置条件在调用 wsl.exe 之前核对，
// 失败时保留 WSL 的原始错误文本，不静默回滚、不删除任何用户目录。
func (c *Client) Manage(ctx context.Context, d Distro, op, value string) error {
	if e := ValidateName(d.Name); e != nil {
		return e
	}
	caps, e := c.Probe(ctx)
	if e != nil {
		return e
	}
	var args []string
	switch op {
	case "move":
		if !caps.Move {
			return errors.New("当前 WSL 不支持 --manage --move")
		}
		if !filepath.IsAbs(value) {
			return errors.New("目标必须为绝对路径")
		}
		value = filepath.Clean(value)
		if _, e := os.Lstat(value); !errors.Is(e, os.ErrNotExist) {
			return errors.New("目标目录必须尚不存在")
		}
		args = []string{"--manage", d.Name, "--move", value}
	case "resize":
		if !caps.Resize {
			return errors.New("当前 WSL 不支持 --manage --resize（需支持该选项的 Store WSL，官方要求 2.5+）")
		}
		if value, e = normalizeResize(value); e != nil {
			return e
		}
		args = []string{"--manage", d.Name, "--resize", value}
	case "compact":
		if !caps.Compact {
			return errors.New("当前 WSL 不支持 --manage --compact（需要支持该选项的新版 WSL）")
		}
		args = []string{"--manage", d.Name, "--compact"}
	case "user":
		if !caps.DefaultUser {
			return errors.New("当前 WSL 不支持 --set-default-user；可在发行版内修改 wsl.conf 的 [user] default")
		}
		if !linuxUser.MatchString(value) {
			return errors.New("Linux 用户名无效")
		}
		args = []string{"--manage", d.Name, "--set-default-user", value}
	case "version":
		if !caps.Convert {
			return errors.New("当前 WSL 不支持 --set-version")
		}
		if value != "1" && value != "2" {
			return errors.New("WSL 版本只能为 1 或 2")
		}
		args = []string{"--set-version", d.Name, value}
	default:
		return errors.New("未知管理操作")
	}

	ds, e := c.List(ctx)
	if e != nil {
		return e
	}
	target, e := matchDistro(ds, d)
	if e != nil {
		return e
	}
	switch op {
	case "move":
		if target.Version != 2 {
			return errors.New("移动仅适用于 WSL 2；WSL 1 发行版没有可移动的 VHD 安装目录")
		}
		if target.State != Stopped {
			return errors.New("请先明确停止目标发行版，再执行移动")
		}
		if nestedIn(target.Path, value) {
			return errors.New("目标目录不能是当前安装目录本身或位于其内部")
		}
	case "resize":
		if target.Version != 2 {
			return errors.New("磁盘扩容仅适用于 WSL 2")
		}
		for _, x := range ds {
			if x.State != Stopped {
				return errors.New("扩容前必须由用户明确关闭所有 WSL 发行版；本操作不会自动 shutdown")
			}
		}
	case "compact":
		if target.Version != 2 {
			return errors.New("磁盘压缩仅适用于 WSL 2")
		}
		if target.State != Stopped {
			return errors.New("压缩前必须先停止目标发行版")
		}
	case "version":
		if target.State != Stopped {
			return errors.New("请先明确停止目标发行版，再执行 WSL 版本转换")
		}
	case "user":
		// WSL 会以该发行版执行 id -u 校验用户名，已停止的发行版可能因此被启动，
		// 但这是 WSL 自身的约定，不在这里额外启停。
	}

	if _, e = c.call(ctx, true, nil, args...); e != nil {
		return c.manageFailure(ctx, op, d, target, value, e)
	}
	switch op {
	case "move":
		after, e := c.List(ctx)
		if e != nil {
			return fmt.Errorf("移动命令已执行，但刷新列表失败，请手动核对注册表安装路径: %w", e)
		}
		moved, e := matchDistro(after, d)
		if e != nil {
			return fmt.Errorf("移动命令已执行，但无法在注册表中确认结果: %w", e)
		}
		if !samePath(moved.Path, value) {
			return fmt.Errorf("移动命令已完成，但注册表安装路径为 %q，与目标 %q 不一致；请刷新核对，勿删除原目录", moved.Path, value)
		}
	case "version":
		after, e := c.List(ctx)
		if e != nil {
			return fmt.Errorf("转换命令已执行，但刷新列表失败，请手动核对版本: %w", e)
		}
		converted, e := matchDistro(after, d)
		if e != nil {
			return fmt.Errorf("转换命令已执行，但无法在列表中确认结果: %w", e)
		}
		if fmt.Sprint(converted.Version) != value {
			return fmt.Errorf("转换命令已完成，但列表显示版本为 %d，未达到目标 %s", converted.Version, value)
		}
	}
	return nil
}

// manageFailure 保留 WSL 原始错误，并在移动失败后只读核对注册表路径，明确告诉用户原目录是否被动过。
func (c *Client) manageFailure(ctx context.Context, op string, d, before Distro, value string, cause error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("管理命令已取消；WSL 侧作业可能仍在进行，请刷新核对后再操作: %w", cause)
	}
	if op != "move" {
		return cause
	}
	ds, e := c.List(ctx)
	if e != nil {
		return fmt.Errorf("移动失败，且无法读取注册表核对安装路径；请不要删除原目录 %q: %w", before.Path, cause)
	}
	after, e := matchDistro(ds, d)
	if e != nil {
		return fmt.Errorf("移动失败，且注册表中已找不到该发行版；请自行核对原目录 %q 与目标 %q: %w", before.Path, value, cause)
	}
	if samePath(after.Path, before.Path) {
		return fmt.Errorf("移动失败，安装目录仍为 %q（原目录未被删除）: %w", after.Path, cause)
	}
	return fmt.Errorf("移动失败，但注册表路径已变为 %q；请核对原目录 %q 与目标目录 %q 后再决定保留哪个: %w", after.Path, before.Path, value, cause)
}
