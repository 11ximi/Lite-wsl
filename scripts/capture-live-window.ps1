param(
  [Parameter(Mandatory = $true)][string]$Output,
  [string]$ProcessName = 'lite-wsl'
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
Add-Type @'
using System;using System.Runtime.InteropServices;
public static class LiveCapture {
 public struct RECT {public int Left,Top,Right,Bottom;}
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out RECT r);
 [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr h,IntPtr dc,uint flags);
}
'@
$proc = Get-Process -Name $ProcessName -ErrorAction Stop | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
if (-not $proc) { throw ('no ' + $ProcessName + ' window') }
$handle = $proc.MainWindowHandle
$rect = New-Object LiveCapture+RECT
[void][LiveCapture]::GetWindowRect($handle, [ref]$rect)
$bmp = New-Object Drawing.Bitmap ($rect.Right - $rect.Left), ($rect.Bottom - $rect.Top)
$g = [Drawing.Graphics]::FromImage($bmp)
$dc = $g.GetHdc()
try { $captured = [LiveCapture]::PrintWindow($handle, $dc, 2) } finally { $g.ReleaseHdc($dc) }
[IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($Output)) | Out-Null
$bmp.Save($Output, [Drawing.Imaging.ImageFormat]::Png)
$g.Dispose(); $bmp.Dispose()
[pscustomobject]@{ PID = $proc.Id; Title = $proc.MainWindowTitle; Path = $proc.Path; Output = $Output } | ConvertTo-Json
