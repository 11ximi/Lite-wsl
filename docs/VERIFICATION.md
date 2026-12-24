# 验证记录

环境：Linux/WSL，Go 1.27.4，MyGo `v1.0.0-beta.14`（`go.mod` 固定；历史记录中的版本为当时版本）。参考项目 `/home/suyu/wsl-ui` 只读。

### v0.6.0 共享 UI 库 lite-ui 与设置点击即生效

- 改动：
  - 新增依赖 `github.com/11ximi/lite-ui v0.5.1`：`design.go` 的设计令牌/玻璃/圆角/字号改为 `lite-ui/tokens` 别名（令牌与玻璃数值与 v0.5.1 完全一致），`motion.go` 的曲线/过渡改转出 `lite-ui/motion`，`icons.go` 改走 `lite-ui/icons`，`titlebar.go` 使用 `lite-ui/components.TitleBarLayout`，按钮/提示/徽章/分隔线改用 `lite-ui/components` 原语；同步 `THIRD_PARTY_NOTICES.txt`。
  - 设置页改为点击即生效：删除 `ensureSettingsBaseline` / `settingsDirty` / 底部保存与还原按钮，新增 `persistSettings(applyStartup)` 与 `applyStartupSetting`（写注册表失败回滚内存值并提示错误）；语言、自启与静默、外观三件套、更新开关分别接入 `lite-ui/languageui`、`startupui`、`appearanceui`、`updateui`；轮询秒数与终端/IDE 输入保留 Apply 按钮与 Enter 提交。
  - 安装/卸载向导改为 `lite-ui/setupui` 适配（`internal/app/view_setup.go` 从 600+ 行减为 270 行：`wslSetupEngine` 适配 `internal/setup`，`RunWindow` 委托共享窗口，`PreferredWindowSize`/`Stage`/`ErrorText`/`PreventClose` 转发给 `setupui.UI`）。
  - 更新进度信号 `float32` → `float64` 对齐 `updateui`；删除 15 条死词条（更新面板、向导与旧保存栏文案）。
- 执行：
  - `gofmt -l .` 无输出；`go vet ./...`、`go mod tidy`（无新增差异）、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .` 通过；`go test ./... -count=1` 全部 13 包通过；`go test -race -count=1`（11 个核心包）通过。
  - Windows 交叉编译（`-tags mygo_nowebview -ldflags '-H=windowsgui'`）amd64 与 arm64 均通过。
  - 导出并目检 `setup-install-dark-zh.png`（`lite-ui/setupui` 单表面向导）、`setup-install-light-zh.png`、`settings-dark.png`（无底部保存栏、轮询秒数带「应用」按钮、静默启动在开机自启关闭时禁用）、`workbench-1-zh-dark-1200x840.png`：中英文无截断，令牌与玻璃观感与 v0.5.1 一致。
- 未验证：真实 Windows 上点击即生效对各设置与注册表的实机写入/回滚、`lite-ui/setupui` 窗口实机尺寸与进行中关闭拦截；ARM64 未实机运行；签名发布包由 GitHub Actions Release workflow 生成。

### v0.5.1 lite-kit v0.5.0 与原子写/卸载/启静默开关收尾

- 改动：`github.com/11ximi/lite-kit` 升级到 `v0.5.0`，`settings/store.go`、`actions/service.go`、`backups/store.go`、`config/wslconfig.go` 改用 `lite-kit/atomicfile`（原子写、`BackupCorrupt`）消除重复实现；`internal/setup` 新增 `HandOffUninstall`（同卷零拷贝快速卸载，跨卷回退 `--uninstall-worker`）且临时 worker 改为唯一文件名；静默卸载优先走 `HandOffUninstall`，并补齐交接进程参数 `--wait-pid` / `--remove-user-data` 与 `setup.RunWorker`（修复评审发现的缺陷：交接启动的 worker 会被标准 flag 解析以未知参数直接退出、且不会等待父进程退出）；`main.go` 数据目录改用 `mygo.App.Path(PathUserData)`（已 `SetName("Lite WSL")`，仍为 `%AppData%\Lite WSL`），更新器版本优先读 MyGo 注入的 `mygo.App.Version()`；设置页与安装向导的「静默启动」在未开启开机自启时禁用并联动关闭；`tern*` 命名与旧 Tern 注释清理为 `arc*`；版本号同步至 `0.5.1`。
- 执行：`gofmt -l .` 无输出；`go vet ./...`、`go mod tidy`（无差异）、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .` 通过；`go test ./... -count=1` 全部 13 包通过；`go test -race -count=1`（11 个核心包）通过；Windows 交叉编译（`-tags mygo_nowebview -ldflags '-H=windowsgui'`）amd64 与 arm64 均通过。
- 未验证：真实 Windows 上的 `HandOffUninstall` 同卷重命名快速卸载、跨卷 worker 回退、静默启动开关禁用态渲染与真实注册表写入。

### v0.5.0 公共基础库抽取（lite-kit）、安装向导改版、开机自启/静默启动、目录内卸载快捷方式与中性玻璃

- 改动：
  - 抽取 `github.com/11ximi/lite-kit v0.4.0` 公共依赖（纯 Go、不依赖 MyGo）：`internal/i18n` 改为英文原文为键的目录（`i18n.go` + `zh_cn.go`，复用 `lite-kit/i18n` 与 `i18ncheck` 静态校验，删除旧 key 化目录 `catalog.go` / `visual.go` / `workbench.go` / `setup.go`）；`internal/theme` 复用 `lite-kit/theme`（Arc Light/Dark、强调色归一化为小写 `#rrggbb`、字体校验与字体列表排序）；`internal/app/updater.go` 的自动更新状态机委托 `lite-kit/updater`（generation/回滚/进度节流/忙碌延后行为不变，`updater_test.go` 保持通过）；`internal/setup` 改为 `lite-kit/setup` 的 Lite WSL 适配层；`internal/platform/memory.go` 复用 `lite-kit/platform`；新增 `tools/ci`（`lite-kit/packaging` 的版本/安装器/产物 CLI，当前仅本地可用）。同步更新 `go.mod` / `go.sum` 与 `THIRD_PARTY_NOTICES.txt`。
  - 安装/卸载向导（`internal/app/view_setup.go`、`setup_entry.go`）：头部改为大图标 + 标题 + 版本副标题；安装位置输入 + 「更改…」；选项卡片改为带说明的开关行（桌面快捷方式、开始菜单快捷方式、开机自动启动、静默启动）；完成页与卸载页统一布局；窗口默认尺寸 600×520（最小 560×480）。
  - 开机自启与静默启动：`internal/settings` 新增 `LaunchAtStartup` / `StartMinimized`；`internal/setup` 经 `System.ReadAutostart` / `SetAutostart` 读写 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 的 `Lite WSL` 值（静默启动追加 `--minimized`，卸载时清除）；`InstallOptions` 传入自启选择，升级与静默升级默认沿用现有注册表状态；`main.go` 新增 `--minimized` 参数（`WindowOptions.Hidden` 启动、托盘不可用时回退显示窗口、初始轮询按隐藏降频），启动时以注册表校准设置页显示并注入 `App.StartupApply`；设置页常规区新增两个开关并随「保存」持久化/写注册表。
  - 安装目录卸载入口：安装时在安装目录生成 `卸载 Lite WSL.lnk`（`LiteWsl.exe --uninstall`），加入 `DefaultAppFiles` 与升级清理清单。
  - 透明玻璃（`internal/app/design.go`、`view_settings.go`）：新增 `neutralGlass` 去主题色偏；壳层 Dark 0.22 → 0.16 / Light 0.68 → 0.60（浅色向白 18%）；工作区 0.58/0.74 → 0.52/0.64（中性，不再混入强调色）；设置页 0.80/0.88 → 0.72/0.82；模态 0.86/0.90 → 0.85/0.88；模态侧栏 0.86/0.91 → 0.85/0.89；`sidebarBase` 强调色混合 8%/5% → 4%/2%；同步更新 `AGENTS.md` 与 `docs/ARC-DESIGN-SYSTEM.md`。
- 执行：
  - `gofmt -l .` 无输出；`go vet ./...` 通过；`go mod tidy` 无差异；`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .` 通过；`go test ./... -count=1` 全部 13 包通过（新增 `internal/app/startup_test.go` 覆盖安装向导自启开关透传、升级沿用与设置页保存/持久化；`internal/i18n/catalog_test.go` 与 `internal/app/i18n_keys_test.go` 改用 `i18ncheck` 静态校验全部英文源文）。
  - `go test -race -count=1 ./internal/wsl ./internal/app ./internal/backups ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n ./internal/setup ./internal/theme ./internal/platform` 通过。
  - Windows 交叉编译（`-tags mygo_nowebview -ldflags '-H=windowsgui'`）amd64 与 arm64 均通过。
  - 导出并目检 `setup-install-dark-zh.png`、`setup-install-light-zh.png`、`settings-dark.png`（可见常规页「开机自动启动」「静默启动」开关）、`workbench-1-zh-dark-1200x840.png`（`LITE_WSL_PREVIEW_DIR` + `TestExportPreviews|TestExportSetupPreviews|TestWorkbenchV2Previews`）：中文与英文无截断，开关与按钮右对齐。
- 未验证：真实 Windows 上的注册表 Run 写入/删除、`--minimized` 隐藏启动与托盘常驻、安装目录卸载快捷方式双击进入卸载向导、真实 Acrylic 观感（本轮仅有 headless 预览与像素断言）；`tools/ci installer/collect` 未在本地执行（由 GitHub Actions Release workflow 构建发布产物）。

### v0.4.13 四维性能优化与自研 Arc 安装/卸载向导

- 改动：新增纯 Go `internal/setup` 安装/卸载引擎（Win32 `CreateToolhelp32Snapshot` 单遍进程检测排除自身 PID、原子写入、全量清理 `.mygo-files`/`README.md` 与旧版文件、注册表、COM `IShellLinkW` 快捷方式、临时目录 `--uninstall-worker`）；新增 `internal/app/view_setup.go`、`internal/i18n/setup.go` 与 `setup_entry.go`；`installer/lite-wsl.nsi` 切换为极薄无界面自解压壳（`SilentInstall silent`、`/SOLID lzma` + `DictSize 8`）；构建脚本启用 `-gcflags=all=-l`；新增 `internal/platform/memory_*.go` 托盘隐藏延迟工作集裁剪、窗口隐藏停采样、`viewResourceMonitor` 响应式就地刷新、动效 `Transition` 复用、SVG 懒解析、64×64 标题栏图标解码与类型化 `ApplySnapshot` 零分配比对。版本号同步至 `0.4.13`。
- 执行：`gofmt -l .` 无输出；`go vet ./...`、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .`、`go test ./... -count=1`（全部 12 包，含 `internal/setup`、`setup_ui_test.go`、`memory_opt_test.go`、`version_test.go`）与 10 个核心包 `-race` 全部通过；Windows amd64/ARM64 官方 CLI 构建成功（15.48 / 13.74 MiB）；NSIS 3.13 编译通过（4.54 MiB）；导出并目检 `setup-install-{dark,light}-zh.png`、`setup-uninstall-dark-zh.png`、`setup-install-dark-en.png` 与 `workbench-10-zh-dark-1200x840.png`；Windows 隔离沙箱实测薄壳解压 671.5–683.3 ms、NTFS 拷贝 39.6–49.1 ms、删除 11.7–51.6 ms；Windows `--demo` 实测隐藏 5 秒后 Total `WorkingSet` 1.27 MiB、任务管理器 `WorkingSetPrivate` 0.51 MiB（恢复显示 3.2 ms），`measure-demo.ps1` `toggle` 峰值 64.16–64.42 MiB（0.00% CPU）。
- 未验证：真实 Windows 交互式点击覆盖安装至 `D:\LiteWsl` 与真实注册表/桌面快捷方式写入和卸载自删流程；Inno Setup 安装包；ARM64 未实机运行；签名发布包与更新清单由 GitHub Actions Release workflow 生成。

### v0.4.12 移除改名兼容层

- 改动：删除 `cmd/legacy-launcher`；`scripts/build-release-windows.ps1` 恢复标准单次 MyGo CLI 构建与统一打包，不再注入或过滤过渡 `lite-wsl.exe`；`main.go` / `main_test.go` 移除旧名转发逻辑与 `TestLegacyForwardTarget`；版本号改为 `0.4.12`，同步 README / CHANGELOG / 发行说明。
- 执行：`gofmt -l .` 无输出；`git diff --check`、`go vet ./...`、`go test ./... -count=1`、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .` 通过；Windows amd64/ARM64 官方 CLI 构建成功；NSIS 3.13 试编译 `0.4.12` 安装脚本通过；PowerShell 发布脚本语法解析通过。
- 未验证：真实 Windows 覆盖安装/卸载；Inno Setup 安装包；ARM64 未实机运行；签名发布包与更新清单由 GitHub Actions Release workflow 生成。

