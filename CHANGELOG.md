# Changelog

## v0.6.4

- **移除设置页常驻「设置已保存」提示**：设置全部点击即生效，底栏默认「所有更改已保存」已表达保存状态；删除 `SettingsMsg` 及成功提示分支，仅保留错误告警与默认态，写入失败回滚不变。
- **首页四张资源监视卡片（CPU / 内存 / 磁盘 / 网络）视觉重做**：去掉内嵌凹槽边框，曲线直接画在卡片表面并改用平滑贝塞尔折线、渐变面积与末端光晕（仅保留极淡底基线，无数据不画线）；图标片 26 DIP + 淡强化描边；主数值分级字号（26px / 网络 19px）；图表区吸底对齐；磁盘卡主值为百分比、说明行显示已用/总量与挂载点，底部改为 8 DIP 弹簧容量条与 0–100% 刻度。
- 已执行 `gofmt -l .`、`go vet ./...`、`mygo@v1.0.0-beta.15 vet .`、`go test ./... -count=1`、重点包 `-race`、Windows amd64 交叉编译并导出目检深浅色 / 停止态 / 窄窗预览，详见 [v0.6.4 发行说明](docs/releases/v0.6.4.md)。

## v0.6.3

- **彻底解决右侧工作区发黑发闷与侧栏/顶栏悬停实心色块问题**：
  - 将深色玻璃工作区纸面透度调轻至 `0.42`（浅色维持 `0.70` 与 `lite-music` 对齐），深色右侧整体平均不透明度由 `0.762` 降至 **`0.602`**，不再发黑发闷同时保持高对比度；
  - 将 4 张监控卡片底色改为轻盈白雾提亮（深色 `d.Text.Alpha(0.045)` / 浅色 `rgba(255,255,255,0.44)`）配 `glassLine` 发丝线与 `glassWellBg` 图表槽，卡片清晰浮出通透玻璃底面；
  - 对齐 `lite-music` 的白雾半透明公式（`shellFieldBg` `0.07`、`shellHoverBg` `0.075`、`shellActiveBg` `0.13`），统一修复侧栏搜索框、顶栏命令胶囊、侧栏「导入 / 导出」等全部导航与按钮悬停/按下态、`运行中环境` 计数徽章、`资源监视` 选中标签、`停止` 次级按钮与顶栏图标按钮，彻底消除磨砂玻璃上的实心深蓝灰块。
- 强化 `TestAllPagesGlassAlphaAudit` 回归测试（深色主区平均 alpha 阈值收紧至 `<= 0.68`，并新增侧栏「导入 / 导出」悬停透明断言）。
- 已执行 `gofmt -l .`、`go vet ./...`、`mygo@v1.0.0-beta.15 vet .`、`go test ./... -count=1`（全部 13 包）与 Windows amd64 交叉编译并目检渲染预览，详见 [v0.6.3 发行说明](docs/releases/v0.6.3.md)。

## v0.6.2

- 升级共享 UI 库至 `github.com/11ximi/lite-ui v0.6.1`（调薄玻璃卡片底色为深色 `0.22` / 浅色 `0.46`），同步更新 `THIRD_PARTY_NOTICES.txt`。
- **修复「材质不透明度」滑杆无法拖动及设置弹窗闪回主页**：拆分细粒度 `materialOpacitySig` 驱动壳层与着色器材质，拖动滑杆不再触发全局重建或重复调用底层 DWM `SetVibrancy`；将全部 7 个居中模态移出 `viewRoot` 的 `DynamicOn` 并在 `viewSettingsModal` 原地响应式更新，点击浅/深色、强调色、字体、窗口材质与语言均不再销毁重建 `DialogBase` 或闪回主页。
- **彻底修复主界面玻璃质感被实心底色盖死的问题**：移除 `resource_monitor.go` 紧跟 `applyCardChrome` 之后的实心 `d.Surface` 覆写，将监控卡片默认/悬停/按下态、折线图/磁盘槽位、已停止提示横幅、顶栏命令胶囊、侧栏搜索/筛选/选中/底栏导航按钮、配置页分段与底部保存栏、备份历史与命令面板底条统一改为半透明玻璃色，深色主区平均 alpha 降至 `0.76`。
- **修复交互遗漏**：补齐侧栏左下角「任务活动」按钮点击后的 `a.invalidate()`，点击即刻切页；新增 `TestMaterialOpacitySliderDragKeepsSettingsModalMounted`、`TestSettingsModalControlsNeverUnmountOrBounce` 与 `TestAllPagesGlassAlphaAudit` 回归测试。
- 已执行 `gofmt -l .`、`go vet ./...`、`mygo@v1.0.0-beta.15 vet .`、`go test ./... -count=1`（全部 13 包）与 Windows amd64 交叉编译并目检渲染预览，详见 [v0.6.2 发行说明](docs/releases/v0.6.2.md)。

## v0.6.1

