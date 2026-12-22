# 迁移说明：Rust + Tauri → Go + MyGo

## 结构对照

| 原项目（只读参考） | 本项目 | 说明 |
| --- | --- | --- |
| `src-tauri/src/wsl/executor/wsl_command/real.rs` | `internal/wsl/client.go`、`capabilities.go` | 参数逐项传入，`WSL_UTF8=1`，能力探测后回退 `-d` |
| `crates/wsl-core/src/parser.rs` | `internal/wsl/decode.go`、`parse.go` | UTF-8/BOM/UTF-16LE 解码；名称含空格；本地化状态用 `--running --quiet` 校正 |
| `wsl/import_export.rs` | `internal/wsl/backup.go` | 导入/导出/克隆；导出使用 `O_EXCL`，克隆只用本次临时目录 |
| `wsl/install.rs` | `internal/wsl/install.go` | 在线列表 + `--install -d ... --no-launch` |
| `wsl/executor/terminal/real.rs` | `internal/wsl/lifecycle.go` | 终端 auto/wt/cmd/自定义模板、Explorer、IDE |
| `wsl/resources.rs` | `internal/wsl/resources.go`、`internal/app/poller.go` | 只查询运行中发行版，资源以文字展示 |
| `settings.rs` | `internal/settings/store.go` | 独立数据目录、原子保存、损坏文件备份回退 |
| `actions.rs` | `internal/actions/service.go` | 动作范围、变量、终端执行、JSON 导入导出；不保存口令 |
| 前端 React 页面 | `internal/app/view_*.go` | Native UI，无 HTML/React/IPC |
| Tauri commands | `internal/app/backend.go` | 单一 `Backend` 接口，UI 不拼命令 |

## 有意差异

- 单进程单二进制，无 WebView2、无前端构建链。
- 启动器参数构造集中在 `internal/wsl/lifecycle.go`，未单独建立 `internal/platform/launch_windows.go`；进程创建仍统一走 `platform.Runner`（Windows 隐藏控制台）。
- 未移植原项目的品牌、图标、主题包与前端资产。
- 首版不暴露 OCI/LXC/VHD/重命名/GPU/RDP/注册表安装源等后续功能，避免空壳入口。
- 原项目 `settings.rs` 的配置不自动导入，避免覆盖用户既有状态。

## 行为兼容点

- 目标发行版名称含空格时按列尾解析，不使用简单 `strings.Fields` 取首列。
- 本地化输出可能包含 UTF-16LE；解码后再解析。
- 停止的发行版读取 `wsl.conf` 前必须经界面确认，轮询不得隐式启动发行版。
- 长任务不设置客户端超时；取消仅取消客户端等待，不回滚、不停止 WSL 作业。

## 授权冲突

对记录提交 `b9b45e235829931a0edec50045d47b59c86646d9` 的原始文件重新核实：`LICENSE` 为 GPL-3.0、`package.json` 为 GPL-3.0-only、`src-tauri/Cargo.toml` 为 BUSL-1.1。上游的元数据不一致仍未解决，不能据此声称上游许可已澄清。

Lite WSL v0.1.0 使用本仓库的 GPL v3 文本与对应源码标签发布。当前 Windows 构建只使用 `go.mod` 中声明的 Go 模块，不打包参考项目的 Rust/TypeScript 源码、品牌、图标或资产；MyGo、Go 模块、着色器与 NSIS 运行时的授权全文见根目录 `THIRD_PARTY_NOTICES.txt`，随二进制一起分发。将来若引入上游代码或资产，仍需针对该内容单独核实授权。

## MyGo 0.9.2 → 1.0 界面引擎迁移

本仓库固定 `github.com/egoist/mygo v1.0.0-beta.14`（预发行版本）；构建脚本固定调用同一版本的官方 CLI。MyGo 1.0 用保留式、signal 驱动的原生 `ui` 取代了 0.9 每帧重建的即时模式 API，因此升级不仅是依赖版本号变化。

### 运行模型

