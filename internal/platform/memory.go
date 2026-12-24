package platform

import kitplatform "github.com/11ximi/lite-kit/platform"

// TrimProcessMemory 回收 Go 堆内存并将空闲工作集页归还给操作系统。
func TrimProcessMemory() { kitplatform.TrimProcessMemory() }
