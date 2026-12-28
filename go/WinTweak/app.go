package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type tweakDef struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Desc   string   `json:"desc"`
	Rating int      `json:"rating"`
	Admin  bool     `json:"admin"`
	Action bool     `json:"action"`
	Status string   `json:"status"`
	Up     []string `json:"up"`
	Down   []string `json:"down"`
	Run    string   `json:"run"`
}

type categoryDef struct {
	Title  string     `json:"title"`
	Tweaks []tweakDef `json:"tweaks"`
}

type tweakView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Rating int    `json:"rating"`
	Admin  bool   `json:"admin"`
	Action bool   `json:"action"`
	Active bool   `json:"active"`
}

type categoryView struct {
	Title  string      `json:"title"`
	Tweaks []tweakView `json:"tweaks"`
}

type stateView struct {
	Admin      bool           `json:"admin"`
	Categories []categoryView `json:"categories"`
}

type opResult struct {
	OK     bool   `json:"ok"`
	Output string `json:"output"`
}

// ctxWindowTitle ist der Fenstertitel des separaten
// Kontextmenü-Verwaltungsfensters (WinTweak.exe --ctxwindow).
const ctxWindowTitle = "WinTweak – Kontextmenü-Verwaltung"

type App struct {
	ctx        context.Context
	exeDir     string
	sudoPath   string
	categories []categoryDef
	admin      bool
	ctxWindow  bool
}

func NewApp(ctxWindow bool) *App {
	a := &App{ctxWindow: ctxWindow}

	exe, err := os.Executable()
	if err == nil {
		a.exeDir = filepath.Dir(exe)
	} else {
		a.exeDir, _ = os.Getwd()
	}
	a.sudoPath = filepath.Join(a.exeDir, "sudo.exe")
	a.admin = isAdmin()
	a.categories = a.loadCategories()

	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if a.ctxWindow {
		// Das neu gestartete Fenster oeffnet sich ohne Fokus (Windows
		// verweigert fremden Prozessen das Vordergrund-Stealing). Sobald
		// das Fenster existiert, wird es aktiv in den Vordergrund geholt –
		// erlaubt durch AllowSetForegroundWindow in OpenCtxWindow.
		go func() {
			deadline := time.Now().Add(10 * time.Second)
			for time.Now().Before(deadline) {
				if hwnd := findWindowByTitle(ctxWindowTitle); hwnd != 0 {
					procShowWindow.Call(hwnd, 9) // SW_RESTORE
					procSetForegroundWindow.Call(hwnd)
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
		}()
	}
}

// windowInfo beschreibt Modus und Rechte des aktuellen Fensters.
type windowInfo struct {
	Mode  string `json:"mode"` // "main" oder "ctx"
	Admin bool   `json:"admin"`
}

// GetWindowInfo sagt dem Frontend, ob es im Haupt- oder im
// Kontextmenü-Fenster läuft und ob es Adminrechte hat.
func (a *App) GetWindowInfo() windowInfo {
	mode := "main"
	if a.ctxWindow {
		mode = "ctx"
	}
	return windowInfo{Mode: mode, Admin: a.admin}
}

var (
	user32DLL                    = syscall.NewLazyDLL("user32.dll")
	procFindWindowW              = user32DLL.NewProc("FindWindowW")
	procSetForegroundWindow      = user32DLL.NewProc("SetForegroundWindow")
	procShowWindow               = user32DLL.NewProc("ShowWindow")
	procAllowSetForegroundWindow = user32DLL.NewProc("AllowSetForegroundWindow")
)

// findWindowByTitle liefert das Handle des Fensters mit exakt diesem Titel.
func findWindowByTitle(title string) uintptr {
	t, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return 0
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(t)))
	return hwnd
}

// OpenCtxWindow öffnet das separate Kontextmenü-Verwaltungsfenster
// (eigene WinTweak-Instanz mit --ctxwindow). Ist es bereits offen,
// wird es in den Vordergrund geholt statt ein zweites zu öffnen.
func (a *App) OpenCtxWindow() (res opResult) {
	a.logLine("\r\n[OpenCtxWindow]")
	defer func() {
		a.logLine("[OpenCtxWindow-Ergebnis] ok=%v %.200q", res.OK, res.Output)
	}()
	if hwnd := findWindowByTitle(ctxWindowTitle); hwnd != 0 {
		procShowWindow.Call(hwnd, 9) // SW_RESTORE
		procSetForegroundWindow.Call(hwnd)
		return opResult{OK: true}
	}
	self, err := os.Executable()
	if err != nil {
		return opResult{OK: false, Output: err.Error()}
	}
	cmd := exec.Command(self, "--ctxwindow")
	cmd.Dir = a.exeDir
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return opResult{OK: false, Output: "Fenster konnte nicht geöffnet werden: " + err.Error()}
	}
	// Dem neuen Fenster erlauben, sich selbst in den Vordergrund zu holen
	// (sonst oeffnet es hinter dem Hauptfenster und wirkt wie "nichts passiert").
	procAllowSetForegroundWindow.Call(0xFFFFFFFF) // ASFW_ANY
	return opResult{OK: true}
}

