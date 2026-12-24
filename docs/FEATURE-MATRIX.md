# 功能矩阵（对照上游 USER-GUIDE）

分类严格区分证据等级：

- **模拟验证**：fake runner／临时目录／headless View 测试通过，未对真实发行版执行。
- **真实只读**：2026-12-09 在宿主执行的 `wsl --version`、`--list --verbose`、`--help`、注册表读取与 VHD 文件元数据读取。
- **真实写操作**：未执行。本轮禁止启停、安装、注销、转换、配置写入与真实扩容／移动。
- **缺失**：没有实现，或首版明确不做入口。

`docs/USER-GUIDE` 来自只读参考项目 `/home/suyu/wsl-ui/docs/USER-GUIDE.md`。测试通过不等于真实 WSL 操作验证。

| 上游功能 | 状态 | UI 路径 | 后端／测试证据 | 边界与说明 |
| --- | --- | --- | --- | --- |
| 列表、状态、WSL 版本、默认项 | 模拟验证 + 真实只读 | 发行版列表、详情概览 | `internal/wsl/client.go`、`parse.go`；`wsl_test.go`；`dist/verification/wsl-readonly.json` | 宿主查询到 Ubuntu 与 archlinux，均为 Running / 2，默认 Ubuntu |
| 搜索、状态筛选、WSL 版本筛选 | 模拟验证 | 列表工具栏 | `view_distros.go`、`advanced_test.go`、`visual_test.go` | 只构建可见行；筛选变化时必须刷新选择，已覆盖 |
| 运行、停止、重启、设默认、注销、全局 shutdown | 模拟验证 | 行内启停、更多菜单、详情、确认弹层 | `app_test.go`、`safety_test.go` | 注销必须输入精确名称；停止/重启/关闭均有确认 |
| 终端、Explorer、IDE | 模拟验证（launcher 参数） | 行内终端、更多菜单、详情 | `wsl_test.go::TestLaunchStrategies`、`internal/wsl/lifecycle.go` | 真实窗口是否出现未验证；IDE 路径经 `wslpath` 转换、以 `$0` 传参并 detached 启动 |
| 在线安装 | 模拟验证 | 在线安装页 | `install.go`、`app_test.go` | 受 `wsl --list --online` 与 `--install --no-launch` 能力影响；未真实安装 |
| tar 导入、导出、克隆 | 模拟验证 + Native 选择器接线 | 导入/导出/克隆标签页 | `backup.go`、`backup_test.go` | 导出禁止覆盖；克隆清理自有临时目录；真实文件选择未在 Windows 点击验收 |
| 导入/导出/克隆页内选择发行版 | 模拟验证 + headless UI | 导入 / 导出 / 克隆 | `view_backup.go`、`updates_backup_test.go` | 目标绑定身份；失效时禁用；未真实导出/导入 |
| 自动更新检查、下载与安装交接 | 模拟验证 + 本地官方 CLI 签名构建/验签 | 设置 → 常规 → 软件更新；标题栏与命令栏入口 | `updater.go`、`updater_test.go`、`mygo.json`、`scripts/build-windows.sh`、`scripts/build-release-windows.ps1`、`.github/workflows/release.yml` | 使用固定 MyGo v1.0.0-beta.14 官方更新器与 Ed25519 公钥：检查 GitHub `releases/latest/download/update-<target>.json`，官方 `Update.Install` 校验归档大小、SHA-256、Ed25519 签名与 `signature2`（绑定版本/架构/应用标识符）并替换应用文件，`App.Relaunch` 重启生效；手动“下载并安装”或自动安装（默认关闭），长时间任务在下载/安装前和重启前都会等待完成；保留旧版 NSIS/便携命名与 `SHA256SUMS.txt` 供旧客户端迁移；本轮仅通过模拟更新器测试与 CLI 版本一致性校验，未生成新的签名发布包；真实 Windows 安装、重启交接与 GitHub 真实更新下载未实机验收 |
| 资源监视与进程详情 | 模拟验证 + 真实只读 /proc 采样 | 资源监视页、CPU/内存详情弹窗、资源故障重启确认 | `wsl/resources.go`、`resource_monitor.go`、`resource_modal.go`、`resource_errors.go`、`resource_insights_test.go`、`resource_errors_test.go`、`resources_test.go` | 默认 2 秒；逐核心 ticks、进程 CPU/RSS、uptime、负载、真实字节磁盘/网络；停止态横幅与弱化卡片，不自动启动；只在资源监视标签/详情弹窗按需采样，其他页面只刷新列表；`BatchResources` 复用 `List` 的运行状态（每轮 3 次 `wsl.exe`）；采样脚本合并为单次 `awk` 读取 `/proc`（宿主机实测中位约 20 ms，旧脚本约 61 ms）；25 秒预算到期降级为提示并保留部分结果；v0.3.7 起 `/proc/[0-9]*/stat` 短命进程缺失/不可读不再导致整段采样失败，错误提示限单行摘要；资源采样错误按服务异常、采样执行失败、输出格式、权限/功能/虚拟化等转成中英可读原因与建议，不直接展示退出码；连续两次可恢复故障（采样失败或超时）弹一次「WSL 可能需要重启」，提供「立即重启 WSL」与「稍后手动重启」，同一故障稍后不再重复弹窗，恢复后再故障重新提示；立即重启执行全局 `wsl --shutdown` 并重新初始化 WSL，不自动启动原发行版，存在运行中任务时阻止执行 |
| 安装路径、GUID、VHD 文件名大小 | 模拟验证 + 真实只读 | 详情概览 | `manage.go`、`wsl-readonly.json`、`registry-readonly.txt` | 详情分别显示 VHD 文件字节数与 VHDX 元数据虚拟容量 |
| Linux 系统信息 | 模拟验证 | 详情概览 | `manage.go::SystemInfo` | 停止态拒绝查询且不自动启动；真实读取未执行 |
| `.wslconfig` 编辑 | 模拟验证 | 设置 → WSL 全局配置 / 命令栏 | `wslconfig.go`、`ini.go`、`view_wslconfig_editor.go`、`arc_wslconfig_test.go` | 图形化设置与直接编辑文件（悬浮编辑层）共享同一份 `config.Document` 与草稿；混合换行、BOM、注释与未知键保留；外部修改冲突检测；未保存切换/重载提示；清空需确认 |
| `.wslconfig` 结构化字段 | 模拟验证 | 设置 → WSL 全局配置 | `config/fields.go`、`config_fields.go`、`view_settings.go` | 内存、CPU、swap、swapFile、vmIdleTimeout、网络模式下拉、localhostForwarding、dnsTunneling、firewall、autoProxy、guiApplications、nestedVirtualization、pageReporting、kernel、kernelCommandLine、autoMemoryReclaim、sparseVhd；草稿校验后写回，不支持的选项不静默丢弃 |
| 磁盘空间分析与 VHDX 压缩 | 模拟验证 | 详情 → 管理 → 存储与位置 | `manage.go`、`manage_test.go`、`advanced_test.go` | 运行态通过只读 `df -B1 /` 区分 Linux 使用量与宿主 VHDX 文件大小/虚拟容量，停止态不启动；一键压缩需 WSL 2、目标已停止、支持 `--compact` 且二次确认，失败保留原文不自动回滚 |
| `wsl.conf` 编辑 | 模拟验证 | 详情 → 配置 | `distroconfig.go`、`ini.go`、`safety_test.go` | 运行中打开页面自动读取，停止态需用户确认启动；读取前禁止保存；目标身份与原文版本校验；root 原子写入；PID+时间戳目录锁与陈旧锁回收；清空需确认 |
| `wsl.conf` 结构化字段 | 模拟验证 | 详情 → 配置 | `config/fields.go`、`config_fields.go` | systemd、默认用户、interop；其余走保留式高级文本 |
| 配置冲突检测 | 模拟验证 | 配置页错误提示 | `safety_test.go`、`advanced_test.go` | 外部修改时拒绝覆盖；全局配置使用字节比较 |
| 自定义动作新增/编辑/删除/运行 | 模拟验证 | 自定义动作页 | `actions/service.go`、`advanced_test.go` | 编辑与删除确认已接线；运行前重新读取目标身份 |
| 动作 scope 与 sudo | 模拟验证 | 动作页；终端 | `actions/service_test.go` | 后端与 UI 都拒绝范围外执行；sudo 仅在终端运行 |
| 动作变量 | 模拟验证 | 动作表单 | `actions/service_test.go` | `DISTRO_NAME` / `DISTRO_ID` 通过环境参数传递，不拼入 shell 源码；`HOME`/`USER` 由 shell 提供；`WINDOWS_HOME` 通过 cmd.exe + wslpath 推导，失败留空 |
| 动作导入/导出 | 模拟验证 + Native 选择器接线 | JSON 路径与浏览按钮 | `service.go`、`file_picker.go` | 导入替换当前库，需用户选择文件；1 MiB 大小上限；真实点击未验收 |
| 任务活动、失败原文、取消 | 模拟验证 | 任务活动页、底栏 | `tasks/manager.go`、`poller_test.go`、`safety_test.go` | 锁外通知、历史数量限制、取消保留 WSL 作业语义提示 |
| 移动安装目录 | 模拟验证 | 详情 → 管理 | `manage.go`、`manage_test.go` | 能力探测；必须已停止；目标必须不存在；刷新注册表路径核对 |
| 磁盘扩容 | 模拟验证 | 详情 → 管理 | `manage.go`、`manage_test.go` | 需能力支持；必须无运行中发行版；不自动 shutdown；整数单位 |
| WSL 1/2 转换 | 模拟验证 | 详情 → 管理 | `manage.go`、`manage_test.go` | 能力探测；必须停止；执行后列表核对版本 |
| 默认用户 | 模拟验证 | 详情 → 管理 / wsl.conf | `manage.go`、`fields.go` | 优先 `--set-default-user`（能力支持）；否则明确提示用 wsl.conf |
| 托盘快捷操作与系统通知 | 模拟验证（真实桌面集成未验收） | 托盘菜单；设置 → 常规 | `tray.go`、`main.go`、`notifications.go`、`extensions_test.go` | 动态列出各发行版终端/Explorer/启动/停止子菜单（停止需确认）、默认终端、刷新、退出与运行数 Tooltip；任务完成/失败与新版本系统通知（版本去重，可关闭，默认开启）；真实 Windows 托盘交互与通知权限/点击未人工验收 |
| 健康检查与诊断中心 | 模拟验证 | 设置 → 诊断 | `diagnostics.go`、`extensions_test.go` | 只读汇总版本、发行版统计、配置校验、更新、失败任务、VHDX/磁盘；复制报告到剪贴板；不写配置、不启动/停止发行版 |
| `.wslconfig` 场景模板与差异预览 | 模拟验证 | 设置 → WSL 全局配置 | `wslconfig_templates.go`、`extensions_test.go` | 4 个场景模板仅修改共享草稿并先展示字段级差异；保留注释/未知键/BOM/换行，保存仍走备份、原子替换与冲突检测；未真实写入用户 `.wslconfig` |
| 备份清单、历史与归档校验 | 模拟验证 | 导入/导出/克隆页 → 导出历史/导入校验 | `internal/backups/store.go`、`backup_history.go`、`view_backup.go`、`extensions_test.go` | 导出后记录真实大小与 SHA-256 到 `backups.json`（上限 200）；历史页与导入页校验匹配/篡改；不删除归档；真实 tar 导出与校验未在 Windows 执行 |
| 安装/卸载向导、安装目录卸载快捷方式 | 模拟验证（真实 Windows 未验收） | NSIS 薄壳 → 自研 Arc 向导；开始菜单与安装目录卸载快捷方式 | `internal/setup/`、`internal/app/view_setup.go`（`lite-ui/setupui` 适配）、`setup_entry.go`、`setup_test.go`、`setup_ui_test.go` | 支持静默安装 `/S`；安装目录写入 `卸载 Lite WSL.lnk`（`LiteWsl.exe --uninstall`），升级/卸载清理旧版遗留；真实 Windows 交互安装与快捷方式双击未人工验证 |
| 开机自启与静默启动 | 模拟验证（真实注册表未写入） | 安装向导选项；设置 → 常规 | `internal/setup/setup.go`（`lite-kit/setup` + `lite-kit/platform`）、`internal/app/view_settings.go`（`lite-ui/startupui`）、`main.go`、`internal/settings/store.go`、`startup_test.go` | 设置页点击即生效并立即写入当前用户 Run 项 `Lite WSL`（静默启动追加 `--minimized`），失败回滚；卸载清除；启动时以注册表校准显示；真实 Windows 登录自启与托盘启动未验证 |
| 托盘、关闭到托盘、主题、双语、设置持久化 | 模拟验证（桌面集成未验收） | 设置、窗口生命周期 | `main.go`、`tray.go`、`settings/store.go`、`app.go`、`app_test.go` | 常规设置全部点击即生效（`persistSettings`，无底部保存按钮），轮询秒数经 Apply/Enter 校验保存；托盘创建失败保留窗口入口；动态菜单/通知接线见上行；桌面托盘交互未人工验收 |
| 主题 | 已实现（真实渲染测试 + Windows 截图） | 设置 → 外观 | `internal/theme/`、`internal/app/theme.go`、`view_settings.go`（`lite-ui/appearanceui`） | 跟随系统 / Arc Light / Arc Dark + 强调色与界面字体定制；不再内置第三方编辑器主题（旧设置自动回退 Arc Dark）；无自定义编辑器 |
| 远程桌面 xrdp、GPU 状态、物理盘/VHD 挂载、重命名、OCI/LXC/URL 安装、注册表安装源 | 缺失 | 无入口 | - | 已在 README 列为后续；未实现时不放占位按钮（VHDX 压缩已实现，见上方「磁盘空间分析与 VHDX 压缩」） |
| 状态栏 WSL IP、挂载数量、健康状态详情 | 缺失 | 无入口 | - | 未把系统 IP 或挂载状态作为本轮功能 |
| 多语言（15 种）、RTL、自动检测 | 缺失（仅中文/英文） | 设置 | `i18n` | 中英完整，其他语言不做占位 |

