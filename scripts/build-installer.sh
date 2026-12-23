#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# 生成 Windows 安装包并静默升级 D:/LiteWsl/LiteWsl.exe。
# 可用环境变量覆盖：LITE_WSL_INSTALL_DIR（安装包与程序目录）、ISCC。
version="$(sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' mygo.json | head -1)"
version="${version:-0.4.12}"
install_dir="${LITE_WSL_INSTALL_DIR:-/mnt/d/LiteWsl}"

iscc="${ISCC:-}"
if [ -z "$iscc" ]; then
  for candidate in \
    "/mnt/c/Program Files (x86)/Inno Setup 6/ISCC.exe" \
    "/mnt/c/Program Files/Inno Setup 6/ISCC.exe" \
    /mnt/c/Users/*/AppData/Local/Programs/Inno\ Setup\ 6/ISCC.exe; do
    if [ -x "$candidate" ]; then
      iscc="$candidate"
      break
    fi
  done
fi
[ -n "$iscc" ] || { echo "未找到 Inno Setup ISCC.exe；请先安装 Inno Setup 6" >&2; exit 1; }
[ -d "$install_dir" ] || { echo "安装目录不存在: $install_dir" >&2; exit 1; }

# 运行中的旧版不能覆盖；不替用户结束进程。
for process_name in LiteWsl.exe lite-wsl.exe; do
  if /mnt/c/Windows/System32/tasklist.exe /FI "IMAGENAME eq $process_name" /FO CSV 2>/dev/null | grep -qi "$process_name"; then
    echo "$process_name 正在运行，请先退出后再生成安装包" >&2
    exit 1
  fi
done

echo "==> 构建 Windows 程序"
LITE_WSL_OUT_DIR="$PWD/dist/candidate" bash scripts/build-windows.sh

# 暂存到 Windows 本地盘目录，避免 ISCC.exe 通过 \\wsl.localhost UNC 路径读取卡住。
stage="$(mktemp -d "$install_dir/.lite-wsl-stage.XXXXXX")"
trap 'rm -rf "$stage"' EXIT
cp dist/candidate/LiteWsl.exe "$stage/LiteWsl.exe"
cp dist/candidate/LiteWsl.ico "$stage/LiteWsl.ico"
cp dist/candidate/LICENSE dist/candidate/NOTICE dist/candidate/THIRD_PARTY_NOTICES.txt \
  dist/candidate/.mygo-files dist/candidate/README.md "$stage/"
cp installer/lite-wsl.iss "$stage/lite-wsl.iss"
# 同步安装目录和安装包输出目录。
win_install_dir="$(wslpath -w "$install_dir")"
sed -i "s#^DefaultDirName=.*#DefaultDirName=${win_install_dir//\\//}#; s#^OutputDir=.*#OutputDir=${win_install_dir//\\//}#" "$stage/lite-wsl.iss"

echo "==> 编译安装包"
"$iscc" /Q "/DMyAppVersion=$version" "$(wslpath -w "$stage/lite-wsl.iss")"

setup="$install_dir/LiteWSL-Setup-$version.exe"
[ -f "$setup" ] || { echo "安装包未生成: $setup" >&2; exit 1; }
setup_hash="$(sha256sum "$setup" | awk '{print $1}')"
echo "安装包: $(wslpath -w "$setup")"
echo "SHA-256: $setup_hash"

echo "==> 静默安装到 $(wslpath -w "$install_dir")"
log="$install_dir/LiteWSL-Setup.log"
"$setup" /VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- "/LOG=$(wslpath -w "$log")"

installed="$install_dir/LiteWsl.exe"
for _ in $(seq 1 30); do
  [ -f "$installed" ] && break
  sleep 1
done
[ -f "$installed" ] || { echo "安装后未找到 $installed" >&2; exit 1; }
installed_hash="$(sha256sum "$installed" | awk '{print $1}')"
echo "已安装: $(wslpath -w "$installed")"
echo "SHA-256: $installed_hash"
if [ "$installed_hash" != "$(sha256sum dist/candidate/LiteWsl.exe | awk '{print $1}')" ]; then
  echo "安装后的程序与候选构建哈希不一致" >&2
  exit 1
fi
for stale in lite-wsl.exe lite-wsl.ico Uninstall.exe; do
  if [ -e "$install_dir/$stale" ]; then
    echo "安装后仍存在旧文件名 $install_dir/$stale" >&2
    exit 1
  fi
done
# 新版安装验证通过后，再清理本项目的旧安装包。
find "$install_dir" -maxdepth 1 -type f -name 'LiteWSL-Setup-*.exe' ! -path "$setup" -print -delete 2>/dev/null | sed 's#^#已删除旧安装包: #' || true
echo "安装日志: $(wslpath -w "$log")"
echo "安装完成。旧版 exe 已被新版替换，图标缓存已请求刷新。"
