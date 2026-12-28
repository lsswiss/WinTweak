package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// CtxEntry beschreibt einen Kontextmenü-Eintrag (shell-Verb oder shellex-Handler).
type CtxEntry struct {
	Key   string `json:"key"`   // reg.exe-Syntax, z.B. HKCR\Directory\shell\TreeSize Free
	Name  string `json:"name"`  // Anzeigename
	Where string `json:"where"` // Kontext: Dateien, Ordner, Laufwerke, ...
	Scope string `json:"scope"` // System (HKLM) oder Benutzer (HKCU)
	Reg   string `json:"reg,omitempty"` // vollständiger .reg-Inhalt (nur in deactivatedmenus.json)
}

// ctxListScript enumeriert alle Kontextmenü-Einträge und gibt sie als JSON aus.
const ctxListScript = `
$ErrorActionPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8

Add-Type -Namespace WT -Name Mu -MemberDefinition @'
[System.Runtime.InteropServices.DllImport("kernel32.dll", SetLastError = true)]
public static extern System.IntPtr LoadLibraryEx(string lpFileName, System.IntPtr hFile, uint dwFlags);
[System.Runtime.InteropServices.DllImport("user32.dll", CharSet = System.Runtime.InteropServices.CharSet.Unicode)]
public static extern int LoadString(System.IntPtr hInstance, uint uID, System.Text.StringBuilder lpBuffer, int nBufferMax);
'@

function Resolve-Mui([string]$ref) {
  if ($ref -notmatch '^@(.+),(-?\d+)$') { return $ref }
  $h = [WT.Mu]::LoadLibraryEx($Matches[1], [IntPtr]::Zero, 2)
  if ($h -eq [IntPtr]::Zero) { return $ref }
  $sb = New-Object System.Text.StringBuilder 1024
  $n = [WT.Mu]::LoadString($h, [uint32]([math]::Abs([int64]$Matches[2])), $sb, $sb.Capacity)
  if ($n -le 0) { return $ref }
  return $sb.ToString()
}

function Resolve-ClsName([string]$id) {
  $k = [Microsoft.Win32.Registry]::ClassesRoot.OpenSubKey("CLSID\$id")
  if ($k -eq $null) {
    $k = [Microsoft.Win32.Registry]::LocalMachine.OpenSubKey("SOFTWARE\WOW6432Node\Classes\CLSID\$id")
  }
  if ($k -ne $null) { $n = $k.GetValue($null); $k.Close(); if ($n) { return [string]$n } }
  return $null
}

$verbLocs = [ordered]@{
  '*\shell'                        = 'Dateien'
  'AllFilesystemObjects\shell'     = 'Alle Dateiobjekte'
  'Directory\shell'                = 'Ordner'
  'Directory\Background\shell'     = 'Ordnerhintergrund'
  'Drive\shell'                    = 'Laufwerke'
  'Folder\shell'                   = 'Ordner'
}
$shellexLocs = [ordered]@{
  '*\shellex\ContextMenuHandlers'                        = 'Dateien'
  'AllFilesystemObjects\shellex\ContextMenuHandlers'     = 'Alle Dateiobjekte'
  'Directory\shellex\ContextMenuHandlers'                = 'Ordner'
  'Directory\Background\shellex\ContextMenuHandlers'     = 'Ordnerhintergrund'
  'Drive\shellex\ContextMenuHandlers'                    = 'Laufwerke'
  'Folder\shellex\ContextMenuHandlers'                   = 'Ordner'
}
$builtinVerbs = @('open','runas','runasuser','edit','explore','find','print','printto','properties','cut','copy','paste','delete','rename','createshortcut','save','add','play','opennew','view','preview')

$out = New-Object System.Collections.Generic.List[object]
$scopes = @(
  @{ N = 'System';   Hive = [Microsoft.Win32.RegistryHive]::LocalMachine },
  @{ N = 'Benutzer'; Hive = [Microsoft.Win32.RegistryHive]::CurrentUser }
)

foreach ($scope in $scopes) {
  $base = [Microsoft.Win32.RegistryKey]::OpenBaseKey($scope.Hive, [Microsoft.Win32.RegistryView]::Registry64).OpenSubKey('SOFTWARE\Classes')
  if ($base -eq $null) { continue }

  foreach ($rel in $verbLocs.Keys) {
    $k = $base.OpenSubKey($rel)
    if ($k -eq $null) { continue }
    foreach ($n in $k.GetSubKeyNames()) {
      if ($builtinVerbs -contains $n.ToLowerInvariant()) { continue }
      $sk = $k.OpenSubKey($n)
      if ($sk -eq $null) { continue }
      $active = ($sk.GetSubKeyNames() -contains 'command') -or
                ($sk.GetValueNames() -contains 'DelegateExecute') -or
                ($sk.GetValueNames() -contains 'ExplorerCommandHandler') -or
                ($sk.GetValueNames() -contains 'SubCommands')
      if ($active) {
        $disp = $sk.GetValue($null)
        if (-not $disp) { $disp = $n }
        $disp = Resolve-Mui ([string]$disp)
        $out.Add([pscustomobject]@{ key = "HKCR\$rel\$n"; name = [string]$disp; where = $verbLocs[$rel]; scope = $scope.N })
      }
      $sk.Close()
    }
    $k.Close()
  }

  foreach ($rel in $shellexLocs.Keys) {
    $k = $base.OpenSubKey($rel)
    if ($k -eq $null) { continue }
    foreach ($n in $k.GetSubKeyNames()) {
      $sk = $k.OpenSubKey($n)
      if ($sk -eq $null) { continue }
      $disp = $sk.GetValue($null)
      if ($disp -and $disp -match '^\{[0-9a-fA-F-]+\}$') {
        $resolved = Resolve-ClsName $disp
        if ($resolved) { $disp = $resolved }
        elseif ($n -notmatch '^\{[0-9a-fA-F-]+\}$') { $disp = $n }
      }
      if (-not $disp) { $disp = $n }
      $disp = Resolve-Mui ([string]$disp)
      $out.Add([pscustomobject]@{ key = "HKCR\$rel\$n"; name = [string]$disp; where = $shellexLocs[$rel]; scope = $scope.N })
      $sk.Close()
    }
    $k.Close()
  }

  # Dateityp-spezifische Verben: .ext -> ProgID\shell und SystemFileAssociations\.ext\shell
  foreach ($ext in $base.GetSubKeyNames()) {
    if ($ext -notmatch '^\.[A-Za-z0-9]{1,12}$') { continue }
    $ek = $base.OpenSubKey($ext)
    if ($ek -eq $null) { continue }
    $prog = $ek.GetValue($null)
    $ek.Close()
    $targets = New-Object System.Collections.Generic.List[string]
    if ($prog) { $targets.Add([string]$prog + '\shell') }
    $targets.Add('SystemFileAssociations\' + $ext + '\shell')
    $label = $ext.Substring(1).ToUpperInvariant() + '-Dateien'
    foreach ($t in $targets) {
      $k = $base.OpenSubKey($t)
      if ($k -eq $null) { continue }
      foreach ($n in $k.GetSubKeyNames()) {
        if ($builtinVerbs -contains $n.ToLowerInvariant()) { continue }
        $sk = $k.OpenSubKey($n)
        if ($sk -eq $null) { continue }
        $active = ($sk.GetSubKeyNames() -contains 'command') -or
                  ($sk.GetValueNames() -contains 'DelegateExecute') -or
                  ($sk.GetValueNames() -contains 'ExplorerCommandHandler') -or
                  ($sk.GetValueNames() -contains 'SubCommands')
        if ($active) {
          $disp = $sk.GetValue($null)
          if (-not $disp) { $disp = $n }
          $disp = Resolve-Mui ([string]$disp)
          $out.Add([pscustomobject]@{ key = "HKCR\$t\$n"; name = [string]$disp; where = $label; scope = $scope.N })
        }
        $sk.Close()
      }
      $k.Close()
    }
  }
  $base.Close()
}

$out | Sort-Object name, where, key | ConvertTo-Json -Compress -Depth 3
`

