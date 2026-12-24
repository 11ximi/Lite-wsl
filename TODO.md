# TODO

路线图以本文件为准；当前重点是真机验收、性能与采样证据补齐，以及保持文档与中间产物精简。

## 已完成（近期）

- [x] 引入共享 UI 库 `github.com/11ximi/lite-ui v0.5.1`（v0.6.0）：设计令牌/动效/图标/组件与 `setupui`、`startupui`、`appearanceui`、`languageui`、`updateui` 复用共享实现，设置页改为点击即生效，见 [v0.6.0 发行说明](docs/releases/v0.6.0.md)。

- [x] 依赖与原生 UI 升级到 MyGo `v1.0.0-beta.14`：迁移 signal 保留式视图、`style` 属性、动效/玻璃/对话框与测试 API；构建 CLI、文档与第三方声明同步，见 [docs/VERIFICATION.md](docs/VERIFICATION.md)。
- [x] 移除镜像源功能：只保留 WSL 官方目录在线安装与 tar 导入；相关代码、测试、词条与文档已清理。
- [x] UI 迁移到 Arc 风格：竖向侧边栏、圆角内容卡片、命令栏、浮层层级与动效收口；设计规范见 [docs/ARC-DESIGN-SYSTEM.md](docs/ARC-DESIGN-SYSTEM.md)。
- [x] `.wslconfig` 两种编辑方式：图形化设置与直接编辑文件共享同一份 `config.Document` 与草稿语义，保留格式、备份、原子写与冲突检测。
- [x] 轮询与采样优化：只在资源监视标签/资源弹窗按需采样，其他页面只刷新列表；`BatchResources` 复用 `List` 的权威运行状态（每轮 3 次 `wsl.exe`）；Linux 采样合并为单次 `awk` 读取 `/proc`；采样超时降级为提示并保留部分结果；超时文案走 i18n。
- [x] 清理过期文档与中间产物：移除旧 Tern 设计资料、一次性返工/评审记录与多 Pi 并行计划，修正功能矩阵与 AGENTS 的过时描述。
- [x] 升级 `lite-kit v0.5.0`（v0.5.1）：原子写统一到 `lite-kit/atomicfile`、同卷快速卸载、自启/静默开关联动，见 [v0.5.1 发行说明](docs/releases/v0.5.1.md)。
- [x] 公共基础库抽取到 `github.com/11ximi/lite-kit`（v0.5.0）：`internal/i18n` 英文源文目录 + `i18ncheck` 静态校验、`internal/theme`、自动更新状态机 `lite-kit/updater`、`internal/setup` 适配层与 `lite-kit/platform` 内存裁剪；新增开机自启/静默启动（`--minimized`）、安装向导改版与中性透明玻璃调校，见 [v0.5.0 发行说明](docs/releases/v0.5.0.md)。
- [x] 打包体积、安装/卸载速度、运行内存四维优化与自研 Arc 风格安装/卸载向导（v0.4.13）：启用 `-gcflags=all=-l`、切换极薄无界面 NSIS 自解压引导壳（`DictSize 8`）+ 纯 Go `internal/setup` 引擎与 `LiteWsl.exe --setup` / `--uninstall` 原生图形向导（修复卸载漏删 `.mygo-files`/`README.md` 残留目录问题）、托盘隐藏停采样与延迟工作集裁剪、消除资源监视每轮整树重建与稳态反射分配，实测数据见 [docs/PERFORMANCE.md](docs/PERFORMANCE.md)。

## 待办

- [ ] 真实 Windows 真机验证：托盘菜单与通知点击/权限、真实 WSL 导出/导入/备份校验、模板保存到用户 `.wslconfig`、长任务安装/导入/更新升级流程。
- [ ] 物理 125%/150% 显示缩放切换与跨显示器拖拽验收（需要多 DPI 显示器环境）。
- [ ] 毛玻璃与逐帧 GPU 时间量化、真实交互延迟与首帧时间测量；长时间内存/句柄趋势与冷启动多次统计。
- [ ] 50 个运行发行版的真实轮询/采样耗时与超时行为；任务并发压测（当前只到 20 个）。
- [ ] `scripts/measure-demo.ps1` 在 PowerShell 7 与非英文区域验证。
- [ ] 多语言（当前中英）、自研安装/卸载向导交互流程与真实 Windows 桌面/开始菜单快捷方式及注册表集成人工验收。
- [ ] 真实 Windows 上 `wsl --manage` 能力探测与临时自建发行版的写操作验证（不操作用户现有发行版）。

## 后续范围（首版不提供入口）

OCI/Docker/Podman 层合并、LXC/远程 rootfs、物理盘/VHD 挂载、重命名、GPU/RDP、注册表安装源管理、状态栏 WSL IP、挂载数量等。不得以占位按钮或假功能出现在界面。
