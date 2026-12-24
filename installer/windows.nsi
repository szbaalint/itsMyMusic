Unicode true
!include "MUI2.nsh"
!include "x64.nsh"

Name "itsMyMusic"
OutFile "../itsMyMusic-${VERSION}-Setup.exe"
RequestExecutionLevel admin
InstallDir "$PROGRAMFILES64\itsMyMusic"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\itsMyMusic"

!define MUI_COMPONENTSPAGE_NODESC
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Hungarian"

Var PreviousDir

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "Az itsMyMusic 64 bites Windows rendszert igényel."
    Abort
  ${EndIf}
  SetRegView 64
  ReadRegStr $PreviousDir HKLM "${UNINSTALL_KEY}" "InstallLocation"
  ${If} $PreviousDir != ""
    StrCpy $INSTDIR $PreviousDir
  ${EndIf}
FunctionEnd

Section "itsMyMusic"
  SectionIn RO
  SetShellVarContext all
  SetOutPath "$INSTDIR"
  File "../itsMyMusic.exe"
  ; Remove the legacy executable only on an in-place upgrade.
  ${If} $PreviousDir == "$INSTDIR"
    Delete "$INSTDIR\itsMyMusic-Console.exe"
  ${EndIf}
  WriteUninstaller "$INSTDIR\Uninstall-itsMyMusic.exe"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayName" "itsMyMusic"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\itsMyMusic.exe"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall-itsMyMusic.exe"'
  WriteRegDWORD HKLM "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINSTALL_KEY}" "NoRepair" 1
  Delete "$SMPROGRAMS\itsMyMusic.lnk"
SectionEnd

Section "Parancsikon létrehozása a Start menüben"
  CreateShortcut "$SMPROGRAMS\itsMyMusic.lnk" "$INSTDIR\itsMyMusic.exe"
SectionEnd

Section "Uninstall"
  SetRegView 64
  SetShellVarContext all
  Delete "$SMPROGRAMS\itsMyMusic.lnk"
  Delete "$INSTDIR\itsMyMusic.exe"
  Delete "$INSTDIR\Uninstall-itsMyMusic.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "${UNINSTALL_KEY}"
SectionEnd
