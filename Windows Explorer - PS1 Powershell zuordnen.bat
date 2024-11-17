:: Inhalt der .bat-Datei zum Verknüpfen von .ps1 mit PowerShell:
@echo off
REG ADD "HKCU\Software\Classes\.ps1" /ve /d "Microsoft.PowerShellScript.1" /f
REG ADD "HKCU\Software\Classes\Microsoft.PowerShellScript.1\Shell\Open\Command" /ve /d "\"C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe\" -ExecutionPolicy Bypass -File \"%%1\"" /f
echo .ps1 files have now been linked to PowerShell.
pause
