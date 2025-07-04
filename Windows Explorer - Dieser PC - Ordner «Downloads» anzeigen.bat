@echo off
REM ueberpruefen, ob das Skript mit Administratorrechten ausgefuert wird
NET SESSION >nul 2>&1
IF %ERRORLEVEL% NEQ 0 (
    echo Dieses Skript muss als Administrator ausgefuehrt werden!
    pause
    exit /b
)

REM Hinzufuegen des Schluessels fuer den Downloads-Ordner
reg add "HKEY_LOCAL_MACHINE\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\MyComputer\NameSpace\{088e3905-0323-4b02-9826-5d99428e115f}" /f

REM HiddenByDefault auf 0 setzen:
reg add "HKEY_LOCAL_MACHINE\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\MyComputer\NameSpace\{088e3905-0323-4b02-9826-5d99428e115f}" /v "HiddenByDefault" /t REG_DWORD /d 0 /f


echo Der Registrierungsschluessel fuer den Downloads-Ordner wurde erfolgreich hinzugefuegt!
pause
