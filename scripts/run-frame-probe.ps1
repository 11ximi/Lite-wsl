param(
  [Parameter(Mandatory = $true)][string]$Executable,
  [Parameter(Mandatory = $true)][string]$Output
)
$ErrorActionPreference = 'Stop'
$data = Join-Path ([IO.Path]::GetTempPath()) ('lite-wsl-probe-' + [Guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($data) | Out-Null
if (Test-Path $Output) { Remove-Item $Output -Force }
$env:LITE_WSL_FRAME_LOG = $Output
$proc = $null
try {
  $proc = Start-Process -FilePath $Executable -ArgumentList @('--demo', '--data-dir', ('"' + $data + '"')) -PassThru
  $deadline = [DateTime]::UtcNow.AddSeconds(25)
  do { Start-Sleep -Milliseconds 200; $proc.Refresh() } while ($proc.MainWindowHandle -eq 0 -and -not $proc.HasExited -and [DateTime]::UtcNow -lt $deadline)
  try { (New-Object -ComObject WScript.Shell).AppActivate($proc.Id) | Out-Null } catch {}
  $deadline = [DateTime]::UtcNow.AddSeconds(90)
  do {
    Start-Sleep -Milliseconds 250
    $proc.Refresh()
  } while (-not (Test-Path $Output) -and -not $proc.HasExited -and [DateTime]::UtcNow -lt $deadline)
  Start-Sleep -Milliseconds 500
  if (-not (Test-Path $Output)) { throw 'frame probe did not produce a report' }
  Get-Content -Raw $Output
} finally {
  if ($proc) { $proc.Refresh(); if (-not $proc.HasExited) { Stop-Process -Id $proc.Id -Force }; $proc.Dispose() }
  Remove-Item Env:\LITE_WSL_FRAME_LOG -ErrorAction SilentlyContinue
  if ([IO.Directory]::Exists($data)) { [IO.Directory]::Delete($data, $true) }
}