### v0.4.10 修复改名引起的自动更新循环

- 现象：0.4.8 通过 MyGo 官方更新到 0.4.9 时，更新器保留正在运行的 `lite-wsl.exe` 旧名，重启仍进入 0.4.8 并反复提示更新；`D:\LiteWsl` 可能残留 `.mygo-previous` 或缺失部分文件。
- 改动：`main.go` 增加旧名启动转发（`legacyForwardTarget` / `forwardLegacyExecutable`）：以 `lite-wsl.exe` 启动且同目录存在 `LiteWsl.exe` 时启动 `LiteWsl.exe` 并退出；`scripts/build-release-windows.ps1` 在 `0.4.10` 的签名更新归档中通过临时 `resources/lite-wsl.exe` 注入与 `LiteWsl.exe` 同版本的过渡副本，便携包与 NSIS 暂存阶段过滤该副本及 `.mygo-files` 条目；新增 `TestLegacyForwardTarget`。
- 执行：`gofmt -l .` 无输出；`go vet ./...`、`go test ./... -count=1`、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .` 通过；本地构建确认 `resources/lite-wsl.exe` 会进入 `.mygo-files`；Windows amd64/ARM64 官方 CLI 构建成功；NSIS 3.13 试编译通过；PowerShell 发布脚本语法解析通过。
- 未验证：真实 Windows 上 0.4.8→0.4.10 自动更新、0.4.9→0.4.10 更新、NSIS 覆盖安装/卸载；Inno Setup 安装包；ARM64 未实机运行；签名发布包与更新清单由 GitHub Actions Release workflow 生成。

### v0.4.9 进程名与 Windows 可执行文件资源统一

- 改动：`mygo.json` 的 `name` 改为 `LiteWsl`，`windows.icon` 指向 `assets/LiteWsl.ico`（原 `lite-wsl.ico`）；删除过期 `rsrc_windows_amd64.syso` / `rsrc_windows_arm64.syso`，让 MyGo CLI 生成图标、清单与版本信息；NSIS 安装包使用 `LiteWsl.exe` / `LiteWsl.ico` / `LiteWslUninstall.exe` 并在覆盖安装时删除 `lite-wsl.exe` / `lite-wsl.ico` / `Uninstall.exe`，`.onInit` 同时检查新旧进程；Inno 脚本同步新文件名并清理旧文件；构建/打包脚本与 `capture-live-window.ps1` 同步更新。新增 `TestWindowsArtifactNamesStayConsistent`。
- 执行：`gofmt -l .` 无输出；`git diff --check`、`go vet ./...`、`go test ./... -count=1`、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .` 通过；`LITE_WSL_OUT_DIR=/tmp/lite-wsl-049-check ./scripts/build-windows.sh` 生成 `Built LiteWsl 0.4.9` 与 `LiteWsl.exe` / `LiteWsl.ico`（`.mygo-files` 名称正确）；ARM64 官方 CLI 构建通过并生成 `LiteWsl.exe` / `LiteWsl.ico`；NSIS 3.13 在 `/tmp/lite-wsl-nsis-049` 试编译 `LiteWSL-Setup-0.4.9.exe` 通过；检查 exe 内版本资源包含 `LiteWsl.exe`、`Lite WSL` 与 `0.4.9`。
- 未验证：真实 Windows 上覆盖安装/卸载与旧版 `lite-wsl.exe` 清理、`D:\LiteWsl` 既有安装升级；Inno Setup 安装包（本机未安装 ISCC 试编译）；ARM64 未实机运行；签名发布包与更新清单由 GitHub Actions Release workflow 生成。

### 移除终端系第三方主题

- 改动：项目定位为 WSL 管理器而非终端软件，外观设置只保留模式（跟随系统/浅色/深色，即 Arc Light/Arc Dark）+ 强调色 + 界面字体；删除 6 套经典主题（`themes_gen.go`、`docs/classic-themes.json`、`internal/theme/gen`）与 10 套额外主题（含 Opaque Glass 两套）及 `Theme.Opaque/Border` 字段与对应玻璃/边框分支；未知或旧主题 ID 由 `theme.Normalize` 回退 Arc Dark，不让设置文件失效。
- 测试：重写 `internal/theme` 测试（模式校验、旧主题回退、解析与强调色）；更新 `theme_test.go`（默认/跟随系统/持久化/对比度 `TestThemeContrast`/外观模式与窄窗）、`glass_regression_test.go`、`customization_test.go`、`theme_preview_test.go`、`visual_test.go`、`workbench_test.go`、`tern_test.go` 与预览场景，移除 `TestOpaqueGlassThemesStayOpaqueOnAllPages`。
- 执行：`gofmt -l .` 无输出；`go vet ./...`、`go test ./... -count=1`、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .`、Windows amd64 交叉编译通过；导出并目检外观设置页（仅模式/强调色/字体）。
- 未验证：真实 Windows 窗口中的外观页渲染与旧 `settings.json` 升级（headless 已断言回退 Arc Dark）。

### 更新状态内联到版本检查行

- 改动：把检查中、已是最新、下载进度（阶段文字 + 百分比 + `ProgressBar`，总长度未知时不确定动画）、等待/就绪/安装中状态从版本检查行下方移到该行中部空位，与「检查更新」按钮同排显示，避免在常规页向下滚动才能看到进度与「已是最新」提示；下方保留「发现新版本」操作行与错误 notice；进度/阶段仍由绑定信号实时刷新。
- 文案：英文 `update.downloading`/`downloadingBytes` 缩短为 `Downloading…`，避免窄列截断；`Tooltip` 绑定阶段信号显示完整文本。
- 回归：`TestUpdateSettingsShowsCheckingAndUpToDateStatus` 增加断言「已是最新」小字与「检查更新」按钮同排且不越过按钮；`TestUpdateDownloadShowsProgressAndSignalsRefresh` 增加进度条内联在版本检查行且位于按钮左侧的断言；导出 `settings-update-downloading-{light,dark}`，并以临时 headless 渲染导出检查中与已是最新状态预览目检。
- 执行：`gofmt -l .` 无输出；`go vet ./...`、`go test ./... -count=1`、`mygo vet`、Windows amd64 交叉编译通过。
- 去重：下载/等待/就绪阶段不再在下方重复「发现新版本 x」行；刚发现更新（未下载）时该提示只在版本检查行内显示一次，下方仅保留右对齐操作按钮（打开发行页 / 下载并安装 / 重启并更新）；`TestUpdateDownloadShowsProgressAndSignalsRefresh` 增加文本节点计数断言（下载/就绪阶段 0 次、刚发现更新时 1 次），并目检 `settings-update-downloading-light.png`。
- 未验证：真实 Windows 窗口下滚动与下载回调观感（headless 验证）。

### .wslconfig 结构化表单开关与设置页一致

- 改动：`internal/app/config_fields.go` 的 `configGlobalBool` 与 `configBool` 从 `ui.Switch(sig, label)` 改为 `ui.Switch(sig, "").Label(label)`，不再渲染与行标题重复的可见文字，轨道统一贴右对齐（与设置页 `ternSwitch` 一致）；`label` 仍作为无障碍名称保留。
- 回归：新增 `TestWSLConfigSwitchesMatchSettingsStyle`（1220×1800 让整页结构化表单进入布局）：断言配置表单所有开关宽度 ≤44（仅轨道）、右缘一致且与「网络模式」下拉右缘对齐；临时 headless 渲染目检网络/系统与虚拟化各组开关与下拉对齐。
- 执行：`gofmt -l .` 无输出；`go vet ./...`、`go test ./... -count=1`、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .`、Windows amd64 交叉编译通过。
- 未验证：真实 Windows 窗口下的配置表单渲染（headless 已验证）。

### 浅色主题侧栏玻璃提亮

- 现象：浅色主题下系统材质底层偏暗时，壳层玻璃（Light 0.36）透出较多暗色，侧栏/顶栏合成后显中灰（截图约 `#B7C1CE`）。
- 改动：`shellChrome` 浅色玻璃基色向白混合 30% 并提高不透明度至 0.68（Dark 保持 0.22），工作区/设置/模态不变；以模拟材质底 `#A2ACBA` 合成验证侧栏由约 `#B4B8BC` 提亮到 `#D1D9E2`、工作区保持白色。
- 回归：`TestArcThemesLayerGlassAndDistinctShells` 增加浅色壳层 alpha ≥150 断言（避免过透显灰）；同步更新 `AGENTS.md`、`docs/ARC-DESIGN-SYSTEM.md` 玻璃层级数值（壳层 Dark 0.22 / Light 0.68）。
- 执行：`gofmt -l .` 无输出；`go vet ./...`、`go test ./... -count=1`、`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .`、Windows amd64 交叉编译通过；临时 headless 合成预览目检浅色侧栏。
- 未验证：真实 Windows 11 Acrylic 下的浅色侧栏观感（需真机）。

### 透明玻璃与主题色强度调校

