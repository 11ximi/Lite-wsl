package wsl

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
)

// resourceQuery 一次 shell 调用取回内存、磁盘、负载及可选的按发行版隔离的 CPU/RSS 与共享网卡计数。
// 只读 /proc 与 df，不写文件、不启动服务，也不改变发行版状态。
const resourceQuery = `cat /proc/meminfo; printf '\n__DISK__\n'; df -h /; printf '\n__LOAD__\n'; cat /proc/loadavg; ` +
	`printf '\n__CPU__\n'; head -n 1 /proc/stat; grep -c '^cpu[0-9]' /proc/stat 2>/dev/null || echo 0; ` +
	`awk 'BEGIN{s=0} {n=split($0,a,")"); if(n>=2){split(a[n],b," "); s+=b[12]+b[13]}} END{print s}' /proc/[0-9]*/stat 2>/dev/null || echo 0; ` +
	`printf '\n__RSS__\n'; awk '/^VmRSS:/{s+=$2} END{print s+0}' /proc/[0-9]*/status 2>/dev/null || echo 0; ` +
	`printf '\n__NET__\n'; cat /proc/net/dev 2>/dev/null`

// Resources 取单个发行版的资源。先只读查一次运行列表，绝不为已停止的发行版执行 Linux 命令
// （Exec 在 WSL2 上会隐式启动发行版）。
func (c *Client) Resources(ctx context.Context, d Distro) (Resources, error) {
	s, e := c.call(ctx, false, nil, "--list", "--running", "--quiet")
	if e != nil {
		return Resources{}, e
	}
	if !runningNames(s)[d.Name] {
		return Resources{}, errors.New("资源不可用：发行版未运行")
	}
	return c.resourcesRunning(ctx, d)
}

func (c *Client) resourcesRunning(ctx context.Context, d Distro) (Resources, error) {
	out, e := c.Exec(ctx, d, false, nil, "sh", "-c", resourceQuery)
	if e != nil {
		return Resources{}, e
	}
	return ParseResources(out, time.Now().UnixNano())
}

// ParseResources 解析 resourceQuery 的输出；__CPU__ / __RSS__ / __NET__ 为可选扩展段，
// 缺失时保持零值以兼容旧格式输出。
func ParseResources(out string, sampledAt int64) (Resources, error) {
	memPart, rest, ok := strings.Cut(out, "__DISK__")
	if !ok {
		return Resources{}, errors.New("资源输出格式无效")
	}
	diskPart, afterDisk, ok := strings.Cut(rest, "__LOAD__")
	if !ok {
		return Resources{}, errors.New("资源输出格式无效")
	}
	loadPart, afterLoad, hasCPU := strings.Cut(afterDisk, "__CPU__")

	var mem []string
	for _, l := range strings.Split(memPart, "\n") {
		if strings.HasPrefix(l, "MemTotal:") || strings.HasPrefix(l, "MemAvailable:") {
			mem = append(mem, strings.TrimSpace(l))
		}
	}
	res := Resources{
		Memory:    strings.Join(mem, "\n"),
		Disk:      strings.TrimSpace(diskPart),
		Load:      strings.TrimSpace(loadPart),
		SampledAt: sampledAt,
	}
	if !hasCPU {
		return res, nil
	}
	cpuPart, afterCPU, hasRSS := strings.Cut(afterLoad, "__RSS__")
	parseCPUSection(cpuPart, &res)
	if !hasRSS {
		return res, nil
	}
	rssPart, afterRSS, hasNet := strings.Cut(afterCPU, "__NET__")
	if kb, err := strconv.ParseUint(strings.TrimSpace(rssPart), 10, 64); err == nil {
		res.DistroRSSBytes = kb * 1024
	}
	if hasNet {
		parseNetSection(afterRSS, &res)
	}
	return res, nil
}

func parseCPUSection(section string, res *Resources) {
	var lines []string
	for _, l := range strings.Split(section, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			lines = append(lines, t)
		}
	}
	if len(lines) < 3 {
		return
	}
	fields := strings.Fields(lines[0])
	if len(fields) >= 2 && fields[0] == "cpu" {
		var total uint64
		for _, f := range fields[1:] {
			v, err := strconv.ParseUint(f, 10, 64)
			if err == nil {
				total += v
			}
		}
		res.VMCPUTicks = total
	}
	if cores, err := strconv.Atoi(lines[1]); err == nil && cores > 0 {
		res.CPUCores = cores
	}
	if dt, err := strconv.ParseUint(lines[2], 10, 64); err == nil {
		res.DistroCPUTicks = dt
	}
}

func parseNetSection(section string, res *Resources) {
	var rx, tx uint64
	found := false
	for _, l := range strings.Split(section, "\n") {
		iface, stats, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		iface = strings.TrimSpace(iface)
		if iface == "" || iface == "lo" || strings.Contains(iface, " ") {
			continue
		}
		fields := strings.Fields(stats)
		if len(fields) < 10 {
			continue
		}
		r, er := strconv.ParseUint(fields[0], 10, 64)
		t, et := strconv.ParseUint(fields[8], 10, 64)
		if er == nil && et == nil {
			rx += r
			tx += t
			found = true
		}
	}
	if found {
		res.NetRxBytes = rx
		res.NetTxBytes = tx
		res.HasNet = true
	}
}

func runningNames(list string) map[string]bool {
	names := map[string]bool{}
	for _, n := range Names(list) {
		names[n] = true
	}
	return names
}

// BatchResources 每次快照只校正一次运行列表，之后的 Linux 采样串行执行（并发上限 1），
// 单个发行版失败只记录该发行版的错误，不影响其他发行版。
func (c *Client) BatchResources(ctx context.Context, ds []Distro) (map[string]Resources, string) {
	result := map[string]Resources{}
	running, e := c.call(ctx, false, nil, "--list", "--running", "--quiet")
	if e != nil {
		return result, e.Error()
	}
	names := runningNames(running)
	var notes []string
	done := map[string]bool{}
	for _, d := range ds {
		if ctx.Err() != nil {
			break
		}
		if d.State != Running || !names[d.Name] || done[d.Name] {
			continue
		}
		done[d.Name] = true
		r, e := c.resourcesRunning(ctx, d)
		if e != nil {
			if ctx.Err() != nil {
				// 取消不是发行版故障，不要把 "context canceled" 混进资源提示。
				break
			}
			notes = append(notes, d.Name+": "+e.Error())
			continue
		}
		result[d.Name] = r
	}
	return result, strings.Join(notes, "; ")
}
