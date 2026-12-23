package i18n

// 安装向导与卸载向导词条。
func init() {
	entries := map[string][2]string{
		"setup.windowTitle":          {"Lite WSL 安装程序", "Lite WSL Setup"},
		"setup.uninstallWindowTitle": {"卸载 Lite WSL", "Uninstall Lite WSL"},
		"setup.installTitle":         {"安装 Lite WSL", "Install Lite WSL"},
		"setup.upgradeTitle":         {"升级 Lite WSL", "Upgrade Lite WSL"},
		"setup.installSubtitle":      {"原生 Windows WSL 发行版管理与监控工作台", "Native Windows WSL distribution manager & monitor"},
		"setup.upgradeSubtitle":      {"检测到已安装版本，将原地升级并保留你的全部配置与数据。", "Existing installation detected. Upgrading preserves all your settings and data."},
		"setup.targetDir":            {"安装位置", "Install location"},
		"setup.browse":               {"浏览…", "Browse…"},
		"setup.desktopShortcut":      {"创建桌面快捷方式", "Create desktop shortcut"},
		"setup.startMenuShortcut":    {"创建开始菜单快捷方式", "Create Start Menu shortcuts"},
		"setup.installAction":        {"立即安装", "Install"},
		"setup.upgradeAction":        {"立即升级", "Upgrade"},
		"setup.retryAction":          {"重试", "Retry"},
		"setup.cancel":               {"取消", "Cancel"},
		"setup.close":                {"完成", "Finish"},
		"setup.installing":           {"正在安装 Lite WSL…", "Installing Lite WSL…"},
		"setup.installDone":          {"安装完成", "Installation complete"},
		"setup.upgradeDone":          {"升级完成", "Upgrade complete"},
		"setup.installDoneDesc":      {"Lite WSL 已就绪，安装路径：%s", "Lite WSL is ready at %s"},
		"setup.launchNow":            {"完成后启动 Lite WSL", "Launch Lite WSL now"},
		"setup.runningError":         {"检测到 %s 正在运行。请先从托盘退出程序，再点击重试。", "%s is currently running. Quit it from the system tray and try again."},
		"setup.uninstallTitle":       {"卸载 Lite WSL", "Uninstall Lite WSL"},
		"setup.uninstallSubtitle":    {"将从你的电脑移除应用程序、快捷方式与卸载注册信息。", "Removes the application files, shortcuts, and Windows uninstall entry."},
		"setup.uninstallPath":        {"已安装位置", "Installed location"},
		"setup.removeUserData":       {"同时删除用户配置与自定义动作数据", "Also remove user settings and custom actions"},
		"setup.removeUserDataHint":   {"不会影响任何 WSL 发行版或虚拟磁盘；仅清理 %s", "Never touches any WSL distributions or VHDX files; only removes %s"},
		"setup.uninstallAction":      {"确认卸载", "Uninstall"},
		"setup.uninstalling":         {"正在卸载 Lite WSL…", "Uninstalling Lite WSL…"},
		"setup.uninstallDone":        {"卸载完成", "Uninstall complete"},
		"setup.uninstallDoneDesc":    {"Lite WSL 已从系统中干净移除。", "Lite WSL has been cleanly removed from your system."},
		"setup.stageCheck":           {"检查运行中的进程…", "Checking running processes…"},
		"setup.stageCopy":            {"正在写入程序文件…", "Writing application files…"},
		"setup.stageRegister":        {"正在写入系统注册信息…", "Registering application…"},
		"setup.stageShortcuts":       {"正在创建快捷方式…", "Creating shortcuts…"},
		"setup.stageRemoveFiles":     {"正在移除程序文件…", "Removing application files…"},
		"setup.stageRemoveShortcuts": {"正在清理快捷方式…", "Removing shortcuts…"},
		"setup.stageRemoveRegistry":  {"正在清理注册信息…", "Cleaning up registry…"},
		"setup.stageDone":            {"已完成", "Done"},
	}
	for k, v := range entries {
		messages[k] = v
	}
}
