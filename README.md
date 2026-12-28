# WinTweak

WinTweak ist ein Windows-Tuning-Tool für Anwender: Ein einziges Fenster, in dem sich
Windows-Einstellungen, Explorer-Erweiterungen und Wartungs-Aufgaben per Klick ein- und
ausschalten lassen: ohne Eingabeaufforderung, ohne Registry-Kenntnisse.

## Download & Setup

Das Setup (`WinTweak-amd64-installer.exe`) steht auf den **GitHub Releases**
zum Download bereit:

**https://github.com/lsswiss/WinTweak/releases**

Dort die neueste Version öffnen, die Setup-Datei herunterladen und ausführen. Der
Installer legt WinTweak inklusive aller benötigten Dateien unter
`C:\Program Files\Langmeier Software\WinTweak` ab und erstellt Verknüpfungen im
Startmenü und auf dem Desktop.

## Funktionen

- **Tweak-Katalog** – Tweaks in vier Kategorien:
  *Windows Explorer*, *Windows allgemein*, *Entwickler* und *Werkzeuge*.
  Jeder Tweak zeigt Name, Kurzbeschreibung und Sterne-Bewertung.
- **Zustandsanzeige** – WinTweak prüft im Hintergrund, welche Tweaks aktiv sind,
  und stellt Schalter und Status dar.
- **Ein-Klick-Schalter** – Jeder Tweak lässt sich aktivieren und wieder
  deaktivieren; dahinter stehen PowerShell-Skripte (Registry, Dateien, Dienste).
- **Administrator-Tweaks** – Tweaks, die Adminrechte brauchen, starten WinTweak
  über die beiliegende `sudo.exe` elevated neu. Es erscheint genau **ein**
  UAC-Prompt pro Vorgang, alle Skripte laufen danach ohne weitere Rückfragen.
- **Kontextmenü-Verwaltung** – Zusätzliches Fenster (Button im Hauptfenster),
  das alle Einträge im Explorer-Kontextmenü auflistet und einzeln deaktiviert
  bzw. wiederherstellt. Deaktivierte Einträge werden als `.reg`-Backup in
  `%Localappdata%\WinTweak\deactivatedmenus.json` sicher abgelegt.
- **Aktions-Tweaks** – Einmalig ausführbare Aufgaben (z. B. Energiebericht
  erzeugen, Lokale User verwalten, CPU-Fresser anzeigen).
- **ViVeTool-Integration** – Feature-Flags von Windows 11 lassen sich direkt
  aus Tweaks heraus setzen/entfernen (beiliegende `vivetool/ViVeTool.exe`).

## Voraussetzungen

- Windows 10 oder Windows 11 (64 Bit)
- PowerShell (in Windows enthalten)

## Installation

Alternativ zum Setup (siehe oben) lässt sich WinTweak auch portabel betreiben: Alle Dateien
müssen zusammen im selben Ordner liegen, die `WinTweak.exe` findet ihre Ressourcen relativ zu sich selbst.

Erforderliche Dateien neben `WinTweak.exe`:

| Datei | Zweck |
|---|---|
| `tweaks.json` | Der gesamte Tweak-Katalog (Text, editierbar) |
| `sudo.exe` | UAC-Elevation für Admin-Tweaks |
| `replaceslop-gocopypath.exe` | Helfer für den „Pfad kopieren“-Eintrag |
| `vivetool\` | ViVeTool.exe + Feature-Dictionary für Windows-11-Feature-Flags |

Danach `WinTweak.exe` starten.

## Bedienung

1. **Kategorie wählen** – Links die Kategorie, rechts die Tweaks.
2. **Schalten** – Klick auf einen Tweak schaltet ihn um (an ↔ aus).
   Aktive Tweaks sind farblich hervorgehoben.
3. **Aktionen ausführen** – Aktions-Tweaks haben einen eigenen
   „Ausführen“-Button und laufen einmalig.
4. **Kontextmenü pflegen** – Über den Button im Hauptfenster öffnet sich die
   Kontextmenü-Verwaltung: Einträge lassen sich deaktivieren und jederzeit
   über das Backup wiederherstellen.

Alle Vorgänge (auch Fehler) werden mit Zeitstempel in `log.txt` neben der
Exe protokolliert – dort lohnt ein Blick, wenn etwas unerwartet läuft.

## Eigene Tweaks hinzufügen

Der Katalog liegt als lesbare JSON-Datei `tweaks.json` neben der Exe und kann
beliebig erweitert werden, ohne das Programm neu zu bauen:

```json
{
  "categories": [
    {
      "title": "Meine Kategorie",
      "tweaks": [
        {
          "id": "mein-tweak",
          "name": "Kurzer Name",
          "desc": "Was der Tweak bewirkt.",
          "rating": 4,
          "admin": true,
          "action": false,
          "status": "reg query \"HKCU\\Software\\MeinTweak\" | Out-Null; exit $LASTEXITCODE",
          "up":   [ "reg add \"HKCU\\Software\\MeinTweak\" /f | Out-Null" ],
          "down": [ "reg delete \"HKCU\\Software\\MeinTweak\" /f | Out-Null" ],
          "run":  ""
        }
      ]
    }
  ]
}
```

Felder:

| Feld | Bedeutung |
|---|---|
| `id` | Eindeutige ID (Kleinbuchstaben, Bindestriche) |
| `name` | Anzeigename im Programm |
| `desc` | Kurzbeschreibung für Anwender |
| `rating` | Sterne 1–5 |
| `admin` | `true` = benötigt Adminrechte (läuft elevated über `sudo.exe`) |
| `action` | `true` = einmalig ausführbare Aktion statt Ein/Aus-Schalter |
| `status` | PowerShell-Ausdruck; Exitcode 0 = aktiv, sonst inaktiv |
| `up` / `down` | Skripte zum Ein- bzw. Ausschalten (der Reihe nach) |
| `run` | Skript für Aktions-Tweaks |
| `{{ExeDir}}` | Platzhalter für den Programmordner, z. B. `"{{ExeDir}}\\vivetool\\ViVeTool.exe"` |

Regeln für die Texte: an Windows-Anfänger richten, keine Entwickler- oder
Administrator-Details in der UI.

## Kommandozeilen-Modi

Die Exe versteht ein paar interne Aufrufe (werden vom Programm selbst genutzt):

```
WinTweak.exe                      Hauptfenster
WinTweak.exe --ctxwindow          Kontextmenü-Verwaltungsfenster
WinTweak.exe --on <id>            Tweak aktivieren (elevated)
WinTweak.exe --off <id>           Tweak deaktivieren (elevated)
WinTweak.exe --run <id>           Aktions-Tweak ausführen (elevated)
```

## Entwicklung

- **Stack:** [Wails v2](https://wails.io) (Go-Backend) mit eingebettetem
  Frontend (vanilla HTML/CSS/JS in `frontend/`)
- **Bauen:** `wails build`
- Nach dem Build die fertige Exe in das Projektverzeichnis kopieren und
  allfällig laufende Instanzen beenden:

  ```sh
  cp build/bin/WinTweak.exe WinTweak.exe
  ```

- Im Entwicklungsmodus mit Hot-Reload: `wails dev`

## Autor & Lizenz

Urs Langmeier – Langmeier Software (urs.langmeier@langmeier-software.com).
Lizenz: siehe `LICENSE.txt`.
