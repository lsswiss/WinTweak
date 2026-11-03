@echo off
:: Administrator-Rechte prüfen
net session >nul 2>&1
if %errorLevel% neq 0 (
    echo BITTE ALS ADMINISTRATOR AUSFUEHREN!
    pause
    exit /b
)

echo Wende erweiterte Registry-Fixes an...

:: --- 1. STARTSEITE (HOME) ENTFERNEN ---
:: Methode A: HubMode aktivieren
reg add "HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer" /v "HubMode" /t REG_DWORD /d 1 /f
:: Methode B: Aus dem globalen Desktop-Namensraum loeschen
reg delete "HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\Desktop\NameSpace\{f874310e-b6b7-47dc-bc84-b9e6b38f5903}" /f >nul 2>&1
:: Methode C: Benutzerbasierten CLSID-Eintrag auf unsichtbar setzen
reg add "HKCU\Software\Classes\CLSID\{f874310e-b6b7-47dc-bc84-b9e6b38f5903}" /v "System.IsPinnedToNameSpaceTree" /t REG_DWORD /d 0 /f

:: --- 2. GALERIE (GALLERY) ENTFERNEN ---
:: Methode A: Den neuen offiziellen Schalter nutzen
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced" /v "ShowGallery" /t REG_DWORD /d 0 /f
:: Methode B: Aus dem globalen Desktop-Namensraum loeschen
reg delete "HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\Desktop\NameSpace\{e88865ea-0e1c-4e20-9aa6-edcd0212c87c}" /f >nul 2>&1
:: Methode C: Dynamischen Namensraum loeschen (falls vorhanden)
for /f "tokens=*" %%a in ('reg query "HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\Desktop" /k /f "NameSpace_"') do (
    reg delete "%%a\{e88865ea-0e1c-4e20-9aa6-edcd0212c87c}" /f >nul 2>&1
)

:: --- 3. STANDARD-ORDNER AUF "DIESER PC" SETZEN ---
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced" /v "LaunchTo" /t REG_DWORD /d 1 /f

echo.
echo Starte Windows Explorer neu...
taskkill /f /im explorer.exe
timeout /t 2 >nul
start explorer.exe

echo.
echo Fertig! Bitte pruefen, ob die Eintraege jetzt verschwunden sind.
pause