- 升级到 `github.com/egoist/mygo v1.0.0-beta.15` 与 `github.com/11ximi/lite-ui v0.6.0`，同步清理 `THIRD_PARTY_NOTICES.txt` 中随 MyGo 升级移除的 `golang.org/x/net`。
- **统一透明玻璃质感与 Windows 10 / 低版本 Windows 11 兜底**：对齐 `lite-music` 的单层全窗磨砂外壳（Dark 0.27 / Light 0.66 混白 25%）、通透工作区（0.60 / 0.70）与半透明磨砂卡片（0.56 / 0.76）；弹窗、设置模态与侧栏浮层改用 MyGo `glass.Glass` 液态玻璃材质；设置 → 外观新增「窗口材质（玻璃 / 透明 / 不透明）」与「材质不透明度（50%–95%）」即时保存控件；无系统 DWM 材质的 Windows 10 / Windows 11 21H2 在玻璃模式下启用着色器玻璃兜底并新增 `TestGlassWin10FallbackAndMaterialModes` 回归测试。
- **修复安装向导实机问题**：通过 `lite-ui v0.6.0` 修复 Windows 11 标题栏右上角三键重影（保留 `WS_THICKFRAME` 并以 `Min/MaxWidth/Height + DisableMaximize` 锁定尺寸）、修复「更改…」按钮首帧禁用态、选择目录（如 `D:\` 或 `D:\Apps`）时自动生成 `LiteWsl` 子目录；修正 NSIS 引导脚本与发布脚本硬编码 `D:\LiteWsl` 的问题，改为标准 Windows 默认路径 `$LOCALAPPDATA\Programs\LiteWsl`。
- 已执行 `gofmt -l .`、`go vet ./...`、`mygo@v1.0.0-beta.15 vet .`、`go test ./... -count=1`（全部 13 包）与 Windows amd64 交叉编译；未在真实 Windows 10/11 实机上验证玻璃观感、标题栏三键与安装器目录选择，详见 [v0.6.1 发行说明](docs/releases/v0.6.1.md)。

## v0.6.0

- 引入共享 UI 库 `github.com/11ximi/lite-ui v0.5.1`：语义令牌与中性玻璃、动效曲线/过渡、线形图标库与 Arc 组件原语（`tokens` / `motion` / `icons` / `components`），本仓库 `design.go`、`motion.go`、`icons.go`、`titlebar.go` 改为薄适配，视觉常量（含玻璃层级 0.16/0.60、0.52/0.64 等）与既有观感保持不变；同步 `THIRD_PARTY_NOTICES.txt`。
- **设置页改为点击即生效**：语言、关闭到托盘、桌面通知、开机自启/静默启动、自动检查/安装更新、外观模式/强调色/字体切换后立即保存并应用，取消底部「保存设置 / 还原」与未保存基线；写入注册表失败时回滚开关与内存值并显示错误；资源轮询秒数与终端/IDE 输入保留「应用」按钮与回车提交校验。语言、外观、自启、更新四块分别复用 `lite-ui/languageui`、`appearanceui`、`startupui`、`updateui`。
- **安装/卸载向导复用 `lite-ui/setupui`**：单一表面自动定高窗口（品牌图标、原地升级检测、盘符根目录自动补子目录、进度就地刷新、进行中防关闭、同卷快速卸载交接），删除本仓库重复的向导视图实现，`View()` 仅委托共享窗口；`setup_ui_test.go` 与预览导出改用 `PreferredWindowSize`。
- 更新下载进度信号改为 `float64`（对齐 `updateui`）；清理 15 条已迁移到 lite-ui 或功能移除后遗留的死词条。版本号同步至 `0.6.0`。
- 已执行 `gofmt -l .`、`go vet ./...`、`go mod tidy`（无新增差异）、`mygo vet`、`go test ./... -count=1`、重点包 `-race`、Windows amd64/ARM64 交叉编译并导出目检安装向导/设置/工作台预览；未在真实 Windows 上验证点击即生效写入注册表、lite-ui/setupui 窗口在实机的尺寸与关闭拦截，详见 [v0.6.0 发行说明](docs/releases/v0.6.0.md)。

## v0.5.1

- 升级到 `github.com/11ximi/lite-kit v0.5.0`：设置、动作库、备份历史与 `.wslconfig` 的原子写与损坏文件备份统一改用 `lite-kit/atomicfile`，删除重复实现；卸载新增同卷零拷贝快速路径（跨卷自动回退 `--uninstall-worker`），临时卸载进程改为唯一文件名并支持 `--wait-pid` 等待父进程退出（新增 `setup.RunWorker`）；数据目录与版本号读取改用 MyGo 官方 `mygo.App.Path(PathUserData)` / `mygo.App.Version()`（目录仍为 `%AppData%\Lite WSL`，开发运行回退内置版本常量）。
- 设置页与安装向导：「静默启动」在未开启「开机自动启动」时禁用，关闭开机自启时自动取消静默启动，避免无效选项。
- 内部清理：残留的 `tern*` 命名与旧 Tern 注释改为 `arc*`/Arc 描述。
- 已执行 `gofmt -l .`、`go vet ./...`、`go mod tidy`（无差异）、`mygo vet`、`go test ./... -count=1`、重点包 `-race`、Windows amd64/ARM64 交叉编译；未在真实 Windows 验证同卷快速卸载、跨卷 worker 与注册表自启写入，详见 [v0.5.1 发行说明](docs/releases/v0.5.1.md)。

## v0.5.0

- 公共基础库抽取到 `github.com/11ximi/lite-kit v0.4.0`（纯 Go、不依赖 MyGo）：`internal/i18n` 改为英文原文为键的目录并复用 `lite-kit/i18n` + `i18ncheck` 静态校验；`internal/theme` 复用 `lite-kit/theme`（强调色统一归一化为小写 `#rrggbb`）；自动更新状态机委托 `lite-kit/updater`；`internal/setup` 作为 `lite-kit/setup` 的适配层；内存工作集裁剪复用 `lite-kit/platform`；新增 `tools/ci`（`lite-kit/packaging` 本地校验命令）；同步更新 `THIRD_PARTY_NOTICES.txt`。
- 新功能：**开机自启与静默启动**——安装向导与设置 → 常规均可开关；写入当前用户 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 的 `Lite WSL` 值（静默启动追加 `--minimized`），卸载时自动清除，启动时以注册表校准设置页显示；`--minimized` 启动时窗口先隐藏驻留托盘，托盘不可用时回退显示窗口。安装目录新增 `卸载 Lite WSL.lnk` 卸载入口，并在升级/卸载时清理。
- 自研安装/卸载向导改版：大图标头部 + 版本副标题、带说明的开关选项卡片（含开机自启、静默启动）、统一的完成页与卸载页布局，窗口默认尺寸 600×520。
- 透明玻璃调校：新增 `neutralGlass` 去主题色偏，壳层 Dark 0.16 / Light 0.60、工作区 0.52/0.64（不再混入强调色）、设置页 0.72/0.82、模态 0.85/0.88、模态侧栏 0.85/0.89，`sidebarBase` 强调色混合降至 4%/2%；规范同步到 `AGENTS.md` 与 `docs/ARC-DESIGN-SYSTEM.md`。
- 已执行 `gofmt -l .`、`go vet ./...`、`go mod tidy`（无差异）、`mygo vet`、`go test ./... -count=1`、重点包 `-race`、Windows amd64/ARM64 交叉编译并导出目检安装向导/设置/工作台预览；未在真实 Windows 上验证注册表自启写入、`--minimized` 托盘启动、`卸载 Lite WSL.lnk` 与真实 Acrylic 观感，详见 [v0.5.0 发行说明](docs/releases/v0.5.0.md) 与 [docs/VERIFICATION.md](docs/VERIFICATION.md)。

## v0.4.13

