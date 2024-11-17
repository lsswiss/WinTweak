@echo off
:: Überprüfen, ob das Skript mit Administratorrechten ausgeführt wird
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo This script must be run as an administrator.
    pause
    exit /b
)

:: Führen Sie powercfg /energy aus
powercfg /energy

:: Pause zum Anhalten des Skripts, damit der Benutzer die URL des Berichts sehen kann
pause