// ListContextMenu liefert alle Kontextmenü-Einträge des Explorers.
func (a *App) ListContextMenu() ([]CtxEntry, error) {
	out, code, err := a.runPS(ctxListScript, false)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("Abfrage fehlgeschlagen (Exitcode %d): %s", code, strings.TrimSpace(out))
	}
	var entries = []CtxEntry{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &entries); err != nil {
		return nil, fmt.Errorf("Antwort der Abfrage nicht lesbar: %v", err)
	}
	// "New Menu Handler" (Menüeintrag „Neu") darf der User nicht deaktivieren.
	filtered := entries[:0]
	for _, e := range entries {
		if !strings.EqualFold(strings.TrimSpace(e.Name), "New Menu Handler") {
			filtered = append(filtered, e)
		}
	}
	return filtered, nil
}

// ctxRemovePreamble definiert die Backup-Funktion für das Remove-Skript.
const ctxRemovePreamble = `
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$script:ctxFehler = $false

function Escape-RegString([string]$s) {
  if ($null -eq $s) { return '' }
  return (($s -replace '["\\]', '\$0') -replace '(\r|\n)', ' ')
}

function Hex-Bytes([byte[]]$b, [string]$typ) {
  return ('{0}:' -f $typ) + (($b | ForEach-Object { '{0:x2}' -f $_ }) -join ',')
}

function Emit-RegValue([System.Text.StringBuilder]$sb, [string]$name, [Microsoft.Win32.RegistryKey]$rk) {
  $kind = $rk.GetValueKind($name)
  $val = $rk.GetValue($name)
  $label = if ($name -eq '') { '@' } else { '"' + (Escape-RegString $name) + '"' }
  switch ($kind) {
    'String'       { $sb.AppendLine($label + '="' + (Escape-RegString ([string]$val)) + '"') | Out-Null }
    'ExpandString' { $sb.AppendLine($label + '=' + (Hex-Bytes ([Text.Encoding]::Unicode.GetBytes([string]$val + [char]0)) 'hex(7)')) | Out-Null }
    'MultiString'  { $sb.AppendLine($label + '=' + (Hex-Bytes ([Text.Encoding]::Unicode.GetBytes(($val -join [string][char]0) + ([string][char]0 + [char]0))) 'hex(7)')) | Out-Null }
    'DWord'        { $sb.AppendLine($label + ('=dword:{0:x8}' -f [uint32]$val)) | Out-Null }
    'QWord'        { $sb.AppendLine($label + '=' + (Hex-Bytes ([BitConverter]::GetBytes([uint64]$val)) 'hex(b)')) | Out-Null }
    'Binary'       { $sb.AppendLine($label + '=' + (Hex-Bytes ([byte[]]$val) 'hex(3)')) | Out-Null }
    default        { $sb.AppendLine($label + '=' + (Hex-Bytes ([byte[]]$val) 'hex(0)')) | Out-Null }
  }
}

function Write-RegKey([System.Text.StringBuilder]$sb, [Microsoft.Win32.RegistryKey]$rk, [string]$regPath) {
  $sb.AppendLine('[' + $regPath + ']') | Out-Null
  foreach ($vn in $rk.GetValueNames()) { Emit-RegValue $sb $vn $rk }
  $sb.AppendLine() | Out-Null
  foreach ($sn in $rk.GetSubKeyNames()) {
    $sub = $rk.OpenSubKey($sn)
    if ($sub -ne $null) { Write-RegKey $sb $sub ($regPath + '\' + $sn); $sub.Close() }
  }
}
`

