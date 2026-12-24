# Lite WSL Arc Design System

Lite WSL 的界面采用 **Arc / Zen 浏览器风格** 的原生桌面设计语言：外层壳层（隐藏标题栏、竖向侧边栏与底部状态条）融为一体，右侧是圆角、略微抬升的内容卡片；整体安静、轻盈、高密度但克制。

本文件是当前唯一的界面设计规范（旧 Tern 规范已清理）。

## 1. 表面层级与令牌（`github.com/11ximi/lite-ui/tokens`，`internal/app/design.go` 薄适配）

所有页面代码必须在 UI 主线程内通过 `d := design()` 获取 `designTokens`，再以 `s.Background(d.Surface)` 等样式属性应用到元素，禁止写死色值或直接判断主题名取色。MyGo 1.0 的样式是 `github.com/egoist/mygo/style` 包的属性（约定导入为 `s`）；颜色仍以这里的主题令牌为唯一来源，通过绑定或条件样式跟随后续状态变化。

| 令牌 | 含义 | 用途 |
| --- | --- | --- |
| `Shell` / `Sidebar` | 窗口外层壳层底色 | 顶栏、竖向侧边栏、卡片外边距、底部状态条；无材质时为中性主题壳层（`sidebarSurface` 仅混入 4%/2% 强调色），Vibrancy 可用时由 `shellChrome` 提供中性半透明玻璃（Dark 0.16 / Light 0.60） |
| `WorkspaceBg` / `Canvas` | 内容工作区底色 | 右侧圆角内容卡片（`workspaceRadius = 12`）；当主题的 `Page` 与 `Sidebar` 亮度接近时自动微调以保持层级 |
| `Surface` / `Panel` | 内容卡片内部容器 | 仪表条、设置分组卡片、表单面板 |
| `SidebarActive` | 侧边栏选中态 | 深色为柔和亮阶胶囊；浅色为纯白卡片并附轻阴影 |
| `CardBorder` / `Line1–Line4` | 1 DIP 发丝线 | 在 1× / 1.25× / 1.5× / 2× 分数缩放下保持可见（由 `TestHairlinesSurviveFractionalScaling` 守护） |
| `Text` / `Text2` / `Text3` / `Text4` | 4 级文本层级 | 主文字 ≥ 7:1（内置主题），次文字与语义文字 ≥ 4.5:1；`Text2` / `Text3` 在顶栏、侧栏、页脚所在的混合壳层（`sidebarSurface`）上同样 ≥ 4.5:1（由 `TestThemeContrast` 守护） |
| `Accent` / `AccentFill` / `AccentSoft` | 强调色 | 仅用于主按钮、开启态开关、焦点环、当前激活图标与状态圆点；`OnAccent` 自动按对比度取白/黑 |
| `Success` / `Warning` / `Danger` | 语义状态色 | 运行态、过渡/未保存提示、危险操作与错误横幅；均配文字或图标，不只依赖颜色 |

内置主题只有 `internal/theme/builtin.go` 的 `Arc Dark` 与 `Arc Light`（模式：跟随系统 / 浅色 / 深色），默认 `theme.Default`（Arc Dark）；不再内置第三方编辑器/终端主题，未知或旧主题 ID 回退默认。个性化通过强调色（8 个预设或自定义 `#RRGGBB`）与界面字体完成。页面不直接判断主题名；MyGo 1.0 中会变化的主题、窗口材质与尺寸通过 `s.Palette` 或 `ui.Reader` 绑定读取，不在视图主体只读一次。

## 2. 壳层与布局

- **隐藏标题栏（36 DIP）**：保留 Windows 原生边缘、阴影与右上角三键；最左上角展示真实应用图标与名称，侧栏展开时折叠开关对齐 228 DIP 侧栏右缘；通过 `c.TitleBar()`（`ui.Reader[ui.TitleBar]`，在布局绑定中读取或在布局计算时显式 `.Get()`）的 `Right` 严格预留安全区，并在可拖动区域调用 `DragWindow()`；宽度 ≥ 900 时居中展示 `Ctrl+K` 命令栏胶囊，窄窗回退为搜索图标按钮；宽窗且侧栏展开时右侧仅保留刷新、关闭 WSL 与设置，窄窗或折叠侧栏时补充安装/导入导出/自定义动作图标。
- **竖向侧边栏（228 DIP）**：直接画在壳层上，不加厚重分隔线。包含搜索框、状态筛选、虚拟化可折叠分组列表（运行中 / 已停止 / 其他；子项缩进并配连续 1 DIP 树形竖引导线，选中项点亮强调色，已停止项使用空心圆点与较淡文字）与底部功能入口（在线安装、导入/导出、自定义动作；任务活动统一由右下角状态栏进入）。`Ctrl+B` 折叠后，指针悬停窗口左缘 8 DIP 区域可平滑滑出毛玻璃悬浮侧边栏。
- **透明玻璃为核心**：系统材质可用时窗口以半透明玻璃透出模糊的桌面/应用背景为主体，主题色只作低饱和染色点缀；强调色用于主按钮、文字高亮、开启态开关、焦点环、选中态与状态圆点等前景元素，不用于大面积背景染色。玻璃层级：壳层 Dark 0.16 / Light 0.60（中性玻璃基色去主题色偏，浅色再向白混合 18%，避免叠在偏暗桌面材质上显灰）、工作区 0.52/0.64（中性、不混强调色）、设置页 0.72/0.82、模态 0.85/0.88、模态侧栏 0.85/0.89；无材质环境回退到不透明主题色。
- **右侧圆角内容卡片**：以 `applyWorkspaceCard` 渲染（12 DIP 圆角、1 DIP 边框、轻阴影）；顶区收紧为 2 行（第 1 行：身份 + 状态胶囊 + 默认徽标 + 终端/启停/重启；第 2 行：左侧无框图标标签 `资源监视 / 配置 / 管理` 与右侧 `资源管理器 / IDE 打开目录` 统一 28 DIP / 13px / 14px 图标样式）。切换发行版或页面仅更新卡片内部，外层壳层静止。
- **侧栏页脚状态条（26 DIP）**：位于左侧边栏底部（不再使用横跨全窗的底部状态栏）——左侧仅显示状态圆点与 WSL 版本/状态，右侧仅显示「任务活动」（仅在有运行中/失败任务时展示计数、进度与取消按钮）。
- **最小窗口（960×640 DIP）**：与双栏断点（960 DIP）对齐，始终保持双栏 Arc 布局（在 1080p 150% 缩放下仍完整适配）。

