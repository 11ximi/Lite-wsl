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
type Resources struct {
	Memory, Disk, Load string
	// SampledAt 是采样时间（Unix 纳秒），用于计算相邻采样的速率。
	SampledAt int64
	// DistroCPUTicks 为当前发行版 PID 命名空间内进程 utime+stime 之和（可按发行版隔离）。
	// VMCPUTicks 为 /proc/stat 首行总 jiffies（共享 WSL 虚拟机）；CPUCores 为逻辑核心数。
	DistroCPUTicks, VMCPUTicks uint64
	CPUCores                   int
	// DistroRSSBytes 为当前发行版 PID 命名空间内进程 VmRSS 之和（字节，可按发行版隔离；不含内核页缓存）。
	DistroRSSBytes uint64
	// NetRxBytes / NetTxBytes 为非回环网卡累计收发字节（/proc/net/dev，WSL 2 所有发行版共享网络命名空间）。
	NetRxBytes, NetTxBytes uint64
	HasNet                 bool
}
