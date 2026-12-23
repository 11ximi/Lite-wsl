# 性能与生命周期记录

本文件记录可复现的命令与原始数据，不是性能承诺。`dist/` 已被 `.gitignore` 忽略，因此文中引用的
JSON/pprof 只存在于本地工作区，仓库里只有命令与文本结果；换机器重跑会得到不同数字。

环境（本轮）：WSL2 Linux 6.18.58.1-microsoft-standard-WSL2，Go 1.27.4 linux/amd64，
AMD Ryzen 5 PRO 6650U（12 线程），Windows 11 宿主。Windows 侧采样使用同一台机器的
`dist/perf/lite-wsl.exe`（`GOOS=windows` 交叉编译，`-tags mygo_nowebview -ldflags '-H=windowsgui' -trimpath`）。

## 1. 可重复的 Go benchmark（Linux/WSL）

```bash
# 原始输出：dist/perf/benchmarks.txt（本地件）
go test ./internal/wsl ./internal/app -run '^$' -bench . -benchmem -benchtime=300ms -count=5

# 只看本轮关注的场景
go test ./internal/wsl -run '^$' -bench 'ParseVerbose|Names|DecodeUTF16|BatchResources' -benchmem
go test ./internal/app -run '^$' -bench 'Workbench|ResourceSnapshot' -benchmem
```

取 5 次运行的中位数（括号内为 min..max）：

| 场景 | ns/op（中位） | 分配/op |
| --- | ---: | ---: |
| 200 行 `--list --verbose` 解析（`BenchmarkParseVerbose`） | 66,344（55,610..86,228） | 73,113 B / 613 |
| 200 行 `--list --quiet` 名称解析（`BenchmarkNames`） | 6,954（6,635..7,432） | 12,736 B / 8 |
| 200 段 UTF-16LE 中文解码（`BenchmarkDecodeUTF16`） | 48,458（46,634..53,102） | 63,616 B / 10 |
| 资源快照：200 个发行版、100 个运行中，100 次串行采样（`BenchmarkBatchResources`，假 Runner；运行状态复用 List） | 237,939（188,621..262,639） | 126,665 B / 1,242 |
| 实际 View：10 行（`BenchmarkWorkbench/10`，headless 帧重建） | 295,669（285,695..321,065） | 4,712 B / 105 |
| 实际 View：50 行 | 308,505（301,834..369,921） | 5,956 B / 119 |
| 实际 View：200 行 | 356,119（331,336..484,039） | 9,018 B / 121 |
| 无变化资源快照应用：10 行（`BenchmarkResourceSnapshot/10`） | 236（216..260） | 48 B / 2 |
| 无变化资源快照应用：50 行 | 225（217..280） | 48 B / 2 |
| 无变化资源快照应用：200 行 | 235（197..263） | 48 B / 2 |

解读：

- `BatchResources` 的 0.2ms 是**进程内**开销（解码、切分、解析）。真实代价在 `wsl.exe` 进程启动
  （每次采样一次 shell，串行）；这里无法用 Linux benchmark 度量，别把 0.24ms 当成真实轮询耗时。
  真实 Linux 侧采样脚本本身在宿主机实测（10–15 次运行，`sh -c resourceQuery`）：旧脚本中位 61 ms，
  合并后的单 `awk` 脚本中位 20 ms（同一台机器、同一次测量；输出从 4487 B 降到 3066 B）。
- 无变化快照应用与行数无关（≈230ns）：`ApplySnapshot` 在等值判断处直接返回 false，不重建资源标签、
  不要求重绘，这就是 5 秒轮询的稳态路径。
- 200 行 View 只比 10 行多 0.1ms 左右、分配只多 4.3KB：`ui.List` 只构建可见行，
  `TestLargeListBuildsOnlyVisibleRows` 校验可见区域不超过 20 行且末行不会被构建。

## 2. Profile 证据

```bash
go test ./internal/app -run '^$' -bench 'BenchmarkWorkbench/200' -benchtime=2s \
  -cpuprofile dist/perf/ui-cpu.pprof -memprofile dist/perf/ui-mem.pprof
go tool pprof -top -nodecount=15 dist/perf/ui-cpu.pprof
```

本轮 top（`dist/perf/ui-cpu-top.txt`）：`ui.(*Painter).element` cum 39.5%、
`ui.flexLayout` 16.4%、`ui.(*Painter).textForeground` 23.8%、`ui.(*engine).commitElement` 12.1%；
`app.(*App).View` cum 21%，其中 `viewDistros` 16.4% 基本都花在 mygo/ui 的布局与绘制里。

