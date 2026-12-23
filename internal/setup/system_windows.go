//go:build windows

package setup

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type windowsSystem struct{}

// DefaultSystem returns the Windows OS integration used by production setups.
func DefaultSystem() System { return windowsSystem{} }

func (windowsSystem) CurrentPID() int { return os.Getpid() }

func (windowsSystem) ExecutablePath() (string, error) { return os.Executable() }

func (windowsSystem) TempDir() string { return os.TempDir() }

func (windowsSystem) RunningProcesses() ([]ProcessEntry, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snap, &pe); err != nil {
		return nil, err
	}
	var out []ProcessEntry
	for {
		out = append(out, ProcessEntry{
			PID:  int(pe.ProcessID),
			Name: windows.UTF16ToString(pe.ExeFile[:]),
		})
		if err := windows.Process32Next(snap, &pe); err != nil {
			break
		}
	}
	return out, nil
}

func (windowsSystem) DefaultInstallDir() string {
	if existing := (windowsSystem{}).ReadInstalledDir(); existing != "" {
		return existing
	}
	if st, err := os.Stat(`D:\`); err == nil && st.IsDir() {
		return `D:\LiteWsl`
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "Programs", "LiteWsl")
	}
	return `C:\LiteWsl`
}

func (windowsSystem) ReadInstalledDir() string {
	for _, spec := range []struct{ path, value string }{
		{RegistryKey, "InstallDir"},
		{UninstallKey, "InstallLocation"},
	} {
		k, err := registry.OpenKey(registry.CURRENT_USER, spec.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := k.GetStringValue(spec.value)
		_ = k.Close()
		if err == nil && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (windowsSystem) WriteRegistry(targetDir, version string, estimatedKB uint32) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, RegistryKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	err = k.SetStringValue("InstallDir", targetDir)
	_ = k.Close()
	if err != nil {
		return err
	}

	uk, _, err := registry.CreateKey(registry.CURRENT_USER, UninstallKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer uk.Close()

	exePath := filepath.Join(targetDir, AppExe)
	iconPath := filepath.Join(targetDir, AppIcon)
	strVals := map[string]string{
		"DisplayName":          AppName,
		"DisplayVersion":       version,
		"DisplayIcon":          iconPath,
		"InstallLocation":      targetDir,
		"Publisher":            Publisher,
		"UninstallString":      fmt.Sprintf(`"%s" --uninstall`, exePath),
		"QuietUninstallString": fmt.Sprintf(`"%s" --uninstall --silent`, exePath),
	}
	for name, val := range strVals {
		if err := uk.SetStringValue(name, val); err != nil {
			return err
		}
	}
	if err := uk.SetDWordValue("NoModify", 1); err != nil {
		return err
	}
	if err := uk.SetDWordValue("NoRepair", 1); err != nil {
		return err
	}
	if estimatedKB > 0 {
		_ = uk.SetDWordValue("EstimatedSize", estimatedKB)
	}
	return nil
}

func (windowsSystem) DeleteRegistry() error {
	var firstErr error
	for _, key := range []string{UninstallKey, RegistryKey} {
		if err := registry.DeleteKey(registry.CURRENT_USER, key); err != nil && !errors.Is(err, registry.ErrNotExist) {
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (windowsSystem) CreateShortcuts(targetDir string, desktop, startMenu bool) error {
	if !desktop && !startMenu {
		return nil
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ole32 := windows.NewLazySystemDLL("ole32.dll")
	coInit := ole32.NewProc("CoInitializeEx")
	coUninit := ole32.NewProc("CoUninitialize")
	coCreate := ole32.NewProc("CoCreateInstance")

	hr, _, _ := coInit.Call(0, 0x2) // COINIT_APARTMENTTHREADED
	const sOK = 0
	const sFalse = 1
	const rpcEChangedMode = 0x80010106
	if uint32(hr) == sOK || uint32(hr) == sFalse {
		defer coUninit.Call()
	} else if uint32(hr) != rpcEChangedMode {
		return fmt.Errorf("CoInitializeEx failed: 0x%x", uint32(hr))
	}

	exePath := filepath.Join(targetDir, AppExe)
	iconPath := filepath.Join(targetDir, AppIcon)

	if startMenu {
		programs, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
		if err != nil {
			return err
		}
		dir := filepath.Join(programs, AppName)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := writeShortcut(coCreate, filepath.Join(dir, AppName+".lnk"), exePath, "", targetDir, iconPath, AppName); err != nil {
			return err
		}
		if err := writeShortcut(coCreate, filepath.Join(dir, "卸载 "+AppName+".lnk"), exePath, "--uninstall", targetDir, iconPath, "卸载 "+AppName); err != nil {
			return err
		}
	}
	if desktop {
		desk, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0)
		if err != nil {
			return err
		}
		if err := writeShortcut(coCreate, filepath.Join(desk, AppName+".lnk"), exePath, "", targetDir, iconPath, AppName); err != nil {
			return err
		}
	}
	return nil
}

func (windowsSystem) RemoveShortcuts() error {
	if programs, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0); err == nil {
		dir := filepath.Join(programs, AppName)
		_ = os.Remove(filepath.Join(dir, AppName+".lnk"))
		_ = os.Remove(filepath.Join(dir, "卸载 "+AppName+".lnk"))
		_ = os.Remove(filepath.Join(dir, "Uninstall "+AppName+".lnk"))
		_ = os.Remove(dir)
	}
	if desk, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0); err == nil {
		_ = os.Remove(filepath.Join(desk, AppName+".lnk"))
	}
	return nil
}

func (windowsSystem) LaunchDetached(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
	}
	return cmd.Start()
}

func (windowsSystem) ScheduleSelfDelete(path string) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	if p16, err := windows.UTF16PtrFromString(path); err == nil {
		_ = windows.MoveFileEx(p16, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
	}
	// Best-effort delayed deletion so the temporary uninstaller vanishes right after exit.
	cmdLine := fmt.Sprintf(`timeout /T 1 /NOBREAK >NUL & del /F /Q "%s"`, strings.ReplaceAll(path, `"`, ""))
	cmd := exec.Command("cmd.exe", "/C", cmdLine)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW | windows.DETACHED_PROCESS,
	}
	return cmd.Start()
}