- 设计调整：透明玻璃为核心、主题与强调色只作点缀。`sidebarBase` 强调色混合由 24%/14% 降为 8%/5%；有材质时壳层透明度 Dark 0.30 / Light 0.45 → 0.22/0.36，工作区 0.68/0.80 → 0.58/0.74（强调色混合 6%/4% → 3%/2%，与壳层合成约 0.67/0.83）；设置页 0.88/0.93 → 0.80/0.88（2%）；模态 0.90/0.94 → 0.86/0.90；模态侧栏/悬停侧栏 0.92/0.95 → 0.86/0.91；设置页左栏叠层 0.35/0.45 → 0.22/0.30、嵌入 0.42/0.52 → 0.30/0.38。无材质与 Opaque 主题仍回退不透明主题色。
- 同步更新 `AGENTS.md` 与 `docs/ARC-DESIGN-SYSTEM.md` 的玻璃层级数值与「透明玻璃为核心、强调色用于前景点缀」说明（Token 对比度由 `shellBaseFor` 自动重算并通过 `TestClassicThemeContrast`）。
- 阈值调整：`TestAllPagesKeepGlassWithVibrancy` 最小合成 alpha 下限 170 → 160；`TestArcThemesLayerGlassAndDistinctShells` 单层工作区 alpha 下限 0.65 → 0.55（叠层设置/模态仍要求更高不透明度且 ≥0.85）。
- 执行：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./... -count=1` 通过；`go test -race ./internal/wsl ./internal/app ./internal/backups ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n` 通过；`go vet`（MyGo CLI）通过；Windows amd64 交叉编译通过；以 `Tester.SetVibrancy(true)` 导出深/浅主题真实 alpha 页面并叠到模拟彩色桌面背景目检：壳层与工作区明显透出背景且呈中性玻璃、强调色仅出现在按钮/高亮/状态等前景。
- 未验证：真实 Windows 11 Acrylic 下的模糊与可读性（需真机），ARM64 仅交叉编译检查。

### v0.4.3 常规设置页平铺

- 改动：常规页去掉「运行偏好 / 软件更新」分组标题与多卡片，语言、偏好、升级 WSL 与软件更新全部平铺在同一卡片内；保存逻辑不变（设置仍由底部「还原 / 保存设置」提交，`.wslconfig` 保持手动保存）；左侧分类导航保持不变。
- 回归：`TestSettingsSwitchesAlignRightWithoutDuplicateLabels` 更新为断言常规页不出现分组标题且设置项顺序正确（语言 → 关闭到托盘 → 升级 WSL → 自动检查 → 检查更新），开关宽度与右对齐断言保留。
- 执行：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./... -count=1` 通过；`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .` 无发现；Windows amd64 交叉编译（`CGO_ENABLED=0 -tags mygo_nowebview -ldflags '-H=windowsgui'`）通过；`LITE_WSL_PREVIEW_DIR=$PWD/dist/previews go test ./internal/app -run TestUpdateAndBackupPreviews -count=1` 重新导出并目检 `settings-general-{light,dark}`。
- 未验证：真实 Windows 安装升级与重启交接、真实 GitHub 在线更新；签名发布包由 GitHub Actions Release workflow 生成。

### v0.4.2 设置页布局与更新下载进度

- 改动：升级 WSL 并入运行偏好卡片；开关使用无可见标签的轨道并通过 `Label` 保留无障碍名；设置描述文案收敛为一句话；更新下载阶段新增状态卡与 `ui.ProgressBar`，进度/阶段由 `updateProgress`/`updateStage` 信号驱动，下载回调不再重建整页。
- 回归：`TestSettingsSwitchesAlignRightWithoutDuplicateLabels`（开关宽度 ≤44、开关与按钮右缘对齐、升级 WSL 位于运行偏好与软件更新之间）与 `TestUpdateDownloadShowsProgressAndSignalsRefresh`（25% 初始、信号更新到 50% 不重建整页、未知总长度隐藏百分比但保留不确定进度条、就绪阶段显示说明与重启按钮且无进度条）通过。
- 执行：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./... -count=1` 通过；`go test -race ./internal/wsl ./internal/app ./internal/backups ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n` 通过；Windows amd64 交叉编译（`CGO_ENABLED=0 -tags mygo_nowebview -ldflags '-H=windowsgui'`）通过；`LITE_WSL_PREVIEW_DIR=$PWD/dist/previews go test ./internal/app -run TestUpdateAndBackupPreviews -count=1` 导出 `settings-general-{light,dark}` 与 `settings-update-downloading-{light,dark}` 并目检。
- 未验证：真实 Windows 安装升级与重启交接、真实 GitHub 在线更新与真实下载回调进度表现；签名发布包由 GitHub Actions Release workflow 生成。

### v0.4.1 保留式视图刷新与选中态修复

- 修复并补回归：侧栏选中胶囊（关闭 `ui.List` 内建选中底色 + `ListRow.Selected()` 绑定）、侧栏行工具提示位置、壳层 `Text2`/`Text3` 对比度（`TestClassicThemeContrast` 增加壳层断言）、侧栏行状态/默认标记刷新（`TestDirectoryRowStateAndDefaultRefresh`）、详情工作区全局配置保存条与模板预览（`TestDetailGlobalConfigStickyBarAndTemplateRefresh`）、`.wslconfig` 直接编辑器输入刷新（`TestWSLConfigEditorRefreshesOnTyping`）、动作编辑校验提示（`TestActionEditorShowsValidationError`）、确认框替换跟随（`TestConfirmReplacedWhileOpenRefreshesDialog`）。每项均在旧实现上确认失败后修复通过。
- 执行：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./... -count=1` 全部通过；`go test -race ./internal/wsl ./internal/app ./internal/backups ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n` 通过；Windows amd64 交叉编译（`CGO_ENABLED=0 -tags mygo_nowebview -ldflags '-H=windowsgui'`）通过；`LITE_WSL_PREVIEW_DIR=$PWD/dist/previews go test ./internal/app -run 'TestExportPreviews|TestWorkbenchV2Previews' -count=1` 与 gallery 导出成功，并目检深/浅主题侧栏与详情配置页 PNG。
- 候选：未执行本地打包与静默安装；签名发布包与更新清单由 GitHub Actions Release workflow 使用 `MYGO_UPDATER_PRIVATE_KEY` 生成。

### MyGo v1.0.0-beta.14 界面引擎升级验证