结论：热点在 MyGo UI 渲染层，不在本仓库的解析/轮询/资源代码里。**没有 profile 证据的部分不做优化**；
本轮对 poller 与 task manager 的修改只针对行为缺陷（见第 4 节），不是凭感觉提速。

## 3. Windows demo 只读采样

脚本：`scripts/measure-demo.ps1`。它只测量自己 `Start-Process` 捕获的 PID，用独立临时数据目录，
结束后按 PID + 开始时间核对并结束自有进程；不按程序名结束用户实例，不写 `D:/YiXiMi`，
`--demo` 模式不访问、不启停任何真实发行版。本轮新增：记录被测二进制的 SHA-256（`SourceSha256`），
可用 `-ExpectedSha256` 强制校验，避免把旧候选的数据当成新候选。

```bash
mkdir -p dist/perf
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags mygo_nowebview \
  -ldflags '-H=windowsgui' -trimpath -o dist/perf/lite-wsl.exe .
sha256sum dist/perf/lite-wsl.exe   # dc6de0a7c4ea63c54341814247eba86d76da793c2d76c812371f282473a92616

/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe -NoProfile -ExecutionPolicy Bypass \
  -File "$(wslpath -w "$PWD/scripts/measure-demo.ps1")" \
  -Executable "$(wslpath -w "$PWD/dist/perf/lite-wsl.exe")" \
  -Output "$(wslpath -w "$PWD/dist/perf/windows-demo.json")" \
  -StageToTemp
```

本轮结果（`CapturedAt=2026-12-09T11:12:19Z`，`OwnedPID=8872`，采样间隔 250ms，每阶段约 4 秒）：

| 阶段 | 样本 | CPU 单核均值 | working set 末值 | private 末值 | threads | handles |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| initial | 15 | 1.94% | 54.73 MiB | 82.73 MiB | 29 | 1168 |
| steady | 16 | 1.86% | 56.62 MiB | 87.84 MiB | 31 | 1181 |
| hidden | 16 | 0.00% | 56.63 MiB | 87.84 MiB | 31 | 1181 |
| refresh（F5） | 16 | 0.00% | 56.63 MiB | 87.84 MiB | 31 | 1181 |
| toggle（同窗口隐藏/显示） | 16 | 0.00% | 56.66 MiB | 87.80 MiB | 31 | 1181 |

同一哈希的第二次运行（`dist/perf/windows-demo-2.json`，`OwnedPID=19372`）：

| 阶段 | 样本 | CPU 单核均值 | working set 末值 | private 末值 | threads | handles |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| initial | 15 | 0.36% | 53.98 MiB | 82.43 MiB | 28 | 1158 |
| steady | 16 | 0.00% | 54.01 MiB | 82.47 MiB | 29 | 1161 |
| hidden | 16 | 0.00% | 54.03 MiB | 82.49 MiB | 29 | 1161 |
| refresh（F5） | 16 | 0.00% | 54.19 MiB | 82.53 MiB | 29 | 1163 |
| toggle | 16 | 0.40% | 54.24 MiB | 82.53 MiB | 29 | 1163 |

启动端点：第一次 **6,394 ms**，第二次同哈希 **206 ms**。端点是 `Start-Process` 调用前到
`MainWindowHandle` 首次非零，**不是**首个可交互帧，也不是冷启动到首帧；`-StageToTemp` 的复制发生在计时之前，
所以两次都从 NTFS 临时目录启动、都不含 UNC 开销。30 倍差异说明这个端点被文件缓存/安全软件扫描主导
（首次是新复制的 17 MB exe），**不能拿单次样本当启动性能**。两次运行结束后复查：没有遗留的 `lite-wsl` 进程，
`%TEMP%\lite-wsl-probe-*` 目录已清空。

清理的边界（本轮实测）：`finally` 覆盖正常结束和脚本内 `throw`；如果 PowerShell 本身被强杀
（例如把输出接到 `head` 后管道提前关闭、或超时工具杀掉进程），`finally` 不会执行，demo 进程会残留。
本轮复现过一次，按 PID + 完整路径核对（确认是 `dist/perf/lite-wsl.exe` 的自有探针）后才结束，
并删除对应的 `lite-wsl-probe-*` 目录。使用脚本时请让它在自己的终端里跑完，不要强杀。

