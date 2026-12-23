#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# 默认保留 D:/LiteWsl 输出；候选验证必须显式指定 dist/candidate。
out_dir="${LITE_WSL_OUT_DIR:-/mnt/d/LiteWsl}"
if [ ! -d /mnt/d ] && [ "$out_dir" = "/mnt/d/LiteWsl" ]; then
  echo "D:/LiteWsl 不可用，回退到 dist" >&2
  out_dir=dist
fi
mkdir -p "$out_dir"
target="$out_dir/LiteWsl.exe"

# 官方 CLI 写入版本、production、公钥与更新 feed；候选构建不要求签名私钥。
# 在输出所在文件系统暂存，检查后逐文件原子改名，最后替换 exe。
task_build_dir="$(mktemp -d "$out_dir/.lite-wsl-build.XXXXXX")"
trap 'rm -rf "$task_build_dir"' EXIT
GOFLAGS="-tags=mygo_nowebview -gcflags=all=-l" CGO_ENABLED=0 \
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 build \
  -platform windows/amd64 -skip-installer -o "$task_build_dir"
task_app_dir="$task_build_dir/windows-amd64"

case "$out_dir" in
  /mnt/[a-zA-Z]/*)
    for check_path in "$target" "$out_dir/lite-wsl.exe"; do
      [ -e "$check_path" ] || continue
      /mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe \
        -NoProfile -ExecutionPolicy Bypass \
        -File "$(wslpath -w "$PWD/scripts/check-output.ps1")" \
        -Target "$(wslpath -w "$check_path")"
    done
    ;;
esac
while IFS= read -r task_file; do
  [ "$task_file" = LiteWsl.exe ] && continue
  mv -f "$task_app_dir/$task_file" "$out_dir/$task_file"
done < "$task_app_dir/.mygo-files"
mv -f "$task_app_dir/.mygo-files" "$out_dir/.mygo-files"
# 清理旧版的不一致文件名，避免安装目录同时保留两套 exe/图标。
rm -f "$out_dir/lite-wsl.exe" "$out_dir/lite-wsl.ico"
mv -f "$task_app_dir/LiteWsl.exe" "$target"
echo "已生成 $target"