// logLine haengt eine Zeile an log.txt neben der exe an (thread-sicher).
var logMu sync.Mutex

func (a *App) logLine(format string, args ...interface{}) {
	logMu.Lock()
	defer logMu.Unlock()
	f, err := os.OpenFile(filepath.Join(a.exeDir, "log.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	ts := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(f, "%s %s\n", ts, fmt.Sprintf(format, args...))
}

// hideWindow verhindert das Aufblitzen von Konsolenfenstern fuer
// Konsolen-Unterprozesse (powershell.exe, reg.exe, net.exe).
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// isAdmin prueft, ob der Prozess mit erhoehten Rechten laeuft.
func isAdmin() bool {
	cmd := exec.Command("net", "session")
	hideWindow(cmd)
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run() == nil
}

// loadCategories liest tweaks.json aus dem Programmverzeichnis.
func (a *App) loadCategories() []categoryDef {
	var f struct {
		Categories []categoryDef `json:"categories"`
	}
	path := filepath.Join(a.exeDir, "tweaks.json")
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tweaks.json nicht lesbar (%s): %v\n", path, err)
		return nil
	}
	if err := json.Unmarshal(data, &f); err != nil {
		fmt.Fprintf(os.Stderr, "tweaks.json: %v\n", err)
	}
	return f.Categories
}

func (a *App) findTweak(id string) *tweakDef {
	for ci := range a.categories {
		for ti := range a.categories[ci].Tweaks {
			t := &a.categories[ci].Tweaks[ti]
			if t.ID == id {
				return t
			}
		}
	}
	return nil
}

// subst ersetzt Platzhalter in Skripten.
func (a *App) subst(s string) string {
	return strings.ReplaceAll(s, "{{ExeDir}}", a.exeDir)
}

// GetState liefert Kategorien und Tweaks sofort ans Frontend (aktiver Zustand
// zunächst unbekannt). Die Statusermittlung läuft im Hintergrund; das
// Ergebnis wird als Event "state" an das Frontend geschickt.
func (a *App) GetState() stateView {
	go a.refreshStates()
	return a.buildView(nil)
}

// stateMu verhindert parallele Hintergrund-Ermittlungen.
var stateMu sync.Mutex
var stateRunning bool

// refreshStates ermittelt alle Status-Skripte parallel und sendet das
// vollständige Ergebnis per Event ans Frontend.
func (a *App) refreshStates() {
	stateMu.Lock()
	if stateRunning {
		stateMu.Unlock()
		return
	}
	stateRunning = true
	stateMu.Unlock()

	defer func() {
		stateMu.Lock()
		stateRunning = false
		stateMu.Unlock()
	}()

	active := a.computeStates()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "state", a.buildView(active))
	}
}

// computeStates führt alle Status-Skripte parallel aus und liefert eine
// Map tweakID -> aktiv.
func (a *App) computeStates() map[string]bool {
	result := map[string]bool{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)

	for ci := range a.categories {
		c := &a.categories[ci]
		for ti := range c.Tweaks {
			t := &c.Tweaks[ti]
			if t.Action || strings.TrimSpace(t.Status) == "" {
				continue
			}
			wg.Add(1)
			go func(t *tweakDef) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				_, code, _ := a.runPS(a.subst(t.Status), false)
				mu.Lock()
				result[t.ID] = code == 0
				mu.Unlock()
			}(t)
		}
	}
	wg.Wait()
	return result
}

// buildView erstellt die Sicht auf die Kategorien; active darf nil sein
// (dann sind alle Tweaks inaktiv dargestellt).
func (a *App) buildView(active map[string]bool) stateView {
	view := stateView{Admin: a.admin}
	for ci := range a.categories {
		c := &a.categories[ci]
		cv := categoryView{Title: c.Title}
		for ti := range c.Tweaks {
			t := &c.Tweaks[ti]
			cv.Tweaks = append(cv.Tweaks, tweakView{
				ID:     t.ID,
				Name:   t.Name,
				Desc:   t.Desc,
				Rating: t.Rating,
				Admin:  t.Admin,
				Action: t.Action,
				Active: active != nil && active[t.ID],
			})
		}
		view.Categories = append(view.Categories, cv)
	}
	return view
}