// ctxRemoveEntry sichert einen Eintrag als .reg-Datei und löscht ihn dann.
// Platzhalter: HIVE, SUBKEY, PARENT, NAME, REGPATH, BACKUP, KEY.
const ctxRemoveEntry = `
# {{KEY}}
try {
  $base = [Microsoft.Win32.RegistryKey]::OpenBaseKey([Microsoft.Win32.RegistryHive]::{{HIVE}}, [Microsoft.Win32.RegistryView]::Registry64).OpenSubKey('SOFTWARE\Classes', $true)
  $rk = $base.OpenSubKey({{SUBKEY}})
  if ($rk -ne $null) {
    $sb = New-Object System.Text.StringBuilder
    $sb.AppendLine('Windows Registry Editor Version 5.00') | Out-Null
    Write-RegKey $sb $rk {{REGPATH}}
    [System.IO.File]::WriteAllText({{BACKUP}}, $sb.ToString(), (New-Object 'System.Text.UnicodeEncoding' -ArgumentList $false, $true))
    $rk.Close()
    $wk = $base.OpenSubKey({{PARENT}}, $true)
    $wk.DeleteSubKeyTree({{NAME}})
    $wk.Close()
    'OK: {{KEY}}'
  } else {
    'NICHT GEFUNDEN (bereits entfernt?): {{KEY}}'
  }
  $base.Close()
} catch {
  'FEHLER: {{KEY}} -- ' + $_.Exception.Message
  $script:ctxFehler = $true
}
`

