; Custom steps for the Windows (NSIS) installer and uninstaller.
; electron-builder includes build/installer.nsh automatically.
;
; Installing over an existing copy: electron-builder's installer first runs
; the installed version's uninstaller silently (/S /KEEP_APP_DATA --updated),
; then installs the new files. That uninstall never asks the question below
; and never touches data, so upgrades keep the user's debts and plan.
;
; Uninstalling from Windows Settings (or the Start Menu): ask whether to keep
; the data or delete it. Keeping is the default. A silent uninstall (/S)
; keeps data unless --delete-app-data is passed.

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
