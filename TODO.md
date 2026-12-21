# TODO

当前迭代方向：**移除镜像源功能、UI 迁移到 Arc 风格、`.wslconfig` 提供两种编辑方式**。约定见 [AGENTS.md](AGENTS.md)。

## 1. 移除镜像源功能

- [x] 删除 `internal/mirror` 包及其测试；移除 `main.go`、`internal/app` 中的镜像接线（`MirrorDownloader`、`mirrorStatus`、`view_mirror.go`、`mirror_install.go` 及对应 `App` 字段/状态）。
- [x] 移除「发现与安装」页的镜像源分段与设置 →「镜像源配置」整页，包括源开关、JSON 编辑、保存条；保留 WSL 官方目录安装与 tar 导入。
- [x] 删除 `mirrors.json` 读写/备份逻辑与相关环境变量、测试开关（`LITE_WSL_LIVE_MIRRORS` / `LITE_WSL_LIVE_DOWNLOAD`），以及 `internal/i18n/mirror.go` 中不再使用的词条。
- [x] 清理 `MirrorProgressFrame` 基准、镜像相关预览用例、`README.md` / `docs/VERIFICATION.md` / `docs/FEATURE-MATRIX.md` 中的镜像说明（`docs/PERFORMANCE.md` 无镜像引用），并在 `CHANGELOG.md` 记录移除。
- [x] 验证：`gofmt -l .`、`go vet ./...`、`go test ./...`、race 与 Windows 交叉编译通过；官方目录安装、目标占用预检与创建锁仍有测试覆盖。

## 2. UI 迁移到 Arc 风格

整体目标：参考 Arc / Zen 浏览器——竖向侧边栏直接画在窗口壳层上、右侧圆角内容卡片、命令栏（`Ctrl+K`）、安静克制；旧的 Tern 视觉参数不再作为依据。

- [x] 重整 `internal/app/design.go` / `theme.go`：保留令牌单一入口（`design(c)`），按 Arc 风格重新定义表面层级、侧边栏、内容卡片、发丝线、文本层级与强调色；页面代码不写死颜色；浅/深与经典主题都保证对比度底线。
- [x] 重整壳层与布局（`titlebar.go`、`view.go`、`view_distros.go`、`workbench.go` 等）：隐藏标题栏 + 竖向侧边栏（搜索、分组、选中态、可折叠/悬停滑出）+ 内容卡片工作区 + 底部状态条；切换条目时壳层不动，只更新工作区；窄窗 760×520 仍可用。
- [x] 统一组件：按钮、输入框、菜单、弹窗、分段控件、列表行沿用同一套 helper；设置、确认与文件编辑采用居中悬浮模态/弹出面板，`Esc` 逐层关闭。
- [x] 命令栏：`Ctrl+K` 作为全局入口，可搜索发行版、跳转页面、触达常用操作与设置项。
- [x] 动效（`motion.go`）：侧边栏折叠/滑出、弹层与模态进退场、选中与悬停反馈使用 MyGo 过渡/弹簧，收口到统一常量；尊重系统「减弱动效」；分数缩放下发丝线不消失。
- [x] 同步更新 headless UI 测试、预览导出（`TestExportPreviews` / `TestWorkbenchV2Previews` / `TestGalleryAtDeviceScales`）与文档；旧的 `docs/TERN-DESIGN-SYSTEM.md` 已清理并替换为 `docs/ARC-DESIGN-SYSTEM.md`。
- [x] 验证：导出 PNG 目检中英、窄窗、浅深主题、空态/失败态与动效；`go test ./...`、race、Windows 交叉编译通过。

## 3. `.wslconfig` 两种编辑方式

- [x] **图形化设置（类似 WSL Settings）**：基于 `internal/config/fields.go` 提供结构化表单（内存、处理器、swap、内核参数、网络模式等），校验失败不写回，未支持项不静默丢弃，表单与原始文档互相映射。
- [x] **直接编辑文件**：点击 `.wslconfig` 文件入口时，以丝滑的弹出层/面板展开原始文本编辑器（带进出场动效、键盘操作与焦点管理），直接编辑完整 INI 文本。
- [x] 两种方式共享同一份 `config.Document` 与草稿语义：切换方式不丢改动、不维护两套并行状态；任一侧有未保存修改时切换或切换目标前保留草稿或提示，不静默覆盖。
- [x] 保留原有安全语义：逐行保留注释、未知键、BOM 与混合换行；保存前备份（`.wslconfig.bak-<纳秒>`）+ 原子替换；外部修改冲突检测；拒绝 NUL/换行/键注入；超过 1 MiB 拒绝载入；清空需确认。
- [x] 补充单元测试、headless 交互测试与预览：表单读写往返、非法值拒绝、直接编辑保存/取消/冲突、两种方式互相切换不丢草稿。

## 4. 托盘、通知、诊断、模板与备份清单（v0.3.6）

- [x] 增强托盘菜单：动态发行版子菜单（终端/Explorer/启动/停止确认）、默认终端、刷新、退出与运行数量 Tooltip。
- [x] 系统通知：任务完成/失败、发现新版本（按版本去重）；设置 → 常规开关默认开启。
- [x] 健康检查与诊断中心：只读汇总版本、发行版统计、配置校验、更新状态、失败任务与磁盘/VHDX，支持复制报告。
- [x] `.wslconfig` 场景模板与字段差异预览；仅写入共享草稿，保存保留原格式并走备份/原子写/冲突检测。
- [x] 导出备份清单与 SHA-256 校验：历史保存在 `backups.json`（最多 200 条），导入与历史页可校验并报告篡改。
- [x] 验证：新增单测/headless 交互测试与预览，`gofmt`、`go vet`、`go test ./...`、重点 race、Windows amd64/ARM64 交叉编译通过。
- [ ] 待真机验证：Windows 托盘交互与通知点击、真实通知权限、真实 WSL 导出/导入校验，以及模板保存到用户 `.wslconfig`。

## 其它待办

- [ ] 物理 125%/150% 显示缩放切换与跨显示器拖拽仍需具备多 DPI 显示器的环境验收；本机为单显示器 96 DPI。
- [ ] 毛玻璃没有量化指标，只有真实窗口截图观感；逐帧 GPU 时间仍未测量。
- [ ] 多语言、安装包与真实 Windows 桌面集成（托盘交互、快捷键、文件选择）的人工验收。

后续范围（首版不提供入口）：OCI/Docker/Podman 层合并、LXC/远程 rootfs、物理盘/VHD 挂载、重命名、GPU/RDP、注册表安装源管理。不得以占位按钮或假功能出现在界面。
