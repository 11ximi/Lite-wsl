# UI 产品评审与主页工作台交付

本轮对应 TODO 2：先交付“发行版主页主从工作台”切片，再完成设置分类与主题令牌收敛，并安装到本机。先由产品经理 agent 只读评估，再由主助手实施；产品经理对修改后的代码与实际 View 图片提出问题并复核，最终判定该切片通过。该判定不代表全部 UI 已完成精调。

## 原界面的评估

结论：控件和设置弹窗具备部分 Tern 特征，但主页的信息架构偏离既定方向。

| 问题 | 修改前的依据 | 用户影响 |
| --- | --- | --- |
| 缺少直达目录，详情通过模态打开 | `dist/previews-before/wslui-home-dark.png`、`wslui-detail-fastfetch-dark.png`；原 `App.View` 调用详情模态 | 查看配置、切换发行版需要反复开关详情，目录被遮挡 |
| 卡片重复展示资源，停止比终端更显眼，注销与高频动作并排 | 修改前深浅色主页图片 | 信息扫描和操作层级不符合开发工作台用途 |
| 标题栏之外另有命令顶栏；动作和任务主要依赖无文字图标 | 原 `viewCommandDeck` 与主页图片 | 占用垂直空间，次级功能不易发现 |
| 设置内部有待收敛的细节 | `wslui-settings-modal-dark.png` 与 `view_settings.go` | 主题名称较长时截断、分类内容重叠、干净态仍有主色保存按钮 |

参考优先级为项目的 [Tern 主规范](TERN-DESIGN-SYSTEM.md)、本机 Tern，再结合系统平台导航原则。只读核实 `/home/suyu/.local/share/tern/build/tern` 内嵌 CSS：主 chrome 字号 13px、常规控件 28px、目录行 32px、分组头 26px、搜索框 28px。未复制 Tern 源码或资产。

主规范和本机 Tern 存在具体尺寸差异，例如设置标题与目录行高；不能把文档中的每个数值当作本机 Tern 的事实。最初一轮为限定改动范围曾保留暖琥珀强调色；收尾轮已按主规范 §3.1 改为 Tern 默认中性黑与蓝色强调，见下文。

辅助参考：

