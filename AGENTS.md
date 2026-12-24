# AGENTS.md

Lite WSL 是一个基于 Go + [MyGo](https://github.com/egoist/mygo) Native UI 的 Windows WSL 管理器，不使用 WebView2 页面，也没有前端构建链。界面与业务全部在 Go 内完成，窗口内容为 `mygo.WindowOptions.Content = ui.View(...)`。核心能力：发行版列表与生命周期、WSL 官方目录在线安装、tar 导入/导出/克隆、`.wslconfig` 与 `/etc/wsl.conf` 保留式编辑（`.wslconfig` 提供图形化设置与直接编辑文件两种方式）、自定义动作、资源轮询、托盘、Arc 风格主题与中英实时切换。

本文件是所有 AI 编码代理与贡献者的共同约定；`CLAUDE.md` 只引用本文件，规则只在这里维护。界面风格目标为 **Arc 风格**（参照 Arc / Zen 浏览器：竖向侧边栏、Space 分组、命令栏、内容卡片、安静克制），不再以旧 Tern 风格参数为准，设计规范见 [docs/ARC-DESIGN-SYSTEM.md](docs/ARC-DESIGN-SYSTEM.md)；验证证据与边界记录在 [docs/VERIFICATION.md](docs/VERIFICATION.md)。

> **当前阶段**：界面引擎已升级到 MyGo `v1.0.0-beta.14`（预发行版本，保留式、signal 驱动视图）；镜像源移除、Arc 风格迁移与 `.wslconfig` 两种编辑方式已完成（旧 Tern 与镜像实现已清理）。后续重点是真机验收、采样/轮询优化与证据补齐，详见 [TODO.md](TODO.md)。

## 技术栈

| 项 | 版本 / 说明 |
| --- | --- |
| Go | 1.27.4+（`go.mod` 要求 1.27.4） |
| UI | `github.com/egoist/mygo` **v1.0.0-beta.14**（预发行版本，`go.mod` 与构建脚本固定，不随意升级）：原生窗口、signal 驱动保留式 `ui`、`style` 属性与动效、绘图、主题、托盘、对话框、官方更新器、`ui.NewTester` headless 测试 |
| 其他依赖 | `github.com/11ximi/lite-ui` **v0.5.1**（共享 MyGo 1.0 UI 体系：`tokens` 语义令牌与玻璃、`motion` 动效、`icons` 线形图标、`components` Arc 原语，以及跨应用功能块 `setupui` / `startupui` / `appearanceui` / `languageui` / `updateui`）；`github.com/11ximi/lite-kit` **v0.5.0**（共享纯 Go 基础库：`atomicfile` 原子写与损坏备份、`i18n` 目录、`theme`、`setup` 安装引擎、`updater` 状态机、`platform` 内存裁剪与自启、`packaging`，不依赖 MyGo）；`golang.org/x/sys` v0.50.0（Windows 进程与注册表）；MyGo 的间接依赖（含 `golang.org/x/crypto`、`github.com/cloudflare/circl` 等）保持由 `go.mod` 锁定 |
| 平台 | Windows 为主力（amd64 发布；ARM64 仅做交叉编译与包结构检查，**未经实机验证**）；Linux/WSL 用于开发、测试与 `--demo` 界面预览 |
| 构建约束 | 纯 Go；Windows 构建固定 `CGO_ENABLED=0` 与 `-tags mygo_nowebview`；官方 CLI 自动附加 `mygo_updates`、生产标记与 `-H=windowsgui`，手工交叉编译检查仍须显式传 `-ldflags '-H=windowsgui'` |
| 版本号 | `mygo.json` 的 `version` 为发行版本来源（同步规则见「版本与发行」） |

**实现边界**：界面只使用 MyGo Native UI 的 `ui.View` 与控件，禁止引入 WebView / HTML / React 页面或 `URL`/`Page` 窗口。界面不拼接任何 `wsl.exe` 参数——所有系统访问经 `internal/app/backend.go` 的 `Backend` 接口进入 `internal/wsl` 与 `internal/config`。授权为 [GPL v3](LICENSE)；不得复制参考项目的 Rust/TypeScript 源码、品牌、图标或前端资产。

## 目录结构

```
main.go                 应用入口、窗口、托盘、轮询、后台内存裁剪与退出生命周期
setup_entry.go          自研安装/卸载入口（--setup / --uninstall / --uninstall-worker）
content_default.go      默认窗口内容（!frame_probe）
content_probe.go        帧探针变体入口（frame_probe，非发行构建）
frame_probe.go          真实窗口帧间隔探针（frame_probe，非发行构建）
internal/platform       可注入执行器 Runner（输出截断上限、隐藏控制台）、进程、注册表、工作集裁剪（`lite-kit/platform` 适配）
internal/setup          Lite WSL 的安装/卸载适配层（基于 `lite-kit/setup`：Win32 进程快照、原子写入与全量清理、注册表与自启、COM 快捷方式、同卷快速卸载与临时卸载进程）
internal/wsl            WSL 命令与解析/解码、能力探测、生命周期、导入导出克隆、资源、管理、VHDX
internal/tasks          任务状态机、互斥键、历史上限、取消语义（只取消客户端等待）
internal/settings       settings.json 校验、原子持久化、损坏文件备份回退
internal/config         INI 保留式编辑（.wslconfig / wsl.conf）、结构化字段校验、冲突检测与锁
internal/actions        自定义动作、scope 匹配、变量展开、JSON 导入导出（1 MiB / 1000 条上限）
internal/backups        导出归档备份清单、SHA-256 校验与历史存储（上限 200 条）
internal/i18n           中英词条目录（英文原文为键：`i18n.go` 适配 `lite-kit/i18n`，`zh_cn.go` 存放简体中文译文）
internal/theme          Arc Light/Dark 主题、强调色与字体工具（`lite-kit/theme` 适配）
internal/app            状态、页面、主题与设计令牌适配（`lite-ui/tokens`）、安装/卸载向导适配（`lite-ui/setupui`）、设置块适配、确认流、轮询、托盘、演示后端
tools/ci                `lite-kit/packaging` 包装的本地 CI 命令（version / installer / collect）
scripts/                Windows 构建、NSIS/Inno 安装包、PowerShell 校验与截图脚本
installer/              lite-wsl.nsi（极薄无界面自解压引导壳） / lite-wsl.iss 安装器脚本
assets/                 应用图标
docs/                   ARC-DESIGN-SYSTEM、VERIFICATION、FEATURE-MATRIX、PERFORMANCE、
                        TROUBLESHOOTING、MIGRATION 与 releases/
```

**依赖方向**：`main → {app, setup, wsl, platform, actions, settings, tasks, theme, config, i18n}`；`app → {setup, wsl, actions, config, settings, tasks, theme, i18n, backups}`；`wsl → platform`；`actions → wsl`；`settings → theme`。

`internal/platform`、`internal/setup`、`internal/wsl`、`internal/tasks`、`internal/settings`、`internal/config`、`internal/actions`、`internal/backups`、`internal/i18n`、`internal/theme` **不得** import `github.com/egoist/mygo` 或 `mygo/ui`，保证可在 Linux 无窗口测试并可注入假执行器。只有 `internal/app`、`main` 及其 `frame_probe` 文件依赖 MyGo。系统调用通过接口注入（`platform.Runner`、`app.Backend`、`config.Executor`、`setup.System`），禁止在业务包中直接执行 `wsl.exe` 或触碰桌面 API。

## 常用命令

```sh
go test ./...                                    # 全部测试（不访问真实 WSL、不联网）
go test -race ./internal/wsl ./internal/app ./internal/backups ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n
go vet ./...                                     # 静态检查
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .   # MyGo 1.0 信号/视图/生命周期静态检查
gofmt -l .                                       # 与 CI 一致的格式检查（应无输出）
go run . --demo                                  # Linux/WSL 界面预览（需要桌面显示环境）
go run . --demo --data-dir /tmp/lite-wsl-dev     # 指定独立数据目录
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags mygo_nowebview \
  -ldflags '-H=windowsgui' -o /tmp/LiteWsl.exe .   # 交叉编译检查
LITE_WSL_OUT_DIR=dist/candidate ./scripts/build-windows.sh   # 构建 Windows 候选 exe
./scripts/build-installer-nsis.sh                # 构建 NSIS 安装包（默认会静默安装；见下）
./scripts/build-installer.sh                     # Inno Setup 版本（需 Windows 已装 ISCC）
```

- `--demo` 只用于界面预览，使用模拟后端与临时数据目录；**正式运行绝不自动回退到演示数据**。Linux/WSL 不加 `--demo` 会直接报错退出，这是有意行为。
- `scripts/build-windows.sh` 与 `scripts/build-release-windows.ps1` 固定调用与 `go.mod` 同版本的 MyGo 官方 CLI（当前 `v1.0.0-beta.14`），并在 `GOFLAGS` 中启用 `-tags=mygo_nowebview -gcflags=all=-l` 缩减二进制与压缩包体积；`go.mod`、构建脚本与版本文档的一致性由 `internal/app/mygo_version_test.go` 守护。脚本默认写入 `/mnt/d/LiteWsl`，不可用时回退 `dist/`；候选验证必须显式设置 `LITE_WSL_OUT_DIR=dist/candidate`。CLI 注入版本、公钥、更新源与生产标记，通过临时文件与原子改名写出程序及 `.mygo-files`，失败不截断旧 exe。
- 自动更新统一走 MyGo 官方 `mygo.Updater`（Ed25519 签名清单与归档；1.0 新增绑定应用标识符、文件类型、目标平台与版本的 `signature2`，同时保留旧 `signature` 以兼容旧客户端）；`MYGO_UPDATER_PRIVATE_KEY` 只允许经环境变量或 GitHub Actions Secret 提供给签名发布构建，禁止写入仓库、文档或日志；本地候选构建不要求私钥，签名发布缺失私钥必须失败。
- `scripts/build-installer-nsis.sh` 默认包含静默安装与哈希核对。只打包不改动已安装程序时用：
  `LITE_WSL_INSTALL=0 LITE_WSL_PACKAGE_DIR=/mnt/d/LiteWsl/release bash scripts/build-installer-nsis.sh`。
  支持 `LITE_WSL_INSTALL_DIR`、`MAKENSIS_EXE`；程序正在运行时安装脚本会中止，**不会结束用户进程**。
- 依赖下载失败时可临时用 `GOPROXY=https://goproxy.cn go mod download`，版本仍由 `go.mod` 固定。

改动完成前至少跑 `gofmt -l .`、`go vet ./...`、`go test ./...`，涉及并发或状态机时补跑 `-race`，并交叉编译 Windows。改了界面必须导出预览 PNG 并实际查看（见「界面测试与证据」）。**不得通过修改 CI 配置或放宽测试断言来让检查通过。**

## 验证与证据规则

- 自动化测试使用假 Runner、假 Backend、`t.TempDir()` 与模拟响应，**绝不**启动真实 WSL、注销/安装发行版、写入用户 `.wslconfig` 或发行版内配置、访问公网。在线安装只通过 `Backend.Install` 的假实现验证参数与流程，不访问网络或下载 rootfs。
- 真实 Windows/WSL 上的读写验证只在用户明确授权下进行，并限定在自建临时实例与可清理目录；结束后核对用户原有发行版列表未被改动。
- [docs/VERIFICATION.md](docs/VERIFICATION.md) **只记录实际执行过的命令与结果**；未执行的项目写入「仍未验证」，不以单元测试或模拟后端代替真实系统写入。[docs/FEATURE-MATRIX.md](docs/FEATURE-MATRIX.md) 严格区分「模拟验证 / 真实只读 / 真实写操作 / 缺失」。
- 界面测试通过 MyGo `ui.NewTester` / `ui.NewTesterWith` 与模拟后端驱动真实 `a.View`，像用户一样点击、输入并断言状态；不启动真实窗口。
- 新增交互必须有 headless 测试；修正安全/生命周期问题必须留下回归测试（参考 `internal/app/safety_test.go`、`motion_accessibility_test.go`、`scaling_test.go`）。

## MyGo 使用约定

- **先查当前版本源码，不要凭印象写 API。** MyGo 固定为 v1.0.0-beta.14（预发行版）；用 `go doc github.com/egoist/mygo/ui <Name>` 或 `go list -m -f '{{.Dir}}' github.com/egoist/mygo` 定位源码、`style` 包与 `docs/ui/`（含 `migration.md`），确认后再写。升级版本时按 `docs/MIGRATION.md` 同步模块、构建 CLI、文档与测试。
- **保留模式**：窗口内容通过 `Content: ui.View(...)` 挂载；`a.View()` 与页面组件函数只在挂载时执行一次，元素保持身份、焦点与本地状态。可变显示状态放在 `ui.Signal` / `ui.Memo` 或应用持有的 signal 中，在 handler/effect 内更新，由属性绑定或 `ui.Show`、`ui.For`、`ui.Dynamic` 驱动更新；视图主体和绑定函数中不写 signal，不把每帧重建整棵元素树当作刷新方式。`Invalidate()` 只重绘，不重新执行视图；不要依赖修改普通结构体字段后再 `Invalidate()` 显示变化。
- **样式与控件**：外观通过 `github.com/egoist/mygo/style`（约定导入为 `s`）的属性表达，如 `.Style(s.Padding(...), s.Gap(...), s.Background(...))`；悬停/按压/焦点/选中状态用 `s.Hover`、`s.Pressed`、`s.Focused`、`s.Checked` 等状态属性，主题色用 `s.Palette` 或现有设计令牌。输入控件接收 signal，交互用 `OnClick`/`OnSubmit` 等 handler，结构变化用 `ui.Show`/`ui.For`/`ui.Dynamic`。元素只在挂载期有效；需要在 handler 中操作焦点或几何时用 `.Ref(&el)` 保存句柄并在有效时调用 `Focus()`/`Bounds()`，初始自动聚焦用 `.AutoFocus()`。
- **信号与上下文**：`c := ui.Current()` 只在视图、handler、effect 或 timer 运行时获取，不能保存到应用状态或传给 goroutine；`c.Size()`、`c.TitleBar()`、`c.Vibrancy()`、`c.WindowActive()` 返回 `ui.Reader`，在绑定中读取或显式 `.Get()`。后台结果只能经 `c.Post` / `a.Dispatch`（真实应用为 `win.Update`）回到 UI 主线程后再写 signal，并检查窗口存活标志；禁止从 goroutine 直接改 signal。
- **线程与测试**：视图、handler、effect 与回调只在 UI 主线程；`App.async` 在测试中同步执行——测试依赖这一行为保持断言同步。
- **生命周期**：`Poller.Stop` 只取消上下文并让代际失效，**绝不等待** Fetch/Apply 返回，不阻塞事件循环；已取消代际的结果不得提交。窗口隐藏/失焦时轮询降频（后台最少 30 秒），回到前台立即抓取一次。任务完成的回调只通知 `RequestRefresh`，不从任务 goroutine 直接读取界面状态。
- **窗口外壳**：`mainWindowOptions` 使用 `TitleBarStyle: mygo.TitleBarHidden`、`TitleBarHeight: 36`、最小 `960×640`、`Vibrancy: mygo.VibrancyAcrylic`，保留原生边缘、阴影与三键。常规主题在 `c.Vibrancy()`（`ui.Reader[bool]`，在绑定或布局计算中读取）为真时窗口根元素（`c.Root()`）通过 `s.Transparent` 保持透明，由顶栏与近中性半透明壳层透出材质；**透明玻璃是视觉核心，主题与强调色只作点缀**：壳层/玻璃底色仅混入极少量主题色，强调色主要用于主按钮、文字高亮、焦点环、选中态与状态圆点等前景元素。主区域圆角工作区使用中性透明玻璃（`workspacePaneBg`，仅混入极少量强调色），内容卡片保持实底保证可读。只有存在叠层（弹窗/设置模态/悬停侧栏覆盖在页面内容上）时才提高不透明度避免上下层信息重叠；设置页/设置模态使用专用 `settingsGlassBg`，普通主区域保持单层透明玻璃；无材质环境（Windows 10 / Linux/headless）必须回退不透明主题色。顶栏必须通过 `c.TitleBar()`（`ui.Reader[ui.TitleBar]`）的高度与 `Right` 安全区让出系统按钮并加 `DragWindow()`；`titlebar_test.go` 覆盖注入 `Right: 138` 的情况。标题栏、侧栏与工作区卡片的间隙必须由 `shellChrome` 半透明玻璃连续填充，不得留下完全透明直接露出材质的“缝”；工作区卡片叠在壳层上时需按合成效果统一调校透明度（当前壳层 Dark 0.16 / Light 0.60（中性玻璃基色去色偏，浅色再向白混合 18% 避免叠暗色桌面显灰），工作区 0.52/0.64（中性、不混强调色），设置页 0.72/0.82，模态 0.85/0.88，模态侧栏 0.85/0.89）。模态统一使用 `Material(glass.Blur)` + 半透明玻璃底（`modalGlassBg` / 设置专用 `settingsGlassBg`），内层不得重复铺同色半透明底；透明玻璃不得让上层信息与下层信息叠在一起。新增页面与模态需通过 `TestAllPagesKeepGlassWithVibrancy`、`TestNoRawTransparentSeamsAroundWorkspace`、`TestEveryDialogUsesGlassMaterial` 与 `TestArcGlassRendersTransparentRootWithVibrancy`。
- **任务与确认**：`tasks.Manager` 回调在锁外触发，可安全重入；同一互斥键同时只允许一个任务；历史有数量上限（默认 100）；完成后清空 `Cancel`。关闭窗口/退出遇长任务必须拦截并确认。
- **时间与测试**：轮询等定时器通过注入的 `Timer` 在测试中用假时钟推进，**测试不 sleep、不依赖墙钟时序**。MyGo 1.0 headless 测试的视图只挂载一次，时间由 `Tester.Advance` 推进（输入步骤底部自动推进 16 ms 虚拟时钟），并行使用 tester/signal 的测试先调用 `ui.TakeTurn(t)`，并检查 `Tester.Untracked()` 与 `StaticEffects()`。需要超时的测试用 `context.WithTimeout` 或通道，不等待真实秒数。
- **新交互用 MyGo 原生控件/能力**：按钮、列表、下拉、弹窗、快捷键、焦点环优先复用 `ui` 1.0 控件、base 控件与现有 `design.go` helper；不要自造一套近似控件。输入控件绑定 signal，结构与文本变化通过绑定/`ui.Show`/`ui.For`/`ui.Dynamic`，不在视图主体轮询状态。所有可交互元素提供可访问标签（`Role`、`Label`）与键盘操作，真实窗口的无障碍行为使用 MyGo 原生控件提供的 UIA 信息。

## 设计语言（Arc）

界面风格目标为 Arc / Zen 浏览器式的原生桌面体验：竖向侧边栏直接画在窗口壳层上，右侧是圆角内容卡片；安静、轻盈、高密度但克制。设计规范见 `docs/ARC-DESIGN-SYSTEM.md`；共享令牌、动效、图标与组件来自 `github.com/11ximi/lite-ui`（`tokens`、`motion`、`icons`、`components`），`internal/app/design.go`、`motion.go`、`icons.go`、`theme.go` 只做薄适配；跨应用功能块（`setupui`、`startupui`、`appearanceui`、`languageui`、`updateui`）也来自 lite-ui，优先复用而不是在本仓库重新实现。

- **颜色只来自主题令牌**：页面代码在 UI 主线程通过 `d := design()` 获取 `designTokens`，以 `.Style(s.Background(d.Surface), ...)` 等属性应用，不要写死色值。`tokensFor` 从 `internal/theme` 的主题数据派生表面层级、发丝线、文本层级与克制语义色（`Accent/AccentFill/AccentSoft`、`Success/Warning/Danger`）。深色主题必须保持表面层级可辨，卡片不能与底板融为一体。对比度底线：主文字 ≥ 7:1，次文字与语义文字 ≥ 4.5:1，主按钮文字按底色亮度取白/黑，必要时压暗 `AccentFill` 而不改色相。会随主题/状态变化的样式用绑定属性或 `s.Dynamic`，不在视图主体只读一次固定颜色。
- **主题来源**：只提供 `system` / `light` / `dark` 三种模式（`internal/theme`：Arc Light 与 Arc Dark），默认 `theme.Default`（Arc Dark）；未知主题（包括旧版本的第三方主题 ID）一律 `Normalize` 回退默认；`system` 由 `a.SystemDark` 或 `c.Theme().Dark` 解析。项目定位是 WSL 管理器而非终端软件，不再内置编辑器/终端系第三方主题；个性化通过强调色预设/自定义 hex 与界面字体完成。Arc 浅色与深色使用同一套语义令牌，页面不直接判断主题名取色。
- **Arc 布局**：
  - 窗口外壳采用隐藏标题栏（`mainWindowOptions`：`TitleBarHidden`、高 36、最小 `960×640`），保留原生边缘、阴影与三键；顶栏通过 `c.TitleBar()`（`ui.Reader[ui.TitleBar]`）的 `Right` 安全区让出系统按钮并加 `DragWindow()`。
  - 左侧竖向侧边栏承载发行版与功能入口（搜索、分组、选中态、折叠），视觉上直接融入壳层，不堆叠厚重面板；收起后可用指针悬停/快捷键滑出。
  - 右侧是圆角内容卡片（表面、留白、发丝线或轻阴影区分层级），与侧栏之间保留 8 DIP 间距；分层圆角为芯片 6 / 控件 8 / 内层 10 / 卡片 14 / 工作区 16 / 弹窗 18 DIP。卡片内是当前发行版/页面的工作区；切换条目时壳层不动，只更新工作区，避免整页跳动。
  - WSL 版本/状态与「任务活动」位于左下侧栏页脚，不再使用横跨全窗的底部状态栏；工作区延伸到底部仅留小间距。
  - 设置、确认与文件编辑使用居中悬浮模态或弹出面板，`Esc` 逐层关闭（先弹层 → 再模态 → 再清空搜索）。命令栏（`Ctrl+K`）作为全局入口，常用操作都能从命令栏触达。
- **安静克制**：少边框、少分隔线，层级靠留白、透明度和细微表面明暗差表达；强调色只出现在主按钮、开启态开关、焦点环、当前激活项与状态圆点。不使用厚重渐变、大面积高饱和色块或装饰性元素。
- **组件与图标统一**：按钮、输入框、菜单、弹窗、分段控件等复用 `design.go` 的薄适配（底层为 `lite-ui/components`），不另写近似样式；未选中的组件状态与选中态在同一处定义。图标统一线形 SVG（`lite-ui/icons`，经 `icons.go` 的 `iconSVG` 访问），不用 emoji 充当图标；新图标先看 lite-ui 是否已有。
- **动效丝滑但克制**：动效常量与 helper 统一收口到 `lite-ui/motion`（本仓库 `motion.go` 只转出别名），优先使用 MyGo 1.0 的 `ui.Animate(&ui.Transition{...})`、`s.Enter` / `s.Exit`、`ui.NewAnimated` / `ui.NewAnimatedColor`、弹簧与 `Transition.Match` 共享元素过渡，交互态用 `s.Hover` / `s.Pressed` 等状态属性。默认只动画绘制属性；需要位置或尺寸变化时显式配置 `Transition.Position` / `Size`。侧边栏折叠/滑出、弹出面板与模态进退场、列表选中、悬停/按压反馈都要平滑跟手，离场比进场更快；不添加无意义的持续动画。新组件复用现有 helper 与常量，不另写时长曲线。
- **尊重系统「减弱动效」**：在绑定中读取 `c.Preferences().ReduceMotion` 或在构建时选择对应属性；为真时保留颜色/透明度过渡（`NonMotion: true`），关闭位移、缩放与弹性；相关回归见 `motion_accessibility_test.go`。
- **缩放**：所有布局按 DIP；在 1×/1.25×/1.5×/2× 下 1 DIP 发丝线必须仍可见（`scaling_test.go` 的 `TestHairlinesSurviveFractionalScaling`），不要用会取整消失的边框画法。
- **状态完整**：加载中、空列表、筛选无结果、WSL 不可用、任务失败原文、配置冲突、保存失败都要有界面；颜色以外同时给文字/图标（无障碍）。未知总长度不伪造百分比，只显示真实字节；数值如实标注内存/磁盘/负载来源，不把 load 当 CPU%。
- **键盘与快捷键**：`Ctrl+,` 设置、`Ctrl+K` 或 `/` 聚焦搜索、`Esc` 逐层关闭、`F5`/`Ctrl+R` 刷新、`↑/↓` 切换发行版、`Ctrl+B` 折叠侧栏。新增功能保持可从界面或命令栏直接触达，快捷键写进提示；所有可交互元素提供可访问 `Role`/`Label`。
- **禁止空壳**：不做占位按钮与假功能——未实现的能力在 `FEATURE-MATRIX.md` 标「缺失」，不在界面留入口。

## 数据与文件

- **运行模式**：正式运行仅限 Windows，数据目录为 `%AppData%\Lite WSL`（`os.UserConfigDir()/Lite WSL`），可用 `--data-dir` 覆盖；`--demo` 使用临时目录并在退出时清理。不导入或覆盖原 Rust 应用的配置。
- **`settings.json`**（`internal/settings`）：字段 `language`（zh/en）、`theme`、`accentColor`（空或 `#RRGGBB`）、`fontFamily`（空或已安装字体名）、`closeToTray`、`terminalCommand`、`idePath`、`pollSeconds`（2–120）。保存前 `Validate`，临时文件 + `Sync` + 原子 `Rename`，权限 `0600`，目录 `0700`；载入时损坏文件改名为 `settings.json.corrupt-<时间戳>` 保留并回退默认值，**绝不覆盖原文件**。未知/空主题回退默认，不使整份设置失效。
- **`actions.json`**（`internal/actions`）：动作库与导入文件上限 `MaxFileBytes = 1 MiB`、`MaxActions = 1000`；拒绝重复 id、空名称/命令、NUL；`scope` 仅 `all` / `specific` / `pattern`（正则须可编译）；`RequiresSudo` 必须 `RunInTerminal`（密码只在交互终端输入，不保存口令）。运行前重新核对目标发行版身份，执行 scope 在后端与 UI 双重校验；变量 `$DISTRO_NAME` / `$DISTRO_ID` 通过环境参数传递，不拼进 shell 源码。
- **`.wslconfig` 与 `/etc/wsl.conf`**（`internal/config`）：逐行保留注释、未知键、BOM 与混合换行风格；拒绝 NUL、换行/键注入与非法键名；单份上限 `MaxConfigBytes = 1 MiB`。保存前写备份（`.wslconfig.bak-<纳秒>`、`/etc/wsl.conf.bak-<时间戳>`）再原子替换；读写前后比对原文，外部修改时拒绝覆盖并提示重新读取；被拒绝的保存不留下备份。`wsl.conf` 通过发行版内 root 脚本写入（先校验内容哈希），使用 PID+时间戳目录锁 `/etc/.lite-wsl-conf.lock` 并回收陈旧锁，绝不覆盖仍存活的锁。清空配置需要确认。
- **`.wslconfig` 的两种编辑方式**：必须同时提供并共享同一份 `config.Document` 与草稿语义，切换方式不丢改动、不产生两套并行状态：
  1. **图形化设置（类似 WSL Settings）**：用结构化表单编辑常用字段（内存、处理器、swap、内核/网络模式等），字段的读取、校验与写回统一走 `internal/config/fields.go`；非法值不写回，未支持的选项不静默丢弃，表单与原文互相映射。
  2. **直接编辑文件**：点击 `.wslconfig` 文件入口时，以一个丝滑的弹出层/面板展开原始文本编辑器（带进出场动效、键盘与焦点管理），用户可直接编辑完整 INI 文本；保留注释、未知键与换行风格，保存仍走备份、原子写与冲突检测。
  两种方式都对应同一个磁盘文件：任一侧有未保存改动时，切换或切换目标文件前应保留草稿或提示处理，不静默覆盖。读取或写入已停止发行版的 `wsl.conf` 仍必须先经界面确认启动。
- **发行版配置读取**：未成功读取前禁止保存；目标发行版身份（GUID/路径）变化时草稿失效。读取或写入已停止发行版的 `wsl.conf` 必须先经界面确认启动——轮询与查询**绝不隐式启动**已停止的发行版。
- **导入/导出/克隆**：安装目录必须是不存在的绝对路径，归档必须是非空普通文件且不能是 `.vhd`/`.vhdx`；导出禁止覆盖（`O_EXCL`）；克隆只清理本任务创建的临时目录；导入失败**不删除**安装目录（可能已有 WSL 创建的部分 VHD）。官方目录安装与 tar 导入共用同名目标创建锁，目标占用时在调用前失败。
- **任务语义**：长任务不设客户端超时；取消只停止本应用等待，不回滚、不停止 WSL 作业，UI 必须如实提示。任务进度 `BytesDone/BytesTotal` 只记真实字节，`BytesTotal = 0` 表示长度未知。
- **命令输出上限**：`platform.MaxCapture = 8 MiB`（stdout/stderr 各自），超出截断并附带标记；向子进程始终报告写入成功，避免 EPIPE 提前退出。新增长命令必须经过 `platform.Runner`。
- **路径与名称校验**：发行版名称经 `wsl.ValidateName`；导入/导出/目录参数必须是绝对路径；导入目录用 `Lstat` 确认不存在；安装目录/归档在做任何写操作前预检。

## 安全与红线

- **自动化与开发测试禁止操作真实 WSL 写操作**：不启动/停止/注销/安装/导入/导出/移动/扩容/转换用户发行版，不写用户 `.wslconfig` 或发行版内 `/etc/wsl.conf`，不执行 `wsl --shutdown`。需要真实窗口时只用 `--demo` + 独立临时数据目录，并按 PID/启动时间清理自建进程。
- **危险操作的确认不可省略**：注销必须输入发行版精确名称；全局 `wsl --shutdown` 列出影响并要求确认；停止/重启有确认；清空配置有确认；有长任务时关闭窗口或退出要拦截并确认。确认取消后应恢复触发控件焦点。
- **删除与失败处理**：导入失败保留安装目录；取消克隆只删除本任务临时目录；配置保存失败清理本次备份；不得在失败路径误删用户数据。
- **输入与资源上限**：所有外部输入（动作 JSON、配置文本、命令输出、发行版名称）都要校验大小、格式与路径；不得放松 `MaxCapture`、`MaxFileBytes`、`MaxActions`、`MaxConfigBytes` 等限制。
- **不内置镜像源**：镜像源功能按产品要求移除。在线安装只使用 WSL 官方目录（`wsl --list --online` 与 `wsl --install -d <name> --no-launch`，经 `Backend.Install`），不下载 rootfs、不做测速/校验/回退，也不在设置页、发现与安装页保留镜像源入口或 `mirrors.json`。删除相关代码、测试、词条与文档，不留下隐藏开关或死代码。
- **在线安装参数**：安装名称必须通过校验；已存在同名发行版或目标被占用时在调用前拒绝；旧版 WSL 不支持 `--no-launch` 时给出清晰错误。
- **凭据**：不在 `actions.json`、`settings.json` 或日志中保存口令；sudo 只在交互终端运行。
- **桌面集成**：托盘创建失败保留窗口入口；关闭到托盘只在托盘可用时生效；退出时 `quitting` 标志必须放行（`shouldHideOnClose` / `shouldPromptBusyOnClose` 的规则不得回退）。开机自启写入当前用户 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 的 `Lite WSL` 值（静默启动追加 `--minimized`）；设置页与安装向导都会写入，卸载时清除；`--minimized` 启动时窗口以 `Hidden` 创建并只驻留托盘（托盘不可用时回退显示窗口）。安装目录保留 `卸载 Lite WSL.lnk`（`LiteWsl.exe --uninstall`），并加入卸载清理清单。
- **授权**：仓库按 GPL v3 发布；参考项目存在 GPL-3.0 与 BUSL-1.1 元数据冲突，只可参考行为，不得复制其源码、品牌、图标或前端资产；新增第三方依赖或资产需同步更新 `THIRD_PARTY_NOTICES.txt` / `NOTICE`。

## 代码规范

- **常规设置点击即生效**：语言、托盘、通知、开机自启/静默启动、更新开关与外观（主题/强调色/字体）切换后立即持久化并应用，没有底部「保存设置」按钮；写入系统（如自启注册表）失败时必须回滚内存值并显示错误。`a.persistSettings(applyStartup)` 是统一入口，`SaveSettings` 仅用于轮询秒数输入的校验与保存。
- **界面文字走 `a.t("English source text", args...)` / `i18n.TFor(lang, text, args...)`**：键就是英文源文，简体中文译文集中写在 `internal/i18n/zh_cn.go`（上下文消歧用 `a.tc(text, ctx)`，键为 `text|context`）。`TestCatalogComplete` 与 `TestViewI18nKeysExist` 由 `lite-kit/i18n/i18ncheck` 静态 AST 扫描 `internal/` 中的 `a.t` / `a.tc` 字面量，要求译文非空、与源文不同且占位符一致，缺失词条或死键都会失败。不要把中文写死在 View 中；后端错误文本可作为原文展示，但新增面向用户的提示优先入目录。移除功能（如镜像源）时同时删除其对应词条，避免遗留死键。
- **语言约定**：标识符、类型名、API 与 git 提交信息用**英文**；注释与面向本语言用户的项目说明可以用中文，沿用文件内既有风格。注释写完整句子，解释「为什么」和不变量（尤其是锁、代际、取消与失败不回滚等语义）。
- **新依赖要克制**：先看标准库与 MyGo v1.0.0-beta.14 是否已有；引入前说明理由，保持纯 Go、`CGO_ENABLED=0` 可构建，避免引入前端运行时或重型框架；新增或升级依赖时同步更新 `THIRD_PARTY_NOTICES.txt` / `NOTICE` 中的版本与授权文本。
- **测试约定**：
  - 每个领域包（`platform`、`wsl`、`tasks`、`settings`、`config`、`actions`、`i18n`、`theme`）的公开行为都要有单元测试；文件系统测试用 `t.TempDir()`，外部进程用假 `platform.Runner`，网络类逻辑用 `httptest` / 注入假实现。
  - 界面测试用 `ui.NewTesterWith(a.View, w, h, ui.TesterOptions{Dark: ...})` + `fakeBackend` + 临时目录，不触碰真实桌面 API；`a.View` 只挂载一次，状态通过 signal 绑定更新，测试用 `ui.TakeTurn(t)`（并行时）与 `tester.Advance` 推进虚拟时钟，不使用 sleep。测试中的异步操作经 `async` 同步执行，必要时用 `tester.Frame` 刷新帧。
  - 版本一致性由 `internal/app/version_test.go` 守护：`mygo.json`、`settings.versionTag`（中英）、`installer/lite-wsl.nsi`、`scripts/build-installer-nsis.sh` 必须一致；`internal/app/mygo_version_test.go` 守护 `go.mod`、Windows 构建脚本固定的 MyGo CLI 版本与技术文档记录一致。
  - 安全、并发、生命周期改动需补对应回归测试（`safety_test.go`、`poller_test.go`、`tasks/manager_test.go`、`config/config_test.go`、`updater_test.go`）。更新逻辑使用可注入的官方更新器接口测试，不访问真实 GitHub 或替换已安装程序。

## 界面测试与证据

界面改动不能只凭代码判断，必须导出真实 `a.View` 渲染并查看：

```sh
# 导出常规预览（每个主题主页/设置/窄窗/空态/确认框等）
LITE_WSL_PREVIEW_DIR="$PWD/dist/previews" go test ./internal/app -run 'TestExportPreviews|TestExportSetupPreviews|TestWorkbenchV2Previews' -count=1

# 导出设备缩放与减弱动效矩阵（1×/1.25×/1.5×/2× × 浅深 × 中英 × 常规/减弱动效）
LITE_WSL_GALLERY_DIR="$PWD/dist/gallery" go test ./internal/app -run TestGalleryAtDeviceScales -count=1

# 单帧渲染成本基准（预算 16.7 ms，不含原生合成/GPU 呈现）
go test ./internal/app -run '^$' -bench 'Workbench' -benchmem
```

- 预览环境变量未设置时测试会 `t.Skip`，不产生产物；`dist/` 已被 `.gitignore` 忽略，证据文件只留在本地，文档里记录命令与文本结果即可。
- 真实 Windows 窗口截图/帧探针（`-tags frame_probe`、`scripts/capture-*.ps1`）只在需要且用户授权时运行，使用临时数据目录并清理自建进程。
- 每次界面改动后检查：中英文无截断、窄窗可用、浅深主题对比度、发丝线在分数缩放可见、减弱动效下无位移缩放、模态 `Esc` 行为正常、空态/失败态完整。

## 分支与 PR 规范

- **新分支按改动内容命名**：`feat/...`、`fix/...`、`docs/...`；从 `origin/main` 切出。
- **禁止直接推送到 `main`**：推送分支并向 `main` 提交 Pull Request。
- **不自行合并 PR**：创建 PR 后等待人工审阅与 CI 通过，除非用户明确要求，否则不要自行合并。
- **PR 与提交信息**：PR 采用 squash 合并；标题用简洁英文说明改了什么，正文说明修改原因、验证方法与未验证边界（界面变动附预览/截图说明），关联 issue 用 `Closes #123`。提交信息用清晰英文说明改了什么及原因，可沿用现有 `feat:` / `fix:` / `docs:` / `test:` 前缀。
- **提交前自检**：`gofmt -l .` 无输出、`go vet ./...`、`go test ./...`、按需 `-race`、Windows 交叉编译通过；不得通过改 CI 或放宽断言让检查通过。

## 版本与发行（CHANGELOG / Release）

- **版本号唯一来源是 `mygo.json` 的 `version`**（不带 `v` 前缀格式是 `0.2.2`）。发版时同步更新：
  - `mygo.json`、`internal/app/updater.go` 的 `Version`、`internal/app/view_settings.go` 与 `internal/i18n/zh_cn.go` 的 `vX.Y.Z · settings.json`（含 `version_test.go` / `updates_backup_test.go`）、`installer/lite-wsl.nsi` 的 `APP_VERSION`、`scripts/build-installer-nsis.sh` 的兜底版本、`README.md` 的下载段、`docs/releases/vX.Y.Z.md`、`CHANGELOG.md`。
  - 改完后跑 `go test ./internal/app -run TestDisplayedVersionMatchesManifest`。
- **发行说明**（`docs/releases/vX.Y.Z.md`）：标题 `# Lite WSL vX.Y.Z`；说明本轮范围、平台与包名（x64/ARM64）、升级方式与默认安装目录、验证边界（ARM64 未实机验证、未执行的写操作等）。
- **CHANGELOG.md**：按版本倒序，标题 `## vX.Y.Z`；每版用简洁条目说明用户可感知的变化与限制，链接到对应发行说明。只写实际完成的内容，未验证项明确写出。
- **安装包构建**：NSIS 为默认可用路径，采用极薄无界面自解压引导壳（`SilentInstall silent`、`/SOLID lzma` + `DictSize 8`），解压后拉起内置 `LiteWsl.exe --setup` 自研 Arc 安装向导（支持 `/S /D=...` 透传静默安装）；卸载由 `LiteWsl.exe --uninstall` 完成（无需独立 `LiteWslUninstall.exe`，升级时自动清理旧卸载器）。Inno Setup 版本需要 Windows 已安装 Inno Setup 6。构建脚本会做候选构建 → 打包 → 静默安装（可选）→ 哈希核对；不替用户结束进程。

## 文档与路线图

- 维护约定：Arc 风格的设计令牌、布局、动效或组件规范发生变化时先更新 [docs/ARC-DESIGN-SYSTEM.md](docs/ARC-DESIGN-SYSTEM.md) 与本文件的「设计语言（Arc）」；新增验证证据写入 [docs/VERIFICATION.md](docs/VERIFICATION.md)；功能与限制对照 [docs/FEATURE-MATRIX.md](docs/FEATURE-MATRIX.md)；性能数据与命令记录在 [docs/PERFORMANCE.md](docs/PERFORMANCE.md)；用户排错见 [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md)。
- **路线图以 [TODO.md](TODO.md) 为准**，不另建重复清单。当前重点：真实 Windows 真机验收（托盘/通知/多 DPI/毛玻璃/长任务）、性能与采样证据补齐、文档与中间产物保持精简。首版不提供入口的后续范围（OCI/Docker/Podman、LXC、VHD 挂载、重命名、GPU/RDP、注册表安装源管理）不得出现占位按钮或假功能。

## AI 代理工作约定

- **先读后写**：改界面前读本文件的「设计语言（Arc）」、当前 `internal/app/view_*.go`、`design.go`、`motion.go`，并优先查 `github.com/11ximi/lite-ui` 现有令牌/组件/功能块；并确认旧 Tern 参数不再作为依据；改 MyGo API 前查 v1.0.0-beta.14 源码与 `docs/ui/migration.md`；改 WSL 行为前读 `internal/wsl` 与 `docs/FEATURE-MATRIX.md` 的证据边界。
- **完成前验证**：按「常用命令」跑格式、vet、测试、按需 race 与 Windows 交叉编译；界面改动必须导出 PNG 查看。
- **如实报告**：区分模拟验证、headless 渲染与真实 Windows/WSL 验证；未执行或无法执行的步骤明确说明，不把测试通过说成真实系统已验证。
- **只做真实功能**：不做占位按钮、假数据、空壳入口；`--demo` 模拟数据只在显式 `--demo` 时使用。
- **不扩大范围**：不顺手重构无关页面、不更改与任务无关的测试断言；安全与生命周期语义的改动先补回归测试。
- **破坏性操作先确认**：涉及真实 WSL 写操作、用户配置写入、安装包覆盖安装、结束进程、推送到远端或合并 PR，必须获得用户明确授权。