// Toggle schaltet einen Tweak um (an = Up, aus = Down).
func (a *App) Toggle(id string) (res opResult) {
	t := a.findTweak(id)
	name := id
	if t != nil {
		name = t.Name
	}
	a.logLine("\r\n[Toggle] %s (%s)", id, name)
	defer func() {
		a.logLine("[Toggle-Ergebnis] %s ok=%v %.300q", id, res.OK, res.Output)
	}()
	if t == nil {
		return opResult{OK: false, Output: "Tweak nicht gefunden: " + id}
	}
	_, code, _ := a.runPS(a.subst(t.Status), false)
	scripts := t.Up
	enable := true
	if code == 0 && strings.TrimSpace(t.Status) != "" {
		scripts = t.Down
		enable = false
	}

	// Admin-Tweak und App nicht elevated: sich selbst elevated neu starten.
	// Die Elevated-Instanz fuehrt alle Skripte auf einmal aus (nur ein UAC-Prompt).
	if t.Admin && !a.admin {
		verb := "--on"
		if !enable {
			verb = "--off"
		}
		return a.runElevatedSelf(id, verb)
	}

	return a.runScripts(scripts, t.Admin)
}

// runElevatedSelf startet WinTweak.exe mit <verb> <id> elevated via sudo.exe
// und wartet auf das Ende. Die Elevated-Instanz fuehrt die Skripte aus und
// schreibt Details in log.txt.
func (a *App) runElevatedSelf(id string, verb string) opResult {
	if _, err := os.Stat(a.sudoPath); err != nil {
		return opResult{OK: false, Output: "sudo.exe nicht gefunden (erwartet neben WinTweak.exe unter " + a.exeDir + ")"}
	}
	self, err := os.Executable()
	if err != nil {
		return opResult{OK: false, Output: err.Error()}
	}
	cmd := exec.Command(a.sudoPath, "--hide", self, verb, id)
	hideWindow(cmd)
	err = cmd.Run()
	if err == nil {
		return opResult{OK: true, Output: "Mit Administratorrechten ausgeführt. Details in log.txt."}
	}
	if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() != 0 {
		return opResult{OK: false, Output: "Elevated-Ausführung fehlgeschlagen (Exitcode " + fmt.Sprint(exit.ExitCode()) + "). Details in log.txt."}
	}
	return opResult{OK: false, Output: "Elevated-Ausführung konnte nicht gestartet werden: " + err.Error()}
}

// applyTweak fuehrt die Up-/Down-Skripte eines Tweaks direkt aus.
// Wird von der elevated gestarteten Instanz (WinTweak.exe --on/--off) genutzt.
func (a *App) applyTweak(id string, enable bool) int {
	t := a.findTweak(id)
	name := id
	if t != nil {
		name = t.Name
	}
	verb := "--off"
	if enable {
		verb = "--on"
	}
	a.logLine("\r\n[Elevated] %s %s (%s)", verb, id, name)
	var res opResult
	if t == nil {
		res = opResult{OK: false, Output: "Tweak nicht gefunden: " + id}
	} else {
		scripts := t.Down
		if enable {
			scripts = t.Up
		}
		// Direkte Ausfuehrung: Diese Instanz laeuft bereits elevated.
		res = a.runScripts(scripts, false)
	}
	a.logLine("[Elevated-Ergebnis] %s ok=%v %.300q", id, res.OK, res.Output)
	if res.OK {
		return 0
	}
	return 1
}

// RunAction fuehrt einen Aktions-Tweak einmalig aus.
func (a *App) RunAction(id string) (res opResult) {
	t := a.findTweak(id)
	name := id
	if t != nil {
		name = t.Name
	}
	a.logLine("\r\n[RunAction] %s (%s)", id, name)
	defer func() {
		a.logLine("[RunAction-Ergebnis] %s ok=%v %.300q", id, res.OK, res.Output)
	}()
	if t == nil {
		return opResult{OK: false, Output: "Tweak nicht gefunden: " + id}
	}
	if t.Admin && !a.admin {
		return a.runElevatedSelf(id, "--run")
	}
	return a.runScripts([]string{t.Run}, t.Admin)
}

