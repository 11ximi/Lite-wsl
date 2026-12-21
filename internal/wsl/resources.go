package wsl

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// resourceQuery 一次 shell 调用取回内存、磁盘、负载及可选的按发行版隔离的 CPU/RSS 与共享网卡计数。
// 只读 /proc 与 df，不写文件、不启动服务，也不改变发行版状态。
//
// 性能：整段采集只启动 awk 一次（外加 df 与 getconf 两个外部工具），由 awk 单遍读取
// /proc/meminfo、/proc/stat、/proc/[0-9]*/stat 等文件并按协议顺序输出，避免此前十几个
// 管道/工具进程重复读取 /proc/[0-9]*/stat。RSS 统一取 /proc/<pid>/stat 的 rss 页数 × 页大小，
// 保证进程合计与逐进程明细来自同一份内核计数。
const resourceQuery = `DISK=$(df -h / 2>/dev/null); PAGE=$(getconf PAGESIZE 2>/dev/null || echo 4096); export DISK PAGE
{ cat /proc/[0-9]*/stat 2>/dev/null || true; } | awk 'BEGIN{
  disk = ENVIRON["DISK"]; page = ENVIRON["PAGE"] + 0;
  while ((getline l < "/proc/meminfo") > 0) if (l ~ /^MemTotal:|^MemAvailable:/) print l;
  close("/proc/meminfo");
  printf "\n__DISK__\n%s", disk;
  printf "\n__LOAD__\n";
  if ((getline l < "/proc/loadavg") > 0) print l;
  close("/proc/loadavg");
  cpu = ""; ncores = 0; cores = "";
  while ((getline l < "/proc/stat") > 0) {
    if (l ~ /^cpu / && cpu == "") cpu = l;
    else if (l ~ /^cpu[0-9]/) { ncores++; cores = cores l "\n"; }
  }
  close("/proc/stat");
  ticks = 0; rssp = 0; procs = "";
  while ((getline l) > 0) {
    p = index(l, "("); q = 0;
    for (i = length(l); i > p; i--) if (substr(l, i, 1) == ")") { q = i; break }
    if (p < 2 || q <= p) continue;
    pid = substr(l, 1, p-1); gsub(/[ \t\r\n]/, "", pid);
    if (pid !~ /^[0-9]+$/) continue;
    comm = substr(l, p+1, q-p-1);
    n = split(substr(l, q+2), f, " ");
    if (n < 22) continue;
    t = f[12] + f[13] + 0; r = f[22] + 0;
    ticks += t; rssp += r;
    gsub(/[\t\r\n]/, " ", comm);
    if (t > 0 || r > 0) procs = procs pid "\t" t "\t" r "\t" comm "\n";
  }
  printf "\n__CPU__\n%s\n%d\n%.0f\n", cpu, ncores, ticks;
  printf "\n__RSS__\n%.0f\n", rssp * page / 1024;
  printf "\n__NET__\n";
  while ((getline l < "/proc/net/dev") > 0) print l;
  close("/proc/net/dev");
  printf "\n__UPTIME__\n";
  if ((getline l < "/proc/uptime") > 0) print l;
  close("/proc/uptime");
  printf "\n__CORES__\n%s", cores;
  printf "\n__PAGESIZE__\n%.0f\n", page;
  printf "\n__PROCS__\n%s", procs;
  exit;
}'`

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
		return Resources{}, fmt.Errorf("资源采样失败: %s", conciseError(e))
	}
	return ParseResources(out, time.Now().UnixNano())
}

// conciseError 只保留错误首行并限制长度，避免把完整 stdout（如 /proc/meminfo）
// 拼进周期性资源提示里撑满界面。
func conciseError(e error) string {
	if e == nil {
		return ""
	}
	msg := e.Error()
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		msg = msg[:i]
	}
	msg = strings.TrimSpace(msg)
	const limit = 240
	if len(msg) <= limit {
		return msg
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(msg[cut]) {
		cut--
	}
	return msg[:cut] + "…"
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
		parseExtendedResources(afterRSS, &res)
	}
	return res, nil
}