- 新增自研 Arc 风格原生图形安装器与卸载器（`LiteWsl.exe --setup` / `--uninstall`）：外层 `installer/lite-wsl.nsi` 精简为极薄无界面自解压引导壳（`SilentInstall silent`、`SetCompressor /SOLID lzma`、`SetCompressorDictSize 8`），与主程序共享同一套 MyGo Native UI、浅/深主题与中英切换；纯 Go `internal/setup` 实现 Win32 单遍进程快照（替代两次 `tasklist.exe`）、`.mygo-files` 原子写入与全量清理（修复卸载残留 `.mygo-files`/`README.md` 导致目录无法删除的缺陷）、注册表与 Win32 COM 快捷方式管理，覆盖安装自动清理旧版 `LiteWslUninstall.exe`。
- 打包体积与安装/卸载提速：构建脚本启用 `-gcflags=all=-l`（安全边界检查不变），便携 ZIP 在 .NET 6+ 优先 `SmallestSize`；即便内置完整安装/卸载 UI，`LiteWsl.exe`（x64）仍从 16.43 MiB 降至 15.48 MiB（-5.8%），NSIS 安装包从 5.23 MiB 降至 4.54 MiB（-13.3%），热态静默安装提速约 2.8×，卸载提速约 2.5×。
- 运行内存深度优化：托盘隐藏/最小化时自动暂停后台 Linux 资源采样并在 MyGo `frameIdle` 后延迟裁剪工作集（Windows 实测隐藏 5 秒后任务管理器内存 `WorkingSetPrivate` 从 31.59 MiB 降至 0.51 MiB，恢复显示 3.2 ms）；消除 `viewResourceMonitor` 每轮轮询整树重建、`ApplySnapshot` 实现稳态 `0 B / 0 allocs`、包级复用动效 `Transition`、按需懒解析 SVG 图标并收紧 GC 软上限。
- 已执行 `gofmt -l .`、`go vet ./...`、`mygo vet`、`go test ./... -count=1`、`-race`、Windows amd64/ARM64 构建、NSIS 3.13 编译、安装/卸载与主工作台预览目检及 Windows `--demo` 内存复测；未在真实 Windows 覆盖正式 `D:\LiteWsl` 与真实注册表/快捷方式，详见 [v0.4.13 发行说明](docs/releases/v0.4.13.md) 与 [docs/PERFORMANCE.md](docs/PERFORMANCE.md)。

## v0.4.12

- 移除为旧版本跨名升级增加的所有兼容层：删除 `cmd/legacy-launcher`、发布脚本中的过渡 `lite-wsl.exe` 注入/过滤逻辑、`main.go` 中的旧名转发与相关测试；发布归档只保留当前 `LiteWsl.exe` 等标准文件。
- 保留统一命名 `LiteWsl.exe` / `LiteWsl.ico` / `LiteWslUninstall.exe` 与安装器旧文件清理；版本号为 `0.4.12`（未发布 `0.4.11`）。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`mygo vet`、Windows amd64/ARM64 构建与 NSIS 试编译；未在真实 Windows 上执行覆盖安装/卸载，详见 [v0.4.12 发行说明](docs/releases/v0.4.12.md)。

## v0.4.10

- 修复 v0.4.9 改名导致的 0.4.8 自动更新循环：v0.4.10 的签名更新归档额外携带与 `LiteWsl.exe` 同版本的过渡 `lite-wsl.exe`，新程序以旧名启动时自动转发到同目录的 `LiteWsl.exe`；便携包与安装包不包含旧名副本，NSIS/Inno 安装器继续清理旧文件。
- 恢复完整安装文件（LICENSE / NOTICE / THIRD_PARTY_NOTICES / README），新增 `TestLegacyForwardTarget` 回归；版本号同步到 `0.4.10`。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`mygo vet`、Windows amd64/ARM64 构建与 NSIS 安装脚本试编译；未在真实 Windows 上执行 0.4.8→0.4.10 自动更新与覆盖安装，详见 [v0.4.10 发行说明](docs/releases/v0.4.10.md)。

## v0.4.9

- 统一进程与安装目录文件名：主程序 `LiteWsl.exe`、图标 `LiteWsl.ico`、卸载器 `LiteWslUninstall.exe`；NSIS/Inno 安装脚本清理旧 `lite-wsl.exe` / `lite-wsl.ico` / `Uninstall.exe`，并检查新旧进程避免覆盖运行中的程序。
- 指定 `windows.icon` 并移除过期 `rsrc_windows_*.syso`，由 MyGo CLI 生成 exe 图标、清单与版本信息（`OriginalFilename` 为 `LiteWsl.exe`）；新增 `TestWindowsArtifactNamesStayConsistent`，同步构建/打包脚本与文档。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`mygo vet`、Windows amd64/ARM64 构建与 NSIS 3.13 安装脚本试编译；未在真实 Windows 上执行覆盖安装/卸载，详见 [v0.4.9 发行说明](docs/releases/v0.4.9.md)。

## v0.4.8

- `.wslconfig` / `wsl.conf` 结构化表单开关与设置页样式统一：`configGlobalBool` 与 `configBool` 改用无可见标签的开关轨道（`ui.Switch(sig, "").Label(label)`），不再重复渲染行标题文字，所有开关贴右对齐并与下拉框等控件右缘对齐；`label` 仍作为无障碍名称保留。
- 新增 `TestWSLConfigSwitchesMatchSettingsStyle` 回归（开关宽度 ≤44、右缘一致且与网络模式下拉对齐）；更新 `docs/VERIFICATION.md`。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`mygo vet`、Windows amd64 交叉编译并目检结构化表单预览；未在真实 Windows 窗口上验证配置表单渲染；详见 [v0.4.8 发行说明](docs/releases/v0.4.8.md)。

## v0.4.7

- 浅色主题侧栏玻璃提亮：系统材质底层偏暗时浅色壳层（原 0.36）透出过多暗色显中灰；浅色 `shellChrome` 基色向白混合 30% 并提高到 0.68（Dark 保持 0.22，工作区/设置页/模态数值不变），侧栏与顶栏呈现浅蓝灰而非中灰；`TestArcThemesLayerGlassAndDistinctShells` 增加浅色壳层 alpha ≥ 150 断言。
- 更新提示去重：下载/等待/就绪阶段不再在版本检查行下方重复「发现新版本 x」行；刚发现新版本时该提示只在版本检查行内显示一次，下方仅保留右对齐操作按钮（打开发行页 / 下载并安装 / 重启并更新）。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`mygo vet`、Windows amd64 交叉编译并目检浅色侧栏合成预览与下载进度预览；未在真实 Windows 11 Acrylic 上验证浅色侧栏观感；详见 [v0.4.7 发行说明](docs/releases/v0.4.7.md)。