const ctxRemoveFooter = `
if ($script:ctxFehler) { exit 1 } else { 'FERTIG' }
`

// psQuote quotingt einen String für PowerShell-Einzelanführungszeichen.
func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// utf16LEWithBOM kodiert s im .reg-Format (UTF-16-LE mit BOM), damit
// reg.exe import Umlaute und Sonderzeichen korrekt übernimmt.
func utf16LEWithBOM(s string) []byte {
	var b bytes.Buffer
	b.Write([]byte{0xFF, 0xFE})
	for _, c := range utf16.Encode([]rune(s)) {
		b.WriteByte(byte(c))
		b.WriteByte(byte(c >> 8))
	}
	return b.Bytes()
}

// decodeRegFile wandelt .reg-Datei-Inhalt (UTF-16-LE mit BOM) in einen
// lesbaren Go-String – so bleibt der Inhalt in der JSON lesbar und
// round-tript sauber (JSON ersetzt ungültige UTF-8-Bytes sonst).
func decodeRegFile(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		u16 := make([]uint16, 0, len(b)/2)
		for i := 2; i+1 < len(b); i += 2 {
			u16 = append(u16, uint16(b[i])|uint16(b[i+1])<<8)
		}
		return string(utf16.Decode(u16))
	}
	return string(b)
}

// ---------- deactivatedmenus.json ----------

// deactivatedFile ist die JSON-Datei mit den deaktivierten Einträgen
// (inkl. .reg-Inhalt zur Wiederherstellung).
func (a *App) deactivatedFile() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = a.exeDir
	}
	return filepath.Join(base, "WinTweak", "deactivatedmenus.json")
}

