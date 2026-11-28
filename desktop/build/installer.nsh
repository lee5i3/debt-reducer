; Custom steps for the Windows (NSIS) installer and uninstaller.
; electron-builder includes build/installer.nsh automatically, in both the
; installer and the uninstaller build (BUILD_UNINSTALLER).
;
; Installing over an existing copy adds two wizard pages after the folder
; page, each shown only when it applies:
;   1. Close Debt Reducer: the app is running. Next stays disabled until it
;      has stopped; a button closes it (then force-closes if it hangs).
;   2. Remove the old version: says which version is installed and where.
;      Install removes it first (its own uninstaller, silently, with
;      /KEEP_APP_DATA --updated so data is never touched), then installs.
; A silent install (/S) shows no pages; electron-builder's install step
; still closes the app and removes the old version itself.
;
; Uninstalling from Windows Settings (or the Start Menu): ask whether to keep
; the data or delete it. Keeping is the default. A silent uninstall (/S)
; keeps data unless --delete-app-data is passed.

!ifndef BUILD_UNINSTALLER
  !include nsDialogs.nsh

  Var drOldVersion   ; installed version, for the remove page
  Var drStatus       ; status line on the current page
  Var drCloseButton
  Var drCloseClicks  ; the second click force-closes

  !macro customPageAfterChangeDir
    Page custom drClosePageCreate drClosePageLeave
    Page custom drRemovePageCreate drRemovePageLeave
    !insertmacro drPageFunctions
  !macroend

  ; The page functions are a macro, expanded with the pages above: this
  ; file is read before electron-builder's common.nsh, which defines
  ; APP_EXECUTABLE_FILENAME and the registry keys they use.
  !macro drPageFunctions

  ; drIsRunning sets $0 to 1 when the user has Debt Reducer open, else 0.
  ; The same tasklist check electron-builder uses without PowerShell.
  Function drIsRunning
    nsExec::Exec `"$SYSDIR\cmd.exe" /C tasklist /FI "USERNAME eq %USERNAME%" /FI "IMAGENAME eq ${APP_EXECUTABLE_FILENAME}" /FO CSV /NH | "$SYSDIR\findstr.exe" /B /I /C:"\"${APP_EXECUTABLE_FILENAME}\""`
    Pop $0 ; findstr exits 0 when it found the app
    ${if} $0 == 0
      StrCpy $0 1
    ${else}
      StrCpy $0 0
    ${endIf}
  FunctionEnd

  ; drNextButton enables ($0 = 1) or disables ($0 = 0) the Next/Install button.
  Function drNextButton
    GetDlgItem $1 $HWNDPARENT 1
    EnableWindow $1 $0
  FunctionEnd

  ; --- Page 1: Close Debt Reducer --------------------------------------

  Function drClosePageCreate
    Call drIsRunning
    ${if} $0 == 0
      Abort ; not running: skip the page
    ${endIf}

    !insertmacro MUI_HEADER_TEXT "Close Debt Reducer" "Debt Reducer is running. It needs to close before setup can continue."
    nsDialogs::Create 1018
    Pop $1

    ${NSD_CreateLabel} 0 0 100% 40u "Debt Reducer is open, so setup can't update it yet.$\r$\n$\r$\nChoose Close Debt Reducer, or close it yourself. Your debts and plan are saved as you go, so nothing is lost."
    Pop $1
    ${NSD_CreateButton} 0 48u 120u 16u "Close Debt Reducer"
    Pop $drCloseButton
    ${NSD_OnClick} $drCloseButton drCloseApp
    ${NSD_CreateLabel} 0 76u 100% 30u "Waiting for Debt Reducer to close..."
    Pop $drStatus

    StrCpy $drCloseClicks 0
    StrCpy $0 0
    Call drNextButton
    ; Check every second; Next comes on once the app has stopped.
    ${NSD_CreateTimer} drClosePoll 1000
    nsDialogs::Show
  FunctionEnd

  Function drClosePoll
    Call drIsRunning
    ${if} $0 == 0
      ${NSD_KillTimer} drClosePoll
      ${NSD_SetText} $drStatus "Debt Reducer is closed. Choose Next to continue."
      EnableWindow $drCloseButton 0
      StrCpy $0 1
      Call drNextButton
    ${endIf}
  FunctionEnd

  ; First click asks the app to close (it stops its server and saves its
  ; window); a second click force-closes it in case it's stuck.
  Function drCloseApp
    Pop $1 ; the button
    IntOp $drCloseClicks $drCloseClicks + 1
    ${if} $drCloseClicks == 1
      ${NSD_SetText} $drStatus "Closing Debt Reducer...$\r$\nIf it doesn't close, choose Force Close."
      ${NSD_SetText} $drCloseButton "Force Close"
      nsExec::Exec `"$SYSDIR\cmd.exe" /C taskkill /IM "${APP_EXECUTABLE_FILENAME}" /FI "USERNAME eq %USERNAME%"`
    ${else}
      ${NSD_SetText} $drStatus "Force-closing Debt Reducer..."
      nsExec::Exec `"$SYSDIR\cmd.exe" /C taskkill /F /IM "${APP_EXECUTABLE_FILENAME}" /FI "USERNAME eq %USERNAME%"`
    ${endIf}
    Pop $1
  FunctionEnd

  Function drClosePageLeave
    Call drIsRunning
    ${if} $0 == 1
      MessageBox MB_OK|MB_ICONEXCLAMATION "Debt Reducer is still running. Close it to continue."
      Abort ; stay on the page
    ${endIf}
    ${NSD_KillTimer} drClosePoll
  FunctionEnd

  ; --- Page 2: Remove the old version ----------------------------------

  Function drRemovePageCreate
    ReadRegStr $1 SHELL_CONTEXT "${UNINSTALL_REGISTRY_KEY}" UninstallString
    ${if} $1 == ""
      Abort ; nothing installed: skip the page
    ${endIf}
    ReadRegStr $drOldVersion SHELL_CONTEXT "${UNINSTALL_REGISTRY_KEY}" DisplayVersion
    ReadRegStr $2 SHELL_CONTEXT "${INSTALL_REGISTRY_KEY}" InstallLocation
    ${if} $drOldVersion == ""
      StrCpy $drOldVersion "the installed version"
    ${endIf}

    !insertmacro MUI_HEADER_TEXT "Remove the old version" "Setup removes Debt Reducer $drOldVersion, then installs ${VERSION}."
    nsDialogs::Create 1018
    Pop $1

    ${NSD_CreateLabel} 0 0 100% 64u "Debt Reducer $drOldVersion is installed in:$\r$\n$2$\r$\n$\r$\nWhen you choose Install, setup removes it first and then installs Debt Reducer ${VERSION}.$\r$\n$\r$\nYour debts, plan and settings are kept."
    Pop $1
    ${NSD_CreateLabel} 0 72u 100% 20u ""
    Pop $drStatus
    nsDialogs::Show
  FunctionEnd

  ; Removes the old version before the install step starts, showing it on
  ; the page. The install step's own removal then finds nothing to do.
  Function drRemovePageLeave
    ${NSD_SetText} $drStatus "Removing Debt Reducer $drOldVersion..."
    StrCpy $0 0
    Call drNextButton
    GetDlgItem $1 $HWNDPARENT 2 ; Cancel
    EnableWindow $1 0
    GetDlgItem $1 $HWNDPARENT 3 ; Back
    EnableWindow $1 0

    InitPluginsDir
    ClearErrors
    ; electron-builder's own removal (installUtil.nsh), called directly: its
    ; macro wrapper isn't defined yet where these pages are.
    Push "SHELL_CONTEXT"
    Call uninstallOldVersion
    ${if} ${Errors}
    ${orIf} $R0 != 0
      ${NSD_SetText} $drStatus "Debt Reducer $drOldVersion couldn't be removed."
      MessageBox MB_OK|MB_ICONEXCLAMATION "Debt Reducer $drOldVersion couldn't be removed (code $R0).$\r$\n$\r$\nMake sure Debt Reducer is closed, then choose Install again."
      StrCpy $0 1
      Call drNextButton
      GetDlgItem $1 $HWNDPARENT 2
      EnableWindow $1 1
      GetDlgItem $1 $HWNDPARENT 3
      EnableWindow $1 1
      Abort ; stay on the page
    ${endIf}
    ${NSD_SetText} $drStatus "Removed. Installing Debt Reducer ${VERSION}..."
  FunctionEnd

  !macroend
