; Lite WSL 极薄无界面自解压引导壳：
; 解压后直接拉起内置的 Arc 风格安装向导（LiteWsl.exe --setup），与主程序共享同一份
; MyGo Native UI，无重复运行库体积；同时完整透传 /S /D=... 静默安装参数。
; 本文件包含中文，构建脚本会以 UTF-8 BOM 保存。
Unicode true
!include "LogicLib.nsh"
!include "FileFunc.nsh"

!ifndef APP_VERSION
  !define APP_VERSION "0.6.3"
!endif
!ifndef OUTDIR
  !define OUTDIR "D:\LiteWsl"
!endif
!ifndef STAGE_WIN
  !define STAGE_WIN "."
!endif
!ifndef INSTDIR_ROOT
  !define INSTDIR_ROOT "$LOCALAPPDATA\Programs\LiteWsl"
!endif
!ifndef APP_ARCH_SUFFIX
  !define APP_ARCH_SUFFIX ""
!endif

!define APP_NAME "Lite WSL"
!define APP_EXE "LiteWsl.exe"
!define APP_ICON "LiteWsl.ico"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "${OUTDIR}\LiteWSL-Setup-${APP_VERSION}${APP_ARCH_SUFFIX}.exe"
InstallDir "${INSTDIR_ROOT}"
InstallDirRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\io.lite-wsl.desktop" "InstallLocation"
RequestExecutionLevel user
SilentInstall silent
SetCompressor /SOLID lzma
SetCompressorDictSize 8
Icon "${STAGE_WIN}\${APP_ICON}"

Section "Bootstrap" SecMain
  InitPluginsDir
  SetOutPath "$PLUGINSDIR\payload"
  File "${STAGE_WIN}\${APP_EXE}"
  File "${STAGE_WIN}\${APP_ICON}"
  File "${STAGE_WIN}\LICENSE"
  File "${STAGE_WIN}\NOTICE"
  File "${STAGE_WIN}\THIRD_PARTY_NOTICES.txt"
  File "${STAGE_WIN}\.mygo-files"
  File "${STAGE_WIN}\README.md"

  ${GetParameters} $R0
  ClearErrors
  ${GetOptions} $R0 "/S" $R1
  ${If} ${Errors}
    ExecWait '"$PLUGINSDIR\payload\${APP_EXE}" --setup --source "$PLUGINSDIR\payload" --dir "$INSTDIR"' $0
  ${Else}
    ExecWait '"$PLUGINSDIR\payload\${APP_EXE}" --setup --silent --source "$PLUGINSDIR\payload" --dir "$INSTDIR"' $0
  ${EndIf}
  SetErrorLevel $0
SectionEnd
