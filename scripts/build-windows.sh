#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# 默认保留 D:/YiXiMi 输出；候选验证必须显式指定 dist/candidate。
out_dir="${LITE_WSL_OUT_DIR:-/mnt/d/YiXiMi}"
if [ ! -d "$out_dir" ] && [ "$out_dir" = "/mnt/d/YiXiMi" ]; then
  echo "D:/YiXiMi 不可用，回退到 dist" >&2
  out_dir=dist
fi
mkdir -p "$out_dir"
target="$out_dir/lite-wsl.exe"

# 在输出所在文件系统构建临时文件，检查后再原子改名，失败不截断旧 exe。
task_build_dir="$(mktemp -d "$out_dir/.lite-wsl-build.XXXXXX")"
trap 'rm -rf "$task_build_dir"' EXIT
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build \
  -trimpath \
  -tags 'mygo_nowebview mygo_noinspector mygo_nodownload' \
  -ldflags '-H=windowsgui -s -w' \
  -o "$task_build_dir/lite-wsl.exe" .

case "$out_dir" in
  /mnt/[a-zA-Z]/*)
    /mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe \
      -NoProfile -ExecutionPolicy Bypass \
      -File "$(wslpath -w "$PWD/scripts/check-output.ps1")" \
      -Target "$(wslpath -w "$target")"
    ;;
esac
mv -f "$task_build_dir/lite-wsl.exe" "$target"
echo "已生成 $target"