!endif

!macro customUnInit
  Var /GLOBAL deleteUserData
  StrCpy $deleteUserData "0"

  ${GetParameters} $R0
  ClearErrors
  ${GetOptions} $R0 "--delete-app-data" $R1
  ${ifNot} ${Errors}
    StrCpy $deleteUserData "1"
  ${elseIfNot} ${Silent}
    MessageBox MB_YESNOCANCEL|MB_ICONQUESTION|MB_DEFBUTTON2 \
      "Do you also want to delete your Debt Reducer data?$\r$\n$\r$\n\
Yes: delete your debts and plan for good, including the copy in the folder chosen under Settings > Data.$\r$\n$\r$\n\
No: keep them. They'll be there if you install Debt Reducer again.$\r$\n$\r$\n\
Cancel: don't uninstall." \
      IDYES debtReducerDeleteData IDNO debtReducerKeepData
    Quit
    debtReducerDeleteData:
      StrCpy $deleteUserData "1"
    debtReducerKeepData:
  ${endIf}
!macroend

; Runs before the app's files are removed, so the app can still be started.
!macro customUnInstall
  ${if} $deleteUserData == "1"
    DetailPrint "Deleting your Debt Reducer data"

    ; The database may have been moved under Settings > Data; the app reads
    ; its config.json and removes the database (and backups) wherever it is.
    ExecWait '"$INSTDIR\${APP_EXECUTABLE_FILENAME}" --remove-data' $R0
    ${if} $R0 != 0
      DetailPrint "Couldn't remove the data in the chosen folder (exit code $R0)"
    ${endIf}

    ; Electron's own folder: config, log, window size and the default
    ; database. Electron always keeps it per user, under the product name.
    SetShellVarContext current
    RMDir /r "$APPDATA\${PRODUCT_NAME}"
    ${if} $installMode == "all"
      SetShellVarContext all
    ${endIf}
  ${endIf}
!macroend