var (
	clsidShellLink  = windows.GUID{Data1: 0x00021401, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIShellLinkW  = windows.GUID{Data1: 0x000214F9, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIPersistFile = windows.GUID{Data1: 0x0000010B, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
)

func comVTableCall(obj uintptr, index uintptr, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + index*unsafe.Sizeof(uintptr(0))))
	callArgs := make([]uintptr, 0, len(args)+1)
	callArgs = append(callArgs, obj)
	callArgs = append(callArgs, args...)
	ret, _, _ := syscall.SyscallN(fn, callArgs...)
	return ret
}

func writeShortcut(coCreate *windows.LazyProc, lnkPath, target, args, workDir, iconPath, desc string) error {
	var link uintptr
	hr, _, _ := coCreate.Call(
		uintptr(unsafe.Pointer(&clsidShellLink)),
		0,
		1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(&iidIShellLinkW)),
		uintptr(unsafe.Pointer(&link)),
	)
	if int32(hr) < 0 || link == 0 {
		return fmt.Errorf("CoCreateInstance(ShellLink) failed: 0x%x", uint32(hr))
	}
	defer comVTableCall(link, 2) // Release

	setStr := func(idx uintptr, s string) error {
		p, err := windows.UTF16PtrFromString(s)
		if err != nil {
			return err
		}
		if r := comVTableCall(link, idx, uintptr(unsafe.Pointer(p))); int32(r) < 0 {
			return fmt.Errorf("IShellLinkW[%d] failed: 0x%x", idx, uint32(r))
		}
		return nil
	}
	if err := setStr(20, target); err != nil { // SetPath
		return err
	}
	if args != "" {
		if err := setStr(11, args); err != nil { // SetArguments
			return err
		}
	}
	if workDir != "" {
		if err := setStr(9, workDir); err != nil { // SetWorkingDirectory
			return err
		}
	}
	if desc != "" {
		if err := setStr(7, desc); err != nil { // SetDescription
			return err
		}
	}
	if iconPath != "" {
		p, err := windows.UTF16PtrFromString(iconPath)
		if err == nil {
			_ = comVTableCall(link, 17, uintptr(unsafe.Pointer(p)), 0) // SetIconLocation
		}
	}

	var pf uintptr
	r := comVTableCall(link, 0, uintptr(unsafe.Pointer(&iidIPersistFile)), uintptr(unsafe.Pointer(&pf))) // QueryInterface
	if int32(r) < 0 || pf == 0 {
		return fmt.Errorf("QueryInterface(IPersistFile) failed: 0x%x", uint32(r))
	}
	defer comVTableCall(pf, 2) // Release

	lnk16, err := windows.UTF16PtrFromString(lnkPath)
	if err != nil {
		return err
	}
	if r := comVTableCall(pf, 6, uintptr(unsafe.Pointer(lnk16)), 1); int32(r) < 0 { // Save
		return fmt.Errorf("IPersistFile.Save failed: 0x%x", uint32(r))
	}
	return nil
}
