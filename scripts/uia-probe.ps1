param(
  [Parameter(Mandatory = $true)][string]$Executable,
  [string]$Output,
  [string]$InvokeNameFile = ''
)
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
Add-Type @'
using System;using System.Runtime.InteropServices;
public static class UiaCapture {
 public struct RECT {public int Left,Top,Right,Bottom;}
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out RECT r);
 [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr h,IntPtr dc,uint flags);
}
'@
$data = Join-Path ([IO.Path]::GetTempPath()) ('lite-wsl-uia-' + [Guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($data) | Out-Null
$proc = $null
try {
  $proc = Start-Process -FilePath $Executable -ArgumentList @('--demo', '--data-dir', ('"' + $data + '"')) -PassThru
  $deadline = [DateTime]::UtcNow.AddSeconds(25)
  do { Start-Sleep -Milliseconds 200; $proc.Refresh(); $handle = $proc.MainWindowHandle } while ($handle -eq 0 -and -not $proc.HasExited -and [DateTime]::UtcNow -lt $deadline)
  if ($handle -eq 0) { throw 'No window handle for the started process' }
  Start-Sleep -Milliseconds 1500
  $root = [System.Windows.Automation.AutomationElement]::FromHandle($handle)
  $all = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants, [System.Windows.Automation.Condition]::TrueCondition)
  $rows = @()
  foreach ($el in $all) {
    $rows += [pscustomobject]@{ Name = $el.Current.Name; Type = $el.Current.ControlType.ProgrammaticName; Patterns = ($el.GetSupportedPatterns() | ForEach-Object { $_.ProgrammaticName }) -join ',' }
  }
  "elements=$($rows.Count)"
  $rows | Where-Object { $_.Name } | Select-Object -First 40 | Format-Table -AutoSize | Out-String -Width 200
  if ($InvokeNameFile) {
    $InvokeName = [IO.File]::ReadAllText($InvokeNameFile, [Text.Encoding]::UTF8).Trim()
    $cond = New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty, $InvokeName)
    $target = $root.FindFirst([System.Windows.Automation.TreeScope]::Descendants, $cond)
    if (-not $target) { throw "no element named $InvokeName" }
    $pattern = $target.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern)
    $pattern.Invoke()
    Start-Sleep -Milliseconds 1200
  }
  if ($Output) {
    $rect = New-Object UiaCapture+RECT
    [void][UiaCapture]::GetWindowRect($handle, [ref]$rect)
    $bmp = New-Object Drawing.Bitmap ($rect.Right - $rect.Left), ($rect.Bottom - $rect.Top)
    $g = [Drawing.Graphics]::FromImage($bmp)
    $dc = $g.GetHdc()
    try { $captured = [UiaCapture]::PrintWindow($handle, $dc, 2) } finally { $g.ReleaseHdc($dc) }
    [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($Output)) | Out-Null
    $bmp.Save($Output, [Drawing.Imaging.ImageFormat]::Png)
    $g.Dispose(); $bmp.Dispose()
    "captured=$Output"
  }
} finally {
  if ($proc) { $proc.Refresh(); if (-not $proc.HasExited) { Stop-Process -Id $proc.Id -Force }; $proc.Dispose() }
  if ([IO.Directory]::Exists($data)) { [IO.Directory]::Delete($data, $true) }
}