- [Microsoft NavigationView](https://learn.microsoft.com/en-us/windows/apps/develop/ui/controls/navigationview)：按窗口宽度适应导航形态，保留内容空间。
- [Apple Sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars)：分组目录、可隐藏导航、简明的层级。
- [Apple Modality](https://developer.apple.com/design/human-interface-guidelines/modality)：模态适用于受限任务，常规导航应保留上下文。

## 已交付的行为

- 宽度 ≥1000px：216px 常驻目录，搜索、状态/WSL 版本筛选、运行中/已停止/其他状态分组与计数、默认星标、可折叠分组。单击直接切换右侧工作区。
- 宽度 <1000px：默认整页目录；单击进入工作区。左上返回或 Esc 返回目录，保留搜索和选中。搜索清空发生在目录中，避免 Esc 清除工作区后隐藏的筛选条件。
- 标题栏集成品牌、页面上下文及全局入口，严格预留原生窗口按钮区域；移除独立命令顶栏的主流程调用。目录底部提供在线安装、导入/导出、自定义动作、任务活动四个文字入口。
- 工作区包含身份、运行状态、终端主操作、次级启停/重启/目录/IDE/更多操作，以及概览、配置、管理三个标签页。配置与管理复用现有业务流程。
- 概览使用一体化四列统计条，20px 数值、完整微进度轨道。负载只显示首个值，其余信息放在提示中；明确说明共享内存、df 与 VHD 的区别、load 与 CPU 使用率的区别。系统信息/Fastfetch 改为次级展开内容。
- 注销保留在更多菜单与管理区，继续要求输入目标发行版名称。配置未读取、读取失败、切换目标时仍禁止保存。
- Ctrl+K、非输入态 `/` 聚焦搜索；Ctrl+B 折叠/恢复目录；目录上下键按分组顺序选择并滚入视口。输入框聚焦时不会劫持上下键。
- 状态栏去掉重复运行状态，显示任务阶段和快捷键提示。窄窗使用 `F5 · Ctrl+,` 简写，隐藏易挤占空间的默认名称；完整信息仍在目录和工作区内可见。演示截图明确显示“演示模式”。

## 收尾轮：设置、主题与安装

- 设置左栏“常规 / 外观 / 外部工具 / WSL 全局配置”互斥：只有输入搜索词时才跨组显示；语言开关归入常规；左栏与右栏使用同一词条，不再出现两个分类名。
- 主题卡删除重复的 `Dark`/`Light` 角标与 10px 低对比小字，名称按可用宽度在 2 列与 3 列间响应式排布并带完整名称提示；8 张卡片（Tern Dark、Tern Light + 6 套经典主题）保留。
- 设置未修改时不再渲染主色“保存设置”与“还原”；出现未保存修改才显示保存条，保存成功后回到干净状态。`WSL 全局配置` 的保存针对配置文件，保持常驻。
- `Tern Dark` 改为规范 §3.1 的中性深色（`#08080A / #0F0F12 / #161619 / #1D1D21`）与蓝色强调 `#5A8CFF`；填充色按白字 4.5:1 自动加深，实测 4.86。浅色主按钮填充由强调色派生并检查文字对比度。6 套经典主题未改。
- 控件强调底色改用主题填充色，避免蓝色背景配白字只有 3.17:1 的对比度；焦点色仍使用 Accent。
- 安装页与备份页统一 `Gap 14`、发丝线分组与页头；安装按钮改为主色。
- 删除主路径已停用的旧卡片、命令顶栏、详情模态代码（`viewDistroCard`、`cardPrimaryAction`、`cardMetricCell`、`cardIconBtn`、`viewDetailModal`、`viewDetailOverview`、`viewCommandDeck`、`ternDeckButton`），避免死代码被误接回；`view_distros.go` 由原始 724 行收敛为约 160 行。

主题/设置/安装页的真实 View 截图在 `dist/previews-finish/`（92 张，含 8 套主题 × 中英 × 主页/目录/工作区/配置，以及设置三分类、安装、备份、确认、任务、空态）。

## 本地安装

本机没有安装 Inno Setup，因此新增 `installer/lite-wsl.nsi` 与 `scripts/build-installer-nsis.sh`，用已安装的 NSIS 3.13 生成安装包并静默安装：

```bash
bash scripts/build-installer-nsis.sh       # 生成并安装到 D:\YiXiMi
LITE_WSL_INSTALL_DIR=/mnt/d/Other bash scripts/build-installer-nsis.sh
```

- 安装目录 `D:\YiXiMi`（`D:\YiXiMi` 此前不存在，本轮按应用的既有默认路径创建）。
- 安装前解析 `tasklist` 判断目标 exe 是否在运行，被占用时中止，不结束用户进程（首版用独占写入检测，会在静默模式误判并中止，已改）。
- 静默安装显式传 `/D=<安装目录>`，不依赖旧注册表里的安装路径。
- 安装后校验 `D:\YiXiMi\lite-wsl.exe` 与 `dist/candidate/lite-wsl.exe` 的 SHA-256 一致。
- 创建开始菜单与桌面快捷方式、卸载程序的卸载注册项，并刷新图标缓存。

安装结果（本轮实测）：

| 项目 | 结果 |
| --- | --- |
| 安装包 | `D:\YiXiMi\LiteWSL-Setup-0.1.0.exe`，9,586,099 字节 |
| 安装包 SHA-256 | `34bcf1a373cf95a8c9a9a5bc5174586bf94b7f27ceec6b887e83dca8d0e02df8` |
| 已安装 exe | `D:\YiXiMi\lite-wsl.exe`，19,906,048 字节 |
| 已安装 exe SHA-256 | `afae41f66ba7cf0e711f5e14fb1cbf2012a93f885dd26dcbe04be3a46b1affe7`，与候选构建一致（脚本内断言） |
| 开始菜单 / 桌面快捷方式 / 卸载项 | 均已创建，卸载项版本 0.1.0 |
| 真实数据启动 | 窗口标题 `Lite WSL`，读取到 archlinux（运行中、WSL 3.0.5.0、1 个发行版） |
| 隔离演示启动 | `--demo --data-dir` 独立目录，捕获后清理，未触碰真实数据 |

真实窗口截图：[Windows 已安装程序（真实 WSL 数据，最终构建）](../dist/previews-finish/windows-installed-final.png)、[Windows 已安装程序（演示数据）](../dist/previews-finish/windows-installed-demo.png)。`-demo` 与真实模式分别验证过一次；演示进程结束后已清理，真实实例保持运行供查看。

## 产品复核记录

收尾轮产品经理复核结论为“通过”，剩余三条非阻断备注已处理或记录：外观/外部工具页删除与标题重复的分组标签；深色主按钮自动加深的规则补进 `docs/TERN-DESIGN-SYSTEM.md` §3.2；安装页多个主色按钮按用户要求保留。

产品经理首轮复核为“有条件通过”，指出窄窗 Esc、资源条、系统信息入口需要收口。主助手修复并补齐截图后，产品经理最终判定“通过”。

设置页初始视口中出现半行内容曾被怀疑为保存栏遮挡。实际滚动到底后，800×600 和 1220×800 的末行均完整显示在保存栏上方；对应测试与截图通过，产品经理撤回该缺陷判断。设置内部未因此扩大修改。

产品经理最终直接查看 8 张图片，覆盖宽窗深浅/中英、窄窗目录、英文工作区与配置、注销确认、两种尺寸的设置滚动底部。其余导出图片不能视为已经逐张人工验收。

## 验证与预览

图片全部来自同一个 `App.View`、隔离测试后端与临时设置目录，不运行真实 WSL 操作。

```bash
go test ./... -timeout 120s
go vet ./...
go test -race ./internal/app ./internal/i18n -timeout 180s
LITE_WSL_PREVIEW_DIR="$PWD/dist/previews-workbench" \
  go test ./internal/app -run '^TestExportWorkbench($|States$)' -count=1
LITE_WSL_OUT_DIR=dist/candidate ./scripts/build-windows.sh
```

全量测试与 vet 通过。新增回归覆盖 8 套主题 × 中英 × 800/1200px 的动作可达性与配置禁存、实际主按钮颜色与对比度、窄窗返回、键盘搜索、200 行虚拟目录选择后自动滚动、分组折叠、配置目标切换、未知状态计数、长名称状态栏边界。

`dist/previews-workbench/` 包含 64 张主题/语言/页面组合与 20 张状态图片。示例：

- [宽窗深色主页](../dist/previews-workbench/home-dark-zh-1200x840.png)
- [宽窗浅色英文主页](../dist/previews-workbench/home-light-en-1200x840.png)
- [800×600 目录](../dist/previews-workbench/directory-dark-zh-800x600.png)
- [800×600 英文工作区](../dist/previews-workbench/workspace-light-en-800x600.png)
- [800×600 配置](../dist/previews-workbench/config-dark-en-800x600.png)
- [800×600 注销确认](../dist/previews-workbench/state-confirm-800x600.png)
- [800×600 设置滚动底部](../dist/previews-workbench/state-settings-bottom-800x600.png)

发行前候选文件为 `dist/candidate/lite-wsl.exe`，`mygo_nowebview` 构建通过。上文哈希和安装截图记录的是本地验收构建；正式发行资产与校验值见 [v0.1.0 发行说明](releases/v0.1.0.md) 和 GitHub 发行页。

Windows 上使用隔离数据目录启动候选 `--demo`，核对进程拥有的窗口标题为 `Lite WSL`，通过 `PrintWindow` 捕获本应用窗口并实际查看，见 [Windows 原生演示窗口](../dist/previews-workbench/windows-owned-window.png)。窗口、目录/工作区和原生三键均实际渲染。结束后仅清理自己启动的演示进程与临时数据目录。首次屏幕区域抓取未得到有效应用画面，已丢弃，未作为验收依据。竞态检查最终通过：`internal/app` 117.434s、`internal/i18n` 通过，退出码 0，完整输出保留于 `dist/race-check.log`。先前两次同步运行遇到工具的 60 秒限制（原始报错 `Command timed out after 60 seconds`），不作为测试通过证据；最终改用后台记录日志完成同一全包检查。

## 后续仍需完成

- 主题弹窗宽 780px、高度自适应 420–600px，与规范 §7.1 的 820×580 仍有差异，按现状记录。
- 主规范里的部分数值（设置标题、目录行高、遮罩色）与本机 Tern 实现不一致，需一次性对齐文档。
- Windows 多 DPI、DirectWrite、毛玻璃与动效帧率的专项验收。本轮模拟后端测试不能代替这些实机结论。
- 安装包卸载项显示名为英文，向导为中文；后续可统一。

# v0.2.0 镜像源安装评审

本轮新增「镜像源安装」界面（安装页分段 + 镜像源配置设置分类），由独立产品经理 agent 做两轮只读评审：先看实际 `App.View` 渲染与代码，再由主助手修改后复核。评审稿保存在会话产物中，此处记录结论与处置。

## 第一轮：有条件通过

阻断项：

1. 发行说明承诺的「回退记录」在界面里没有渲染路径——`state.Failures` 只写不读，`mirror.fallbackNotice` 无人引用。
2. 图集是旧构建产物：设置页底栏显示 `0.1.0`，与 `mygo.json` 的 `0.2.0` 及 `TestDisplayedVersionMatchesManifest` 矛盾。
3. 本轮新增的核心状态（测速结果与推荐源、未知总长度、导入中、完成、失败）没有任何截图，无法验收「状态完备且不误导」。
4. 设置页 JSON 编辑器一打开就停在文档中段，首行被上边框裁掉半行。

## 处置

- 进度区块逐条渲染 `state.Failures`（告警图标 + `mirror.fallbackNotice` + 源错误原文），并加回归测试 `TestMirrorPageKeepsFallbackHistoryAndDropsCancelHintWhenIdle`。回退记录保留到下一次安装开始，不再在导入开始时清空。
- 图集用当前构建重出，共 130 张；新增 `mirror-probed`、`mirror-unknown-length`、`mirror-importing`、`mirror-done`、`mirror-failed` 五个场景，并给下载态注入测速结果与真实运行任务。
- 镜像配置编辑器增加一次性回顶请求（`editor(..., resetTop)` + `MirrorCaretTop`），切换分类、展开配置、重置内置源都会回到首行；同时显式设置正文色，浅色不再出现代码文字比说明文字更淡。回归：`TestMirrorEditorReturnsToTopAndResetStatesItsEffect`。
- 「填入内置配置」后给出「已填入内置配置，保存后生效」提示；完成后只显示「已写入 341.0 MiB」，不再重复阶段名。

## 第二轮：通过（可发布）

四个阻断项均判定已解决。剩余为 P2：回退记录生命周期与文案自洽、完成态重复文案、英文图集里夹具传入中文阶段串、B4 缺少像素级回归、README 仍指向 v0.1.0、`internal/tasks` 注释错位。这些已在本轮修正（README 与发行说明改到 v0.2.0、阶段串走 `i18n.T`、注释归位、回退记录生命周期统一）。

未采纳/延后并记录到 `TODO.md` 的两项系统性问题：

- 分段控件（安装页与主页一级 Tab）未统一为规范 §7.4 的共用外框 + 内部竖线，深浅主题未选中项表现不一致，应抽组件一次改完。
- 长页底部为硬切，缺少滚动提示；既有裁定为「可滚动不算缺陷」，本轮不推翻。

截图无法判断、仍属未验证：键盘焦点顺序、真实动效手感、超长错误原文在 760 宽下的换行。

发布后补充的真实窗口验证（详见 `docs/VERIFICATION.md`）：

- UI Automation 枚举真实窗口 70 个元素，按钮/列表项/文本框分别暴露 `Invoke`/`ScrollItem`/`Value` 模式，名称可读；用 UIA `Invoke` 命中「设置」打开面板并 `PrintWindow` 截图，确认设置分类、开关与 `版本 0.2.0` 在真实 DirectWrite 下正常——上一轮列为「无法从截图判断」的可达性有了一半实证（可见名称与可编程调用；焦点顺序仍需人工键盘验收）。
- 真实窗口帧节奏 p50 18.0–19.2 ms、p95 20.8–22.7 ms（约 51–55 fps）。该机器 Windows「动画效果」关闭，实际走减弱动效路径，因此没有观察到过渡动画；这是系统设置。
- 覆盖安装后以真实数据启动，识别到用户实际发行版与实时资源数值，截图见 `dist/win-installed-realdata.png`。