限制：每阶段只有 15–16 个样本、总时长约 20 秒，不能证明无泄漏；0% 只表示该窗口内未观察到 CPU 时间增长，
不证明没有后台工作。demo 只有 3 个模拟发行版，未覆盖真实 50 个运行发行版的资源轮询、
真实安装/导入长任务、GPU 呈现与高 DPI 交互延迟。

## 4. 本轮修复的缺陷（都有回归测试，先在旧实现上失败）

`internal/app/poller.go`：

1. 父上下文取消后循环已退出，但 `Active()` 仍返回 true（`stopped=false`）。现在循环退出时按代际收尾，
   `Active()` 不再撒谎，且退出后仍可重新 `Start`。
2. 停止状态下 `Refresh()` 会把唤醒留在缓冲区，重启时先立即抓取一次、再被陈旧信号触发第二次
   （实测启动后 100ms 内 2 次抓取）。现在停止状态不排队，`Start` 也会清空遗留信号。
3. `Configure(0, …)` 会得到 0 间隔的 `time.Timer`，等于连续启动 `wsl.exe` 的忙循环。
   `NewPoller`/`Configure` 现在把 `<=0` 钳到 5 秒（设置页本身限制 2–120 秒，这是接口级兜底）。
4. 隐藏/失焦原来会立刻抓一次再降频，每次失焦都白跑一轮 WSL 查询。现在降频只重新计时（`retune` 信号），
   回到前台才立即刷新；显式 `Refresh()`（任务完成等）仍然立即抓取，并合并为一次。

`internal/tasks/manager.go`：

5. 任务函数 panic 会让 goroutine 直接崩溃：整进程退出，或（若被上层 recover）永久占住 `running` 键、
   任务表再也回收不了。现在 panic 转成 `Failed`（`任务内部错误: …`），`cancel` 必定被调用、互斥键必定释放。
6. `ClearFinished` 没有可清理项时也通知 UI 重绘。现在只有真的删掉任务才通知。
7. 历史上限的裁剪逻辑原本在 `Submit` 与完成路径里重复两遍、且是 O(n²)；现在合并为一次前向遍历，
   运行中的任务永不删除。

`internal/wsl/resources.go`：

8. 取消被当成发行版故障写进提示（`Ubuntu: 命令失败 … context canceled`）。现在取消只停止本轮采样，
   保留已完成的结果，不把取消混进资源提示。
9. 同一批里重名的发行版会被采样多次，现在按名称去重。
10. 单发行版 `Resources` 的「是否运行」判断改用同一份运行列表（不再两套循环），
    仍保持“停止态一次命令都不发”。

采集架构收紧（已完成）：

- `BatchResources` 直接复用 `List` 每轮已经用 `--list --running --quiet` 校正过的状态，不再重复启动一次
  `wsl.exe`（每轮从 4 次降到 3 次）；信任同一轮 `List` 的状态仍保证不为已停止发行版执行命令。
- 25 秒预算只影响采样：到期时保留 `List` 与已采到的部分资源，把采样超时降级为资源提示
  （`mon.sampleTimeout`，按当前语言显示）；`List` 失败仍作为列表错误单独报告。
- 只有发行版工作台的资源监视标签（或资源详情弹窗）才为运行中发行版做 Linux 采样；设置、安装、备份、
  动作、任务活动与配置/管理标签只刷新列表，从其他页面切回资源页立即请求一次刷新。
- `resourceQuery` 从十几个工具/管道合并为单次 `awk`：一次遍历 `/proc/stat` 与 `/proc/[0-9]*/stat`，
  不再重复读取 `/proc/[0-9]*/stat` 与 `/proc/[0-9]*/status`；进程与发行版 RSS 统一取 stat 的 rss 页数 × 页大小，
  保证总计与逐进程明细同源。

仍未改（有意）：

- `List` 仍执行 3 次 `wsl.exe`（`--quiet` 取名称、`--verbose` 取版本/状态、`--running --quiet` 校正状态）：
  本地化输出的状态列可能含空格，`--quiet` 是名称可靠来源，暂不为省一次调用牺牲解析鲁棒性。
- 资源结果没有进程内缓存：缓存会让“已停止/刚启动”状态滞后，当前由 `ApplySnapshot` 的等值判断
  抑制重绘，成本约 230ns，不值得再加一层缓存失效逻辑。