- 依赖与 CLI：`go get github.com/egoist/mygo@v1.0.0-beta.14` 后固定 `v1.0.0-beta.14`；`scripts/build-windows.sh`、`scripts/build-release-windows.ps1` 同步固定同一版本；`internal/app/mygo_version_test.go` 守护 `go.mod`、脚本与文档版本一致及第三方声明完整。
- 迁移：执行官方 `go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 migrate-ui -write .` 完成机械 API 迁移；手工将视图改为挂载一次、revision/窗口 signal 触发局部 `Dynamic`、`style` 属性与原生 `Hover/Pressed/Focused` 状态；弹窗与主壳分离以保留触发控件焦点与 `Esc` 逐层关闭。补充回归：`TestCommandPaletteStartsOnSelectionAndPointerDoesNotSnapBack`、`TestConfirmationBlocksBackgroundAndRestoresFocus`、`TestPressScaleHonorsReducedMotion`、`TestEveryDialogUsesGlassMaterial`、`TestResourceSamplingScopeFollowsVisiblePage`、`TestCancelTaskFromUI`。
- 静态与测试：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./...` 全部通过；`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .` 无发现；`go test -race ./internal/wsl ./internal/app ./internal/backups ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n` 通过（`internal/app` 约 83s）。
- 交叉编译：Windows amd64 与 ARM64 均以 `CGO_ENABLED=0`、`-tags mygo_nowebview`、`-ldflags '-H=windowsgui'` 构建通过；另以 `-tags 'mygo_nowebview frame_probe'` 构建帧探针 exe 通过。
- v0.4.0 候选：`LITE_WSL_OUT_DIR="$PWD/dist/candidate" ./scripts/build-windows.sh` 构建成功并输出 `Built lite-wsl 0.4.0`（`dist/candidate/lite-wsl.exe`）；本地未设置签名私钥，CLI 按预期跳过签名更新归档，签名构建留给 GitHub Actions Secret。
- 预览：`LITE_WSL_PREVIEW_DIR=/tmp/lite-wsl-previews go test ./internal/app -run 'TestExportPreviews|TestWorkbenchV2Previews' -count=1` 导出 73 张；`LITE_WSL_GALLERY_DIR=/tmp/lite-wsl-gallery go test ./internal/app -run TestGalleryAtDeviceScales -count=1` 导出 70 张。已目检 One Dark Pro 主页、设置页、800×600 窄窗、命令栏、注销确认弹窗的预览：Arc 层级、文字截断、按钮/输入框、模态玻璃与居中布局正常。
- 未验证：本轮仅 Linux/WSL headless 渲染与交叉编译，未在真实 Windows 上启动 beta.14 窗口，因此托盘、通知、原生毛玻璃、真实 UIA、多 DPI 与 Windows 安装器/更新替换仍未实机验收；MyGo 1.0 需要 `signature2` 的签名更新清单，本轮未生成新的签名发布包或在线更新。


### 更新卡片与自动安装补充

- 更新设置卡片只渲染 Release 说明的单行摘要；`TestUpdateCardKeepsActionsVisibleWithLongReleaseNotes` 以超长 Markdown 在 960×640 与 1220×800 验证“下载并校验”按钮可见、位于窗口内且可点击；完整说明通过发行页打开。
- 自动更新新增 `autoInstallUpdates` 偏好（旧设置缺省为关闭）；`TestAutoUpdaterAutomaticChainDownloadsSilentlyAndSetsQuit`、`TestAutoUpdaterAutomaticInstallWaitsForRunningTasksThenResumes`、`TestAutoUpdaterEnablingAutomaticInstallOnFoundUpdateStartsChain` 与 `TestInstallAutomaticRunsSilentAndRelaunches` 覆盖自动下载、二次哈希校验、静默 `/S` 参数、退出等待、重启已安装程序、任务忙碌等待与 `ResumeAuto` 恢复。
- `main.go` 在任务完成刷新通道调用 `AutoUpdater.ResumeAuto`，通过 `Dispatch` 回到 UI 线程再提交安装状态。
- 已重新导出并目检 `dist/review-previews-fix/settings-update-{light,dark}.png`：自动检查、自动安装、版本检查、更新摘要及操作按钮在浅深主题下均清晰可见。
- 仍未验证：Windows 真机 `/S` 静默安装、重启后的进程与自动更新失败弹窗；仅验证生成的 PowerShell 脚本内容与 headless 状态机。
- 下载可靠性补充：`TestDownloadRetriesInterruptedTransferAndReportsRealProgress`、`TestDownloadStopsAfterThreeInterruptedAttempts`、`TestChecksumMismatchIsNotRetried` 验证中断后 3 次重试、真实已接收字节回调、重试耗尽错误与校验不匹配只下载一次并清理暂存目录；更新下载固定 HTTP/1.1，设置 20 秒响应头、10 秒 TLS 握手与 45 秒无数据停滞超时，元数据检查限制 30 秒。
- Windows 真机复现背景：用户点击下载后曾收到 `unexpected EOF`（代理链路中断），无字节进度且安装按钮提示不清。发布前使用 Windows 上的 Go 客户端验证 `v0.2.3` 检查与两次重复下载均成功（约 1–5 秒，SHA-256 一致）；该证据不等于静默安装/重启已验收。

### v0.3.0 内存与定制功能验证

- 内存：`main.go` 设置 `debug.SetGCPercent(50)`、`debug.SetMemoryLimit(64 << 20)`，隐藏窗口时 `debug.FreeOSMemory()`；资源历史清理已删除发行版并减少 `Prev` 进程切片复制，`sparklineChart` 不再每帧复制点数组。
- Windows demo 采样（同一候选 exe，暖启动稳态）：基线见 `dist/perf/v028-baseline*.json`，调优候选采样见 `dist/perf/memory-test2.json`；`runtime.ReadMemStats` 诊断显示 Go `HeapAlloc≈3.9 MB / HeapSys≈12 MB / Sys≈18 MB`，说明 80 MB+ 私有大头来自 MyGo 原生渲染与系统图形缓冲，不能通过 Go GC 完全消除。改动后实测 Go 堆受控、隐藏后归还，整体 working set 基线受字体/系统缓存冷热影响约 20 MB，结论按暖采样对比。
- 功能单测：`internal/theme` 新增 10 套主题查找/校验/强调色工具；`internal/settings` 覆盖 `accentColor`/`fontFamily` 校验、持久化与非法旧值回退；`internal/app` 覆盖自定义强调色/字体生效与重置、不透明玻璃在 `SetVibrancy(true)` 下仍为实色、外观页新控件与主题卡、`wsl --update` 后台任务提交与 fake runner 参数、资源历史清理。
- 预览：已导出并目检 `dist/v03-preview/appearance-v03-{dark,light}.png`、`opaque-glass-home-{dark,light}.png`、`wsl-update-v03-{dark,light}.png`。
- 未实机验证：真实 Windows `wsl --update` 的 UAC/Store 更新流程、自定义系统字体在 DirectWrite 下的实际字形效果、ARM64 与自动更新静默重启交接。

## v0.2.8 更新检查状态反馈补充

- `TestAutoUpdaterManualCheckReportsUpToDateAndSilentCheckStaysQuiet`：手动检查版本相等时设置 `Checked/UpToDate` 且无错误；启动静默检查最新版不显示提示。
- `TestUpdateSettingsShowsCheckingAndUpToDateStatus`：检查中按钮禁用并显示“正在检查更新…”，完成后显示“已是最新版本（当前版本）”。

## v0.2.7 资源监控与发行版配置优化

- `TestResourceHistoryComputesCoreAndProcessUsage`：相邻采样计算逐核心占用（clamp 0–100%）、进程 CPU（单核口径可超 100%）、进程 RSS 占比与新建进程基线；`TestParseResourcesExtendedCoreUptimeAndProcesses` 覆盖 `/proc` 新分区解析。
- `TestCPUAndMemoryModalsShowProcessesAndTaskManager`：点击 CPU/内存卡片打开弹窗，核对负载、进程名/CPU%、RSS/占比、核心数、运行时间、任务管理器启动与 Esc 关闭；`TestStoppedResourceMonitorShowsBannerMutedCardsAndDoesNotAutoStart` 核对停止态横幅、弱化卡片、弹窗提醒、不自动启动且按钮可启动。
- `TestDistroConfigAutoLoadsForRunningOnly`：运行中切换发行版配置页自动读取；切换停止态不读取、不启动，点击读取仍需确认。
- 真实只读 `/proc` 临时验证（已移除测试文件）：`resourceQuery` 本机执行 31 ms，输出 4520 字节，解析 12 核心、41 进程、uptime 与 RSS。
- 已导出并目检 `dist/resource-preview-v1/resource-{overview,cpu,memory,stopped,config-distro}-{dark,light}.png`：弹窗、核心条、进程表、停止态横幅与配置分段样式在浅深主题可读。
- v0.2.7 发布前重新执行 `gofmt -l .`、`go vet ./...`、`go test ./...`、相关包 `-race` 与 Windows amd64/ARM64 交叉编译；本地用 NSIS 3.13 生成安装包与便携包，未在 Windows 真机执行任务管理器启动与 2 秒采样观察。

## v0.2.6 发布验证

- 更新卡片完全移除详情（`TestUpdateCardKeepsActionsVisibleWithLongReleaseNotes` 断言长 Markdown 不显示，按钮在 960×640 / 1220×800 仍可见可点）。
- 设置底部对齐回归 `TestSettingsBottomFootersShareBaseline` 比较左右页脚中心点差值 ≤1 DIP；预览中左页脚文本为 `v0.2.6 · settings.json`。
- 版本检查改为普通 Releases 页面跳转 + `SHA256SUMS.txt` + 安装包头长度，不访问 GitHub API；`client_test.go` 使用 302 跳转仿真覆盖稳定标签、重试、不可重试校验错误与下载进度，实测对公网 `v0.2.5` 检查与下载成功（3.8 秒）。
- 发布前执行完整测试、race 与双架构交叉编译；未在真机执行 Windows 静默安装/重启交接。

## v0.2.5 发布验证

- v0.2.4 发布后在线验证发现强制 HTTP/1.1 在本地代理链路下导致 GitHub API `EOF`；撤回该改动，恢复默认 HTTP/2，保留 TLS/响应头/停滞超时，并给元数据读取增加 3 次网络重试（校验错误不重试）。
- 下载与元数据重试测试包含：中断传输 2 次后成功并报告真实字节、累计 3 次失败清理暂存包、SHA-256 不匹配只请求一次。
- 本版仍包含 v0.2.4 的更新卡片摘要、自动安装/静默重启选项和新安装默认目录 `D:\LiteWsl`；Windows 真机静默安装/重启交接未实机验收。

## v0.2.4 发布验证

- 修复更新卡片只显示摘要；新增自动下载、静默安装并重启选项（默认关闭，`ResumeAuto` 等待长任务完成）。
- 针对 `unexpected EOF` 增加下载重试与真实字节进度：最多 3 次尝试，SHA-256 不匹配不重试；HTTP/1.1、TLS 10 秒、响应头 20 秒、无数据停滞 45 秒与元数据检查 30 秒超时。
- 默认安装/构建目录改为 `D:\LiteWsl`（`installer/lite-wsl.nsi`、`installer/lite-wsl.iss`、`scripts/build-*.sh`、README），旧目录已注册用户升级时保持原安装位置。
- 本地打包验证见发布打包记录；未在 Windows 真机验证静默安装/重启交接。

## v0.2.3 发布打包

- 版本号同步到 `0.2.3`：`mygo.json`、`internal/app/updater.go`、`internal/i18n/visual.go`、`installer/lite-wsl.nsi`、`scripts/build-installer-nsis.sh`、`README.md`、`CHANGELOG.md` 与 `docs/releases/v0.2.3.md`。
- `gofmt -l .`、`go vet ./...`、`go test ./...`、相关包 `go test -race ...` 全部通过；Windows amd64 与 ARM64 均以 `CGO_ENABLED=0`、`-tags 'mygo_nowebview mygo_noinspector mygo_nodownload'`、`-ldflags '-H=windowsgui -s -w'`、`-trimpath` 交叉编译通过（`file` 确认 PE32+ GUI，x86-64 / ARM64）。
- 使用本机 NSIS 3.13 为两个架构生成安装包，生成 Windows x64/ARM64 便携 ZIP 与源码 ZIP；本地安装包未覆盖运行中的 `D:\YiXiMi\lite-wsl.exe`，未执行静默安装，也未在真实 Windows 上点击安装向导。
- 发布资产命名与 `internal/update` 选择规则一致：`LiteWSL-Setup-0.2.3.exe`、`LiteWSL-Setup-0.2.3-arm64.exe`、两个便携 ZIP、源码 ZIP 与 `SHA256SUMS.txt`；哈希在打包完成后写入清单。

## 自动化命令与结果

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go vet ./...` | 通过 |
| `go test ./...` | 全部通过（actions/app/config/i18n/settings/tasks/wsl） |
| `go test -race ./internal/wsl ./internal/app ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n` | 全部通过 |
| `./scripts/build-windows.sh` | 生成 `dist/candidate/lite-wsl.exe`，`file` 报告 `PE32+ executable ... (GUI), x86-64` |

### 搜索高亮、导入导出与自动更新补充

- `go test ./...`、`go vet ./...`、`gofmt -l .`：本次修改后执行通过（下文命令/结果为本次补充，不替代真实 Windows 验证）。
- `go test -race ./internal/update ./internal/app ./internal/settings -run 'TestStableRelease|TestRejectsPreviews|TestRedirect|TestInvalidPackage|TestInstall|TestAutoUpdater|TestBackupChoose|TestUpdateSettings|TestCommandPalette|TestDefaults|TestAutoCheck' -count=1`：通过。
- `LITE_WSL_PREVIEW_DIR="$PWD/dist/review-previews" go test ./internal/app -run 'TestUpdateAndBackupPreviews' -count=1`：导出并目检 `backup-export-{light,dark}.png`、`settings-update-{light,dark}.png`；标签、下拉目标与更新卡片在浅深主题下可读。
- 自动更新本地模拟覆盖：稳定标签与语义版本比较、架构对应安装包、发行摘要缺失时 `SHA256SUMS.txt`、尺寸/哈希不符拒绝并清理暂存目录、重定向主机白名单、路径穿越拒绝、安装前二次哈希复核、PowerShell 脚本不结束进程、UI 开关保存与入口。未执行：真实 GitHub API（本次请求返回 403）、真实下载、Windows PowerShell 交接与 NSIS 升级安装；自动更新采用公开 Release 摘要/校验和，不是独立密钥签名。
- 已知边界：自动更新只在 Windows 正式运行接线，`--demo` 不访问网络；Linux 测试通过只能证明逻辑与 headless 界面。

## 覆盖的关键行为

- 解码：UTF-16LE + BOM 中文、UTF-8 BOM、空输出。
- 解析：名称含空格、默认标记、本地化/过渡状态、在线列表。
- 列表合并：注册表 GUID/路径、`--running --quiet` 状态校正、空列表。
- 错误：权限、功能未启用、未安装、查询超时。
- 参数边界：换行/短横线开头名称拒绝、`--distribution-id` 能力回退、stdout/stderr 各 8 MiB 输出上限与截断标记。
- 生命周期确认：注销必须输入精确名称，取消不执行；全局关闭列出影响；停止/重启确认。
- 任务：互斥、阶段、失败详情、取消语义、完成清理。
- 配置：CRLF/注释/未知键往返、换行与键注入拒绝、损坏设置备份、`.wslconfig` 落盘前二次冲突校验、`wsl.conf` 以 root 写入、PID+时间戳目录锁与陈旧锁回收、结构化字段失焦提交与网络模式下拉。
- 动作：变量展开与 shell 引号、scope 匹配、JSON 往返、sudo 必须终端、重复 id 拒绝、删除确认、导出路径（`D:/`、UNC）校验、导入大小上限。
- UI（`ui.NewTester` + 模拟后端）：列表/搜索、中英切换、注销确认、关闭确认、任务失败展示、在线安装、设置持久化、`wsl.conf` 停止态确认、动作增删运行、忙碌退出确认、任务取消。
- 轮询：只为运行中发行版查询、不重入、停止后不再查询、错误说明经 Apply 暴露。
- 主题：6 套固定主题与 system/light/dark 解析、One Dark Pro 默认、非法 ID 回退、切换后立即持久化、system 跟随 tester 深浅、6 套文字/状态/主按钮对比度、设置页 6 张卡片与窄窗横向边界。
- 标题栏：`applicationTitleBarLayout` 覆盖原生按钮预留、更高的标题栏、Linux/headless 零占用和负值；`ui.Tester.SetTitleBar` 注入 `Right:138`，断言拖动区不进入原生按钮区、品牌只出现一次。
- 截图：`TestExportPreviews`/`TestExportPreviewsV3` 从真实 View 导出 34 张到 `dist/previews`，覆盖 6 套主题主页、浅色设置、全局配置下拉、800×600 窄窗、空态、危险确认与备份/安装/动作页面；`TestExportThemePreviews`/`TestWorkbenchV2Previews` 另导出各主题与窄窗组合。
- 托盘、系统主题通知、IDE 等桌面集成仍需 Windows 验证；历史视觉返工记录已随旧文档清理，相关 headless 测试仍在 `internal/app` 中。

## WebView2 排除证据

1. 构建使用 `-tags mygo_nowebview`。
2. `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go list -tags mygo_nowebview -f '{{.GoFiles}}' github.com/egoist/mygo/internal/windows` 的输出包含 `webview2_env_off.go`，不包含 `webview2_env.go`。
3. 该发布版本 `webview2_env_off.go` 将 `webViewBuilt` 定义为 `false`，并让页面相关环境启动返回 `errBuiltWithoutWebView`；`mygo.WebViewAvailable()` 返回 false。
4. 应用所有窗口均使用 `Content: ui.View(...)`，没有 `URL`/`Page` 窗口。