## v0.4.6

- 主题精简：项目定位为 WSL 管理器而非终端软件，移除 6 套经典主题与 10 套额外主题（含 Opaque Glass 两套），外观页只保留「外观模式（跟随系统 / 浅色 / 深色，即 Arc Light / Arc Dark）+ 强调色 + 界面字体」；旧设置里的第三方主题 ID 由 `theme.Normalize` 回退 Arc Dark，不让设置文件失效。
- 清理主题相关代码与资源：删除 `themes_gen.go`、`docs/classic-themes.json`、`internal/theme/gen`、`extra.go`（强调色工具移入 `accent.go`）；移除 `Theme.Opaque/Border` 字段与 `design.go` / `view_root.go` / `view_settings.go` 中的 Opaque 分支；透明玻璃不透明度调校与强调色点缀保持不变。
- 测试与文档同步：重写/更新主题、玻璃、自定义、预览、视觉与工作台测试及预览场景，移除 Opaque Glass 相关测试；更新 `AGENTS.md`、`README.md`、`docs/ARC-DESIGN-SYSTEM.md`、`docs/FEATURE-MATRIX.md`、`docs/VERIFICATION.md`。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、重点包 `-race`、`mygo vet`、Windows amd64 交叉编译与 gallery 导出，并目检外观页（只剩模式/强调色/字体）；未在真实 Windows 上验证旧设置升级与窗口渲染；详见 [v0.4.6 发行说明](docs/releases/v0.4.6.md)。

## v0.4.5

- 更新状态内联到「版本检查」行：检查中（Spinner + 正在检查更新…）、已是最新（绿色勾 + 已是最新版本（当前版本）小字）、下载进度（阶段文字 + 百分比 + 进度条，总时长未知时不确定动画）以及等待/就绪/安装中状态都显示在版本检查行中部空位、与「检查更新」按钮同排，无需向下滚动；下方保留「发现新版本」操作行与错误 notice。
- 英文下载字节状态缩短为 `%s / %s`、`update.downloading` 为 `Downloading…`，避免窄列截断；`Tooltip` 绑定阶段信号显示完整文本。
- 回归：`TestUpdateSettingsShowsCheckingAndUpToDateStatus` 增加内联「已是最新」与按钮同排断言；`TestUpdateDownloadShowsProgressAndSignalsRefresh` 增加进度条内联在版本检查行且位于按钮左侧断言；导出并目检 `settings-update-downloading-{light,dark}` 与检查中/已是最新状态预览。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`mygo vet`、Windows amd64 交叉编译；未在真实 Windows 上验证滚动与下载回调观感；详见 [v0.4.5 发行说明](docs/releases/v0.4.5.md)。

## v0.4.4

- 透明玻璃与主题色强度调校：以透明玻璃为核心、主题与强调色只作点缀。壳层强调色混合由 24%/14% 降为 8%/5%，有材质时壳层 Dark 0.30 / Light 0.45 → 0.22/0.36、工作区 0.68/0.80 → 0.58/0.74（强调色混合 3%/2%，合成约 0.67/0.83）、设置页 0.80/0.88、模态 0.86/0.90、模态侧栏/悬停侧栏 0.86/0.91，设置页左栏叠层同步变淡；无材质环境与 Opaque 主题仍回退不透明主题色。强调色继续用于主按钮、文字高亮、焦点环、选中态与状态圆点等前景元素。
- 同步更新 `AGENTS.md` 与 `docs/ARC-DESIGN-SYSTEM.md` 的玻璃层级规范；`TestAllPagesKeepGlassWithVibrancy` 最小合成 alpha 下限 170 → 160、`TestArcThemesLayerGlassAndDistinctShells` 单层工作区 alpha 下限 0.65 → 0.55（叠层设置/模态仍 ≥0.85）。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、重点包 `-race`、`mygo vet`、Windows amd64 交叉编译，并以带 alpha 的 headless 页面叠到模拟桌面背景目检深/浅主题玻璃效果；未在真实 Windows 11 Acrylic 上验证模糊与可读性；详见 [v0.4.4 发行说明](docs/releases/v0.4.4.md)。

## v0.4.3

- 设置页布局整理：常规页不再拆分「运行偏好 / 软件更新」分组与多张卡片，语言、关闭窗口到托盘、桌面通知、资源轮询秒数、升级 WSL、自动检查、自动安装与版本检查全部平铺在同一卡片内，以发丝线分隔；左侧分类导航保持不变。
- 保存逻辑保持不变：常规/工具/更新开关仍由底部「还原 / 保存设置」提交，外观维持原有即时生效与应用按钮，`.wslconfig` 保持手动保存条。
- 更新 `TestSettingsSwitchesAlignRightWithoutDuplicateLabels`：断言常规页不再出现分组标题且设置项顺序正确；重新导出并目检 `settings-general-{light,dark}`。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`mygo vet` 与 Windows amd64 交叉编译；未在真实 Windows 上验证安装升级与重启交接；详见 [v0.4.3 发行说明](docs/releases/v0.4.3.md)。

## v0.4.2

- 设置页布局：将「升级 WSL」并入「运行偏好」卡片底部（搜索只命中时仍单独显示）；开关不再重复渲染可见标签文字，无障碍名称保留，所有开关与「检查并升级 / 检查更新」按钮统一右对齐；精简各设置项中英文描述小字。
- 更新下载体验：下载阶段显示状态卡（阶段文字、百分比与进度条，总长度未知时显示不确定动画）；等待/就绪/安装阶段显示对应图标与简短说明；下载进度与阶段文字改由绑定信号驱动，逐字节回调不再重建整个设置页。
- 新增回归测试 `TestSettingsSwitchesAlignRightWithoutDuplicateLabels`、`TestUpdateDownloadShowsProgressAndSignalsRefresh`，导出并目检 `settings-general-*` 与 `settings-update-downloading-*` 预览。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、重点包 `-race` 与 Windows amd64 交叉编译；未在真实 Windows 上验证安装升级、重启交接、真实下载进度回调与在线更新；详见 [v0.4.2 发行说明](docs/releases/v0.4.2.md)。

## v0.4.1

