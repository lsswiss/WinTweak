package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed tweaks.json
var tweaksEmbedded []byte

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

type App struct {
	ctx        context.Context
	exeDir     string
	sudoPath   string
	categories []categoryDef
	admin      bool
}

func NewApp() *App {
	a := &App{}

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

// loadCategories liest tweaks.json aus dem Programmverzeichnis,
// falls vorhanden, sonst die eingebettete Version.
func (a *App) loadCategories() []categoryDef {
	data := tweaksEmbedded
	if ext, err := os.ReadFile(filepath.Join(a.exeDir, "tweaks.json")); err == nil {
		data = ext
	}
	var f struct {
		Categories []categoryDef `json:"categories"`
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
				_, code, _ := a.runPS(t.Status, false)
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
func (a *App) Toggle(id string) opResult {
	t := a.findTweak(id)
	if t == nil {
		return opResult{OK: false, Output: "Tweak nicht gefunden: " + id}
	}
	_, code, _ := a.runPS(t.Status, false)
	scripts := t.Up
	if code == 0 && strings.TrimSpace(t.Status) != "" {
		scripts = t.Down
	}
	return a.runScripts(scripts, t.Admin)
}

// RunAction fuehrt einen Aktions-Tweak einmalig aus.
func (a *App) RunAction(id string) opResult {
	t := a.findTweak(id)
	if t == nil {
		return opResult{OK: false, Output: "Tweak nicht gefunden: " + id}
	}
	return a.runScripts([]string{t.Run}, t.Admin)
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
// mit UAC-Elevation gestartet. Die Ausgabe wird ueber eine Temp-Datei mitgeführt,
// da ein ueber ShellExecuteEx gestarteter Prozess keine Pipes erbt.
func (a *App) runPS(script string, admin bool) (string, int, error) {
	if admin && !a.admin {
		return "", 1, fmt.Errorf("Administratorrechte erforderlich (sudo.exe nicht verfügbar oder nicht elevated)")
	}

	// Ohne Admin: direkt, Ausgabe ueber Pipes.
	if !admin {
		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
		hideWindow(cmd)
		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		code := 0
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else if err != nil {
			return "", 1, err
		}
		return stdout.String() + stderr.String(), code, nil
	}

	// Mit Admin: Skript + Ausgabe-Umleitung in Temp-Dateien.
	tmp, err := os.CreateTemp("", "wintweak-*.ps1")
	if err != nil {
		return "", 1, err
	}
	defer os.Remove(tmp.Name())
	outFile := tmp.Name() + ".out"
	defer os.Remove(outFile)

	if _, err := tmp.WriteString(script); err != nil {
		tmp.Close()
		return "", 1, err
	}
	tmp.Close()

	wrapper := fmt.Sprintf("& '%s' *>&1 | Out-File -Encoding utf8 '%s'; exit $LASTEXITCODE", tmp.Name(), outFile)
	cmd := exec.Command(a.sudoPath, "--hide", "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", wrapper)
	hideWindow(cmd)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err = cmd.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		return "", 1, err
	}

	out := ""
	if b, rerr := os.ReadFile(outFile); rerr == nil {
		out = string(b)
	}
	if s := stderr.String(); strings.TrimSpace(s) != "" {
		out += "\n" + s
	}
	return out, code, nil
}
