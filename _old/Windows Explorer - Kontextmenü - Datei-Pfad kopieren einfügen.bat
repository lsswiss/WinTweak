@echo off


:: Hinzufügen des Menüeintrags zum Kopieren des Dateipfads

REM ueberpruefen, ob das Skript mit Administratorrechten ausgefuert wird
NET SESSION >nul 2>&1
IF %ERRORLEVEL% NEQ 0 (
    echo Run as Admin!
    pause
    exit /b
)


copy %~dp0\replaceslop-gocopypath.exe %SystemRoot%


:: Erstellt den Hauptschlüssel und setzt den Standardwert (@) auf "Pfad kopieren"
reg add "HKEY_CLASSES_ROOT\Directory\Background\shell\X_CopyPath" /ve /t REG_SZ /d "Copy Path" /f

:: Erstellt den Unterschlüssel "command" und setzt den Befehl für den Standardwert (@)
reg add "HKEY_CLASSES_ROOT\Directory\Background\shell\X_CopyPath\command" /ve /t REG_SZ /d "replaceslop-gocopypath.exe %%V" /f

echo Done. Contextmenu added.
pause