- 修复 MyGo 1.0 保留式视图下的选中态与刷新问题：侧栏关闭 List 内建选中底色并改用 `ListRow.Selected()` 绑定（不再残留旧胶囊/蓝色残块）；侧栏行状态点、文字色、工具提示与默认星标随状态刷新；工具提示移到行右侧不再遮挡分组标题。
- 顶栏/侧栏/页脚的 `Text2` / `Text3` 在强调色壳层底上保证 ≥ 4.5:1（覆盖全部 18 套主题）。
- 详情工作区全局 `.wslconfig` 表单与底部保存条、`.wslconfig` 直接编辑器的未保存标记/清空按钮/统计/保存可用性、动作编辑校验提示、确认框替换后的内容重建与工作区标签字重改为响应式刷新；新增对应 headless 回归测试（均确认修复前失败）。
- 已执行 `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、重点包 `-race`、Windows amd64 交叉编译与预览导出目检；尚未在真实 Windows 上验证安装升级、重启交接、托盘/通知/毛玻璃/UIA/多 DPI 与真实 GitHub 在线更新；详见 [v0.4.1 发行说明](docs/releases/v0.4.1.md)。

## v0.4.0

- 升级到 MyGo 1.0 保留式、signal 驱动原生 UI（固定 `v1.0.0-beta.14`）：视图挂载一次，使用 signal、绑定与局部 `ui.Dynamic` 更新；保持 Arc 布局、主题令牌、玻璃模态与动效规范，设置模态补充明确关闭按钮。
- 修复保留模式下的焦点恢复、`Esc` 分层关闭、任务通知线程安全、减弱动效按压缩放、资源采样作用域、命令栏选择与目录筛选/选中同步；设置、配置、动作、备份、任务活动页改为响应式局部刷新。
- 构建脚本与第三方声明同步到固定 MyGo `v1.0.0-beta.14`；签名更新使用 `signature2` 清单，由官方 CLI 注入生产元数据。新增版本一致性、迁移回归、像素级动效与预览测试。
- 已执行格式、vet、全量测试、重点包 race、`mygo vet`、Windows amd64/ARM64 与帧探针交叉编译，并导出目检预览；尚未在真实 Windows 上验证升级安装、重启交接、托盘/通知/毛玻璃/UIA/多 DPI 与真实 GitHub 在线更新；详见 [v0.4.0 发行说明](docs/releases/v0.4.0.md)。

## v0.3.13

- 自动更新改用固定 MyGo v0.9.2 官方签名更新流程：`mygo.Updater` 从 GitHub 读取 `update-windows-<arch>.json`，校验归档大小、SHA-256 与 Ed25519 签名后替换应用文件，重启后生效；删除自写下载器与 PowerShell 安装助手。
- 保留现有设置/标题栏/命令栏更新入口与长任务等待规则；手动“下载并安装”或自动安装后通过 `mygo.App.Relaunch` 重启，有运行中任务时等待完成。
- 构建与发布改用官方 MyGo CLI 生成签名归档和清单，NSIS/Inno 安装包与便携包补充 `.mygo-files`、README；Release workflow 强制要求 `MYGO_UPDATER_PRIVATE_KEY` 并保留旧版安装资产供 v0.3.12 及更早版本迁移。
- 回归测试：官方更新接口的检查/安装/重启、验签失败拒绝、任务等待、自动安装开关、错误状态与设置页文案；导出并检查浅深主题更新设置预览。
- 尚未在真实 Windows 上验证安装升级替换文件、重启交接与真实 GitHub 在线更新；详见 [v0.3.13 发行说明](docs/releases/v0.3.13.md)。

## v0.3.12

- 资源采样错误改为中英文可读原因与建议：按 WSL 服务异常、发行版内采样失败、输出格式、权限/功能/虚拟化/停止态等分类，不再直接暴露 `exit=`、`0xffffffff` 等退出码；权限、格式或配置类问题不会误报为重启可解决。
- 连续两次可恢复的采样失败或超时后弹出「WSL 可能需要重启」，提供「立即重启 WSL」和「稍后手动重启」；同一故障选择稍后后不会每轮重复弹窗，恢复后再次持续失败才重新提示。
- 立即重启前检查运行中任务，确认后关闭整个 WSL 并重新初始化，不自动启动原发行版；弹窗列出会停止的运行中发行版和未保存数据风险，重启失败仅提示分类原因。
- 新增回归测试覆盖错误分类、连续失败/恢复、稍后去重、任务占用阻止重启、重启失败不暴露原始错误；并导出查看中英文浅深主题的 960×640 最小窗口确认弹窗预览。
- 尚未在真实 Windows 上验证 WSL 崩溃后的恢复流程与真实 `wsl --shutdown` 后重新初始化时序；详见 [v0.3.12 发行说明](docs/releases/v0.3.12.md)。

## v0.3.11

- 修复标题栏下方、侧栏与工作区卡片之间的亮色“缝”：主区域整行恢复 `shellChrome` 强调色玻璃底色，padding 空隙不再直接露出未上色的原生材质。
- 调校透明玻璃视感：`shellChrome` 调整为 Dark 0.30 / Light 0.45，工作区卡片混入少量强调色并调整为 0.68 / 0.80（叠在壳层上合成约 0.78 / 0.89），在保持文字可读的同时让透明模糊更明显；设置页/模态等叠层场景保持更高不透明度。
- 新增 `TestNoRawTransparentSeamsAroundWorkspace` 回归测试，断言标题栏下方、侧栏旁与底部间隙为强调色半透明玻璃而非 alpha=0；同步更新 `AGENTS.md` 与 `docs/VERIFICATION.md`。
- 尚未在真实 Windows 11 窗口上复验最终观感：深色且均匀的背景上 Acrylic 视觉差异本就较弱，建议在亮色或内容丰富的窗口前观察；详见 [v0.3.11 发行说明](docs/releases/v0.3.11.md)。

## v0.3.10

- 修复 Windows 11 Acrylic 透明玻璃完全不可见：根因是只把内容列设透明，而 MyGo 隐式窗口根元素 `c.Root()` 仍绘制不透明主题底色；现已在材质可用且非 Opaque 特殊主题时把 `c.Root()` 设为透明。
- 统一玻璃分层：主区域使用强调色 + 透明玻璃（单层，下面只有系统材质）；标题栏与侧边栏使用强调色半透明壳层；主区域不再叠一层壳层底色导致半透明相乘。
- 叠层场景单独控制透度：设置页/设置模态使用 `settingsGlassBg`，设置模态与动作编辑弹窗使用 `glass.Blur` + 半透明底色，悬停侧栏与其它模态提高叠层不透明度，避免下层页面文字与上层信息重叠。
- `Opaque Glass` / `Opaque Glass Light` 作为特殊主题保持完全不透明；无材质环境（Windows 10 / Linux / headless）回退不透明主题色。
- 新增回归测试覆盖根元素透明、全部页面在材质下保留玻璃、Opaque 主题不透明、所有 `DialogBase` 使用玻璃材质与半透明底色、设置页更高透度与主区域强调色色相。
- 尚未在真实 Windows 11 22H2 窗口上复验修复后的 Acrylic 观感（仅 headless 像素断言与代码/MyGo 文档核对）。详见 [v0.3.10 发行说明](docs/releases/v0.3.10.md)。

## v0.3.9

- 资源采样架构收紧：只在发行版资源监视标签/资源详情弹窗按需采样，其他页面只刷新列表；`BatchResources` 复用 `List` 已校正的运行状态（每轮 `wsl.exe` 从 4 次降到 3 次）；采样脚本合并为单次 `awk` 读取 `/proc`（宿主机同机实测中位约 61 ms → 20 ms），不再重复扫描 `/proc/[0-9]*/stat` 与 `/proc/[0-9]*/status`。
- 采样超时不再丢弃整轮：25 秒预算到期时保留列表与已采到的部分资源，`List` 失败与采样失败分开报告，超时提示按当前语言显示（`mon.sampleTimeout`）；取消/超时保留已完成结果。
- 清理过期文档与中间产物（旧 Tern 设计资料、一次性返工/评审记录、多 Pi 并行计划），精简 README 并更新 TODO/功能矩阵/性能与设计文档。
- 尚未验证：真实 Windows 上 CPU 满载时的采样耗时与界面观感、50 个运行发行版的真实轮询/采样耗时。详见 [v0.3.9 发行说明](docs/releases/v0.3.9.md)。

## v0.3.8

- 在线安装目录右侧按钮精简为统一的「+ 安装」：列表行已经展示发行版名称与描述，不再在按钮上重复名称；完整名称仍保留在可访问标签与 Tooltip 中，窄窗更整洁。

## v0.3.7

- 修复周期性资源采样因 `/proc/<pid>/stat` 短命进程消失或不可读导致 `awk` 以 exit=2 失败、进而整段采样被判失败并弹出巨大红色错误框的问题：进程 CPU/RSS 汇总与进程明细改为容忍缺失文件的 `cat | awk` 流水线，不再把可选进程读取失败扩散成整个资源监视不可用。
- 资源采样失败提示收口为单行摘要并限制 240 字符，避免将完整 `/proc/meminfo` stdout 拼入错误提示；`Client.call` 的错误文本统一把命令输出放到换行之后。
- 新增回归测试：巨大失败输出被裁剪、真实 Linux `/proc` 查询输出可解析进程明细。

## v0.3.6

- 托盘快捷操作与桌面通知：托盘右键菜单动态列出每个发行版的终端、Explorer、启动或停止子菜单（停止仍需确认），顶部可打开默认终端、刷新、显示窗口或退出，悬停提示显示运行中数量；新增桌面通知（任务完成/失败与发现新版本，更新通知按版本去重），设置 → 常规可关闭，默认开启。
- 健康检查与诊断中心：设置 → 诊断只读汇总应用/WSL/内核/Windows 版本、发行版统计、`.wslconfig`/`wsl.conf` 校验、更新状态、最近失败任务与 VHDX/磁盘用量，支持刷新与复制诊断报告；不修改配置、不启动或停止发行版。
- `.wslconfig` 场景模板与差异预览：内置日常开发、低内存设备、镜像网络、systemd 与虚拟化 4 个模板；选择后先显示字段级旧值 → 新值差异，应用仅修改共享草稿，保存仍走备份、原子替换与冲突检测，保留注释、未知键、BOM 与换行风格。
- 备份清单与归档校验：成功导出后计算归档真实大小与 SHA-256 并记录到历史（最多 200 条，保存于数据目录 `backups.json`）；导入页与备份历史可即时校验归档，检测篡改或不匹配并在导入前拒绝已记录但哈希不符的归档，不自动删除备份文件。

## v0.3.5

- 新增磁盘空间分析：详情 → 管理 → 存储与位置区分 Linux 根文件系统已用/总量/可用、VHDX 文件实际占用与虚拟容量；仅运行中只读查询 `df -B1 /`，停止态不自动启动。
- 新增 VHDX 一键压缩：二次确认后在任务系统执行 `wsl --manage <发行版> --compact`，回收已删除文件占用的 Windows 空间；要求 WSL 2、目标已停止、WSL 支持 `--compact`，不自动关闭其他发行版。
- 更新检查超时放宽：TLS 握手/响应头超时从 10s/20s 提高到 30s，总检查预算从 30s 提高到 90s，修复慢速代理链路下读取 `SHA256SUMS.txt` 报 `context deadline exceeded`。
- 移除发行版列表左侧竖引导线，保留选中胶囊、状态圆点与默认星标。

## v0.3.4

- 界面字体改为直接选择本机已安装字体：使用原生 Combobox 读取 `ui.FontFamilies()`，支持输入筛选、去重排序、空值占位「内置字体栈」，保留应用/恢复默认与旧自定义字体值。
- 修复 WSL 升级遇到 Microsoft Store 更新源 HTTP 403：改为执行 `wsl --update --web-download`，并更新设置说明与回归测试。
- 左下任务页脚收口错误摘要：只显示「任务标题 · 状态」，完整错误原文保留在任务活动页与 Tooltip，避免窄侧栏重复“失败/命令失败”及长文本溢出。

## v0.3.3

- 更新流程统一为静默安装并重启：手动下载校验后点击「重启并更新」与自动安装走同一路径，退出后使用 NSIS `/S /D=<当前目录>` 静默覆盖安装、确认新程序存在并重启，不再弹出安装向导；有运行中任务时保持等待。
- 侧栏改用强调色 + 透明玻璃材质：根部在 Acrylic 可用时透明，`sidebarSurface` 将主题壳层色与强调色混合，侧栏更透而工作区保持中性微透，形成更明显的色差。
- 底部布局收口：移除横跨全窗的底部状态栏，将状态灯 + WSL 版本/状态与「任务活动」移入左下侧栏页脚；有任务时在页脚展开最近任务行与取消按钮，工作区延伸到底部仅保留小间距。

## v0.3.2

- Arc 内置主题重做层次：侧栏改为冷调壳层色，主工作区为中性底板，卡片进一步抬升；侧栏与工作区之间增加 8 DIP 间距，浅色与深色层级更清晰。
- 圆角改为分层规范：芯片 6 / 控件 8 / 内层 10 / 卡片 14 / 工作区 16 / 弹窗 18 DIP，并加强工作区与卡片阴影。
- 主窗口启用 Windows 11 Acrylic 原生材质：壳层半透明透出毛玻璃，工作区保留更实的微透层；无材质环境与 Opaque Glass 主题自动回退为不透明主题色。
- 新增玻璃层级、不透明回退与侧栏/工作区色差的 headless 回归测试，并修正 GitHub Actions 发布产物命名与过期资产清理。

## v0.3.1

- 修复 CPU 详情中逻辑核心占用率始终显示为 100%/红色的问题：采样时排除 `/proc/stat` 的 idle、iowait、guest 和 guest_nice 字段，只按实际忙碌时间计算占用率。
- 逻辑核心占用条颜色改为随百分比连续变化：低占用为中性色，中段过渡到黄色，高占用过渡到红色；填充高度仍与占用率对应。

## v0.3.0

- 内存优化：Go 运行时采用更积极的 GC（`GOGC=50`）与 64 MiB 软内存上限，窗口隐藏时异步归还空闲 Go 堆；资源历史清理已删除发行版、上一帧不再保留进程切片、图表不再每帧复制曲线数据。实测 Go 堆约 4 MiB，剩余常驻主要为 MyGo 原生渲染器/字体表面。
- 新增 WSL 自身升级入口（设置 → 常规 → 升级 WSL）：后台任务执行 `wsl --update`，运行中禁止重复触发，失败保留原始错误，不自动关闭或停止发行版。
- 主题扩展：新增 Catppuccin Latte、GitHub Light、Solarized Light、Rosé Pine Dawn、Everforest Dark、Kanagawa Wave、Rosé Pine、Ayu Mirage、Opaque Glass、Opaque Glass Light 共 10 套主题；不透明玻璃主题即使在支持背景材质的窗口也强制使用完全不透明的壳层/卡片/弹窗表面。
- 外观自定义：新增自定义强调色（预设色板 + `#RRGGBB` 输入/应用/恢复默认）与自定义界面字体（输入字体名称，自动追加内置回退栈），校验后立即生效并持久化到 `settings.json` 的 `accentColor` / `fontFamily`；非法值回退默认且不破坏旧设置。

