//go:build windows

package platform

import (
	"runtime"
	"runtime/debug"
	"syscall"

	"golang.org/x/sys/windows"
)

var (
	kernel32Memory               = windows.NewLazySystemDLL("kernel32.dll")
	procSetProcessWorkingSetEx   = kernel32Memory.NewProc("SetProcessWorkingSetSizeEx")
	procSetProcessWorkingSetSize = kernel32Memory.NewProc("SetProcessWorkingSetSize")
)

// TrimProcessMemory 回收 Go 堆内存并将空闲工作集页归还给操作系统。
// 仅在窗口隐藏并等待 GPU 空闲回收后调用，避免前台渲染期引发无谓缺页。
func TrimProcessMemory() {
	runtime.GC()
	debug.FreeOSMemory()
	handle := windows.CurrentProcess()
	allOnes := ^uintptr(0)
	if err := procSetProcessWorkingSetEx.Find(); err == nil {
		_, _, _ = procSetProcessWorkingSetEx.Call(uintptr(handle), allOnes, allOnes, 0)
		return
	}
	if err := procSetProcessWorkingSetSize.Find(); err == nil {
		_, _, _ = procSetProcessWorkingSetSize.Call(uintptr(handle), allOnes, allOnes)
	}
	_ = syscall.Errno(0)
}