以上证明构建标签生效；除 Windows 运行外，未以二进制存在本身判定“无 WebView2”。

## Windows 运行验证

`--demo` 实例已在真实 Windows 桌面启动并截图；托盘交互、真实 WSL 启停/安装/导入导出**未在本环境完成人工验收**，需按 README 在 Windows 桌面手动执行。

### Windows GUI 尝试

- 使用 `dist/capture-print.ps1` 从 Windows 本地临时目录启动自有的 `--demo` 临时实例，等待 `MainWindowHandle` 后用 `PrintWindow` 截取窗口，最后按 PID 与启动时间结束自有进程。窗口与数据目录均使用临时路径。
- 结果：`dist/verification/final-one-dark-pro.png`，1200 × 840，One Dark Pro，标题栏品牌、原生最小化/最大化/关闭按钮、侧栏延伸与页面头部均可见且未重叠。该截图是真实 Windows 渲染，不是 headless 预览。
- 未点击真实主题卡片、未做 Alt-Tab/任务栏/托盘/显示缩放人工验收；这些仍属未验证项。

## 未验证/风险

- 真实 `wsl.exe` 仅做只读核对（`--version`、`-l -v`、注册表、VHDX 元数据、`--exec env`）；启动、停止、注销、安装、导入导出、配置写入未自动执行。自动化测试使用模拟执行器与临时目录。
- Windows 托盘图标、关闭到托盘、主题跟随、窗口缩放未人工观察；仅验证了默认主题的一次真实窗口截图。IDE 启动脚本在临时目录验证了含空格路径的 `wslpath` 转换，但未从应用实际拉起 IDE。
- 在线安装依赖 `--install -d ... --no-launch` 的版本行为；旧版 WSL 可能不支持 `--no-launch`。
- 自定义终端模板支持单/双引号包裹含空格路径；未用真实 `wt.exe` 模板做端到端启动。
- 授权冲突尚未解决（GPL-3.0 vs BUSL-1.1）。

## v0.2.0：镜像源安装与缩放专项

本节只记录本轮实际执行过的验证。未执行的项目写进“仍未验证”，不以单元测试或模拟后端代替真实系统写入。

### 自动化命令

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go vet ./...` | 通过 |
| `go test ./... -timeout 200s` | 全部通过（新增 `internal/mirror`） |
| `go test -race ./internal/app ./internal/i18n ./internal/mirror ./internal/tasks -timeout 300s` | 通过，`internal/app` 97.6s |
| `go test ./internal/app -bench 'WorkbenchFrame|MirrorProgressFrame'` | 见下表 |

单帧内容成本（1220×800，软件布局 + 绘制，基准预算 16.7 ms）：

| 平台 | 主页工作台 | 镜像下载态 |
| --- | --- | --- |
| Linux/WSL（i5-12600KF） | 0.51 ms/op | 0.73 ms/op |
| Windows amd64 | 0.76 ms/op | 0.64 ms/op |

该数字不含原生毛玻璃合成与 GPU 呈现，不能当作最终帧率。

### 镜像引擎与应用接线

`internal/mirror` 覆盖：并发探测部分失败、`Range` 取样上限、按吞吐与延迟排序、重定向后回退、SHA-256 不匹配回退、未知总长度不伪造百分比、取消清理临时文件、导入失败不换源重试、取消导入保留归档、配置持久化与字段校验。

`internal/app` 覆盖：真实字节进度写入任务活动、镜像安装走 `backend.Import` 而非官方目录安装、完成后删除临时归档、同名目标在官方安装/镜像安装/tar 导入之间共用创建锁、目标占用时在触网前失败、镜像配置保存不影响常规设置草稿、源开关只改草稿需显式保存、镜像页在未知总长度时只显示字节、最小窗口 `测速并安装` 可达、设置页版本号与 `mygo.json`/NSIS 脚本一致。

### 真实网络（只读，未注册发行版）

`LITE_WSL_LIVE_MIRRORS=1` 与 `LITE_WSL_LIVE_DOWNLOAD=1` 为显式开关，默认跳过，不在常规测试中访问公网。

2026-12-12 直连实测：

| 源 | Linux/WSL | Windows |
| --- | --- | --- |
| USTC | 617 ms · 1.97 MiB/s | 241 ms · 2.03 MiB/s |
| SJTUG | 789 ms · 1.43 MiB/s | 493 ms · 1.49 MiB/s |
| Ubuntu 官方 | 1.92 s · 0.17 MiB/s | 5 s 超时（探测上限） |
| TUNA | HTTP 403 | HTTP 403 |

- USTC 全量下载 356,739,129 字节，耗时 44.5 秒，落盘前后 SHA-256 均为 `8251e27ffff381a4af5f41dcb94d867de3e0d9774a9241908ab34555d99315ea`，与固定值一致。
- 测试在导入回调中完成哈希与字节校验后返回，`Install` 随即清理临时目录，未调用 `wsl --import`、未创建发行版。
- 记录文件：`dist/mirror-live-linux.json`、`dist/mirror-live-windows.json`、`dist/live-download.log`。

### 渲染、缩放与动效

- `LITE_WSL_GALLERY_DIR` 由 `TestGalleryAtDeviceScales` 导出 130 张实际 `App.View` 渲染：Tern Dark/Light × 中/英 × 1×/1.25×/1.5×/2× × 常规/减弱动效，覆盖主页、镜像空闲、测速结果（推荐源、延迟/吞吐、超时与 403 原文）、未知总长度、下载中、回退记录、导入中、完成、失败、任务活动、设置、镜像源设置与 760 宽窄窗。
- 真实 Windows 窗口截图 `dist/win-home-100.png`：`--demo` + 独立临时数据目录启动，`PrintWindow` 截取，100% 缩放（`GetDeviceCaps(LOGPIXELSX)=96`），标题栏、目录、工作区与状态栏无重叠。
- `TestHairlinesSurviveFractionalScaling` 在 1×/1.25×/1.5×/2× 下断言面板 1 DIP 边框仍有可见像素，避免分数缩放取整后边框消失。
- `TestPressScaleHonorsReducedMotion` 断言 `ReduceMotion` 开启时不出现 0.97 按压缩放、关闭时正常缩放并回弹；`TestMeterReducedMotionJumpsToMeasuredValue` 断言减弱动效下进度条直接跳到实测值；`TestHoverEntersImmediatelyAndLeavesWithFade` 断言悬停移入 0 ms、移出为渐隐而不是跳变。

### 真实 Windows 端到端安装（发布后补测）

在授权下用 `dist/mirrorverify`（临时程序，走同一 `mirror.Install` + `wsl.Client.Import`）对真实 WSL 执行一次完整镜像安装：

| 项 | 结果 |
| --- | --- |
| 下载 | 356,739,129 字节，SHA-256 与固定值一致后才进入导入 |
| 导入 | `wsl --import` 用时 11.8 秒，注册为 WSL 2 |
| 发行版内容 | `wsl -d … --exec sh -c 'cat /etc/os-release'` 返回 `Ubuntu 24.04 LTS` |
| 磁盘 | `ext4.vhdx` 1,321,205,760 字节 |
| 清理 | `wsl --unregister` 后发行版列表只剩用户原有的 `archlinux`，测试目录已删除 |

原始输出：`dist/mirror-verify.log`。仍未覆盖：导入过程中取消、导入失败重试路径（只有模拟后端与单元测试证据）。

### 帧节奏（真实窗口）

`-tags frame_probe` 构建（`content_probe.go` + `frame_probe.go`，默认构建不包含）在真实窗口连续请求 300 帧并记录帧间隔，三次运行：

| 运行 | p50 帧间隔 | p95 帧间隔 | 平均 |
| --- | --- | --- | --- |
| 1 | 18.00 ms | 20.79 ms | 52.2 fps |
| 2 | 18.22 ms | 21.76 ms | 51.0 fps |
| 3 | 19.23 ms | 22.73 ms | 约 51 fps |

首帧含窗口初始化（263–483 ms）已排除在 p50/p95 之外。原始输出：`dist/frame-probe-foreground.json`。

同一台机器的 Windows「动画效果 / client area animation」为关闭（`SPI_GETCLIENTAREAANIMATION = 0`，探针 `reduce_motion: true`），所以实际运行走的是减弱动效路径；这也意味着该机器上不会看到过渡动画，是系统设置而非应用缺陷。

### 真实窗口的无障碍与毛玻璃

- 用 UI Automation 枚举真实窗口，得到 70 个元素，按钮暴露 `InvokePattern`、列表项暴露 `ScrollItemPattern`、搜索框暴露 `Value/TextPattern`；`设置`、`刷新`、`终端 archlinux` 等名称可被读屏获取。
- 通过 UIA `Invoke` 命中「设置」按钮打开设置面板并 `PrintWindow` 截图（`dist/win-settings-modal-100.png`）：设置分类、语言切换、开关、底部 `版本 0.2.0 · settings.json` 均在真实 DirectWrite 渲染下正常，模态外内容可见被压暗的玻璃层。
- 未能从截图判断：焦点环顺序、屏幕阅读器朗读顺序、真实 GPU 合成下的模糊半径观感。

### 覆盖安装与真实数据启动

- 结束正在运行的 v0.1.0（PID 12276）后，用 `LiteWSL-Setup-0.2.0.exe /S /D=D:\YiXiMi` 覆盖安装，退出码 0。
- 安装后的 `D:\YiXiMi\lite-wsl.exe` 与候选构建 SHA-256 完全一致（`f535fa3f…325b`）。
- 以默认数据目录启动真实应用并截图（`dist/win-installed-realdata.png`）：识别到用户真实发行版 `archlinux`、WSL 3.0.5.0，内存 1.6 GiB、磁盘 19G/1007G、负载 0.54 均来自真实采样。

### 仍未验证

- 本机单显示器 96 DPI，无法做物理 125%/150% 切换与跨显示器拖拽。已确认的事实：MyGo 以 `SetProcessDpiAwarenessContext(PER_MONITOR_AWARE_V2)` 运行（`mygo/internal/windows/app.go:153`），布局按 DIP 计算；渲染在 1.25×/1.5×/2× 下已用真实 `App.View` 导出并断言发丝线不消失。`WM_DPICHANGED` 处理属 MyGo `internal/windows/window.go:609`，本仓库未修改该路径。
- 托盘交互、窗口快捷键（Alt-Tab/贴靠）的人工观感未验收。
- 模糊除截图观感外没有量化指标。

## Unreleased：移除镜像源、Arc 风格 UI 与 `.wslconfig` 双模式编辑

本节记录本次在 Linux/WSL 环境实际执行过的自动化验证与 headless 渲染检查（未在真实 Windows/WSL 执行写入、安装或真机截图）。v0.2.0 节中的镜像源证据保留为历史记录；镜像源功能本身已于本轮移除。

### 自动化命令

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go vet ./...` | 通过 |
| `go test ./...` | 全部包通过（含新增创建锁、命令栏、侧边栏悬停滑出与 `.wslconfig` 双模式测试） |
| `go test -race ./internal/wsl ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n` | 通过，无数据竞争 |
| `go test -race ./internal/app -run 'TestCommandPalette\|TestCollapsedSidebar\|TestWSLConfig\|TestCreationMutex\|TestWorkbench'` | 通过，无数据竞争 |
| `go test ./internal/app -run '^$' -bench 'WorkbenchFrame' -benchmem` | `308381 ns/op`（约 `0.31 ms/op`），`10516 B/op`，`302 allocs/op`（1220×800，AMD Ryzen 5 PRO 6650U；不含原生合成与 GPU 呈现） |
| `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags mygo_nowebview -ldflags '-H=windowsgui' -o /tmp/lite-wsl.exe .` | 通过，产物 20M |

