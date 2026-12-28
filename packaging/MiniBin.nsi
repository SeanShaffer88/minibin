Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
!include "WinVer.nsh"
!include "FileFunc.nsh"
!include "Sections.nsh"
!define APPNAME "MiniBin WinRust"
!define VERSION "0.1.0-beta.1"
!define APPKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\MiniBin.WinRust.4AA269C5"
!define RUNKEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define RUNVALUE "MiniBin.WinRust.4AA269C5"
!define MUTEX "Local\MiniBin.WinRust.4AA269C5-839A-49B7-8964-AD894B282A70"
!ifndef BUILD_EXE
!error "BUILD_EXE must be the exact qualified candidate executable"
!endif
!ifndef OUT_EXE
!error "OUT_EXE must be explicit"
!endif
Name "${APPNAME} ${VERSION}"
OutFile "${OUT_EXE}"
InstallDir "$LOCALAPPDATA\Programs\MiniBin-WinRust"
RequestExecutionLevel user
SetCompressor /SOLID lzma
ShowInstDetails show
ShowUninstDetails show
VIProductVersion "0.1.0.1"
VIAddVersionKey "ProductName" "MiniBin WinRust"
VIAddVersionKey "FileDescription" "MiniBin WinRust per-user setup"
VIAddVersionKey "FileVersion" "0.1.0-beta.1"
VIAddVersionKey "LegalCopyright" "MiniBin contributors"

Var RunState
Var ExpectedRun
!define MUI_FINISHPAGE_RUN "$INSTDIR\MiniBin.exe"
!define MUI_FINISHPAGE_RUN_NOTCHECKED
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; Exact distinct Run value admission. Only true NOT_FOUND means absent.
; Query metadata first so ReadRegStr cannot coerce another registry type.
!macro DefineRunReader prefix
Function ${prefix}CheckRunValue
  StrCpy $RunState 2
  StrCpy $ExpectedRun '$\"$INSTDIR\MiniBin.exe$\"'
  System::Call 'advapi32::RegOpenKeyExW(p 0x80000001, w "${RUNKEY}", i 0, i 1, *p .r0) i.r1'
  StrCmp $1 2 absent
  StrCmp $1 0 0 done
  System::Call 'advapi32::RegQueryValueExW(p r0, w "${RUNVALUE}", p 0, *i .r2, p 0, *i .r3) i.r1'
  System::Call 'advapi32::RegCloseKey(p r0)'
  StrCmp $1 2 absent
  StrCmp $1 0 0 done
  StrCmp $2 1 0 done
  ; Exact expected string is short; unknown/oversized data never replaced.
  IntCmp $3 2048 valid_size valid_size done
  valid_size:
  ClearErrors
  ReadRegStr $2 HKCU "${RUNKEY}" "${RUNVALUE}"
  IfErrors done
  StrCmpS $2 $ExpectedRun 0 done
  StrCpy $RunState 1
  Goto done
  absent:
  StrCpy $RunState 0
  done:
FunctionEnd
!macroend
!insertmacro DefineRunReader ""
!insertmacro DefineRunReader "un."

Section "MiniBin (required)" SEC_MAIN
  SectionIn RO
  SetOutPath "$INSTDIR"
  File /oname=MiniBin.exe "${BUILD_EXE}"
  File /oname=LICENSE.txt "..\LICENSE"
  File /oname=ATTRIBUTION.txt "..\ATTRIBUTION.md"
  File /oname=GO-LICENSE.txt "..\third-party\GO-LICENSE.txt"
  File /oname=GO-PATENTS.txt "..\third-party\GO-PATENTS.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "${APPKEY}" "DisplayName" "${APPNAME}"
  WriteRegStr HKCU "${APPKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${APPKEY}" "Publisher" "MiniBin contributors"
  WriteRegStr HKCU "${APPKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${APPKEY}" "DisplayIcon" "$INSTDIR\MiniBin.exe"
  WriteRegStr HKCU "${APPKEY}" "UninstallString" '$\"$INSTDIR\Uninstall.exe$\"'
  WriteRegStr HKCU "${APPKEY}" "QuietUninstallString" '$\"$INSTDIR\Uninstall.exe$\" /S'
  WriteRegDWORD HKCU "${APPKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${APPKEY}" "NoRepair" 1
SectionEnd

Section /o "Start MiniBin when I sign in" SEC_STARTUP
SectionEnd

Section "-Apply selected startup preference"
  Call CheckRunValue
  StrCmp $RunState 2 conflict
  SectionGetFlags ${SEC_STARTUP} $0
  IntOp $0 $0 & ${SF_SELECTED}
  StrCmp $0 ${SF_SELECTED} enable disable
  enable:
    StrCmp $RunState 1 done
    ClearErrors
    WriteRegStr HKCU "${RUNKEY}" "${RUNVALUE}" "$ExpectedRun"
    IfErrors conflict
    Goto done
  disable:
    StrCmp $RunState 0 done
    ClearErrors
    DeleteRegValue HKCU "${RUNKEY}" "${RUNVALUE}"
    IfErrors conflict
    Goto done
  conflict:
    MessageBox MB_ICONSTOP "MiniBin startup registration could not be verified or changed." /SD IDOK
    SetErrorLevel 2
    Abort
  done:
