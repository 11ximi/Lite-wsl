package i18n

import "fmt"

var messages = map[string][2]string{
	"app.title":                  {"Lite WSL", "Lite WSL"},
	"nav.distros":                {"发行版", "Distributions"},
	"nav.install":                {"在线安装", "Online install"},
	"nav.backup":                 {"导入 / 导出", "Import / Export"},
	"nav.settings":               {"设置", "Settings"},
	"nav.actions":                {"自定义动作", "Custom actions"},
	"common.refresh":             {"刷新", "Refresh"},
	"common.cancel":              {"取消", "Cancel"},
	"common.listSep":             {"、", ", "},
	"common.confirm":             {"确认", "Confirm"},
	"common.close":               {"关闭", "Close"},
	"common.search":              {"搜索发行版", "Search distributions"},
	"common.language":            {"语言", "Language"},
	"theme.system":               {"跟随系统", "Follow system"},
	"theme.light":                {"浅色", "Light"},
	"theme.dark":                 {"深色", "Dark"},
	"status.loading":             {"正在加载…", "Loading…"},
	"status.wslMissing":          {"WSL 不可用：请检查安装与权限。", "WSL is unavailable. Check installation and permissions."},
	"distro.default":             {"默认", "Default"},
	"distro.running":             {"运行中", "Running"},
	"distro.stopped":             {"已停止", "Stopped"},
	"distro.transition":          {"过渡中", "Transitioning"},
	"distro.unknown":             {"未知", "Unknown"},
	"distro.version":             {"版本 %d", "Version %d"},
	"distro.start":               {"启动", "Start"},
	"distro.stop":                {"停止", "Stop"},
	"distro.restart":             {"重启", "Restart"},
	"distro.setDefault":          {"设为默认", "Set default"},
	"distro.unregister":          {"注销", "Unregister"},
	"distro.terminal":            {"终端", "Terminal"},
	"distro.explorer":            {"资源管理器", "Explorer"},
	"distro.ide":                 {"IDE 打开目录", "Open in IDE"},
	"distro.shutdown":            {"关闭 WSL", "Shut down WSL"},
	"confirm.unregister.title":   {"注销发行版", "Unregister distribution"},
	"confirm.unregister.body":    {"此操作会永久删除 %s 的文件系统，无法撤销。请输入发行版名称确认：", "This permanently deletes the filesystem of %s. Type the distribution name to confirm:"},
	"confirm.shutdown.body":      {"将停止所有正在运行的发行版及其中的进程，未保存的工作会丢失。确认关闭 WSL？", "This stops every running distribution and its processes; unsaved work is lost. Shut down WSL?"},
	"confirm.stop.body":          {"停止 %s 会终止其中所有进程，未保存的工作会丢失。", "Stopping %s terminates all its processes; unsaved work is lost."},
	"confirm.restart.body":       {"重启 %s 会终止其中所有进程。", "Restarting %s terminates all its processes."},
	"confirm.restartWsl.title":   {"WSL 可能需要重启", "WSL may need a restart"},
	"confirm.restartWsl.body":    {"资源采样持续失败，可能是 WSL 运行异常或无响应。立即重启会关闭整个 WSL，并停止正在运行的发行版：%s。未保存的工作可能丢失，这些发行版不会自动重新启动。", "Resource sampling keeps failing; WSL may be failing or unresponsive. Restarting now shuts down WSL and stops running distributions: %s. Unsaved work may be lost, and those distributions will not be started automatically."},
	"confirm.restartWsl.now":     {"立即重启 WSL", "Restart WSL now"},
	"confirm.restartWsl.later":   {"稍后手动重启", "I'll restart later"},
	"task.running":               {"任务进行中", "Task running"},
	"task.succeeded":             {"已完成", "Completed"},
	"task.failed":                {"失败", "Failed"},
	"task.canceled":              {"已取消（客户端等待）", "Canceled (client wait)"},
	"task.pending":               {"等待中", "Pending"},
	"task.clear":                 {"清除已完成", "Clear finished"},
	"task.none":                  {"暂无任务", "No tasks"},
	"task.cancel":                {"取消任务", "Cancel task"},
	"confirm.cancelTask":         {"取消只停止本应用等待，WSL 作业可能继续且不会回滚。取消“%s”？", "Canceling only stops this app's wait; the WSL job may continue and is not rolled back. Cancel %s?"},
	"task.cancelHint":            {"取消只停止界面等待，不代表回滚或停止 WSL 作业。", "Cancel only stops the UI wait; it does not roll back or stop the WSL job."},
	"install.online":             {"获取在线列表", "Fetch online list"},
	"install.install":            {"安装", "Install"},
	"backup.import":              {"导入 tar", "Import tar"},
	"backup.export":              {"导出 tar", "Export tar"},
	"backup.clone":               {"克隆", "Clone"},
	"backup.name":                {"新发行版名称", "New distribution name"},
	"backup.dir":                 {"安装目录（绝对路径，必须不存在）", "Install directory (absolute, must not exist)"},
	"backup.archive":             {"tar 归档路径（绝对路径）", "tar archive path (absolute)"},
	"backup.target":              {"目标发行版", "Target distribution"},
	"settings.closeToTray":       {"关闭窗口时最小化到托盘", "Close window to tray"},
	"settings.poll":              {"资源轮询秒数", "Resource poll seconds"},
	"settings.wslconfig":         {".wslconfig（尚未保存的修改）", ".wslconfig (unsaved edits)"},
	"settings.distroConfig":      {"wsl.conf（目标发行版）", "wsl.conf (target distribution)"},
	"settings.readConf":          {"读取 wsl.conf", "Read wsl.conf"},
	"settings.confirmStartRead":  {"读取已停止发行版的 wsl.conf 需要启动它。是否启动 %s？", "Reading wsl.conf of a stopped distribution starts it. Start %s?"},
	"settings.confirmStartWrite": {"写入 wsl.conf 需要启动已停止的 %s。是否继续？", "Writing wsl.conf starts the stopped distribution %s. Continue?"},
	"settings.restartHint":       {"保存成功。配置通常在 wsl --shutdown 并重新启动发行版后生效；本应用不会自动关闭 WSL。", "Saved. Configuration usually applies after wsl --shutdown and a restart; this app does not shut down WSL automatically."},
	"settings.saved":             {"设置已保存", "Settings saved"},
	"settings.backupPath":        {"备份：%s", "Backup: %s"},
	"actions.name":               {"名称", "Name"},
	"actions.command":            {"命令（支持 $DISTRO_NAME、$DISTRO_ID）", "Command (supports $DISTRO_NAME, $DISTRO_ID)"},
	"actions.scope":              {"范围：all / specific / pattern", "Scope: all / specific / pattern"},
	"actions.distros":            {"目标发行版（逗号分隔）", "Target distributions (comma separated)"},
	"actions.pattern":            {"正则模式", "Pattern"},
	"actions.runInTerminal":      {"在终端运行", "Run in terminal"},
	"actions.confirm":            {"执行前确认", "Confirm before run"},
	"actions.requiresStopped":    {"要求已停止", "Requires stopped"},
	"actions.requiresSudo":       {"需要 sudo（必须终端运行）", "Requires sudo (terminal only)"},
	"actions.add":                {"添加动作", "Add action"},
	"actions.run":                {"运行", "Run"},
	"actions.delete":             {"删除", "Delete"},
	"actions.deleteTitle":        {"删除动作", "Delete action"},
	"actions.deleteBody":         {"将从动作库移除“%s”，此操作无法撤销。", "This removes %q from the action library and cannot be undone."},
	"actions.deleteConfirm":      {"确认删除", "Delete"},
	"actions.import":             {"导入 JSON", "Import JSON"},
	"actions.export":             {"导出 JSON", "Export JSON"},
	"actions.empty":              {"尚未配置动作。", "No actions configured."},
	"actions.invalid":            {"动作配置无效：%s", "Invalid action: %s"},
	"actions.confirmRun":         {"确认在 %s 上运行“%s”？", "Run %q on %s?"},
	"confirm.nameField":          {"输入发行版名称", "Type the distribution name"},
	"confirm.nameMismatch":       {"名称不匹配，未执行注销", "Name does not match; nothing was unregistered"},
	"confirm.unregister.action":  {"确认注销", "Unregister now"},
	"settings.save":              {"保存设置", "Save settings"},
	"settings.saveWsl":           {"保存 .wslconfig", "Save .wslconfig"},
	"settings.loadWsl":           {"重新读取 .wslconfig", "Reload .wslconfig"},
	"settings.saveConf":          {"保存 wsl.conf", "Save wsl.conf"},
	"settings.pollInvalid":       {"轮询秒数必须是整数", "Poll seconds must be an integer"},
	"backup.needImport":          {"请填写名称、目录与归档路径", "Fill in name, directory and archive"},
	"backup.needExport":          {"请选择发行版并填写绝对归档路径", "Select a distribution and an absolute archive path"},
	"backup.needClone":           {"请选择发行版并填写新名称与目录", "Select a distribution, a new name and a directory"},
	"backup.badPath":             {"请使用绝对路径", "Use an absolute path"},
	"settings.unsaved":           {"有未保存的修改", "Unsaved edits"},
	"tray.show":                  {"显示窗口", "Show window"},
	"tray.terminal":              {"打开默认终端", "Open default terminal"},
	"tray.refresh":               {"刷新", "Refresh"},
	"tray.quit":                  {"退出", "Quit"},
	"tray.distros":               {"发行版快捷操作", "Distribution actions"},
	"tray.noDistros":             {"暂无发行版", "No distributions"},
	"tray.selectDistro":          {"请先选择或设置默认发行版", "Select or set a default distribution first"},
	"tray.openTerminal":          {"打开终端", "Open terminal"},
	"tray.openExplorer":          {"打开文件资源管理器", "Open File Explorer"},
	"tray.stopDistro":            {"停止发行版…", "Stop distribution…"},
	"tray.startDistro":           {"启动发行版", "Start distribution"},
	"tray.tooltip":               {"Lite WSL · %d 个运行中", "Lite WSL · %d running"},
	"quit.busy":                  {"仍有任务进行中。退出只释放本应用的轮询与后台资源，不会停止正在执行的 WSL 作业。继续退出？", "Tasks are still running. Quitting releases this app's polling and background resources but does not stop WSL jobs. Quit anyway?"},
}

func T(lang, key string, args ...any) string {
	pair, ok := messages[key]
	if !ok {
		return key + " (需要添加词条)"
	}
	i := 0
	if lang == "en" {
		i = 1
	}
	if len(args) == 0 {
		return pair[i]
	}
	return fmt.Sprintf(pair[i], args...)
}

func Keys() []string {
	out := make([]string, 0, len(messages))
	for k := range messages {
		out = append(out, k)
	}
	return out
}