### Headless 渲染与目检

- `LITE_WSL_PREVIEW_DIR="$PWD/dist/previews" go test ./internal/app -run 'TestWorkbenchV2Previews|TestExportTernPreviews' -count=1`：导出 36 张预览图，包含新增 `state-command-palette.png`、`state-wslconfig-form.png`、`state-wslconfig-editor.png`。
- `LITE_WSL_GALLERY_DIR="$PWD/dist/gallery" go test ./internal/app -run TestGalleryAtDeviceScales -count=1`：导出 70 张图集（7 场景 × 2 主题/语言 × 1×/1.25×/1.5×/2× 及 1.5× 减弱动效）。
- 已目检 `workbench-10-zh-dark-1200x840.png`、`workbench-10-en-light-1200x840.png`、`workbench-10-zh-dark-800x600.png`、`state-narrow-detail.png`、`state-empty.png`、`state-command-palette.png`、`state-wslconfig-form.png`、`state-wslconfig-editor.png`、`dist/gallery/install-760-dark-zh-1.5xmotion.png`：壳层与圆角内容卡片层级清晰、中英文无截断、1.5× 缩放发丝线可见、760 宽窗可用、镜像源入口已彻底移除。

### 仍未验证

- 真实 Windows 11 原生窗口下的 Vibrancy / 毛玻璃观感、逐帧 GPU 呈现时间与真实 DirectWrite 渲染。
- 物理 125%/150% 显示缩放切换与跨显示器拖拽。
- 真实 Windows 桌面集成（托盘交互、系统快捷键、文件选择对话框）与真实 WSL 安装/导入/写 `.wslconfig` 端到端写入。

## 逻辑核心占用率颜色修正

- 根因：`internal/wsl/resources.go` 的 `parseCoreSection` 将 `/proc/stat` cpuN 行的全部字段（含 idle/iowait）相加，导致每核增量恒等于墙上时间、占用率总显示 100%，CPU 详情里逻辑核心方块一直为红色满格。现只累计忙碌字段（排除 idle/iowait 与已计入 user/nice 的 guest/guest_nice）。
- 颜色改为按占用比例在主题中性色 → 警告黄 → 危险红之间插值（`usageColor`，`internal/app/design.go`），不再使用固定三档蓝/黄/红。
- 验证命令：`gofmt -l .`（无输出）、`go vet ./...`、`go test ./... -count=1`、`go test -race ./internal/wsl ./internal/app -count=1`、`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags mygo_nowebview -ldflags '-H=windowsgui' -o /tmp/lite-wsl.exe .` 均通过。
- 通过 `LITE_WSL_PREVIEW_DIR="$PWD/dist/previews" go test ./internal/app -run TestResourceInsightsPreviews -count=1` 导出并目检 `resource-cpu-light.png` / `resource-cpu-dark.png`：核心方块随占用率呈现中性/黄/红及填充高度变化。
- 仍未验证：真实 Windows 上 WSL2 采样后的实际颜色分布（仅在当前 WSL2 Linux 环境只读核对过 `/proc/stat` 字段语义与 headless 预览）。

### GitHub Actions 自动发布与 v0.3.1 安装包补齐

- `main` 推送时读取 `mygo.json` 的版本号：若远端还没有对应 `vX.Y.Z` tag，则自动创建 tag，在 `windows-latest` 上安装 NSIS 并构建 x64/ARM64 exe、两个 NSIS 安装包、两个便携 ZIP、源码 ZIP 与完整 `SHA256SUMS.txt`，上传并覆盖 Release 资产；tag 已存在则仅执行测试，不重复发布。
- tag 推送与手动 `workflow_dispatch` 也可重跑发布；发布前在 `ubuntu-latest` 执行 `go vet ./...` 与 `go test ./... -count=1`，并在 Windows 包发布后校验六个必需资产。
- 修复首轮发布遗漏安装包导致更新器报 `missing or invalid SHA-256 checksum` 的问题：`v0.3.1` Release 已包含 `LiteWSL-Setup-0.3.1.exe`、`LiteWSL-Setup-0.3.1-arm64.exe` 与对应校验值；对线上 `v0.3.1` 用 `0.3.0/amd64` 客户端执行真实检查已能解析到安装包名与 SHA-256。
- 仍未验证：Windows 真机执行静默安装/自动更新重启交接与 ARM64 实机运行。

## Arc 风格层次、圆角与原生玻璃材质

- 内置 Arc Dark / Arc Light 调整色阶：侧栏为冷调壳层（Dark `#0B151A`、Light `#E6EEF1`），工作区为中性底板（Dark `#1B1D26`、Light `#F8F9FB`），卡片抬升（Dark `#272B36`、Light `#FFFFFF`），并用回归测试断言侧栏与工作区亮度差和无材质回退。
- 圆角层级调整为芯片 6 / 控件 8 / 内层 10 / 卡片 14 / 工作区 16 / 弹窗 18 DIP；工作区与侧栏留 8 DIP 间距，上下留出轻量壳层边距。
- `mainWindowOptions` 启用 `Vibrancy: mygo.VibrancyAcrylic`；`shellChrome` / `workspacePaneBg` 在 `c.Vibrancy()` 为真时使用不同透明度与色相透出材质；Opaque Glass 主题使用更实的透明度但仍透出材质，只有无材质环境保持完全不透明（v0.3.9 修复后补正）。
- 验证命令：`gofmt -l .`（无输出）、`go vet ./...`、`go test ./... -count=1`、`go test -race ./internal/app ./internal/theme -count=1`、Windows amd64/arm64 交叉编译均通过。
- 通过 `LITE_WSL_PREVIEW_DIR="$PWD/dist/previews" go test ./internal/app -run 'TestWorkbenchV2Previews|TestResourceInsightsPreviews' -count=1` 导出并目检 `workbench-1-zh-dark-1200x840.png`、`workbench-1-zh-light-1200x840.png`、`state-settings-dirty-800x600.png`：侧栏与工作区/卡片层级清晰、圆角与间距协调。
- 仍未验证：真实 Windows 11 22H2+ 窗口上的 Acrylic 透出观感（headless 只验证了半透明令牌与不透明回退，真实系统材质需实机确认）。

### 手动更新统一为静默安装并重启

- 根因：手动更新脚本原本特意不带 `/S` 启动 NSIS，保留交互向导；只有开启「自动下载、安装并重启」才走静默安装与重启。
- 修复：`internal/update/install.go` 移除交互分支，手动「重启并更新」和自动链统一使用 `Setup /S /D=<当前安装目录>` 静默安装、校验 `lite-wsl.exe` 存在后重启并清理安装包。
- 回归测试覆盖手动与自动两条路径都使用 `/S` 与 `Start-Process $updated`，且更新按钮文案为「重启并更新」/「立即重启并更新」。
- 仍未验证：真实 Windows 上 NSIS 静默升级、进程退出等待与重启交接（仅 headless/脚本断言与交叉编译验证）。

### 强调色玻璃侧栏与左下状态页脚

- 根部在 `c.Vibrancy()` 且非 Opaque 特殊主题时为透明（`c.Root()` 与内容列都透明），由顶栏与主区域半透明壳层透出 Acrylic；`sidebarSurface` 将主题侧栏色与强调色混合（深色 24%、浅色 14%），当前 `shellChrome` 深色 alpha 0.30 / 浅色 0.45，工作区混入少量强调色并 alpha 0.68 / 0.80，形成明显强调色玻璃层次。
- 移除横跨全窗的底部状态栏：状态灯 + WSL 版本/状态 + 任务活动按钮移入左下侧栏页脚；有任务时在页脚内展开最近任务行与取消按钮，工作区底部只留 6 DIP 间距。
- 回归测试更新 `TestArcThemesLayerGlassAndDistinctShells`、`TestOneDarkProIsDefaultAndSystemFollowsAppearance`，新增 `TestSidebarStatusFooterStaysInLowerLeft`。
- 命令：`gofmt -l .`（无输出）、`go vet ./...`、`go test ./... -count=1`、`go test -race ./internal/app ./internal/theme -count=1`、Windows amd64/arm64 交叉编译通过；导出并目检 `workbench-1-zh-dark-1200x840.png`、`workbench-1-zh-light-1200x840.png`、`workbench-1-zh-dark-800x600.png`。
- 仍未验证：真实 Windows 11 上的 Acrylic 透出观感（headless 验证半透明令牌与强调色混合，系统材质需实机确认）。

### 本机字体直接选择

- 根因：设置页原本只使用文本输入 + 名称字符串校验，未调用 MyGo 提供的本机字体枚举接口 `ui.FontFamilies()`。
- 修复：设置 → 外观 → 界面字体改为原生 `ui.Combobox`，首次打开时缓存 `ui.FontFamilies()` 返回的本机已安装字体（过滤非法名称、去重并忽略大小写排序），支持输入筛选，空值显示「内置字体栈」占位，保留应用/恢复默认与旧自定义值兼容。
- 回归测试 `TestFontPickerListsInstalledFontsAndApplies` 注入模拟字体列表，覆盖过滤去重排序、下拉选择更新草稿、点击应用持久化。
- 命令：`gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`go test -race ./internal/app ./internal/theme ./internal/update -count=1`、Windows amd64/arm64 交叉编译通过；已导出并目检 `appearance-v03-dark.png`、`appearance-v03-light.png`。
- 仍未验证：真实 Windows 11 上 DirectWrite 字体列表的实际数量/排序与实际渲染切换（headless 通过注入字体列表验证交互流程）。

### WSL 更新 403 与任务页脚重复文案

- 截图中的根因是默认 `wsl --update` 更新源返回 `Wsl/UpdatePackage/HTTP_E_STATUS_FORBIDDEN`（HTTP 403），不是发行版状态或资源监视故障。
- `internal/wsl/install.go` 已改为调用 `wsl --update --web-download`，绕过 Microsoft Store 更新源限制，直接使用 Web 下载；设置说明与 README 已同步。
- 左下任务页脚不再把标题、状态、阶段和完整错误全部拼接：失败摘要显示为“任务标题 · 失败”，完整错误保留在任务活动页和 Tooltip；回归测试改为在任务活动页断言原始错误可见。
- 已验证：`gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1`、`go test ./internal/wsl ./internal/app -count=1` 通过。未执行真实 `wsl --update --web-download`，因为开发环境为 Linux/WSL，真实 Windows 更新源与权限仍需实机验证。

### 更新检查超时导致 SHA256SUMS 读取失败

- 根因：本机到 GitHub 的首次 TLS 握手实测约 42 秒；旧 `update.New` 把 TLS 握手/响应头超时设为 10s/20s，`AutoUpdater` 总检查预算仅 30s，重试耗尽预算后在读取 `SHA256SUMS.txt` 时报 `release checksums unavailable: context deadline exceeded`。
- 修复：将 `TLSHandshakeTimeout` / `ResponseHeaderTimeout` 提高至 30s，并将更新检查总预算提高至 90s；新增 `TestClientTimeoutsTolerateSlowReleaseHosts` 与 `TestUpdateCheckTimeoutAllowsSlowGitHubHandshake`。
- 命令：`gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、`go test -race ./internal/app ./internal/update ./internal/theme -count=1`、Windows amd64/arm64 交叉编译通过；网络实测 `releases/latest` 冷握手约 42s 后成功、随后 `SHA256SUMS` 请求 3.3s 成功。
- 仍未验证：真实 Windows 应用进程内的更新检查交互耗时（headless/真实客户端逻辑已覆盖，Windows 网络代理环境仍需实机确认）。

