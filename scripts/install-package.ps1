param(
  [Parameter(Mandatory=$true)][string]$Setup,
  [Parameter(Mandatory=$true)][string]$InstallDir
)
$ErrorActionPreference = 'Stop'
# 使用 .NET Process.WaitForExit() 避免 PowerShell 5.1 Start-Process -Wait 的 ~1 秒轮询延迟。
# NSIS 要求 /D 位于命令行末尾且不加外层引号，剩余内容均视作目标路径。
$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = $Setup
$psi.Arguments = '/S /D=' + $InstallDir
$psi.UseShellExecute = $false
$process = [System.Diagnostics.Process]::Start($psi)
$process.WaitForExit()
if ($process.ExitCode -ne 0) {
  throw ('Installer exited with code ' + $process.ExitCode)
}