- `main.go` 把 `OnBlur` 也当成后台（30 秒起）：这是产品取舍，不是缺陷；若要求“窗口可见但未聚焦仍保持前台频率”，
  需要改 `main.go` 的事件接线，超出本 Pi 的文件范围，先报告。

## 5. 生命周期契约（代码即文档）

- `Poller.Stop` 只取消上下文并让代际失效，**不等待** Fetch/Apply，因此可以在 UI 事件里调用；
  `Done()` 仅供测试和事件循环结束后回收，禁止在 UI 事件中等待。
- 已失效代际的 Fetch 结果不会提交。已经通过有效性检查的 `Apply` 仍可能跑完一次，
  所以 UI 回调必须再检查窗口存活标志与 `Active()`（`main.go` 里就是 `alive && poller.Active()`）。
- 并发上限为 1：`FetchOnce` 的 `busy` 覆盖整个 Fetch+Apply，外部重入直接返回 false。
- 前后台：前台用设置间隔；隐藏/失焦 `max(30s, 6×间隔)`；回到前台立即刷新一次。
- 任务历史上限默认 100（含运行中），`Submit` 与完成路径都会回收最旧的已结束任务。

## 6. 回归测试清单

确定性（假时钟/通道同步，不用 sleep 猜时序）：

- `internal/app/poller_test.go`：`TestPollerStartsImmediatelyThenWaitsInterval`、
  `TestPollerHiddenSlowsDownWithoutFetchResumeRefreshes`、`TestPollerConfigureClampsZeroInterval`、
  `TestPollerHiddenIntervalFloor`、`TestPollerRefreshCoalesces`（用阻塞的计时器工厂证明合并）、
  `TestPollerRefreshWhileStoppedIsDropped`、`TestPollerStopDoesNotWaitAndDropsLateResult`（窗口存活标志）、
  `TestPollerInactiveAfterParentCancel`、`TestPollerRejectsConcurrentFetch`、
  `TestPollerAppliesEverySuccessfulFetch`、`TestFetchResourcesSkipsStoppedDistros`、
  `TestFetchResourcesStopsWhenCanceled`。
- `internal/tasks/manager_test.go`：`TestPanicTaskFailsAndReleasesKey`、
  `TestClearFinishedWithoutFinishedDoesNotNotify`、`TestHooksReenterManager`、
  `TestConcurrentTasksStayBounded`、`TestLoweringLimitPrunesOnNextSubmit`，
  以及原有的失败/取消/上限/锁外通知用例。
- `internal/wsl/resources_test.go`：`TestBatchResourcesOnlyQueriesRunning`、
  `TestBatchResourcesIsolatesPerDistroErrors`、`TestBatchResourcesDedupesNames`、
  `TestBatchResourcesStopsOnCancelWithoutNoise`、`TestResourcesRunningPayloadLabels`。

验证命令与本轮结果：

```text
gofmt -l .                                   # 无输出
go vet ./...                                 # 通过
go test ./... -count=1                       # 10 个包全部 ok
go test -race ./internal/app ./internal/tasks ./internal/wsl -count=1
                                             # ok app 5.4s / tasks 1.0s / wsl 1.2s
```

资源标签口径（用测试钉住）：`Memory` 是 `/proc/meminfo` 的 `MemTotal/MemAvailable`（WSL 共享虚拟机视角），
`Disk` 是 `df -h /` 原始行（不是 VHD 大小），`Load` 是 `/proc/loadavg`（不是 CPU 百分比）。
界面文案见 `resource.vmMemory` / `resource.filesystem` / `resource.loadOnly`。

## 7. 历史记录（早期候选，本工作区没有对应文件）

以下数字来自更早的候选构建，原始 JSON 在 `dist/performance/`，该目录是本地构建产物、不在仓库里，
本工作区也不存在这些文件，无法复核。保留它们只为说明采样方法和早期观测，不要当作当前二进制的数据：

| 阶段（候选 `368b9daf…`） | 样本 | CPU 单核均值 | working set 末值 | private 末值 | threads | handles |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| initial | 15 | 0% | 53.82 MiB | 81.67 MiB | 28 | 1160 |
| steady | 16 | 2.59% | 54.11 MiB | 81.82 MiB | 29 | 1164 |
| hidden | 16 | 0.37% | 54.11 MiB | 81.82 MiB | 29 | 1164 |
| refresh（F5） | 16 | 1.12% | 55.07 MiB | 82.77 MiB | 30 | 1174 |
| toggle | 15 | 0.40% | 55.13 MiB | 83.04 MiB | 30 | 1176 |

