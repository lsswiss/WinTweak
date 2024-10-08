@echo off
rem Codepage auf UTF-8 setzen
chcp 65001 >nul
rem Codepage auf ANSI setzen
rem chcp 1252 >nul


:: Hinzufügen des Menüeintrags zum Kopieren des Dateipfads

REM ueberpruefen, ob das Skript mit Administratorrechten ausgefuert wird
NET SESSION >nul 2>&1
IF %ERRORLEVEL% NEQ 0 (
    echo Dieses Skript muss als Administrator ausgeführt werden!
    pause
    exit /b
)

(
	echo Dim textToCopy
	echo ' Text, der in die Zwischenablage kopiert werden soll:
	echo Set objArgs = WScript.Arguments : If objArgs.Count ^> 0 Then filePath = objArgs(0^)
	echo textToCopy = filePath
	echo.
	echo ' Erstelle eine temporäre Datei
	echo Dim fso, tempFile
	echo Set fso = CreateObject("Scripting.FileSystemObject"^)
	echo tempFile = fso.GetSpecialFolder(2^) ^& "\tempClipboard.txt" ' Temporäre Datei im Temp-Verzeichnis
	echo.
	echo ' Schreibe den Text in die temporäre Datei
	echo With fso.CreateTextFile(tempFile, True^)
	echo     .Write textToCopy
	echo     .Close
	echo End With
	echo.
	echo ' Führe den Clip-Befehl aus, um den Inhalt der Datei in die Zwischenablage zu kopieren
	echo Set WshShell = CreateObject("WScript.Shell"^)
	echo WshShell.Run "cmd /c type """ ^& tempFile ^& """ | clip", 0, True
	echo.
	echo ' Lösche die temporäre Datei
	echo fso.DeleteFile tempFile
	echo.
	echo ' Bestätigung anzeigen
	echo WshShell.Popup "Der Pfad '" ^& textToCopy ^& "' wurde in die Zwischenablage kopiert.", 2
) > "%temp%\3726a287-f58b-4839-b5c6-1164cbf70c01.vbs"


rem Inhalt der Textdatei in UTF-8-codierte Datei umwandeln
rem UTF-8:
rem powershell -Command "Get-Content '%temp%\3726a287-f58b-4839-b5c6-1164cbf70c01.vbs' | Set-Content -Path '%SystemRoot%\68d00387-980d-484e-a323-b47b044b3037.vbs' -Encoding UTF8"
rem Unicode:
powershell -Command "Get-Content '%temp%\3726a287-f58b-4839-b5c6-1164cbf70c01.vbs' | Set-Content -Path '%SystemRoot%\68d00387-980d-484e-a323-b47b044b3037.vbs' -Encoding Unicode"


:: Menüeintrag für Dateien
reg add "HKCR\*\shell\CopyFilePath" /v "MUIVerb" /t REG_SZ /d "Dateipfad kopieren" /f
reg add "HKCR\*\shell\CopyFilePath\command" /t REG_SZ /d "wscript.exe %SystemRoot%\68d00387-980d-484e-a323-b47b044b3037.vbs \"%%1\"" /f

:: Menüeintrag für Ordner
reg add "HKCR\Directory\shell\CopyFilePath" /v "MUIVerb" /t REG_SZ /d "Ordnerpfad kopieren" /f
reg add "HKCR\Directory\shell\CopyFilePath\command" /t REG_SZ /d "wscript.exe %SystemRoot%\68d00387-980d-484e-a323-b47b044b3037.vbs \"%%1\"" /f

echo Kontextmenüeintrag hinzugefügt!
pause


