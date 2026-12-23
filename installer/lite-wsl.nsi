; Lite WSL NSIS 安装脚本（本地安装与静默升级）。
; 由 scripts/build-installer-nsis.sh 传入版本、输出目录、暂存目录（Windows 路径）。
; 本文件包含中文，必须以 UTF-8 BOM 保存，构建脚本会自动补 BOM。
Unicode true
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "StrFunc.nsh"
${StrStr}

!ifndef APP_VERSION
  !define APP_VERSION "0.4.10"
!endif
!ifndef OUTDIR
  !define OUTDIR "D:\LiteWsl"
!endif
!ifndef STAGE_WIN
  !define STAGE_WIN "."
!endif
!ifndef INSTDIR_ROOT
  !define INSTDIR_ROOT "D:\LiteWsl"
!endif
!ifndef APP_ARCH_SUFFIX
  !define APP_ARCH_SUFFIX ""
!endif

!define APP_NAME "Lite WSL"
!define APP_EXE "LiteWsl.exe"
!define APP_ICON "LiteWsl.ico"
!define APP_UNINSTALL "LiteWslUninstall.exe"
!define LEGACY_APP_EXE "lite-wsl.exe"
!define LEGACY_APP_ICON "lite-wsl.ico"
!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\LiteWSL"

Name "${APP_NAME}"
BrandingText "${APP_NAME} ${APP_VERSION}"
OutFile "${OUTDIR}\LiteWSL-Setup-${APP_VERSION}${APP_ARCH_SUFFIX}.exe"
InstallDir "${INSTDIR_ROOT}"
InstallDirRegKey HKCU "Software\LiteWSL" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 32
XPStyle on

!define MUI_ABORTWARNING
!define MUI_ICON "${STAGE_WIN}\${APP_ICON}"
!define MUI_UNICON "${STAGE_WIN}\${APP_ICON}"
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "启动 ${APP_NAME}"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "English"

; 旧版正在运行时不能覆盖可执行文件：解析 tasklist 输出，不替用户结束进程。
Function .onInit
  nsExec::ExecToStack `"$SYSDIR\tasklist.exe" /FI "IMAGENAME eq ${APP_EXE}" /FO CSV /NH`
  Pop $0
  Pop $1
  StrCmp $0 "0" check_process
  MessageBox MB_ICONSTOP|MB_OK "无法检查正在运行的进程，安装已中止。" /SD IDOK
  SetErrorLevel 2
  Quit
check_process:
  ${StrStr} $2 $1 "${APP_EXE}"
  StrCmp $2 "" check_legacy
  MessageBox MB_ICONSTOP|MB_OK "${APP_NAME} 正在运行。请先从托盘退出，再重新运行安装程序。" /SD IDOK
  SetErrorLevel 2
  Quit
check_legacy:
  nsExec::ExecToStack `"$SYSDIR\tasklist.exe" /FI "IMAGENAME eq ${LEGACY_APP_EXE}" /FO CSV /NH`
  Pop $0
  Pop $1
  StrCmp $0 "0" check_legacy_process
  MessageBox MB_ICONSTOP|MB_OK "无法检查正在运行的进程，安装已中止。" /SD IDOK
  SetErrorLevel 2
  Quit
check_legacy_process:
  ${StrStr} $2 $1 "${LEGACY_APP_EXE}"
  StrCmp $2 "" done
  MessageBox MB_ICONSTOP|MB_OK "${APP_NAME}（旧版 ${LEGACY_APP_EXE}）正在运行。请先从托盘退出，再重新运行安装程序。" /SD IDOK
  SetErrorLevel 2
  Quit
done:
FunctionEnd

Section "Lite WSL" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  File "${STAGE_WIN}\${APP_EXE}"
  File "${STAGE_WIN}\${APP_ICON}"
  File "${STAGE_WIN}\LICENSE"
  File "${STAGE_WIN}\NOTICE"
  File "${STAGE_WIN}\THIRD_PARTY_NOTICES.txt"
  File "${STAGE_WIN}\.mygo-files"
  File "${STAGE_WIN}\README.md"
  ; 新旧文件名不能并存，升级时清理旧版遗留的 exe、图标与卸载器。
  Delete "$INSTDIR\${LEGACY_APP_EXE}"
  Delete "$INSTDIR\${LEGACY_APP_ICON}"
  Delete "$INSTDIR\Uninstall.exe"
  WriteUninstaller "$INSTDIR\${APP_UNINSTALL}"
  WriteRegStr HKCU "Software\LiteWSL" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\${APP_ICON}"
  WriteRegStr HKCU "${UNINST_KEY}" "Publisher" "Lite WSL contributors"
  WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" '"$INSTDIR\${APP_UNINSTALL}"'
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoRepair" 1
  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_ICON}" 0
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\卸载 ${APP_NAME}.lnk" "$INSTDIR\${APP_UNINSTALL}"
  CreateShortCut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_ICON}" 0
  System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\${APP_EXE}"
  Delete "$INSTDIR\${APP_ICON}"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\NOTICE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.txt"
  Delete "$INSTDIR\${APP_UNINSTALL}"
  Delete "$INSTDIR\${LEGACY_APP_EXE}"
  Delete "$INSTDIR\${LEGACY_APP_ICON}"
  Delete "$INSTDIR\Uninstall.exe"
  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\卸载 ${APP_NAME}.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"
  Delete "$DESKTOP\${APP_NAME}.lnk"
  DeleteRegKey HKCU "${UNINST_KEY}"
  DeleteRegKey HKCU "Software\LiteWSL"
  RMDir "$INSTDIR"
  System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
SectionEnd