// applyRun fuehrt das Run-Skript eines Aktions-Tweaks direkt aus.
// Wird von der elevated gestarteten Instanz (WinTweak.exe --run) genutzt.
func (a *App) applyRun(id string) int {
	t := a.findTweak(id)
	name := id
	if t != nil {
		name = t.Name
	}
	a.logLine("\r\n[Elevated] --run %s (%s)", id, name)
	var res opResult
	if t == nil {
		res = opResult{OK: false, Output: "Tweak nicht gefunden: " + id}
	} else {
		res = a.runScripts([]string{t.Run}, false)
	}
	a.logLine("[Elevated-Ergebnis] %s ok=%v %.300q", id, res.OK, res.Output)
	if res.OK {
		return 0
	}
	return 1
}

// runScripts fuehrt eine Liste von PowerShell-Skripten nacheinander aus.
func (a *App) runScripts(scripts []string, admin bool) opResult {
	var outputs []string
	for _, s := range scripts {
		if strings.TrimSpace(s) == "" {
			continue
		}
		out, code, err := a.runPS(a.subst(s), admin)
		out = strings.TrimSpace(out)
		if err != nil {
			return opResult{OK: false, Output: fmt.Sprintf("Ausführung fehlgeschlagen: %v\n%s", err, out)}
		}
		if code != 0 {
			msg := fmt.Sprintf("Befehl mit Exitcode %d fehlgeschlagen:\n%s\n\n%s", code, s, out)
			if out == "" {
				msg = fmt.Sprintf("Befehl mit Exitcode %d fehlgeschlagen (keine Ausgabe):\n%s", code, s)
			}
			return opResult{OK: false, Output: msg}
		}
		if out != "" {
			outputs = append(outputs, out)
		}
	}
	return opResult{OK: true, Output: strings.Join(outputs, "\n")}
}

// runPS fuehrt ein PowerShell-Skript aus. Bei admin=true wird es ueber sudo.exe
// mit UAC-Elevation gestartet. Die Ausgabe wird in Temp-Dateien umgeleitet,
// nicht ueber Pipes: Vom Skript gestartete GUI-Programme (z.B. Netplwiz oder
// Installations-Assistenten) erben sonst die Pipe-Handles, und cmd.Wait
// blockiert erst, wenn auch diese Prozesse beendet sind.
func (a *App) runPS(script string, admin bool) (out string, code int, runErr error) {
	// Jeden Aufruf samt Ergebnis in log.txt festhalten.
	defer func() {
		status := "OK"
		if runErr != nil || code != 0 {
			status = "FEHLER"
		}
		a.logLine("[%s] admin=%v exit=%d script=%.200q", status, admin, code, script)
		if runErr != nil {
			a.logLine("  runErr: %v", runErr)
		}
		if o := strings.TrimSpace(out); o != "" {
			a.logLine("  output: %.500q", o)
		}
	}()

	outFile, err := os.CreateTemp("", "wintweak-out-*.txt")
	if err != nil {
		return "", 1, err
	}
	defer os.Remove(outFile.Name())
	readOut := func() string {
		b, rerr := os.ReadFile(outFile.Name())
		if rerr != nil {
			return ""
		}
		return string(b)
	}

	if !admin {
		// Ohne Admin: direkt, Ausgabe in Temp-Datei.
		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
		hideWindow(cmd)
		cmd.Stdout = outFile
		cmd.Stderr = outFile
		err := cmd.Run()
		outFile.Close()
		code := 0
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else if err != nil {
			return "", 1, err
		}
		return readOut(), code, nil
	}

	// Mit Admin: Skript + Ausgabe-Umleitung in Temp-Dateien.
	if _, err := os.Stat(a.sudoPath); err != nil {
		return "", 1, fmt.Errorf("sudo.exe nicht gefunden (erwartet neben WinTweak.exe unter %s)", a.exeDir)
	}
	tmp, err := os.CreateTemp("", "wintweak-*.ps1")
	if err != nil {
		return "", 1, err
	}
	defer os.Remove(tmp.Name())
	psOutFile := tmp.Name() + ".out"
	defer os.Remove(psOutFile)

	if _, err := tmp.WriteString(script); err != nil {
		tmp.Close()
		return "", 1, err
	}
	tmp.Close()

	wrapper := fmt.Sprintf("& '%s' *>&1 | Out-File -Encoding utf8 '%s'; exit $LASTEXITCODE", tmp.Name(), psOutFile)
	cmd := exec.Command(a.sudoPath, "--hide", "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", wrapper)
	hideWindow(cmd)
	cmd.Stdout = outFile
	cmd.Stderr = outFile
	err = cmd.Run()
	outFile.Close()
	code = 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		return "", 1, err
	}

	out = readOut()
	if b, rerr := os.ReadFile(psOutFile); rerr == nil {
		out += string(b)
	}
	return out, code, nil
}
