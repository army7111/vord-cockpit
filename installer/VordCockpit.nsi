; Installer di Vord Cockpit (NSIS, costruito su Linux con makensis da tools/installer.sh).
; Mette l'agent in Programmi, il monitor virtuale (Virtual Display Driver) col suo driver firmato, l'attività
; pianificata che l'icona lancia senza domande, le regole del firewall. La disinstallazione toglie tutto.
Unicode true
!include "MUI2.nsh"

!ifndef VERSIONE
  !define VERSIONE "0.0.0"
!endif
!ifndef USCITA
  !define USCITA "VordCockpitSetup.exe"
!endif
!define NOME "Vord Cockpit"
!define CHIAVE "Software\Microsoft\Windows\CurrentVersion\Uninstall\VordCockpit"

Name "${NOME} ${VERSIONE}"
OutFile "${USCITA}"
InstallDir "$PROGRAMFILES64\Vord Cockpit"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
BrandingText "${NOME} ${VERSIONE}"
VIProductVersion "${VERSIONE}.0"
VIAddVersionKey /LANG=1040 "ProductName" "${NOME}"
VIAddVersionKey /LANG=1040 "FileDescription" "Installazione di ${NOME}"
VIAddVersionKey /LANG=1040 "FileVersion" "${VERSIONE}"
VIAddVersionKey /LANG=1040 "ProductVersion" "${VERSIONE}"
VIAddVersionKey /LANG=1040 "LegalCopyright" "GPL-3.0"

!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TEXT "Vord Cockpit porta gli schermi e i pulsanti degli aerei di DCS World sul tuo tablet Android.$\r$\n$\r$\nVerranno installati:$\r$\n  - il programma Vord Cockpit;$\r$\n  - un monitor virtuale (Virtual Display Driver), acceso solo mentre Vord Cockpit è aperto;$\r$\n  - le regole del firewall di Windows per il tablet.$\r$\n$\r$\nChiudi DCS prima di continuare."
!define MUI_FINISHPAGE_TEXT "Fatto.$\r$\n$\r$\nOgni volta che vuoi volare: apri Vord Cockpit dall'icona sul desktop, poi DCS.$\r$\nLa prima volta, nella finestra di Vord Cockpit c'è il QR per scaricare l'app sul tablet e quello per abbinarlo."
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Apri Vord Cockpit adesso"
!define MUI_FINISHPAGE_RUN_FUNCTION Avvia
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Italian"

Function Avvia
  Exec '"$SYSDIR\schtasks.exe" /Run /TN "Vord Cockpit"'
FunctionEnd

Section "Vord Cockpit"
  SetShellVarContext all
  ; un agent già aperto va chiuso (l'exe sarebbe bloccato)
  nsExec::Exec '"$SYSDIR\schtasks.exe" /End /TN "Vord Cockpit"'
  nsExec::Exec '"$SYSDIR\taskkill.exe" /IM VordCockpit.exe /T'
  Sleep 2000
  SetOutPath "$INSTDIR"
  File "..\dist\setup\VordCockpit.exe"
  File "..\LICENSE"
  SetOutPath "$INSTDIR\driver"
  File "terzi\vdd\MttVDD.inf"
  File "terzi\vdd\mttvdd.cat"
  File "terzi\vdd\MttVDD.dll"
  File "terzi\nefconc.exe"
  File "terzi\LICENSE-VirtualDisplayDriver.txt"
  File "terzi\LICENSE-nefcon.txt"
  File "vdd_settings.xml"
  File "..\dist\setup\installa.ps1"
  File "..\dist\setup\disinstalla.ps1"

  DetailPrint "Monitor virtuale, attività e firewall..."
  nsExec::ExecToLog '"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -ExecutionPolicy Bypass -File "$INSTDIR\driver\installa.ps1" -Dir "$INSTDIR"'
  Pop $0
  StrCmp $0 "0" +3
    MessageBox MB_ICONEXCLAMATION "Qualcosa non è andato nell'installazione del monitor virtuale (codice $0).$\r$\nI dettagli sono in $INSTDIR\installazione.log"
    DetailPrint "ERRORE $0: vedi installazione.log"

  ; l'icona lancia l'attività pianificata (privilegi elevati senza la finestra di Windows)
  CreateShortcut "$DESKTOP\Vord Cockpit.lnk" "$SYSDIR\schtasks.exe" '/Run /TN "Vord Cockpit"' "$INSTDIR\VordCockpit.exe" 0 SW_SHOWMINIMIZED
  CreateShortcut "$SMPROGRAMS\Vord Cockpit.lnk" "$SYSDIR\schtasks.exe" '/Run /TN "Vord Cockpit"' "$INSTDIR\VordCockpit.exe" 0 SW_SHOWMINIMIZED

  WriteUninstaller "$INSTDIR\Disinstalla.exe"
  WriteRegStr HKLM "${CHIAVE}" "DisplayName" "${NOME}"
  WriteRegStr HKLM "${CHIAVE}" "DisplayVersion" "${VERSIONE}"
  WriteRegStr HKLM "${CHIAVE}" "Publisher" "Army7111"
  WriteRegStr HKLM "${CHIAVE}" "DisplayIcon" "$INSTDIR\VordCockpit.exe"
  WriteRegStr HKLM "${CHIAVE}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${CHIAVE}" "URLInfoAbout" "https://github.com/army7111/vord-cockpit"
  WriteRegStr HKLM "${CHIAVE}" "UninstallString" '"$INSTDIR\Disinstalla.exe"'
  WriteRegStr HKLM "${CHIAVE}" "QuietUninstallString" '"$INSTDIR\Disinstalla.exe" /S'
  WriteRegDWORD HKLM "${CHIAVE}" "NoModify" 1
  WriteRegDWORD HKLM "${CHIAVE}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  SetShellVarContext all
  DetailPrint "Chiudo Vord Cockpit e tolgo monitor virtuale, attività e firewall..."
  nsExec::ExecToLog '"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -ExecutionPolicy Bypass -File "$INSTDIR\driver\disinstalla.ps1" -Dir "$INSTDIR"'
  Delete "$DESKTOP\Vord Cockpit.lnk"
  Delete "$SMPROGRAMS\Vord Cockpit.lnk"
  RMDir /r "$INSTDIR\driver"
  Delete "$INSTDIR\VordCockpit.exe"
  Delete "$INSTDIR\VordCockpit.exe.vecchio"
  Delete "$INSTDIR\vord-video.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\installazione.log"
  Delete "$INSTDIR\Disinstalla.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "${CHIAVE}"
SectionEnd
