@echo off
:: Skript, um alle Schlüssel in HKEY_CURRENT_USER\Keyboard Layout\Preload zu löschen

echo Entferne alle Schlüssel in HKEY_CURRENT_USER\Keyboard Layout\Preload...

:: Löscht alle Unterschlüssel im Preload-Zweig
reg delete "HKEY_CURRENT_USER\Keyboard Layout\Preload" /f

:: Erstellt einen leeren Preload-Schlüssel, um sicherzustellen, dass der Pfad vorhanden bleibt
reg add "HKEY_CURRENT_USER\Keyboard Layout\Preload"

echo Alle Schlüssel erfolgreich gelöscht.
pause
