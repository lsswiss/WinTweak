# WinTweak

## Build

Nach jedem `wails build` die fertige exe immer in das Projektverzeichnis kopieren und starten (allfällige laufende Instanzen beenden/abschiessen):

```sh
cp build/bin/WinTweak.exe WinTweak.exe
```

Ziel: `.\WinTweak.exe`

## Installer bauen (NSIS)

Voraussetzung: NSIS installiert (`winget install NSIS.NSIS`).

```sh
wails build --nsis
```

Ergebnis: `build/bin/WinTweak-amd64-installer.exe`. Der Installer legt WinTweak inkl.
`WinTweak.exe`, `tweaks.json`, `sudo.exe`, `replaceslop-gocopypath.exe` und `vivetool/`
unter `C:\Program Files\Langmeier Software\WinTweak` ab und erstellt Startmenü-
sowie Desktop-Verknüpfung. Die einzubettenden Dateien sind in
`build/windows/installer/project.nsi` (Sektion `Section`) per `File`-Anweisungen
deklariert. Metadaten (Produktname, Version, Copyright) kommen aus `wails.json`
unter `info`.