### 移除发行版列表左侧竖引导线

- 按确认的样式方案：移除发行版列表项左侧 1px 树形竖引导线（含选中强调段），选中行胶囊、状态圆点、名称与默认星标保持不变。
- 已导出并目检 `workbench-10-zh-dark-1200x840.png`、`workbench-1-zh-light-1200x840.png`：列表项对齐正常，选中胶囊与状态点清晰。

### 磁盘空间分析与 VHDX 一键压缩

- `internal/wsl/types.go` 新增 `DiskUsage`；`Details` 仅在发行版运行中执行只读 `df -B1 /` 解析根文件系统已用/可用/总量，停止态绝不为了展示启动发行版；`manage.go` 新增 `parseDiskUsage`。
- `Capabilities` 新增 `--compact` 能力探测；`Manage` 新增 `compact` 操作，要求 WSL 2、目标发行版已停止、WSL 帮助包含 `--compact`，否则拒绝且不调用 `wsl.exe`；命令使用 `wsl --manage <name> --compact`，不自动 shutdown。
- 管理页「存储与位置」新增磁盘空间分析行（Linux 使用量 / VHDX 文件占用 / 虚拟容量 / 重新分析）与压缩并回收空间行（一键压缩 → 二次确认 → 任务系统执行）；管理任务成功后通过 UI 线程重新读取详情刷新 VHDX 大小；无 `--compact` 或运行中显示明确标记。
- 回归测试：`TestParseDiskUsage`、`TestDetailsReadsDiskUsageOnlyWhenRunning`、`TestManagementContracts/compact`、运行中 compact 拒绝、`TestDiskAnalysisAndCompactWorkflow`（分析信息、确认流、任务调用）。
- 命令：`gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1`、`go test -race ./internal/app ./internal/wsl ./internal/theme -count=1`、Windows amd64/arm64 交叉编译通过；导出并目检 `dist/previews/state-management.png`。
- 仍未验证：真实 Windows 上 `wsl --manage <distro> --compact` 的 VHDX 回收效果、耗时与 3.0.1+ 能力、`df -B1 /` 真实数据（仅 fake runner/预览夹具验证）。

## v0.3.6：托盘、通知、诊断、配置模板与备份清单

### 自动化命令

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go vet ./...` | 通过 |
| `go test ./... -count=1` | 全部包通过（含 `internal/backups` 新包与 `internal/app` 新增 tray/通知/诊断/模板/备份历史 headless 测试） |
| `go test -race ./internal/wsl ./internal/theme ./internal/update ./internal/backups ./internal/settings ./internal/config ./internal/actions ./internal/tasks ./internal/i18n -count=1` | 全部通过，无数据竞争 |
| `go test -race ./internal/app -run 'TestTrayMenuReflects|TestNotificationsRespect|TestDiagnosticReport|TestWSLConfigTemplate|TestBackupHistoryAndArchive|TestWSLConfig|TestSettings|TestUpdate' -count=1` | 通过（51.9s），无数据竞争 |
| `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags mygo_nowebview -ldflags '-H=windowsgui' -o /tmp/lite-wsl-0.3.6-amd64.exe .` | 通过，产物 23M |
| `GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -tags mygo_nowebview -ldflags '-H=windowsgui' -o /tmp/lite-wsl-0.3.6-arm64.exe .` | 通过，产物 21M |

### 新增覆盖与 Headless 预览

- 托盘：`TestTrayMenuReflectsDistrosAndActions` 用假后端验证动态发行版子菜单（运行中显示停止、已停止显示启动）、默认终端、停止确认、空列表占位、刷新/退出/显示回调与运行数量 Tooltip。
- 通知：`TestNotificationsRespectSettingAndDeduplicateUpdates` 验证任务成功/失败通知、缺少 UI Dispatch 不触发、更新通知按版本去重、关闭开关后静默；`internal/settings` 新增默认开启与显式关闭持久化测试。
- 诊断：`TestDiagnosticReportAndCopy` 验证 WSL/内核/Windows 版本、发行版统计、配置校验、更新与失败任务原文汇总，点击「复制诊断报告」写入剪贴板。
- 配置模板：`TestWSLConfigTemplatePreviewApplyAndSave` 验证预览不改草稿/不写盘、应用后保存保留 BOM/CRLF/注释/未知键并生成备份；`TestWSLConfigTemplateHeadlessUI` 通过 headless 点击模板与「应用模板到草稿」。
- 备份：`internal/backups` 新增清单上限/去重/损坏与普通文件校验测试；`TestBackupHistoryAndArchiveVerification` 验证导出清单、历史页渲染、点击校验通过、篡改文件后报不匹配，以及带清单的篡改归档在导入前被拒绝且未调用后端。
- `LITE_WSL_PREVIEW_DIR=/tmp/lw-ext-prev go test ./internal/app -run TestExtensionPreviews -count=1` 导出并目检 `diagnostics-light/dark.png`、`settings-templates-light/dark.png`、`backup-history-light/dark.png`：浅深主题、中文文案、差异行与备份历史按钮可见，模板按钮文字在修复 `ButtonBase` 可见子文本后正常显示。

### 仍未验证

- 真实 Windows 桌面托盘菜单交互（子菜单点击、Tooltip、系统通知权限与点击聚焦窗口）。
- 真实 Windows 上导出 tar 后的清单记录与归档 SHA-256 校验（当前仅 fake backend 写入模拟归档测试）。
- 真实用户 `.wslconfig` 上应用场景模板并保存（当前仅在临时目录测试文件验证保留格式、备份与写入）。
- ARM64 实机运行与安装包静默升级重启交接（仅交叉编译与既有发布脚本验证）。

## v0.3.7：资源采样 `/proc` race 与错误提示收口

- 根因确认：截图报错为 `archlinux: 命令失败 (exit=2) ...` 并附带完整 `/proc/meminfo`。资源查询末尾遍历 `/proc/[0-9]*/stat` 的 `awk` 在短命进程消失或 `/proc` 项不可读时以 2 退出；因是脚本最后一条命令，`sh -c` 整体返回 2，`Client.call` 又把完整 stdout 拼进错误文本，最终周期提示显示成巨大红框。
- 修复：进程 CPU/RSS 汇总与进程明细改为 `cat /proc/[0-9]*/stat 2>/dev/null || true | awk ...` 读取，缺失条目不再使采样失败；`resourcesRunning` 把错误裁剪为单行最多 240 字符；`Client.call` 的错误输出统一换行分隔。
- 验证命令：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./... -count=1` 全部通过；`go test -race ./internal/wsl ./internal/app -run 'TestResource|TestBatch|TestSnapshot|TestParseResources' -count=1` 通过；Windows amd64/ARM64 交叉编译通过（临时产物已删除）。
- 新增测试：`TestBatchResourcesTrimsHugeCommandFailure`、`TestResourceQueryReadsLinuxProc`（在宿主 Linux 只读执行真实查询并验证进程明细解析）。
- 仍未验证：真实 Windows 上 `wsl.exe` 对运行中 `archlinux` 的连续资源采样与界面实机显示。

## v0.3.8：在线安装按钮精简

- `view_install.go` 的在线目录安装按钮改为固定「+ 安装」，通过 `Label` / `Tooltip` 保留「安装 <发行版名>」完整名称。
- 回归测试 `TestOnlineInstallWiring` 验证可访问标签存在且按钮宽度小于 90 DIP；`gofmt -l .`、`go vet ./...`、`go test ./... -count=1` 通过；已导出并目检 `install-dark.png`（按钮统一为「+ 安装」，列表整齐）。
- 仍未验证：真实 Windows 高 DPI/窄窗下按钮视觉与点击观感。

## v0.3.9：轮询与采样优化与文档清理

