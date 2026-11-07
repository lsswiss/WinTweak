@echo off
:: Last Active Click aktivieren:
:: Klick auf ein gruppiertes Taskleisten-Icon oeffnet direkt das zuletzt
:: aktive Fenster der App, statt die Mini-Vorschau zu zeigen.
:: Der Wert liegt in HKCU - keine Administrator-Rechte noetig.

echo Aktiviere Last Active Click...

reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced" /v "LastActiveClick" /t REG_DWORD /d 1 /f

echo.
echo Starte Windows Explorer neu...
taskkill /f /im explorer.exe
timeout /t 2 >nul
start explorer.exe

echo.
echo Fertig! Klick auf ein gruppiertes Icon springt jetzt zum letzten aktiven Fenster.
echo Die Vorschau erscheint weiterhin beim Ueberfahren mit der Maus.
echo Rueckgaengig: LastActiveClick in HKCU\...\Explorer\Advanced auf 0 setzen.
pause
