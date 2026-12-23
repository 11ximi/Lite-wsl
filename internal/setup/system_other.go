//go:build !windows

package setup

import (
	"os"
	"path/filepath"
)

type stubSystem struct{}

// DefaultSystem returns a non-Windows preview/development system stub.
func DefaultSystem() System { return stubSystem{} }

func (stubSystem) CurrentPID() int                                                 { return os.Getpid() }
func (stubSystem) ExecutablePath() (string, error)                                 { return os.Executable() }
func (stubSystem) RunningProcesses() ([]ProcessEntry, error)                       { return nil, nil }
func (stubSystem) DefaultInstallDir() string                                       { return filepath.Join(os.TempDir(), "LiteWsl") }
func (stubSystem) ReadInstalledDir() string                                        { return "" }
func (stubSystem) WriteRegistry(targetDir, version string, estKB uint32) error     { return nil }
func (stubSystem) DeleteRegistry() error                                           { return nil }
func (stubSystem) CreateShortcuts(targetDir string, desktop, startMenu bool) error { return nil }
func (stubSystem) RemoveShortcuts() error                                          { return nil }
func (stubSystem) LaunchDetached(exe string, args ...string) error                 { return nil }
func (stubSystem) ScheduleSelfDelete(path string) error                            { return nil }
func (stubSystem) TempDir() string                                                 { return os.TempDir() }
