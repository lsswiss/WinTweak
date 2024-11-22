@echo off
title Kontextmenü verwalten - Windows 11
color 0a

echo =========================================
echo   Windows 11 Kontextmenü anpassen
echo =========================================
echo.
echo Wählen Sie eine Option:
echo.
echo 1) Doppeltes Kontextmenü entfernen
echo 2) Änderungen rückgängig machen (Kontextmenü hinzufügen)
echo 3) Beenden
echo.

set /p choice=Wählen Sie eine Option (1/2/3): 

if "%choice%"=="1" (
    echo Entferne modernes Kontextmenü...
    reg add "HKCU\Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}\InprocServer32" /f /ve
    echo Fertig! Starten Sie den Explorer neu.
    pause
    exit
) else if "%choice%"=="2" (
    echo Wiederherstellen des modernen Kontextmenüs...
    reg delete "HKCU\Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}" /f
    echo Fertig! Starten Sie den Explorer neu.
    pause
    exit
) else if "%choice%"=="3" (
    echo Beenden...
    exit
) else (
    echo Ungültige Auswahl! Bitte versuchen Sie es erneut.
    pause
    exit
)