func parseExtendedResources(rest string, res *Resources) {
	before, tail, ok := strings.Cut(rest, "__UPTIME__")
	parseNetSection(before, res)
	if !ok {
		return
	}
	if before, tail, ok = strings.Cut(tail, "__CORES__"); ok {
		parseUptimeSection(before, res)
	} else {
		parseUptimeSection(tail, res)
		return
	}
	if before, tail, ok = strings.Cut(tail, "__PAGESIZE__"); ok {
		parseCoreSection(before, res)
	} else {
		parseCoreSection(tail, res)
		return
	}
	pageSize := uint64(4096)
	if before, tail, ok = strings.Cut(tail, "__PROCS__"); ok {
		pageSize = parsePageSizeSection(before)
		parseProcSection(tail, res, pageSize)
		return
	}
	_ = parsePageSizeSection(tail)
}

func parseUptimeSection(section string, res *Resources) {
	f := strings.Fields(section)
	if len(f) == 0 {
		return
	}
	seconds, err := strconv.ParseFloat(f[0], 64)
	if err == nil && seconds >= 0 {
		res.UptimeSeconds = uint64(seconds)
	}
}

func parseCoreSection(section string, res *Resources) {
	var cores []uint64
	for _, line := range strings.Split(section, "\n") {
		f := strings.Fields(strings.TrimSpace(line))
		if len(f) < 2 || !strings.HasPrefix(f[0], "cpu") || f[0] == "cpu" {
			continue
		}
		// /proc/stat 的 cpuN 字段顺序为 user nice system idle iowait irq softirq steal guest guest_nice。
		// 只累计忙碌时间：idle/iowait 不占用 CPU，guest/guest_nice 已分别计入 user/nice，
		// 若全部相加则每核增量恒等于墙上时间，占用率会永远显示 100%。
		var total uint64
		for idx, raw := range f[1:] {
			switch idx {
			case 3, 4, 8, 9: // idle, iowait, guest, guest_nice
				continue
			}
			if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
				total += v
			}
		}
		cores = append(cores, total)
	}
	res.CPUCoreTicks = cores
}

func parsePageSizeSection(section string) uint64 {
	f := strings.Fields(section)
	if len(f) == 0 {
		return 4096
	}
	v, err := strconv.ParseUint(f[0], 10, 64)
	if err != nil || v < 512 || v > 1<<20 {
		return 4096
	}
	return v
}

func parseProcSection(section string, res *Resources, pageSize uint64) {
	res.HasProcesses = true
	for _, line := range strings.Split(section, "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), "\t", 4)
		if len(parts) < 4 {
			continue
		}
		pid, err := strconv.Atoi(parts[0])
		if err != nil || pid <= 0 {
			continue
		}
		ticks, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			continue
		}
		pages, err := strconv.ParseUint(parts[2], 10, 64)
		if err != nil {
			continue
		}
		if pages > ^uint64(0)/pageSize {
			pages = 0
		}
		res.Processes = append(res.Processes, ProcessInfo{
			PID: pid, Name: strings.TrimSpace(parts[3]), CPUTicks: ticks, RSSBytes: pages * pageSize,
		})
	}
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

// BatchResources 串行采样运行中的发行版（并发上限 1）；单个发行版失败只记录该发行版的错误，
// 不影响其他发行版，已取得的结果在超时/取消时也会保留。
//
// 是否运行直接复用 List 的结果：List 每轮已经用权威的 `--list --running --quiet` 校正过状态，
// 这里不再重复启动一次 wsl.exe。信任 List 的状态仍能保证不为已停止的发行版执行命令。
func (c *Client) BatchResources(ctx context.Context, ds []Distro) (map[string]Resources, string) {
	result := map[string]Resources{}
	var notes []string
	done := map[string]bool{}
	for _, d := range ds {
		if ctx.Err() != nil {
			break
		}
		if d.State != Running || done[d.Name] {
			continue
		}
		done[d.Name] = true
		r, e := c.resourcesRunning(ctx, d)
		if e != nil {
			if ctx.Err() != nil {
				// 超时/取消不是发行版故障，不要把 "context canceled" 混进资源提示；
				// 上层会保留已采到的结果并给出降级提示。
				break
			}
			notes = append(notes, d.Name+": "+e.Error())
			continue
		}
		result[d.Name] = r
	}
	return result, strings.Join(notes, "; ")
}
