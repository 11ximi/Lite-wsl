package wsl

type State string

const (
	Running    State = "running"
	Stopped    State = "stopped"
	Transition State = "transition"
	Unknown    State = "unknown"
)

type Distro struct {
	Name, ID, Path string
	State          State
	Version        int
	Default        bool
}
type Online struct{ Name, Description string }
type ProcessInfo struct {
	PID      int
	Name     string
	CPUTicks uint64
	RSSBytes uint64
}

type DiskUsage struct {
	UsedBytes, AvailableBytes, TotalBytes uint64
	Known                                 bool
}

type Resources struct {
	Memory, Disk, Load string
	// SampledAt 是采样时间（Unix 纳秒），用于计算相邻采样的速率。
	SampledAt int64
	// DistroCPUTicks 为当前发行版 PID 命名空间内进程 utime+stime 之和（可按发行版隔离）。
	// VMCPUTicks 为 /proc/stat 首行总 jiffies（共享 WSL 虚拟机）；CPUCores 为逻辑核心数。
	DistroCPUTicks, VMCPUTicks uint64
	CPUCores                   int
	// DistroRSSBytes 为当前发行版 PID 命名空间内进程 RSS 之和（字节，取自 /proc/<pid>/stat 的
	// rss 页数 × 页大小，可按发行版隔离；不含内核页缓存；与逐进程明细同源）。
	DistroRSSBytes uint64
	// NetRxBytes / NetTxBytes 为非回环网卡累计收发字节（/proc/net/dev，WSL 2 所有发行版共享网络命名空间）。
	NetRxBytes, NetTxBytes uint64
	HasNet                 bool
	// CPUCoreTicks 为每个逻辑核心累计 jiffies（/proc/stat cpuN），供逐核心差分。
	CPUCoreTicks []uint64
	// UptimeSeconds 为发行版内核启动后的秒数（/proc/uptime）。
	UptimeSeconds uint64
	// Processes 为当前发行版 PID 命名空间进程快照（只读 /proc/PID/stat）。
	Processes    []ProcessInfo
	HasProcesses bool
}