SectionEnd

Function .onInit
  SetShellVarContext current
  StrCpy $INSTDIR "$LOCALAPPDATA\Programs\MiniBin-WinRust"
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "Windows 11 x64 is required." /SD IDOK
    Abort
  ${EndIf}
  ${IfNot} ${AtLeastWin11}
    MessageBox MB_ICONSTOP "Windows 11 is required." /SD IDOK
    Abort
  ${EndIf}
  System::Call 'kernel32::OpenMutexW(i 0x100000, i 0, w "${MUTEX}") p.r0'
  StrCmp $0 0 +4
    System::Call 'kernel32::CloseHandle(p r0)'
    MessageBox MB_ICONSTOP "Exit MiniBin from its tray menu before installing." /SD IDOK
    Abort
  ; Existing directory requires the exact app registration identity.
  IfFileExists "$INSTDIR\." 0 new_install
    ReadRegStr $0 HKCU "${APPKEY}" "InstallLocation"
    StrCmpS $0 $INSTDIR existing_install
    Goto collision
  new_install:
    ClearErrors
    ReadRegStr $0 HKCU "${APPKEY}" "InstallLocation"
    IfErrors preference
    Goto collision
  existing_install:
    ReadRegStr $0 HKCU "${APPKEY}" "DisplayName"
    StrCmpS $0 "${APPNAME}" preference
  collision:
    MessageBox MB_ICONSTOP "An unrecognized MiniBin folder or registration was found. Setup will not overwrite it." /SD IDOK
    Abort
  preference:
    Call CheckRunValue
    StrCmp $RunState 2 startup_conflict
    StrCmp $RunState 1 0 explicit
    SectionSetFlags ${SEC_STARTUP} ${SF_SELECTED}
  explicit:
    ${GetParameters} $0
    ClearErrors
    ${GetOptions} $0 "/AUTORUN" $1
    ${IfNot} ${Errors}
      SectionSetFlags ${SEC_STARTUP} ${SF_SELECTED}
    ${EndIf}
    ClearErrors
    ${GetOptions} $0 "/NOAUTORUN" $1
    ${IfNot} ${Errors}
      SectionSetFlags ${SEC_STARTUP} 0
    ${EndIf}
    Goto done
  startup_conflict:
    MessageBox MB_ICONSTOP "An unrecognized startup registration was found. Setup will not overwrite it." /SD IDOK
    Abort
  done:
FunctionEnd

Function un.onInit
  SetShellVarContext current
  StrCmpS $INSTDIR "$LOCALAPPDATA\Programs\MiniBin-WinRust" +3
    MessageBox MB_ICONSTOP "Unrecognized installation path." /SD IDOK
    Abort
  System::Call 'kernel32::OpenMutexW(i 0x100000, i 0, w "${MUTEX}") p.r0'
  StrCmp $0 0 +4
    System::Call 'kernel32::CloseHandle(p r0)'
    MessageBox MB_ICONSTOP "Exit MiniBin from its tray menu before uninstalling." /SD IDOK
    Abort
  ReadRegStr $0 HKCU "${APPKEY}" "InstallLocation"
  StrCmpS $0 $INSTDIR 0 conflict
  ReadRegStr $0 HKCU "${APPKEY}" "DisplayName"
  StrCmpS $0 "${APPNAME}" 0 conflict
  Call un.CheckRunValue
  StrCmp $RunState 2 conflict done
  conflict:
    MessageBox MB_ICONSTOP "Installation or startup identity could not be verified." /SD IDOK
    Abort
  done:
FunctionEnd

Section "Uninstall"
  Call un.CheckRunValue
  StrCmp $RunState 2 conflict
  StrCmp $RunState 0 files
  ClearErrors
  DeleteRegValue HKCU "${RUNKEY}" "${RUNVALUE}"
  IfErrors conflict
  files:
  Delete "$INSTDIR\MiniBin.exe"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\ATTRIBUTION.txt"
  Delete "$INSTDIR\GO-LICENSE.txt"
  Delete "$INSTDIR\GO-PATENTS.txt"
  Delete "$INSTDIR\Uninstall.exe"
  DeleteRegKey HKCU "${APPKEY}"
  RMDir "$INSTDIR"
  Goto done
  conflict:
    MessageBox MB_ICONSTOP "Startup registration changed. Uninstall will not delete an unrecognized value." /SD IDOK
    SetErrorLevel 2
    Abort
  done:
SectionEnd