- `internal/wsl/resources.go`：`resourceQuery` 由十几个工具/管道合并为单次 `awk`，一次读取 `/proc/meminfo`、`/proc/stat`、`/proc/[0-9]*/stat`、`/proc/net/dev`、`/proc/uptime`；不再重复扫描 `/proc/[0-9]*/stat` 与 `/proc/[0-9]*/status`，发行版与进程 RSS 统一取 stat 的 rss 页数 × 页大小；`BatchResources` 直接复用 `List` 已校正过的运行状态，每轮省掉重复的 `wsl.exe` 运行列表查询，超时/取消时保留已采到的结果。
- `internal/app/snapshot.go`：`FetchSnapshot(ctx, b, sampleResources)` 在采样阶段耗尽 25 秒预算时保留列表与部分资源，通过 `SamplingTimeout` 标记由展示层按当前语言渲染（`mon.sampleTimeout`）；`List` 失败仍单独作为错误返回。`Page`/`DetailTab`/`ResourceModal` 决定是否采样资源详情（`NeedsResourceSample` 原子标志，仅 UI 主线程写入），其他页面只刷新列表；切回资源页立即 `RequestRefresh`。
- 新增/更新测试：`TestFetchSnapshotSamplingTimeoutKeepsPartialSnapshot`、`TestFetchSnapshotListFailureStaysError`、`TestFetchSnapshotSamplingFailureKeepsSnapshot`、`TestFetchSnapshotSkipsSamplingWhenNotNeeded`、`TestResourceSamplingScopeFollowsVisiblePage`、`TestResourceNoticeLocalizesTimeout`、`TestBatchResourcesOnlyQueriesRunning`（断言不再重复查运行列表）、`TestBatchResourcesIsolatesPerDistroErrors`、`TestBatchResourcesStopsOnCancelWithoutNoise`（取消后保留已有结果），并扩展 `TestResourceQueryReadsLinuxProc` 校验真实 `/proc` 的 CPU 核心、ticks、RSS、网络与 uptime。
- 真实 Linux 只读测量（宿主机，同一机器同一次测量，`sh -c resourceQuery` 10–15 次）：旧脚本中位 61.0 ms（输出 4487 B），新脚本中位 20.1 ms（输出 3066 B）。
- 验证命令结果：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./... -count=1` 全部通过；`go test -race ./internal/wsl -count=1` 通过，`go test -race ./internal/app -run 'TestFetchSnapshot|TestResourceSampling|TestResourceNotice|TestResourceHistory|TestResourceInsights|TestPoller|TestBatch'` 通过，`go test -race ./internal/i18n ./internal/tasks ./internal/settings ./internal/config` 通过；Windows amd64/ARM64 交叉编译通过（临时产物已删除）。
- 文档清理：删除过期的 `docs/TERN-DESIGN.md`、`docs/tern-themes.json`、`docs/MULTI-PI-PLAN.md`、`docs/REDESIGN-BRIEF.md`、`docs/UI-PRODUCT-REVIEW.md`、`docs/UI-REFRESH.md`；精简重写 `README.md`，更新 `TODO.md`、`AGENTS.md`、`docs/ARC-DESIGN-SYSTEM.md`、`docs/FEATURE-MATRIX.md` 与 `docs/PERFORMANCE.md` 中的过时描述。
- 仍未验证：真实 Windows 上 CPU 满载时的采样耗时、超时提示与界面观感，50 个运行发行版的总采样耗时与超时行为；本轮只有 fake runner/backend、headless 测试与宿主机 Linux 只读查询。

## v0.3.10：Arc 透明玻璃修复与全量排查

- 现象：Windows 11 22H2（build 22621）上运行 v0.3.9，窗口扩展样式确认 `WS_EX_NOREDIRECTIONBITMAP` 已设置、`DwmGetWindowAttribute(38)` 返回 `backdrop=3`（Acrylic），但用彩色测试窗垫在应用窗口后方截屏，窗口内部完全不透明，看不到材质。
- 根因：`internal/app/view.go` 只把 `ui.Column(c)` 内容列设为透明，而 MyGo 的隐式窗口根元素 `c.Root()` 仍按主题绘制不透明背景（页底色），把整层 Acrylic 材质盖住。按 MyGo v0.9.2 `ui.Context.Vibrancy` 文档，需要把 `c.Root().Background(ui.Transparent)` 设成透明。
- 修复：`c.Vibrancy()` 为真且非 Opaque 特殊主题时把 `c.Root()` 与内容列都设为透明；`Opaque Glass` / `Opaque Glass Light` 特殊主题与无材质环境保持不透明主题色。
- 回归测试：`TestArcGlassRendersTransparentRootWithVibrancy` 用 headless `Tester.SetVibrancy(true)` 检查壳层像素 alpha：无材质为 255，常规主题有材质时小于 255，`opaque-glass` 特殊主题在材质下仍为 255；`TestOpaqueGlassThemeStaysOpaqueWithVibrancy` 断言特殊主题所有表面保持完全不透明。
- 全量排查（`TestAllPagesKeepGlassWithVibrancy`、`TestOpaqueGlassThemesStayOpaqueOnAllPages`、`TestEveryDialogUsesGlassMaterial`）发现并修复的同类阻断与最终口径：
  - `internal/app/view.go`：标题栏、侧栏与工作区之间的空隙必须由 `shellChrome` 强调色玻璃连续填充。若只给标题栏/侧栏上色而整行透明，空隙会变成直接露出原生材质的亮色“缝”。当前壳层 Dark alpha 0.30 / Light 0.45，工作区卡片混入少量强调色并叠在壳层上（Dark 0.68 / Light 0.80，合成后约 0.78 / 0.89），既明显透出材质，又不会让空隙露出未上色材质；内容卡片保持实底保证可读。新增 `TestNoRawTransparentSeamsAroundWorkspace` 断言这些间隙为半透明强调色玻璃而非 alpha=0。
  - 设置页/设置模态属于叠层场景：打开设置页时工作区卡片切换为专用 `settingsGlassBg`（混入强调色，Dark alpha 0.88 / Light 0.93），设置模态同样使用 `settingsGlassBg` + `glass.Blur`，内层右栏透明避免重复叠层，左栏用 `tintedSurface` 半透明主题色，保证设置项不与下层页面信息叠在一起。
  - 动作编辑弹窗盖在当前页面上属于叠层，定为 `glass.Blur` + `modalGlassBg`（Dark 0.90 / Light 0.94），下层页面保持模糊压暗且文字不透上来。
  - `Opaque Glass` / `Opaque Glass Light` 按特殊主题处理：`shellChrome`、`workspacePaneBg`、`settingsGlassBg`、`modalGlassBg`、`modalSidebarBg` 均保持完全不透明，不显示材质。
  - 回归防护：`TestAllPagesKeepGlassWithVibrancy` 遍历 6 个页面 × 4 个常规/经典主题，断言有材质时最小 alpha 在 170–254 之间（既有玻璃又不接近完全透明穿底）、关闭材质后整窗不透明；`TestOpaqueGlassThemesStayOpaqueOnAllPages` 断言特殊主题在材质下整窗 alpha == 255；`TestEveryDialogUsesGlassMaterial` 静态扫描所有 `ui.DialogBase` 回调必须包含 `glass.Blur` 与半透明玻璃底（`modalGlassBg` 或 `settingsGlassBg`）；`TestArcThemesLayerGlassAndDistinctShells` 校验主区域强调色色相与设置页更高不透明度。
- 仍未在真实 Windows 窗口上复验修复后的 Acrylic 观感（本轮按用户要求不再前台弹窗；仅完成 headless 像素断言与代码/MyGo 文档核对）。

## v0.3.11：透明缝修复与玻璃透度调校

- 现象：v0.3.10 截图中标题栏下方、侧栏与工作区卡片之间存在亮色“缝”，且整体透明感不明显。
- 根因：主区域整行底色改为 `Transparent` 后，标题栏下方 4px、侧栏与卡片之间 8px、底部 6px 等 padding 空隙没有任何视图背景，直接露出原生 Acrylic 材质；同时壳层/工作区不透明度偏高，在深色背景下看起来近似实色。
- 修复：恢复主区域整行 `shellChrome` 强调色玻璃底色，空隙与标题栏/侧栏连续同色，不再露出未上色材质；`shellChrome` 调为 Dark 0.30 / Light 0.45，`workspacePaneBg` 混入少量强调色并调为 0.68 / 0.80（叠在壳层上合成约 0.78 / 0.89）；叠层场景（设置页/设置模态/动作编辑/悬停侧栏）保持更高不透明度。
- 回归测试：新增 `TestNoRawTransparentSeamsAroundWorkspace` 断言三处间隙 alpha 在 0–254 之间（为强调色半透明玻璃而非完全透明）；既有 `TestAllPagesKeepGlassWithVibrancy`、`TestOpaqueGlassThemesStayOpaqueOnAllPages`、`TestEveryDialogUsesGlassMaterial`、`TestArcGlassRendersTransparentRootWithVibrancy` 继续通过。
- 验证：`gofmt -l .`、`go vet ./...`、`go test ./... -count=1`、Windows amd64/ARM64 交叉编译通过。
- 仍未验证：真实 Windows 11 窗口上的最终玻璃观感（本轮只有 headless 像素断言与截图/像素分析；用户在深色背景下观感仍会偏弱，需在亮色或内容丰富的窗口前方观察）。

## v0.3.13：切换 MyGo 官方签名更新路线

- 实现：删除自写 `internal/update` 下载与 PowerShell 安装助手；`internal/app/updater.go` 通过固定 MyGo v0.9.2 的 `mygo.Updater` 检查 GitHub `releases/latest/download/update-<target>.json`，`Update.Install` 校验归档大小、SHA-256 与 Ed25519 签名后替换应用文件，`mygo.App.Relaunch` 重启生效。保留现有设置/标题栏/命令栏入口与任务等待语义；自动安装前和重启前都等待运行中的 WSL 任务（`updater_test.go` 用 fake provider 覆盖，不触网）。
- 打包：`mygo.json` 加入 `updates.publicKey` / `updates.github` / `deltas: 0`、`windows.displayName` / `installDirName` 与 resources；`scripts/build-windows.sh`、`scripts/build-release-windows.ps1` 改用 `go run github.com/egoist/mygo/cmd/mygo@v0.9.2 build -skip-installer` 生成官方签名归档与清单，同时保留旧六项资产供 v0.3.12 及更早客户端迁移；NSIS/Inno 暂存与脚本新增 `.mygo-files`、`README.md`。Release workflow 要求 `MYGO_UPDATER_PRIVATE_KEY` Secret，校验并最后上传两份 `update-windows-*.json`。
- 密钥：通过 `go run github.com/egoist/mygo/cmd/mygo@v0.9.2 keygen` 在仓库外本机配置目录生成 Ed25519 密钥对（私钥权限 0600，未写入仓库/日志/提交；公钥写入 `mygo.json`）；私钥由用户通过 GitHub Actions Secret 上传，本文不记录私钥内容。
- 验证命令与结果：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./... -count=1` 全部通过；`go test -race ./internal/app ./internal/wsl ./internal/i18n ./internal/tasks -count=1` 通过；`bash -n` 构建脚本通过；无私钥 `LITE_WSL_OUT_DIR=/tmp/lite-wsl-candidate-check bash scripts/build-windows.sh` 通过并包含 `.mygo-files`/README；使用本机私钥分别构建 Windows amd64/arm64 官方签名包，生成的 `update-windows-{amd64,arm64}.json` 包含版本、归档 URL、大小与签名；独立 Go 校验程序确认 amd64 归档大小一致、Ed25519 签名有效且篡改字节后验签失败；签名 exe 字符串包含 `https://github.com/11ximi/lite-wsl/releases/latest/download/update-windows-amd64.json` 与公钥；导出并目检 `settings-update-{dark,light}.png` 更新文案与按钮无溢出。
- 未验证：本地未执行真实 Windows 安装/替换文件/重启交接与真实 GitHub 更新下载；当前固定 MyGo v0.9.2 的签名仅绑定归档摘要，未使用 MyGo 1.0 的 `signature2` 绑定字段；未做真实 Windows 签名包安装与升级冒烟。私钥已由用户上传 GitHub Actions Secret，发布构建由 Release workflow 使用该 Secret 完成。

## v0.3.12：资源采样错误可读化与 WSL 重启确认

- 现象：用户截图显示 `Ubuntu1: 资源采样失败: 命令失败 (exit=4294967295): exit status 0xffffffff`，随后确认是 WSL 崩溃；旧界面直接展示退出码且没有恢复入口。
- 实现：`internal/app/resource_errors.go` 把资源错误按 WSL 服务异常、发行版内采样执行失败、格式错误、权限/功能/虚拟化/停止态/取消分类，按中英文渲染为可读原因与建议，不展示退出码；连续两次可恢复故障或超时后，通过现有确认弹窗提供「立即重启 WSL」和「稍后手动重启」，同一故障签名稍后不重复弹窗，恢复后重置；立即重启前检查运行中任务，确认后调用 `Backend.Lifecycle(ctx, "shutdown", wsl.Distro{})` 并以只读 `Backend.List` 重新初始化 WSL，不自动启动任何发行版。
- 不改后端命令语义：未新增自动重启循环；权限、功能未启用、虚拟化、输出格式与停止态错误不会误报为重启可解决。
- 测试：`TestResourceNoticeClassifiesErrorsWithoutRawExit`、`TestResourceNoticeNonRestartableErrorsDoNotOfferRestart`、`TestRepeatedResourceFailureOffersRestartOnceAndResetsAfterRecovery`、`TestRepeatedSamplingTimeoutOffersRestart`、`TestImmediateWSLRestartChecksBusyTasksAndShutsDown`、`TestWSLRestartFailureDoesNotExposeRawError`，并更新 `TestResourceNoticeLocalizesTimeout`。
- 验证命令与结果：`gofmt -l .` 无输出；`go vet ./...` 通过；`go test ./... -count=1` 全部包通过；`go test -race ./internal/app ./internal/wsl ./internal/i18n ./internal/tasks -count=1` 通过；Windows amd64/ARM64 交叉编译通过（临时产物已删除）。
- 预览：`LITE_WSL_PREVIEW_DIR=/tmp/lite-wsl-restart-previews go test ./internal/app -run TestWSLRestartConfirmPreviews -count=1` 导出并目检 `wsl-restart-{zh,en}-{light,dark}.png`：960×640 最小窗口下标题、说明、受影响发行版列表和两个按钮均可见，无中英文截断。
- 仍未验证：真实 Windows 上 WSL 崩溃时的恢复流程、真实 `wsl --shutdown` 后只读 `List` 重新初始化时序与系统级异常；本轮仅 fake backend/headless 弹窗与静态交叉编译，未触碰真实 WSL 或用户配置。
