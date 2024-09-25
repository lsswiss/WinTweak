@echo off
:: Snap-Assist in Windows deaktivieren

:: Deaktiviere Vorschläge für weiteres Fenster beim Andocken
reg add "HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced" /v SnapAssist /t REG_DWORD /d 0 /f

:: Deaktiviere das automatische Andocken von Fenstern
reg add "HKEY_CURRENT_USER\Control Panel\Desktop" /v WindowArrangementActive /t REG_SZ /d 0 /f

:: Neustart des Explorer-Prozesses, um die Änderungen sofort wirksam zu machen
taskkill /f /im explorer.exe
start explorer.exe

echo Snap-Assist wurde deaktiviert.
