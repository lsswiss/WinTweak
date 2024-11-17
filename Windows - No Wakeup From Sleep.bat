@echo off

:: Automatisches Aufwachen verhindern, damit der Akku nicht leergemacht wird in der Laptoptasche.

:: Check if the script is run with administrator privileges
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Error: This script must be run as an administrator.
    pause
    exit /b 1
)

:: Disable Wake Timers in the Registry for both AC and DC (battery) mode
echo Disabling Wake Timers for AC and DC...

:: Disable Wake Timers for AC power (plugged in)
reg add "HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Controls\Power" /v "ActiveWakeTimer" /t REG_DWORD /d 0 /f

:: Disable Wake Timers for battery power (on battery)
reg add "HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Controls\Power" /v "InactiveWakeTimer" /t REG_DWORD /d 0 /f

echo Wake timers have been disabled.

:: Inform the user that changes are applied
pause