## 本轮修复的装配缺陷

| 缺陷 | 修复 | 证据 |
| --- | --- | --- |
| `RuntimeApply` 未赋值，终端/IDE 设置不生效 | main 注入启动器与轮询配置 | `main.go`；`ConfigureLaunchers` 测试 |
| 轮询只更新资源，不更新列表/默认项 | 快照同时应用列表、默认项、状态、资源 | `TestSnapshotUpdatesStatesAndAvoidsUnchangedRedraw` |
| Stop 等待 Fetch/UI，可能阻塞事件循环 | 可取消上下文，Stop 不等待，结果提交核对代际与存活标志 | `TestStopCancelsFetchWithoutWaitingForUI` |
| `win.Update` 无变化仍重绘 | 快照比较后才 invalidation | 同上 |
| 前后台同一频率 | 隐藏/失焦至少 30 秒，并合并配置唤醒 | `TestForegroundIntervalsWithFakeClock` |
| `ClearFinished` 持锁回调 | 锁外通知，任务完成回收取消函数，历史上限 | `TestClearFinishedNotifiesOutsideLockAndPrunes` |
| 动作 scope 不生效、sudo 语义缺失 | 后端拒绝范围外；sudo 走交互终端 | `TestScopeRejectedAndSudoUsesInteractiveTerminal` |
| 未读取配置即可保存 | 读取成功、目标身份、原文版本三重保护 | `TestConfigRequiresLoadedIdentityAndDetectsConflict` |
| 混合换行/BOM 往返丢格式 | 逐行保存结束符 | `TestMixedNewlinesPreserved` |
| 清空配置误覆盖 | 明确确认弹层 | `safety_test.go` |
| 任务输出把终端启动当成功 | 终端结果明确提示在终端查看 | `app.go` |
| 资源标签把 load 当 CPU、df 当 VHD | 标签和详情说明严格区分，VHD 取文件大小 | `resource_format.go`、`manage.go` |
| 导入失败清理不确定数据 | 失败不删除安装目录，保留 WSL 可能创建的 VHD | `backup_test.go` |

## 证据边界

- Windows demo 采样来自本轮自建候选，只启动脚本自有进程；未启停用户发行版，未写入用户 `.wslconfig` 或发行版配置。
- 真实发行版写操作（启停、安装、注销、移动、扩容、转换、配置保存）本轮未执行。任何“可用”结论仅表示代码路径与模拟契约通过，不表示用户环境已验证。
- 真实 GUI 菜单、Native Dialog、托盘、焦点、窗口缩放未人工观察；headless 渲染仅代表 MyGo 软件渲染器。
- `--manage --move` / `--resize` / `--set-default-user` 的能力探测基于当前 `wsl --help` 文本；该帮助在当前 WSL 3.0.5 上返回码为 255，已按内容识别，但仍需真实临时发行版验证。
- 上游授权的 GPL-3.0／BUSL-1.1 冲突仍未解决。