## v0.2.8

- 手动“检查更新”增加明确状态反馈：检查期间按钮禁用并显示“正在检查更新…”，已是最新版本时显示“已是最新版本（当前版本）”，检查失败继续保留错误原文；启动时静默自动检查已是最新时不打扰界面。

## v0.2.7

- 资源监视默认刷新改为 2 秒（可按 2–120 秒调整），历史窗口扩展为 40 次采样；CPU/内存卡片增加可点击详情弹窗，展示负载、最近 80 秒曲线与平均/峰值、逐逻辑核心占用条、真实进程 CPU/RSS 明细、RSS 占比、运行时间与任务管理器入口。
- 资源采样扩展只读 `/proc` 查询：逐核心累计 ticks、内核运行时间、分页大小与按进程 CPU ticks/RSS；应用按相邻采样差分计算核心与进程 CPU 占用（可超过 100% 单核口径），内存按进程 RSS 计算占比；停止态清空旧快照。
- 网络监控文案改为「下行 / 上行」，移除「共享网卡 / 收发」描述；停止态资源页增加明确未运行横幅、启动入口与弱化卡片，详情弹窗同样提示系统未运行且不自动启动。
- 发行版配置在运行中打开即自动读取 `/etc/wsl.conf`；停止态不隐式启动并提示需确认，切换发行版时保持身份校验；配置分段控件改为更宽松的 36 DIP 分段样式与清晰选中态。

