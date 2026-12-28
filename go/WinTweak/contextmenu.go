package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CtxEntry beschreibt einen Kontextmenü-Eintrag (shell-Verb oder shellex-Handler).
type CtxEntry struct {
	Key   string `json:"key"`   // reg.exe-Syntax, z.B. HKCR\Directory\shell\TreeSize Free
	Name  string `json:"name"`  // Anzeigename
	Where string `json:"where"` // Kontext: Dateien, Ordner, Laufwerke, ...
	Scope string `json:"scope"` // System (HKLM) oder Benutzer (HKCU)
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
  'Folder\shell'                   = 'Ordner (Folder)'
}
$shellexLocs = [ordered]@{
  '*\shellex\ContextMenuHandlers'                        = 'Dateien'
  'AllFilesystemObjects\shellex\ContextMenuHandlers'     = 'Alle Dateiobjekte'
  'Directory\shellex\ContextMenuHandlers'                = 'Ordner'
  'Directory\Background\shellex\ContextMenuHandlers'     = 'Ordnerhintergrund'
  'Drive\shellex\ContextMenuHandlers'                    = 'Laufwerke'
  'Folder\shellex\ContextMenuHandlers'                   = 'Ordner (Folder)'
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
	var entries []CtxEntry
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &entries); err != nil {
		return nil, fmt.Errorf("Antwort der Abfrage nicht lesbar: %v", err)
	}
	return entries, nil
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
  $rk = $base.OpenSubKey('{{SUBKEY}}')
  if ($rk -ne $null) {
    $sb = New-Object System.Text.StringBuilder
    $sb.AppendLine('Windows Registry Editor Version 5.00') | Out-Null
    Write-RegKey $sb $rk '{{REGPATH}}'
    [System.IO.File]::WriteAllText('{{BACKUP}}', $sb.ToString(), (New-Object System.Text.UnicodeEncoding($false, $true)))
    $rk.Close()
    $wk = $base.OpenSubKey('{{PARENT}}', $true)
    $wk.DeleteSubKeyTree('{{NAME}}')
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

// RemoveContextMenu sichert die übergebenen Einträge als .reg-Dateien im
// Ordner ctxmenu-backup neben der exe und entfernt sie dann aus der Registry.
func (a *App) RemoveContextMenu(entries []CtxEntry) (res opResult) {
	a.logLine("\r\n[CtxMenu] %d Einträge zum Entfernen", len(entries))
	defer func() {
		a.logLine("[CtxMenu-Ergebnis] ok=%v %.300q", res.OK, res.Output)
	}()
	if len(entries) == 0 {
		return opResult{OK: true, Output: "Nichts ausgewählt."}
	}

	backupDir := filepath.Join(a.exeDir, "ctxmenu-backup")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return opResult{OK: false, Output: "Backup-Ordner nicht anlegbar: " + err.Error()}
	}

	stamp := time.Now().Format("20060102-150405")
	var sb strings.Builder
	sb.WriteString(ctxRemovePreamble)
	for i, e := range entries {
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

		block := ctxRemoveEntry
		quoted := map[string]string{
			"{{HIVE}}":    hive,
			"{{SUBKEY}}":  psQuote(rel),
			"{{PARENT}}":  psQuote(parent),
			"{{NAME}}":    psQuote(name),
			"{{REGPATH}}": psQuote(regRoot + `\` + rel),
			"{{BACKUP}}":  psQuote(filepath.Join(backupDir, fmt.Sprintf("%s_%03d.reg", stamp, i+1))),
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
	out, code, err := a.runPS(sb.String(), !a.admin)
	out = strings.TrimSpace(out)
	if err != nil {
		return opResult{OK: false, Output: err.Error() + "\n" + out}
	}
	if code != 0 {
		return opResult{OK: false, Output: out}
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
