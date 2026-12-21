# Lite WSL

基于 Go + [MyGo](https://github.com/egoist/mygo) Native UI 的 Windows WSL 管理器，不使用 WebView2 页面。
界面与业务全部在 Go 内完成，窗口内容为 `mygo.WindowOptions.Content = ui.View(...)`。

## 下载 v0.3.7

从 [GitHub Releases](https://github.com/11ximi/Lite-wsl/releases/tag/v0.3.7) 下载 Windows x64 或 ARM64 安装包，或解压便携包后运行 `lite-wsl.exe`。程序使用本机 WSL；ARM64 仅做交叉编译和包结构检查，未经实机验证。

安装包默认安装到 `D:\LiteWsl`，首次安装可在向导中选择其他目录。设置中可手动检查更新，或开启「自动下载、安装并重启」：下载校验完成后，手动点击「重启并更新」或自动流程都会退出、静默安装并重启，无需再点安装向导；下载显示真实字节进度，网络中断自动重试最多 3 次。便携版、安装目录均附带授权文本；校验值见发行页的 `SHA256SUMS.txt`。完整功能和验证边界见 [v0.3.6 发行说明](docs/releases/v0.3.7.md)。

## 功能

- 发行版列表、搜索、状态、默认标记；启动、停止、重启、设为默认、注销、全局 `wsl --shutdown`。
- 终端、Explorer、IDE 启动；终端支持 `auto`、`wt`、`cmd` 与自定义命令模板。
- 在线发行版列表与 `wsl --install -d <name> --no-launch`（官方目录）；设置 → 常规通过 `wsl --update --web-download` 升级 WSL 组件，绕过 Microsoft Store 更新源限制，进入任务系统并可查看失败原文。
- tar 导入、导出、克隆（导出临时 tar 后导入）；路径、重名、目录占用校验。
- 导入 / 导出 / 克隆页内独立选择源发行版（不随侧栏切换改变）；导入明确从归档创建新发行版。
- 任务状态、阶段、错误详情、互斥与取消（取消只停止客户端等待，不回滚 WSL 作业）。
- 软件更新：默认启动时读取 GitHub Releases 的稳定版跳转与 `SHA256SUMS.txt`（不依赖受限流的 GitHub API），也可在设置中手动检查，更新卡片只显示版本号与操作按钮；仅匹配当前版本更新的同架构 NSIS 安装包，下载后校验大小与 SHA-256。下载校验后点击「重启并更新」即退出并静默安装到当前目录后重启，不再打开 NSIS 向导；可在设置 → 常规开启「自动下载、安装并重启」，有运行中的任务时等待任务结束。检查失败、无对应架构或校验失败不会提供安装，也不会结束其他进程。
- 内存与性能：Go 运行时设置 50% GC 与 64 MiB 软内存上限，隐藏窗口后归还空闲 Go 堆；资源历史按 80 秒窗口保留并清理已删除发行版。MyGo 原生渲染器的字体/表面内存为主要常驻部分。
- 资源监视：默认每 2 秒刷新（可在设置中调整为 2–120 秒；隐藏/失焦时降频）。CPU 与内存卡片可点击打开平滑详情弹窗，展示实时占用率、负载、最近 80 秒曲线与平均/峰值、逐逻辑核心占用、按 CPU 或内存排序的进程明细（PID、名称、RSS 与占用比例）、运行时间与 Windows 任务管理器入口；停止的发行版显示明确的未运行横幅、弱化卡片且绝不自动启动。
- 磁盘空间与压缩：详情 → 管理 → 存储与位置显示磁盘空间分析（区分 Linux 文件系统已用/总量/可用、VHDX 文件占用与虚拟容量），停止态不自动启动；「一键压缩」在确认后执行 `wsl --manage <发行版> --compact` 回收已删除文件占用的 Windows 空间，需已停止的 WSL 2 与支持 `--compact` 的新版 WSL。
- `.wslconfig` 与发行版 `/etc/wsl.conf` 编辑：`.wslconfig` 同时提供图形化设置与直接编辑文件（悬浮编辑层）两种方式，共享同一份草稿；新增 4 个场景模板（日常开发、低内存设备、镜像网络、systemd 与虚拟化），先展示字段级差异预览，应用到草稿后再走备份、原子保存与冲突检测；运行中的发行版打开配置页自动读取 `/etc/wsl.conf`，停止态明确提示并只在用户确认后启动；保留注释、未知键、BOM 与换行风格。
- 自定义动作：名称、命令、`$DISTRO_NAME`/`$DISTRO_ID` 变量、终端运行、JSON 导入导出。
- 托盘（单击显示/还原窗口、动态右键菜单：显示窗口、打开默认终端、刷新、按发行版列出终端/Explorer/启动/停止子菜单、退出；悬停提示运行数量）、桌面系统通知（任务完成/失败与发现新版本，可在设置中关闭）、关闭到托盘、Arc Dark 默认与浅色/深色/跟随系统、6 套经典主题 + 10 套额外主题（含不透明玻璃深/浅主题）、自定义强调色与界面字体（直接选择本机已安装字体并支持输入筛选）、全局命令栏（`Ctrl+K`）、中英实时切换、设置持久化。
- 健康检查与诊断中心（设置 → 诊断）：只读汇总应用/WSL/内核/Windows 版本、发行版运行统计、全局与发行版配置校验、更新状态、最近失败任务、VHDX 与磁盘用量，一键复制诊断报告；不修改配置、不启动或停止发行版。
- 备份清单与归档校验：成功导出后记录归档路径、真实字节数、SHA-256 与时间到备份历史；导入或历史页可按需校验归档完整性，导入前若存在清单记录会拒绝哈希不匹配的归档，不自动删除备份文件。
- `--demo` 仅用于界面预览，全部使用模拟数据；正式运行不会自动回退到演示数据。

## TODO

详见 [TODO.md](TODO.md)：

1. 移除镜像源功能，保留 WSL 官方目录与 tar 导入
2. UI 迁移到 Arc 风格
3. `.wslconfig` 图形化设置与直接编辑文件两种方式

后续范围（首版不提供入口）：OCI/Docker/Podman 层合并、LXC/远程 rootfs、物理盘/VHD 挂载、重命名、GPU/RDP、注册表安装源管理。

## 构建

要求 Go 1.27.4+。固定依赖 `github.com/egoist/mygo v0.9.2`（该发布版本真实支持 `mygo_nowebview` 标签）。

```bash
# Linux 下开发/测试
go test ./...
go run . --demo        # 需要桌面显示环境

# Windows exe（无 WebView2），默认输出到 D:/LiteWsl/lite-wsl.exe
./scripts/build-windows.sh
# 自定义输出目录：
LITE_WSL_OUT_DIR=dist ./scripts/build-windows.sh
# 等价于：
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags mygo_nowebview \
  -ldflags '-H=windowsgui' -o /mnt/d/LiteWsl/lite-wsl.exe .
```

WSL 中默认写入 `/mnt/d/LiteWsl`；该目录不可用时脚本回退到 `dist/`。

大功能更新后，在 WSL 中执行以下命令生成安装包并安装新版。本机没有 Inno Setup 时可用 NSIS 版本，行为一致（构建 → 打包 → 静默安装 → 校验哈希）：

```bash
bash scripts/build-installer-nsis.sh
```

NSIS 版安装包位于 `D:\LiteWsl\LiteWSL-Setup-<版本号>.exe`，安装目录同样是 `D:\LiteWsl`，会创建开始菜单、桌面快捷方式与卸载项，并在安装后校验已安装程序与候选构建一致。目标 exe 正在运行时安装会中止，不结束你的进程。可用 `MAKENSIS_EXE` 指定 Windows NSIS 编译器；未指定时自动检查常见安装目录。

只构建发行包、不改动已安装程序：

```bash
LITE_WSL_INSTALL=0 LITE_WSL_PACKAGE_DIR=/mnt/d/LiteWsl/release \
  bash scripts/build-installer-nsis.sh
```

`LITE_WSL_INSTALL_DIR` 控制默认安装目标，`LITE_WSL_PACKAGE_DIR` 控制安装包输出位置。

Inno Setup 版本（需要 Windows 已安装 Inno Setup 6）：

```bash
bash scripts/build-installer.sh
```

安装包保存在 `D:\LiteWsl\LiteWSL-Setup-<版本号>.exe`，程序安装到 `D:\LiteWsl\lite-wsl.exe`。脚本检测到程序仍在运行时会停止，请先从托盘退出。安装会替换旧版程序、创建桌面和开始菜单快捷方式，并刷新图标缓存；文件哈希核对通过后才删除旧版本安装包。安装日志保存在 `D:\LiteWsl\LiteWSL-Setup.log`。可用 `ISCC` 指定编译器路径，用 `LITE_WSL_INSTALL_DIR` 指定 WSL 格式的安装及安装包输出目录。

若默认代理下载模块失败，可临时使用 `GOPROXY=https://goproxy.cn go mod download`，版本仍由 `go.mod` 固定。

## 运行

- 正式运行：在 Windows 上双击 `D:\LiteWsl\lite-wsl.exe`。应用数据位于 MyGo 用户数据目录（Windows 为 `%AppData%\Lite WSL`），设置与动作不会导入或覆盖原 Rust 应用配置。
- 演示：`lite-wsl.exe --demo`，仅模拟数据。
- 托盘不可用时窗口仍是完整入口；关闭到托盘只在托盘创建成功时生效。
- 长任务（安装、导入、导出、注销）不设客户端超时；取消只取消本应用等待。

## 测试

```bash
go test ./...
go test -race ./internal/wsl ./internal/app ./internal/backups ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n
go vet ./...
```

界面测试使用 MyGo 的 headless `ui.NewTester` 与模拟后端，不启动真实 WSL、不写系统配置。
详见 [docs/VERIFICATION.md](docs/VERIFICATION.md)。

## 目录

```
main.go                 应用入口、窗口、托盘、轮询与退出生命周期
internal/platform       可注入执行器、进程隐藏、注册表
internal/wsl            WSL 命令、解析/解码、能力探测、生命周期、导入导出、资源
internal/tasks          任务状态机、互斥与取消
internal/settings       应用设置原子持久化
internal/config         INI 保留式编辑、.wslconfig、wsl.conf
internal/actions        自定义动作、变量展开、导入导出
internal/i18n           中英词条
internal/app            状态、页面、确认流、轮询、托盘、演示后端
```

## 授权说明

Lite WSL 按本仓库的 [GPL v3](LICENSE) 发布，源码与对应版本标签一同提供。MyGo 使用 MIT，其他构建依赖保留各自授权；发行包与安装目录包含 [第三方授权全文](THIRD_PARTY_NOTICES.txt)。

行为参考项目在所记录提交中存在 GPL-3.0 与 BUSL-1.1 元数据不一致，已重新核实并保留记录；本发行包使用 Go 依赖构建，不打包该项目的 Rust/TypeScript 源码、品牌、图标或前端资产。详见 [NOTICE](NOTICE) 和 [迁移说明](docs/MIGRATION.md)。