## v0.2.6

- 修复设置底部左右页脚基线不一致：左侧版本号与右侧保存状态栏统一为 34 DIP 高度并垂直居中，左侧版本标识缩短为 `vX.Y.Z · settings.json`，补充 headless 对齐回归测试。
- 更新卡片完全移除 Release 详情，只显示版本号和操作按钮，完整说明通过「打开发行页」查看。
- 移除 GitHub API 匿名限流依赖（403 Forbidden）：改为读取 `github.com/11ximi/lite-wsl/releases/latest` 的普通跳转获取最新稳定标签，再读取 `SHA256SUMS.txt` 与安装包 `HEAD` 长度；元数据请求仍保留最多 3 次网络重试。

## v0.2.5

- 保留 Go 默认 HTTP/2 协商（v0.2.4 强制 HTTP/1.1 在部分代理链路下导致 GitHub API EOF）；版本元数据读取也加入最多 3 次网络中断重试，校验错误仍不重试。

## v0.2.4

- 修复更新设置卡片直接显示整篇 Release Markdown 导致内容撑满、操作按钮难以点击的问题：现在只显示单行摘要，完整内容通过「打开发行页」查看，下载与安装按钮在窄窗和默认窗口下保持可见。
- 新增「自动下载、安装并重启」选项（默认关闭）：开启后发现新版本会自动下载并校验，校验通过后退出应用、使用 NSIS 静默安装并在完成后重新启动；存在运行中任务时等待任务结束再安装，可在界面中立即退出安装或关闭自动安装。
- 下载更新显示真实已接收字节与总量，网络中断自动重试最多 3 次（校验不匹配不重试），最终失败给出本地化提示；下载连接固定 HTTP/1.1 并加入 TLS/响应头/无数据停滞超时，避免代理链路下长时间停在“正在下载并校验”。
- 新安装的默认目录从早期开发路径 `D:\YiXiMi` 改为 `D:\LiteWsl`，同步更新 NSIS / Inno 脚本、构建脚本与 README；已有安装保留注册表中的原目录，升级不搬移用户数据。
- 自动安装保存到 `settings.json` 的 `autoInstallUpdates`，更新设置重置与保存状态同步覆盖自动检查与自动安装两项。

## v0.2.3

- 修复命令栏搜索框打开时高亮固定停在第一项（如 archlinux）的问题：初始高亮当前发行版，鼠标移动更新高亮，键盘上下移动保持并滚动到可见区域，Enter 执行当前高亮条目。
- 导入 / 导出 / 克隆页调整为更易读的分段标签与留白，导出和克隆可在页内下拉选择任意发行版（目标绑定发行版身份，不随侧栏切换；目标消失时禁用操作且不回退），导入明确提示从归档创建新发行版。
- 新增自动更新：默认启动检查稳定发行版（可关闭），设置页与标题栏/命令栏发现新版本时提供入口，显示发行说明与当前版本/架构；下载 NSIS 安装包限制 256 MiB、只允许 GitHub Release 地址、校验大小和 SHA-256（优先发行元数据，缺失时回退 `SHA256SUMS.txt`），失败清理暂存包；「退出并安装」先复核安装包再交等待助手，退出当前程序后启动标准 NSIS 向导。