启动端点 6,536 ms；同一候选从 UNC 路径（`\\wsl.localhost\…`）启动为 13,278 ms，
稳态 working set 57.10 MiB、private 88.21 MiB、threads 33、handles 1193。UNC 启动更慢符合预期，
不能当作正常安装路径的性能。另一个临时构建（`51d520d1…`）启动端点 6,367 ms，
稳态 working set 53.95 MiB、private 81.61 MiB、threads 29、handles 1163，隐藏与刷新窗口 CPU 采样均值 0%。

## 8. 2026-12-23 四维优化记录（v0.4.13：打包体积 / 自研安装卸载 / 运行内存）

本轮针对 `v0.4.13`（在 `v0.4.12` 代码基线上实施优化并同步版本号；MyGo `v1.0.0-beta.14`、Go `1.27.4`）完成了打包体积、自研 Arc 风格安装/卸载器与运行内存四维优化，以下全部为同机实测数据（未触碰用户 `D:\LiteWsl` 正式安装目录或真实 WSL 发行版）：

### 8.1 打包体积前后对比

- 改动：`scripts/build-windows.sh` 与 `scripts/build-release-windows.ps1` 在 `GOFLAGS` 中启用 `-gcflags=all=-l`；`installer/lite-wsl.nsi` 切换为极薄无界面自解压引导壳（`SilentInstall silent`、`SetCompressor /SOLID lzma`、`SetCompressorDictSize 8`，移除 `MUI2`/`nsExec`/`tasklist.exe`/`SHChangeNotify`），解压后直接拉起内置 `LiteWsl.exe --setup` 自研 Arc 安装界面；便携 `.zip` 在 .NET 6+ 优先使用 `SmallestSize`。

| 产物 | 优化前 | 优化后（含自研安装/卸载 UI） | 变化 |
| --- | ---: | ---: | ---: |
| `LiteWsl.exe` (`windows/amd64`) | 17,227,264 B (16.43 MiB) | **16,227,840 B (15.48 MiB)** | **-5.8% (-999 KiB)** |
| `LiteWsl.exe` (`windows/arm64`) | 15,479,296 B (14.76 MiB) | **14,408,704 B (13.74 MiB)** | **-6.9% (-1.02 MiB)** |
| `LiteWSL-Setup-0.4.12.exe` (NSIS x64) | 5,489,009 B (5.23 MiB) | **4,759,582 B (4.54 MiB)** | **-13.3% (-712 KiB)** |
| `LiteWSL-0.4.12-windows-x64.zip` | 7,061,001 B (6.73 MiB) | **6,195,748 B (5.91 MiB)** | **-12.3% (-845 KiB)** |
| `lite-wsl-0.4.12-windows-amd64.tar.gz` | 7,045,266 B (6.72 MiB) | **6,222,678 B (5.93 MiB)** | **-11.7% (-803 KiB)** |

### 8.2 安装与卸载速度前后对比（Windows NTFS 隔离沙箱，Direct `Process.WaitForExit()`）

- 改动：彻底移除 `.onInit` 中两次外部 `tasklist.exe`（原占 781–1,031 ms），改为纯 Go `CreateToolhelp32Snapshot` 单遍进程检查（排除自身 PID）；字典从 `32 MiB` 降至 `8 MiB`；纯 Go `internal/setup` 按 `.mygo-files` 原子写入与全量清理（修复旧版卸载漏删 `.mygo-files`/`README.md` 导致目录无法删除的缺陷）；`scripts/install-package.ps1` 改用 `.NET Process.WaitForExit()` 消除 PowerShell 5.1 轮询量化延迟。

| 指标 | 优化前（热态） | 优化后（热态） |
| --- | ---: | ---: |
| NSIS 静默安装总耗时 | 2,121–2,239 ms（中位 2,180 ms） | 薄壳解压 **671.5–683.3 ms** + NTFS 原子写入 **39.6–49.1 ms**（总计 **~750–800 ms**） |
| 卸载与目录清理 | `_?=` 167–183 ms / 普通卸载 373.3 ms（且残留 `.mygo-files`、`README.md`） | 纯 Go 卸载 NTFS 文件删除 **11.7–51.6 ms**（含自拷贝 worker 约 **~100–150 ms**），目录零残留 |
| `makensis` 编译耗时 | 11.84–12.27 s | **10.76 s** |

