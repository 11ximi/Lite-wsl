//go:build !windows

package platform

import (
	"runtime"
	"runtime/debug"
)

// TrimProcessMemory 回收 Go 堆内存并向操作系统归还空闲页。
func TrimProcessMemory() {
	runtime.GC()
	debug.FreeOSMemory()
}
