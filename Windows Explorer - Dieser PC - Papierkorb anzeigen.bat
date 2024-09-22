@echo off
REM ueberpruefen, ob das Skript mit Administratorrechten ausgefuert wird
NET SESSION >nul 2>&1
IF %ERRORLEVEL% NEQ 0 (
    echo Dieses Skript muss als Administrator ausgefuehrt werden!
    pause
    exit /b
)

REM Hinzufuegen des Schluessels fuer den Downloads-Ordner
reg add "HKEY_LOCAL_MACHINE\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\MyComputer\NameSpace\{645FF040-5081-101B-9F08-00AA002F954E}" /f

echo Der Registrierungsschluessel fuer den Downloads-Ordner wurde erfolgreich hinzugefuegt!
pause
