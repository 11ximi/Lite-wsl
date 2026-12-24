#!/usr/bin/env bash
# 构建 NSIS 安装包；LITE_WSL_INSTALL=0 时只打包，不触碰正在使用的安装版本。
set -euo pipefail
cd "$(dirname "$0")/.."

version="$(sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' mygo.json | head -1)"
version="${version:-0.6.4}"
install_dir="${LITE_WSL_INSTALL_DIR:-/mnt/d/LiteWsl}"
package_dir="${LITE_WSL_PACKAGE_DIR:-$install_dir}"
install_mode="${LITE_WSL_INSTALL:-1}"
case "$install_mode" in
  0|1) ;;
  *) echo "LITE_WSL_INSTALL 只能是 0 或 1" >&2; exit 1 ;;
esac
for task_dir in "$install_dir" "$package_dir"; do
  case "$task_dir" in
    /mnt/[a-zA-Z]/*) ;;
    *) echo "安装和打包目录必须是 Windows 路径（/mnt/c/... 或 /mnt/d/...）: $task_dir" >&2; exit 1 ;;
  esac
done
if [ "$install_mode" = 1 ]; then
  for check_path in "$install_dir/LiteWsl.exe" "$install_dir/lite-wsl.exe"; do
    [ -e "$check_path" ] || continue
    /mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe \
      -NoProfile -ExecutionPolicy Bypass -File "$(wslpath -w "$PWD/scripts/check-output.ps1")" \
      -Target "$(wslpath -w "$check_path")"
  done
fi

makensis_exe="${MAKENSIS_EXE:-}"
if [ -z "$makensis_exe" ]; then
  for candidate in \
    "/mnt/c/Program Files (x86)/NSIS/makensis.exe" \
    "/mnt/c/Program Files/NSIS/makensis.exe" \
    "${XDG_CACHE_HOME:-$HOME/.cache}/mygo/nsis-3.13/makensis.exe" \
    "${XDG_CACHE_HOME:-$HOME/.cache}/nsis-manual/nsis-3.13/makensis.exe"; do
    if [ -x "$candidate" ]; then makensis_exe="$candidate"; break; fi
  done
fi
[ -n "$makensis_exe" ] && [ -x "$makensis_exe" ] || { echo "未找到 Windows makensis.exe，请用 MAKENSIS_EXE 指定路径" >&2; exit 1; }

mkdir -p "$package_dir"
echo "==> 构建 Windows 程序"
LITE_WSL_OUT_DIR="$PWD/dist/candidate" bash scripts/build-windows.sh

stage="$(mktemp -d "$package_dir/.lite-wsl-nsis.XXXXXX")"
trap 'rm -rf "$stage"' EXIT
cp dist/candidate/LiteWsl.exe dist/candidate/.mygo-files dist/candidate/README.md \
  dist/candidate/LiteWsl.ico dist/candidate/LICENSE dist/candidate/NOTICE \
  dist/candidate/THIRD_PARTY_NOTICES.txt "$stage/"
win_install_dir="$(wslpath -w "$install_dir")"
win_package_dir="$(wslpath -w "$package_dir")"
win_stage="$(wslpath -w "$stage")"

echo "==> 编译安装包（NSIS）"
# NSIS 通过 Windows 本地路径读取暂存文件；中文脚本以 UTF-8 BOM 编码。
default_instdir="${LITE_WSL_DEFAULT_INSTDIR:-\$LOCALAPPDATA\\Programs\\LiteWsl}"
python3 - "$default_instdir" "$win_package_dir" "$win_stage" "$version" "$stage/installer.nsi" <<'PYEOF'
import sys
default_instdir, package_dir, stage_dir, version, output = sys.argv[1:]
with open("installer/lite-wsl.nsi", encoding="utf-8-sig") as f:
    source = f.read()
defines = "Unicode true\n" + "".join(
    f'!define {key} "{value}"\n' for key, value in (
        ("OUTDIR", package_dir), ("INSTDIR_ROOT", default_instdir),
        ("STAGE_WIN", stage_dir), ("APP_VERSION", version),
    )
)
source = source.replace("Unicode true\n", defines, 1)
with open(output, "w", encoding="utf-8-sig", newline="\r\n") as f:
    f.write(source)
PYEOF
"$makensis_exe" "$(wslpath -w "$stage/installer.nsi")" >dist/nsis-build.log 2>&1 || { tail -20 dist/nsis-build.log >&2; exit 1; }
setup="$package_dir/LiteWSL-Setup-$version.exe"
[ -f "$setup" ] || { echo "安装包未生成: $setup" >&2; exit 1; }
echo "安装包: $(wslpath -w "$setup")"
echo "SHA-256: $(sha256sum "$setup" | awk '{print $1}')"
if [ "$install_mode" = 0 ]; then
  echo "仅构建安装包，未改动已安装程序。"
  exit 0
fi

/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe \
  -NoProfile -ExecutionPolicy Bypass -File "$(wslpath -w "$PWD/scripts/install-package.ps1")" \
  -Setup "$(wslpath -w "$setup")" -InstallDir "$win_install_dir"
installed="$install_dir/LiteWsl.exe"
[ -f "$installed" ] || { echo "安装后未找到 $installed" >&2; exit 1; }
cmp -s dist/candidate/LiteWsl.exe "$installed" || { echo "安装后的程序与候选构建不一致" >&2; exit 1; }
[ -f "$install_dir/LiteWsl.ico" ] || { echo "安装后未找到 $install_dir/LiteWsl.ico" >&2; exit 1; }
for stale in lite-wsl.exe lite-wsl.ico LiteWslUninstall.exe; do
  if [ -e "$install_dir/$stale" ]; then
    echo "安装后仍存在旧文件名 $install_dir/$stale" >&2
    exit 1
  fi
done
echo "已安装: $(wslpath -w "$installed")"
echo "SHA-256: $(sha256sum "$installed" | awk '{print $1}')"
echo "安装完成。"
