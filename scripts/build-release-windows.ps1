param(
    [string]$Version = "",
    [string]$OutputDir = "dist/release",
    [string]$Makensis = ""
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

if (-not $Version) {
    $Version = (Get-Content mygo.json -Raw | ConvertFrom-Json).version
}
if ($Version -notmatch '^\d+\.\d+\.\d+$') {
    throw "invalid release version: $Version"
}
$tag = "v$Version"
$notes = Join-Path $root "docs/releases/$tag.md"
if (-not (Test-Path $notes)) {
    throw "missing release notes: $notes"
}

if (-not $Makensis) {
    $candidates = @(
        "${env:ProgramFiles(x86)}\NSIS\makensis.exe",
        "$env:ProgramFiles\NSIS\makensis.exe"
    )
    foreach ($candidate in $candidates) {
        if ($candidate -and (Test-Path $candidate)) {
            $Makensis = $candidate
            break
        }
    }
}
if (-not $Makensis -or -not (Test-Path $Makensis)) {
    $cmd = Get-Command makensis -ErrorAction SilentlyContinue
    if ($cmd) { $Makensis = $cmd.Source }
}
if (-not $Makensis -or -not (Test-Path $Makensis)) {
    throw "未找到 makensis.exe，请安装 NSIS 或通过 -Makensis 指定路径"
}

$out = if ([IO.Path]::IsPathRooted($OutputDir)) { $OutputDir } else { Join-Path $root $OutputDir }
if (Test-Path $out) {
    Remove-Item $out -Recurse -Force
}
New-Item -ItemType Directory -Path $out | Out-Null

$goTags = "mygo_nowebview mygo_noinspector mygo_nodownload"
$ldflags = "-H=windowsgui -s -w"
$targets = @(
    @{ Arch = "amd64"; Label = "x64"; Suffix = "" },
    @{ Arch = "arm64"; Label = "arm64"; Suffix = "-arm64" }
)
$assets = New-Object System.Collections.Generic.List[string]
$nsiSource = Get-Content "installer/lite-wsl.nsi" -Raw

foreach ($target in $targets) {
    $arch = $target.Arch
    $label = $target.Label
    $suffix = $target.Suffix
    $buildDir = Join-Path $out "build-$arch"
    New-Item -ItemType Directory -Path $buildDir | Out-Null
    $exe = Join-Path $buildDir "lite-wsl.exe"

    $env:GOOS = "windows"
    $env:GOARCH = $arch
    $env:CGO_ENABLED = "0"
    & go build -trimpath -tags $goTags -ldflags $ldflags -o $exe .
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed for $arch"
    }

    # 便携包：包含程序、授权文本、图标、README 与对应发行说明。
    $pkgRoot = Join-Path $out "LiteWSL-$Version-windows-$label"
    $pkgDocs = Join-Path $pkgRoot "docs/releases"
    New-Item -ItemType Directory -Path $pkgDocs -Force | Out-Null
    Copy-Item -Path $exe -Destination (Join-Path $pkgRoot "lite-wsl.exe")
    Copy-Item -Path @("assets/lite-wsl.ico", "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.txt", "README.md") -Destination $pkgRoot
    Copy-Item -Path $notes -Destination (Join-Path $pkgDocs "$tag.md")
    $zip = Join-Path $out "LiteWSL-$Version-windows-$label.zip"
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [System.IO.Compression.ZipFile]::CreateFromDirectory($pkgRoot, $zip, [System.IO.Compression.CompressionLevel]::Optimal, $true)
    $assets.Add($zip)

    # NSIS 安装包：暂存安装所需文件，并传入版本与架构后缀。
    $stage = Join-Path $out "stage-$arch"
    New-Item -ItemType Directory -Path $stage | Out-Null
    Copy-Item -Path $exe -Destination (Join-Path $stage "lite-wsl.exe")
    Copy-Item -Path @("assets/lite-wsl.ico", "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.txt") -Destination $stage
    $outWin = $out
    $stageWin = $stage
    $defines = @(
        "Unicode true",
        "!define OUTDIR `"$outWin`"",
        "!define INSTDIR_ROOT `"D:\LiteWsl`"",
        "!define STAGE_WIN `"$stageWin`"",
        "!define APP_VERSION `"$Version`"",
        "!define APP_ARCH_SUFFIX `"$suffix`""
    ) -join "`r`n"
    $patched = [Regex]::new("(?m)^Unicode true\r?$").Replace($nsiSource, $defines, 1)
    $nsiPath = Join-Path $stage "installer.nsi"
    [IO.File]::WriteAllText($nsiPath, $patched, (New-Object Text.UTF8Encoding($true)))
    & $Makensis $nsiPath | Out-Host
    if ($LASTEXITCODE -ne 0) {
        throw "makensis failed for $arch"
    }
    $setup = Join-Path $out "LiteWSL-Setup-$Version$suffix.exe"
    if (-not (Test-Path $setup)) {
        throw "安装包未生成: $setup"
    }
    $assets.Add($setup)
}

# 源码包使用当前检出的提交（发布 tag 应与之一致）。
$sourceZip = Join-Path $out "LiteWSL-$Version-source.zip"
& git archive --format=zip "--prefix=LiteWSL-$Version-source/" -o $sourceZip HEAD
if ($LASTEXITCODE -ne 0) {
    throw "git archive failed"
}
$assets.Add($sourceZip)

$sums = foreach ($file in $assets) {
    $hash = (Get-FileHash -Path $file -Algorithm SHA256).Hash.ToLowerInvariant()
    "$hash  $(Split-Path -Leaf $file)"
}
[IO.File]::WriteAllText((Join-Path $out "SHA256SUMS.txt"), (($sums -join "`n") + "`n"), (New-Object Text.UTF8Encoding($false)))

foreach ($target in $targets) {
    foreach ($name in @("build-$($target.Arch)", "stage-$($target.Arch)", "LiteWSL-$Version-windows-$($target.Label)")) {
        $path = Join-Path $out $name
        if (Test-Path $path) { Remove-Item $path -Recurse -Force }
    }
}
Write-Host "已生成发布资产：$out"
Get-ChildItem -Path $out -File | Sort-Object Name | Format-Table Name, Length