### 8.3 运行内存前后对比（Windows `--demo` 与 Go 基准）

- 改动：
  1. `main.go`：`configureRuntimeMemory()` 调整为 `SetGCPercent(40)` + `SetMemoryLimit(32 << 20)`；窗口隐藏/最小化后延迟 2.5 秒（晚于 MyGo `frameIdle = 2s`）调用 `platform.TrimProcessMemory()`（`runtime.GC()` + `debug.FreeOSMemory()` + Windows `SetProcessWorkingSetSizeEx`）；`OnShow`/`OnFocus` 立即取消待执行裁剪。
  2. `internal/app/snapshot.go` & `state.go`：`SetWindowVisible(false)` 在托盘隐藏期间暂停 Linux 资源采样，恢复显示立即刷新；类型化 `distrosEqual`/`resourcesEqual` 取代 `reflect.DeepEqual`（稳态 `BenchmarkResourceSnapshot` 分配从 `48 B / 2 allocs` 降至 **`0 B / 0 allocs`**）。
  3. `internal/app/workbench.go` & `resource_monitor.go`：移除 `workspaceBodyKey` 中的 `SampledAt`/`histLen`，`viewResourceMonitor` 改为常驻挂载 + 响应式文本/曲线 `Repaint`，消除每 2 秒整树重建；`appendSample` 改为定容原地滑窗。
  4. `internal/app/motion.go` / `design.go` / `tray.go` / `icons.go`：包级复用 `*ui.Transition` 与组合属性、缓存主题令牌并在 `ui.OnCleanup` 清理 `designStore`、标题栏品牌图标改解码 64×64 `tray.png`（位图内存降为 1/16）、40 枚 SVG 图标改为按需懒解析。

| 观测口径 | 优化前 | 优化后 | 说明 |
| --- | ---: | ---: | --- |
| 隐藏 5 秒后 Total `WorkingSet`（独立探针） | 64.30 MiB | **1.27 MiB（-98.0%）** | `ShowWindow` 恢复显示耗时 **3.2 ms** |
| 隐藏 5 秒后任务管理器内存（`WorkingSetPrivate`） | 31.59 MiB | **0.51 MiB（-98.4%）** | 后台常驻托盘几乎零物理内存占用 |
| `measure-demo.ps1` `toggle` 阶段峰值 | 89.30 MiB WS / 110.22 MiB Priv / 6.83% CPU | **64.16–64.42 MiB WS / 91.68–92.36 MiB Priv / 0.00% CPU** | 消除显隐切换与周期重建导致的内存爬升 |
| `BenchmarkResourceSnapshot/200` 稳态分配 | 48 B / 2 allocs | **0 B / 0 allocs** | `TestSteadyApplySnapshotZeroAllocs` 回归守护 |

> 注：Go 1.27 只要链接 `crypto/rand`（由 `mygo` 引入），PE `.data` 段即固定包含 32.00 MiB `.noptrbss`（`crypto/internal/fips140/drbg.memory`），它计入 Windows `PrivateMemorySize64`（提交配额）但不占用物理内存（不计入 `WorkingSet` 与任务管理器“内存”列）。

## 9. 仍未验证 / 缺项

- 真实 Windows 交互延迟、首帧时间、GPU 呈现：只有 headless 帧重建和 `MainWindowHandle` 端点。
- 真实 50 个运行发行版的轮询耗时、串行采样的总时长与超时行为：需要 Windows + 真实发行版，
  本轮按约束没有启停任何真实发行版。
- 长时间（分钟/小时级）内存与句柄趋势、GC 行为：本轮每阶段约 4 秒，无法证明有/无泄漏。
- 任务并发压测只到 20 个任务；真实的安装/导入长任务没有在 Windows 上跑过。
- `scripts/measure-demo.ps1` 的改动（哈希记录/校验）只在本机 PowerShell 5.1 上验证过：
  哈希不匹配会在启动任何进程前 `throw`（实测），匹配时报告里带 `SourceSha256`；
  没有在 PowerShell 7 或非英文区域设置下验证。中文提示在 `cmd` 代码页下会显示为乱码，文件本身是 UTF-8。
- 启动端点受文件缓存/安全软件影响极大（同哈希 206 ms vs 6,394 ms），本轮没有做多次冷启动统计。