func (a *App) loadDeactivated() ([]CtxEntry, error) {
	data, err := os.ReadFile(a.deactivatedFile())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var entries []CtxEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func (a *App) saveDeactivated(entries []CtxEntry) error {
	if err := os.MkdirAll(filepath.Dir(a.deactivatedFile()), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.deactivatedFile(), data, 0o644)
}

// ListDeactivated liefert die deaktivierten Einträge aus deactivatedmenus.json
// (ohne .reg-Inhalt, der bleibt nur serverseitig).
func (a *App) ListDeactivated() ([]CtxEntry, error) {
	entries, err := a.loadDeactivated()
	if err != nil {
		return nil, fmt.Errorf("deactivatedmenus.json nicht lesbar: %v", err)
	}
	if entries == nil {
		entries = []CtxEntry{} // nil würde als JSON null ankommen
	}
	for i := range entries {
		entries[i].Reg = ""
	}
	return entries, nil
}

// ctxRestoreEntry importiert einen gespeicherten .reg-Block zurück.
// reg.exe schreibt seine Erfolgsmeldung auf stderr – deshalb 2>$null,
// die Pruefung laeuft ausschliesslich ueber $LASTEXITCODE.
// Platzhalter: FILE, KEY.
const ctxRestoreEntry = `
# {{KEY}}
try {
  & reg.exe import {{FILE}} 2>$null | Out-Null
  if ($LASTEXITCODE -ne 0) { throw "reg import Exitcode $LASTEXITCODE" }
  'OK: {{KEY}}'
} catch {
  'FEHLER: {{KEY}} -- ' + $_.Exception.Message
  $script:ctxFehler = $true
}
`

// upsertDeactivated ersetzt einen vorhandenen Eintrag mit gleichem
// Schlüssel+Scope oder hängt ihn neu an.
func upsertDeactivated(stored []CtxEntry, e CtxEntry) []CtxEntry {
	id := e.Key + "|" + e.Scope
	filtered := stored[:0]
	for _, x := range stored {
		if x.Key+"|"+x.Scope != id {
			filtered = append(filtered, x)
		}
	}
	return append(filtered, e)
}

// RestoreContextMenu schreibt die übergebenen Einträge aus ihrer in
// deactivatedmenus.json gespeicherten .reg-Sicherung zurück in die Registry
// und entfernt sie daraus.
func (a *App) RestoreContextMenu(entries []CtxEntry) (res opResult) {
	a.logLine("\r\n[CtxMenu-Restore] %d Einträge zum Wiederherstellen", len(entries))
	defer func() {
		a.logLine("[CtxMenu-Restore-Ergebnis] ok=%v %.300q", res.OK, res.Output)
	}()
	if len(entries) == 0 {
		return opResult{OK: true, Output: "Nichts ausgewählt."}
	}
	stored, err := a.loadDeactivated()
	if err != nil {
		return opResult{OK: false, Output: "deactivatedmenus.json nicht lesbar: " + err.Error()}
	}
	byID := map[string]*CtxEntry{}
	for i := range stored {
		byID[stored[i].Key+"|"+stored[i].Scope] = &stored[i]
	}

	needAdmin := false
	var tmpFiles []string
	defer func() {
		for _, f := range tmpFiles {
			os.Remove(f)
		}
	}()

	var sb strings.Builder
	// Continue statt Stop: Erfolgsmeldungen von reg.exe landen auf stderr
	// und wuerden sonst als Fehler gewertet; Fehler laufen ueber try/catch
	// und $LASTEXITCODE.
	sb.WriteString("$ErrorActionPreference = 'Continue'\n$script:ctxFehler = $false\n")
	for _, e := range entries {
		s, ok := byID[e.Key+"|"+e.Scope]
		if !ok {
			return opResult{OK: false, Output: "Keine Sicherung in deactivatedmenus.json gefunden für: " + e.Key}
		}
		if s.Scope == "System" {
			needAdmin = true
		}
		tmp, err := os.CreateTemp("", "wintweak-restore-*.reg")
		if err != nil {
			return opResult{OK: false, Output: "Temp-Datei nicht anlegbar: " + err.Error()}
		}
		tmpFiles = append(tmpFiles, tmp.Name())
		if _, err := tmp.Write(utf16LEWithBOM(s.Reg)); err != nil {
			tmp.Close()
			return opResult{OK: false, Output: "Temp-Datei nicht schreibbar: " + err.Error()}
		}
		tmp.Close()

		block := ctxRestoreEntry
		quoted := map[string]string{
			"{{FILE}}": psQuote(tmp.Name()),
			"{{KEY}}":  e.Key,
		}
		for k, v := range quoted {
			block = strings.ReplaceAll(block, k, v)
		}
		sb.WriteString(block)
	}
	sb.WriteString(ctxRemoveFooter)

	// HKLM-Einträge brauchen Adminrechte: elevated über sudo.exe, sonst direkt.
	out, code, err := a.runPS(sb.String(), needAdmin && !a.admin)
	out = strings.TrimSpace(out)
	if err != nil {
		return opResult{OK: false, Output: err.Error() + "\n" + out}
	}
	if code != 0 {
		return opResult{OK: false, Output: out}
	}

	// Wiederhergestellte Einträge aus deactivatedmenus.json entfernen.
	restored := map[string]bool{}
	for _, e := range entries {
		restored[e.Key+"|"+e.Scope] = true
	}
	remaining := stored[:0]
	for _, x := range stored {
		if !restored[x.Key+"|"+x.Scope] {
			remaining = append(remaining, x)
		}
	}
	if err := a.saveDeactivated(remaining); err != nil {
		a.logLine("[CtxMenu-Restore] deactivatedmenus.json nicht schreibbar: %v", err)
	}
	return opResult{OK: true, Output: out}
}

// RemoveContextMenu sichert die übergebenen Einträge (temporär als .reg,
// der Inhalt landet in deactivatedmenus.json) und entfernt sie dann aus der
// Registry.
func (a *App) RemoveContextMenu(entries []CtxEntry) (res opResult) {
	a.logLine("\r\n[CtxMenu] %d Einträge zum Entfernen", len(entries))
	defer func() {
		a.logLine("[CtxMenu-Ergebnis] ok=%v %.300q", res.OK, res.Output)
	}()
	if len(entries) == 0 {
		return opResult{OK: true, Output: "Nichts ausgewählt."}
	}

	// Temporäre .reg-Dateien (wird nach dem Einlesen in die JSON gelöscht).
	var tmpFiles []string
	defer func() {
		for _, f := range tmpFiles {
			os.Remove(f)
		}
	}()

	var sb strings.Builder
	sb.WriteString(ctxRemovePreamble)
	for _, e := range entries {
		rel, ok := strings.CutPrefix(e.Key, `HKCR\`)
		if !ok || !strings.Contains(rel, `\`) {
			return opResult{OK: false, Output: "Ungültiger Schlüssel: " + e.Key}
		}
		idx := strings.LastIndex(rel, `\`)
		parent, name := rel[:idx], rel[idx+1:]

		hive := "LocalMachine"
		regRoot := `HKEY_CLASSES_ROOT`
		if e.Scope == "Benutzer" {
			hive = "CurrentUser"
			regRoot = `HKEY_CURRENT_USER\Software\Classes`
		}

		tmp, err := os.CreateTemp("", "wintweak-ctx-*.reg")
		if err != nil {
			return opResult{OK: false, Output: "Temp-Datei nicht anlegbar: " + err.Error()}
		}
		tmp.Close()
		tmpFiles = append(tmpFiles, tmp.Name())

		block := ctxRemoveEntry
		quoted := map[string]string{
			"{{HIVE}}":    hive,
			"{{SUBKEY}}":  psQuote(rel),
			"{{PARENT}}":  psQuote(parent),
			"{{NAME}}":    psQuote(name),
			"{{REGPATH}}": psQuote(regRoot + `\` + rel),
			"{{BACKUP}}":  psQuote(tmp.Name()),
			"{{KEY}}":     e.Key,
		}
		for k, v := range quoted {
			block = strings.ReplaceAll(block, k, v)
		}
		sb.WriteString(block)
	}
	sb.WriteString(ctxRemoveFooter)

	// Eintraege unter HKLM brauchen Adminrechte. Laeuft die App bereits
	// elevated, direkt ausfuehren; sonst einmal ueber sudo.exe elevaten.
	needAdmin := false
	for _, e := range entries {
		if e.Scope == "System" {
			needAdmin = true
		}
	}
	out, code, err := a.runPS(sb.String(), needAdmin && !a.admin)
	out = strings.TrimSpace(out)
	if err != nil {
		return opResult{OK: false, Output: err.Error() + "\n" + out}
	}
	if code != 0 {
		return opResult{OK: false, Output: out}
	}

	// Deaktivierte Einträge (mit .reg-Inhalt aus der Temp-Datei) in
	// deactivatedmenus.json eintragen, damit sie wiederhergestellt werden können.
	if stored, lerr := a.loadDeactivated(); lerr == nil {
		for i, e := range entries {
			if i >= len(tmpFiles) {
				break
			}
			content, rerr := os.ReadFile(tmpFiles[i])
			if rerr != nil || len(content) == 0 {
				continue // Eintrag war nicht (mehr) in der Registry, keine Sicherung
			}
			e.Reg = decodeRegFile(content)
			stored = upsertDeactivated(stored, e)
		}
		if serr := a.saveDeactivated(stored); serr != nil {
			a.logLine("[CtxMenu] deactivatedmenus.json nicht schreibbar: %v", serr)
		}
	} else {
		a.logLine("[CtxMenu] deactivatedmenus.json nicht lesbar: %v", lerr)
	}
	return opResult{OK: true, Output: out}
}

// RestartExplorer startet den Windows-Explorer neu, damit Änderungen am
// Kontextmenü sofort sichtbar werden (Explorer cached Shell-Erweiterungen).
func (a *App) RestartExplorer() (res opResult) {
	out, code, err := a.runPS("taskkill /f /im explorer.exe; Start-Sleep -Milliseconds 800; Start-Process explorer.exe", false)
	out = strings.TrimSpace(out)
	if err != nil {
		return opResult{OK: false, Output: err.Error() + "\n" + out}
	}
	if code != 0 {
		return opResult{OK: false, Output: out}
	}
	return opResult{OK: true, Output: out}
}