- 移除镜像源安装与测速功能（`internal/mirror`、`mirrors.json`、发现与安装页镜像源分段、设置 → 镜像源配置分类、相关词条与测试开关）；保留 WSL 官方在线目录安装与 tar 导入，并保留同名目标创建互斥锁。
- UI 迁移至 Arc / Zen 风格：外层壳层与竖向侧边栏融为一体（折叠后悬停左缘滑出悬浮侧栏），右侧为圆角内容卡片工作区；新增 `Arc Dark` / `Arc Light` 内置主题与统一令牌；`Ctrl+K` 升级为全局命令栏（搜索发行版、页面、常用操作与设置项），`/` 聚焦目录搜索；`Esc` 逐层关闭浮层。
- `.wslconfig` 提供图形化设置（扩展至内存/CPU/swap、swapFile、空闲超时、网络开关与模式、GUI/嵌套虚拟化/内核参数与实验性选项）与直接编辑文件（平滑悬浮 INI 编辑器）两种方式，共享同一份 `config.Document` 与草稿语义；切换方式不丢改动，未保存时重载或切换目标文件需确认，保留备份、原子替换与冲突检测。
- 聚焦 WSL 2 并梳理工作区与重复入口：「概览」改为「资源监视」（4 张矢量图表卡片：CPU/内存/磁盘按发行版隔离统计，网络明确标注共享 VM 网卡；移除环境信息与 fastfetch）；「配置」页直接内置全局 `.wslconfig` 与 `wsl.conf` 切换；「管理」页改为分组操作行与专属弹窗；移除界面 WSL 1 版本筛选与转换（后端保留最小识别防误操作）；移除工作区重复 `…` 菜单、宽窗顶栏重复图标、侧栏「任务活动」与设置弹窗内重复 `.wslconfig` 入口；工作区顶区收紧为 2 行且左右无框图标按钮样式统一，侧栏增加连续树形竖引导线与空心停止态圆点。
- V4 极简收口与最小窗口调整：将最小窗口提高至 `960×640`（与双栏断点对齐，避免缩成单栏）；顶栏命令栏胶囊收为右侧搜索图标按钮（`Ctrl+K` 不变）；监控卡片移除右上角 4 个胶囊徽标、磁盘框内重复文案与底部冗长说明，来源口径直接融入副标题与悬停提示；底部状态栏仅保留左侧状态点/WSL 版本与右侧「任务活动」（有活动/失败任务时展开计数与取消）。

- 细节收尾与产物体积优化：顶栏最左上角改用真实嵌入应用图标（`icon.png`），侧栏展开时折叠开关对齐 228 DIP 侧栏右缘，宽窗（`≥ 900`）恢复居中 `Ctrl+K` 命令栏胶囊（两侧保留拖动区，窄窗回退搜索图标）；`.wslconfig` 的 `networkingMode` / `autoMemoryReclaim` 增加随当前选项变化的动态解释，常用字段补齐取值提示；`scripts/build-windows.sh` 启用 `-trimpath -tags 'mygo_nowebview mygo_noinspector mygo_nodownload' -ldflags '-H=windowsgui -s -w'`，Windows amd64 exe 从 `20,056,064 B`（19.13 MiB）降至 `13,593,600 B`（12.96 MiB，约 -32.2%）；清理已下线的 fastfetch 代码与 ASCII 艺术、`resourceText`、`DetailInfo.LinuxOS`、`MoreDistro`/`SystemInfoOpen` 状态字段、未使用样式辅助函数、3 个未使用 SVG 图标与 68 个未使用 i18n 词条。

## v0.2.2

- 图标线条加粗（76→120），16 像素的通知区域和任务栏里三条竖线可分辨；ARM64 资源段同步。详见[发行说明](docs/releases/v0.2.2.md)。

## v0.2.1

- 程序、安装器与快捷方式改用 Lite 系列图标。提供 Windows ARM64 交叉编译包，未经 ARM64 实机测试。详见[发行说明](docs/releases/v0.2.1.md)。

## v0.2.0

镜像源安装与动效/缩放松紧，详细范围、验证分层及限制见 [发行说明](docs/releases/v0.2.0.md)。

- 新增镜像源安装：内置官方、USTC、SJTUG、TUNA，并发测速后按延迟与实测吞吐选源，失败自动回退。
- 固定 Ubuntu 24.04 镜像 SHA-256；校验通过才调用一次 `wsl --import`，导入失败不换源重试，取消后保留归档并如实报告。
- 「发现与安装」页新增镜像源分段：源开关、延迟/吞吐或错误原文、推荐标记、真实字节进度、回退记录与取消；未知总长度不伪造百分比。
- 设置新增「镜像源配置」分类：内置清单、每源启停、JSON 编辑；`mirrors.json` 保存前备份并原子替换，与常规设置草稿互不影响。
- 官方安装、镜像安装与 tar 导入共用同名环境创建锁；安装页先做目标预检，拒绝已存在名称/目录时不触网。
- 系统「减弱动效」时停用按压缩放与滑块拉伸；修复悬停色快速移入移出跳变；浅色开关轨道提高对比度；最小窗口 760×520。
- 真实网络只读验证：四源测速与 USTC 全量下载哈希校验通过；未在本机执行真实 `wsl --import` 镜像安装。

## v0.1.0

首个公开发行版，详细范围、验证及限制见 [发行说明](docs/releases/v0.1.0.md)。

- 发布原生 Windows x64 WSL 管理器、安装包和便携包，不依赖 WebView2 页面。
- 使用左侧分组目录与右侧内联工作区，窄窗切换保留搜索和选中。
- 统一 Tern 深浅主题、六套经典主题、配置与管理、设置分类、任务反馈和操作层级。
- 提供发行版生命周期、官方目录安装、tar 导入/导出/克隆、配置编辑、自定义动作与托盘。
- 增加 Windows NSIS 安装/仅打包模式、进程占用保护、安装文件一致性检查与分发授权文件。
- 尚未实现镜像测速与自动回退；Windows 多 DPI 和动效专项验收继续跟踪。