- 窗口仍通过 `mygo.WindowOptions.Content = ui.View(...)` 挂载。视图函数改为 `func()`，窗口打开时只执行一次；元素保持身份，直到 `ui.Show`、`ui.For`、`ui.Dynamic` 或注释初始条件将其移除。普通 `if`/`for` 只决定构建时的结构。
- 可变显示状态使用 `ui.NewSignal`、`ui.NewSignalFunc`、`ui.NewMemo` 等；通过给属性传 signal、memo 或获取函数建立绑定，在 `OnClick`/`OnSubmit` 等 handler 中修改状态。视图主体、绑定函数和 goroutine 中都不能写 signal，且不能依赖修改结构体字段后再调用 `Invalidate()` 让视图重跑；`Invalidate` 只重绘，不重新执行视图。
- 外观统一通过 `style` 包的属性表达（约定导入为 `s`）：`.Style(s.Padding(...), s.Gap(...), s.Background(...))`；交互态用 `s.Hover`、`s.Pressed`、`s.Focused` 等属性，组件状态值由 signal/binding 驱动。主题颜色由 `s.Palette` 和现有设计令牌提供，不写死色值。
- 窗口服务通过 `c := ui.Current()` 在视图或 handler 内获取，不能保存到应用状态或在 goroutine 中调用。`c.Size()`、`c.TitleBar()`、`c.Vibrancy()`、`c.WindowActive()` 返回 `ui.Reader`；会变化的尺寸、标题栏安全区与材质状态必须在绑定中读取或显式 `.Get()`。后台结果用 `c.Post`（或窗口 `Update`）回到 UI 线程，signal 只在 UI 主线程写入。
- 输入控件接收 signal；文本通过 `ui.Text(signal)` / `ui.Textf` / 绑定函数更新，不再每帧读结构体指针。元素句柄保持存在时才能在 handler 中调用 `Focus()`、`Bounds()`；视图中的初始自动聚焦使用 `.AutoFocus()`。
- 动效改为 `ui.Animate(&ui.Transition{...})`、`s.Enter` / `s.Exit` 和 `ui.NewAnimated` / `ui.NewAnimatedColor`。默认只动画绘制属性；需要位置或尺寸变化时必须显式设置 `Transition.Position` / `Size`。`NonMotion` 保留颜色与透明度过渡并关闭位移、缩放和弹性，配合 `ReduceMotion` 使用。
- 列表使用 `ui.List(items, key, row)` 等项目集合 API 与 `.Select(signal)`；行函数按 key 保持身份，`ListRow.Index()` / `Selected()` 在绑定中读取。弹窗、菜单和 toast 也必须按 1.0 的 signal 接口迁移，旧的 `*ui.Context`、`ListState`、`Hovered()`、`Clicked()`、`AnimateColor` 等每帧 API 不再可用。

### 升级步骤与验证

1. 将 `go.mod` 与 Windows 构建脚本固定的 MyGo 版本同步到 `v1.0.0-beta.14`，保持 `CGO_ENABLED=0` 与 `-tags mygo_nowebview`；官方 CLI 会注入 `mygo_updates`、生产元数据与 `-H=windowsgui`。
2. 先预览机械改写，再应用后逐项处理残留：

```sh
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 migrate-ui .
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 migrate-ui -write .
```

3. 手动迁移机械工具无法判断的状态、条件结构、输入绑定、动效和组件接口，并清除已解决或不可保留的迁移提示；不得把整窗改成每帧 `Dynamic` 来规避 signal 建模。
4. 按常规运行 `gofmt -l .`、`go vet ./...`、`go test ./...`、按需 `-race` 与 Windows 交叉编译，并运行 MyGo 1.0 静态检查：

```sh
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .
```

5. headless 测试通过 `ui.NewTester` / `ui.NewTesterWith` 驱动真实视图；时间用 `Tester.Advance` 推进，不 sleep。并行测试涉及 tester 或 signal 时先调用 `ui.TakeTurn(t)`，并检查 `Tester.Untracked()`、`StaticEffects()` 等信号错误报告。

### 版本与验证边界

`v1.0.0-beta.14` 仍处于 1.0 预发行阶段，公开 API 可能在 1.0 正式版前调整；升级其他 MyGo 版本时继续同步依赖、构建 CLI、文档与版本一致性测试。自动化与 headless 测试不代替真实 Windows 上的原生窗口、毛玻璃材质、高 DPI、托盘与更新安装验证；实际已执行的命令与未验证项以 [VERIFICATION.md](VERIFICATION.md) 为准。