## 3. 浮层、命令栏与 `Esc` 逐层关闭

所有模态与弹出层均通过 1.0 的 `ui.DialogBase` / `ui.Dialog`（可见性由 `*ui.Signal[bool]` 或显式 `ui.Show` 信号控制，不使用旧式本地布尔指针）与 `glass.Blur` + `modalGlassBg` 渲染，统一焦点管理与遮罩点击关闭；`Esc` 在 handler 中修改对应信号/状态，严格按以下顺序逐层收起：

1. 行内更多菜单
2. 确认弹窗（注销、关机、停止、清空、放弃未保存修改、退出确认）
3. 资源详情弹窗（CPU / 内存）
4. 全局命令栏（`Ctrl+K`）
5. `.wslconfig` 直接文件编辑面板
6. 自定义动作编辑弹窗
7. 设置双栏模态窗（`Ctrl+,`）
8. 折叠侧边栏悬停滑出层
9. 窄窗工作区返回目录
10. 目录搜索关键字

## 4. 动效规范（`github.com/11ximi/lite-ui/motion`，`internal/app/motion.go` 别名）

- 所有时长与曲线收口到 `lite-ui/motion`（本仓库 `motion.go` 别名）；MyGo 1.0 使用 `ui.Animate(&ui.Transition{...})`、`s.Enter` / `s.Exit` 与 `ui.NewAnimated` / `ui.NewAnimatedColor`，默认只动画绘制属性，需要位置或尺寸变化时显式声明 `Transition.Position` / `Size`。进场轻盈、离场更快：
  - 悬停颜色：0 ms 移入、150 ms 移出渐隐（`NonMotion: true`，由 `s.Hover` 等状态属性触发）
  - 按压缩放：0.97 微缩，100 ms 压下、300 ms 弹回（状态样式结合动画属性）
  - 居中模态：260 ms 进 / 130 ms 出
  - 命令栏：200 ms 进 / 110 ms 出
  - `.wslconfig` 编辑层：260 ms 进 / 140 ms 出
  - 悬停侧边栏：200 ms 进 / 130 ms 出
- **减弱动效**：当 `c.Preferences().ReduceMotion` 为真时，保留颜色/透明度过渡，关闭位移、缩放与弹性（`NonMotion: true`，由 `motion_accessibility_test.go` 守护）。

## 5. MyGo 1.0 实现约束

- 视图与组件函数只在挂载时执行一次；界面状态必须由 `ui.Signal` / `ui.Memo` 或应用持有的 signal 驱动，元素属性通过值、signal/memo 或读取函数绑定。不要通过每帧重建整页或只调用 `Invalidate()` 刷新内容。
- 结构变化使用 `ui.Show`、`ui.For` / `ui.ForStore`、`ui.Dynamic`；`For` key 必须来自条目的稳定标识，不能使用常量或条目地址。列表、表格与分组集合使用 MyGo 1.0 的数据驱动控件。
- 样式写成 `style` 属性，交互态写成 `s.Hover`、`s.Pressed`、`s.Focused`、`s.Disabled` 等状态属性；主题令牌保持现有 Arc 语义，不引入与主题无关的固定颜色。
- 窗口服务在视图或 handler 内用 `ui.Current()` 获取，不能存入应用状态或在 goroutine 中调用；后台结果经 `c.Post` / `Window.Update` 返回 UI 主线程，只有主线程写 signal。
- 有风险的可视改动必须用 headless `ui.NewTester` 测试驱动真实交互，并用导出预览 PNG 人工检查；MyGo 1.0 的 `Tester.Advance` 驱动虚拟时钟，输入步骤自动推进 16 ms，不依赖墙钟 sleep。
