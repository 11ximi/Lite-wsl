# Lite WSL

基于 Go + [MyGo](https://github.com/egoist/mygo) Native UI 的 Windows WSL 管理器：原生单窗口、不使用 WebView2，也没有前端构建链。界面与业务全部在 Go 内完成，所有系统访问经 `internal/app/backend.go` 的 `Backend` 接口进入 `internal/wsl`。

## 下载与安装

- 最新版本见 [Releases](https://github.com/11ximi/lite-wsl/releases)（当前 v0.4.13，提供 x64 / ARM64 安装包、便携包与签名更新归档，校验值见发行页 `SHA256SUMS.txt`）。
- 安装包采用极薄自解压引导壳 + **内置 Arc 风格图形安装/卸载向导**（`LiteWsl.exe --setup` / `--uninstall`），与主程序共享同一套原生 UI、浅/深主题与中英双语，无需独立 `LiteWslUninstall.exe`，覆盖安装会自动清理旧版遗留文件。
- 默认安装到 `D:\LiteWsl`，安装向导中可自由修改；卸载向导默认保留用户数据，可按需勾选清理 `%AppData%\Lite WSL`（绝不触碰任何 WSL 发行版或虚拟磁盘）。应用数据存于 `%AppData%\Lite WSL`（可用 `--data-dir` 覆盖），覆盖升级不会丢失设置。
- 设置中可手动检查更新，或开启「自动下载、安装并重启」：使用 MyGo 官方签名更新源（内置 Ed25519 公钥验签、替换应用文件后重启）；有运行中的任务时等待任务完成。
- 程序使用本机 WSL；ARM64 仅做交叉编译与包结构检查，未经实机验证。

## 功能

- **发行版管理**：列表、搜索、状态筛选、默认标记；启动、停止、重启、设为默认、注销（需输入精确名称）、全局 `wsl --shutdown` 确认。
- **安装与备份**：WSL 官方目录在线安装、tar 导入/导出/克隆、归档 SHA-256 校验与备份历史。
- **终端与工具**：终端（auto / wt / cmd / 自定义命令）、Explorer、IDE 启动。
- **资源监视**：默认 2 秒刷新（可调 2–120 秒），CPU/内存详情弹窗、逐核心占用、进程排行、网络与磁盘字节；只在资源页按需采样，停止态不自动启动；采样错误转为可读原因与建议，持续失败时可立即重启 WSL 或稍后手动重启。
- **配置编辑**：`.wslconfig` 图形化设置与直接编辑文件共享同一份草稿，内置场景模板与字段差异预览；`/etc/wsl.conf` 保留式编辑（注释、未知键、BOM、换行风格、备份、原子写、冲突检测）。
- **磁盘与 VHDX**：磁盘空间分析、一键压缩（`--compact`）、移动安装目录、扩容、WSL 1/2 转换、默认用户。
- **其他**：自定义动作、托盘与系统通知（缩进托盘/最小化后自动暂停后台采样并回收工作集内存）、命令栏（`Ctrl+K`）、健康检查与诊断中心、中英实时切换、跟随系统/Arc Light/Arc Dark 主题与强调色、界面字体定制、关闭到托盘。
- `--demo` 仅用于界面预览，使用模拟数据；正式运行不会回退到演示数据。

## 构建与测试

要求 Go 1.27.4+，固定依赖 `github.com/egoist/mygo v1.0.0-beta.14`（当前为预发行版本）。界面使用 MyGo 1.0 的 signal 驱动保留式视图：视图只挂载一次，状态通过 signal 与绑定更新，不再每帧重建整棵元素树。Windows 正式构建使用固定版本的 MyGo 官方 CLI 注入版本、更新源与公钥；发布签名更新清单需要 `MYGO_UPDATER_PRIVATE_KEY`，本地候选构建不要求私钥。

```sh
go test ./...          # 不访问真实 WSL、不联网
go vet ./...
gofmt -l .
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 vet .

go run . --demo        # Linux/WSL 界面预览（需要桌面显示环境）
LITE_WSL_OUT_DIR=dist/candidate ./scripts/build-windows.sh
bash scripts/build-installer-nsis.sh   # 默认含静默安装；只打包见脚本注释
```

Windows 构建固定 `CGO_ENABLED=0` 与 `-tags mygo_nowebview`（发布脚本同时附加 `-gcflags=all=-l` 缩减二进制与安装包体积）；官方 MyGo CLI 自动附加生产标记、`mygo_updates`、`-H=windowsgui` 与更新元数据。升级到 1.0 预发行版的迁移说明与未验证边界见 [docs/MIGRATION.md](docs/MIGRATION.md)，构建细节见 [AGENTS.md](AGENTS.md) 与 `scripts/`。

## 文档

- [TODO.md](TODO.md) · [CHANGELOG.md](CHANGELOG.md)
- [docs/VERIFICATION.md](docs/VERIFICATION.md)（验证命令、结果与未验证边界）
- [docs/FEATURE-MATRIX.md](docs/FEATURE-MATRIX.md) · [docs/PERFORMANCE.md](docs/PERFORMANCE.md) · [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md)
- [docs/ARC-DESIGN-SYSTEM.md](docs/ARC-DESIGN-SYSTEM.md) · [docs/MIGRATION.md](docs/MIGRATION.md)

## 授权

按 [GPL v3](LICENSE) 发布。第三方依赖与授权全文见 [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt) 与 [NOTICE](NOTICE)；行为参考项目存在 GPL-3.0 / BUSL-1.1 元数据不一致，本项目不打包其源码、品牌、图标或前端资产。
