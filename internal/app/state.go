package app

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/backups"
	"lite-wsl/internal/config"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

type Confirm struct {
	Kind                     string
	Distro                   wsl.Distro
	Names                    []string
	Input                    string
	Err                      string
	Text, Original, Identity string
}

type UpdateInfo struct {
	Available         bool
	Version           string
	Notes             string
	PageURL           string
	Stage             string
	Kind              string
	Error             string
	Auto              bool
	Checking          bool
	Checked           bool
	UpToDate          bool
	Downloaded, Total int64
}

type UpdateBridge interface {
	Interfaces() (current, arch string, automatic, autoInstall bool)
	SetAutomatic(bool) error
	SetAutoInstall(bool) error
	Check()
	Download()
	Install(bool)
	OpenPage(string)
	ResumeAuto()
}

type App struct {
	// revision is bumped by invalidate; UI sections bind to it so external
	// state changes refresh without rebuilding the entire window.
	revision       *ui.Signal[uint64]
	updateProgress *ui.Signal[float32]
	updateStage    *ui.Signal[string]
	ResourceModal  string
	Updates        UpdateBridge
	Update         UpdateInfo
	ConfAdvanced   bool

	Context context.Context

	EditingActionID   string
	WSLConfigOriginal string
	WSLConfigExists   bool

	DetailInfo    wsl.DetailInfo
	DetailCaps    wsl.Capabilities
	DetailErr     string
	DetailBusy    bool
	ManageOp      int
	ManageValue   string
	ManageModalOp string

	ChoosePath func(string, func(string, error))
	CopyText   func(string)
	Notify     func(title, body string)
	Backend    Backend
	Store      *settings.Store
	Settings   settings.Settings
	Tasks      *tasks.Manager
	Actions    *actions.Service
	// Dispatch 把后台结果送回 UI 主线程；为 nil 时同步执行（仅测试与 demo）。
	Dispatch func(func())
	// Post 是无窗口测试中的 Context.Post；后台任务靠它把 signal 更新排到下一帧。
	postMu     sync.RWMutex
	Post       func(func())
	Invalidate func()

	Lang, ThemeSetting string
	LangIdx, ThemeIdx  int
	Page               string

	// 下列状态仅控制视觉呈现，不改变业务任务与执行语义。
	FilterIdx, BackupTab, SettingsTab           int
	DetailOpen, ActionEditorOpen, TasksExpanded bool
	SettingsOpen, SidebarCollapsed              bool
	SidebarHoverOpen, SidebarHoverDismissed     bool
	CommandPaletteOpen, FocusCommandPalette     bool
	CommandPointerX, CommandPointerY            float32
	CommandPointerValid                         bool
	CommandQuery                                string
	CommandIndex                                int
	WSLConfigEditorOpen, WSLConfigCaretTop      bool
	FocusWSLConfigEditor                        bool
	WSLTemplatePreview                          *wslConfigTemplatePreview
	FocusDistroSearch                           bool
	SettingsQuery                               string
	SidebarRunningFolded, SidebarStoppedFolded  bool
	DistroList                                  *ui.ListElement[directoryRow, string]
	ListIndex, DetailTab, ConfigSubTab          int
	Loading                                     bool
	ResourceLabels                              map[string][3]string
	ResourceHistory                             map[string]*distroResourceHistory

	Distros                []wsl.Distro
	Query, Selected        string
	ListErr, Status, Toast string

	// samplingResources 只由 UI 主线程写入，轮询 goroutine 通过 NeedsResourceSample 原子读取。
	samplingResources atomic.Bool
	// windowHidden 标记主窗口已隐藏到托盘：隐藏期间暂停 Linux 资源采样，回到前台立即恢复。
	windowHidden atomic.Bool

	Online    []wsl.Online
	OnlineErr string

	Resources          map[string]wsl.Resources
	ResourceNote       string
	ResourceTimeout    bool
	ResourceFailure    int
	ResourcePrompted   string
	ResourceRestarting bool

	ImportName, ImportDir, ImportArchive string
	ExportPath, CloneName, CloneDir      string
	BackupMsg, BackupErr                 string
	BackupTarget                         string
	BackupStore                          *backups.Store
	BackupHistory                        []backups.Entry
	BackupHistoryLoaded                  bool
	BackupHistoryErr                     string
	ArchiveVerifyPath, ArchiveVerifyMsg  string
	ArchiveVerifyErr                     string
	ArchiveVerifying                     bool
	ArchiveVerifyGen                     uint64

	WSLConfig                    *config.Document
	WSLConfigText, WSLConfigPath string
	WSLConfigMsg, WSLConfigErr   string

	ConfLoaded, ConfBusy                   bool
	ConfOriginal, ConfIdentity             string
	ConfGeneration                         uint64
	ConfigDrafts                           map[string]string
	ConfigFocus                            map[string]bool
	RequestRefresh                         func()
	ConfTarget, ConfText, ConfMsg, ConfErr string
	DistroConf                             map[string]string

	Confirm                           *Confirm
	ActionsPath, ActionMsg, ActionErr string
	ActionDistrosText                 string
	OnQuitConfirmed                   func()
	OnRelaunchConfirmed               func()
	OnQuitPrompt                      func()
	ThemeApply                        func(string)
	SystemDark                        func() bool
	RuntimeApply                      func(settings.Settings)
	// StartupApply 把开机自启与静默启动写入系统（真实应用注入注册表实现，测试留空）。
	StartupApply                           func(enabled, silent bool) error
	Demo                                   bool
	ActionDraft                            actions.Action
	SettingsPoll, SettingsMsg, SettingsErr string
	// 仅用于设置页未保存状态栏对比，不改变持久化语义。
	SettingsBaselineReady       bool
	SettingsBaseline            settings.Settings
	SettingsBaselinePoll        string
	SettingsBaselineAutomatic   bool
	SettingsBaselineAutoInstall bool
	NotifiedVersion             string
	AccentDraft                 string
	FontDraft                   string
	FontChoices                 []string
	FontChoicesLoaded           bool
	// ListFonts 仅供测试注入已安装字体；nil 时读取 MyGo/ui.FontFamilies()。
	ListFonts func() []string
}
