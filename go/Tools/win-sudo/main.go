// Command sudo ist ein sudo-Äquivalent für Windows:
// Es führt einen Befehl mit Administratorrechten aus und löst dazu
// einen UAC-Prompt über das "runas"-Verb von ShellExecuteEx aus.
//
// Aufruf: sudo.exe <Befehl> [Argumente ...]
//
// sudo wartet auf das Ende des Befehls und übernimmt dessen Exitcode.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	seeMaskNoCloseProcess = 0x00000040 // hProcess des gestarteten Programms liefern
	swShownormal          = 1
	waitObject0           = 0x00000000
	infinite              = 0xFFFFFFFF
	stillActive           = 259
)

// shellExecuteInfo entspricht der Windows-Struktur SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         uintptr
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     uintptr
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    uintptr
	dwHotKey     uint32
	hIcon        uintptr // Union mit hMonitor
	hProcess     uintptr
}

var (
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procShellExecuteEx      = shell32.NewProc("ShellExecuteExW")
	procWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")
	procGetExitCodeProcess  = kernel32.NewProc("GetExitCodeProcess")
	procCloseHandle         = kernel32.NewProc("CloseHandle")
)

func usage() {
	fmt.Fprintf(os.Stderr, "Aufruf: sudo <Befehl> [Argumente ...]\n\n")
	fmt.Fprintf(os.Stderr, "Führt <Befehl> mit Administratorrechten aus (UAC-Prompt).\n")
	fmt.Fprintf(os.Stderr, "sudo wartet auf das Ende des Befehls und übernimmt dessen Exitcode.\n")
}

// quoteArg quotet ein einzelnes Argument für die Windows-Kommandozeile.
func quoteArg(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\n\v\"") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

func buildParameters(args []string) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = quoteArg(a)
	}
	return strings.Join(parts, " ")
}

// nShow steuert die Fensteranzeige des gestarteten Programms
// (1 = normal, 0 = versteckt bei Aufruf mit --hide).
var nShow int32 = swShownormal

// runElevated startet program mit dem "runas"-Verb (UAC-Elevation),
// wartet auf das Ende und liefert den Exitcode zurück.
func runElevated(program string, args []string, dir string) (uint32, error) {
	lpVerb, _ := syscall.UTF16PtrFromString("runas")
	lpFile, _ := syscall.UTF16PtrFromString(program)
	lpParameters, _ := syscall.UTF16PtrFromString(buildParameters(args))
	var lpDirectory *uint16
	if dir != "" {
		lpDirectory, _ = syscall.UTF16PtrFromString(dir)
	}

	sei := shellExecuteInfo{
		cbSize:       uint32(unsafe.Sizeof(shellExecuteInfo{})),
		fMask:        seeMaskNoCloseProcess,
		lpVerb:       lpVerb,
		lpFile:       lpFile,
		lpParameters: lpParameters,
		lpDirectory:  lpDirectory,
		nShow:        nShow,
	}

	r, _, callErr := procShellExecuteEx.Call(uintptr(unsafe.Pointer(&sei)))
	if r == 0 {
		if callErr != syscall.Errno(0) {
			return 0, fmt.Errorf("UAC-Elevation fehlgeschlagen: %v", callErr)
		}
		return 0, fmt.Errorf("UAC-Elevation fehlgeschlagen (ShellExecuteEx)")
	}
	if sei.hProcess == 0 {
		return 0, fmt.Errorf("kein Prozess-Handle erhalten")
	}
	defer procCloseHandle.Call(sei.hProcess)

	w, _, _ := procWaitForSingleObject.Call(sei.hProcess, infinite)
	if w != waitObject0 {
		return 0, fmt.Errorf("Warten auf Prozess fehlgeschlagen")
	}

	var exitCode uint32
	g, _, _ := procGetExitCodeProcess.Call(sei.hProcess, uintptr(unsafe.Pointer(&exitCode)))
	if g == 0 {
		return 0, fmt.Errorf("Exitcode konnte nicht gelesen werden")
	}
	if exitCode == stillActive {
		return 0, fmt.Errorf("Prozess läuft unerwartet noch")
	}
	return exitCode, nil
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(1)
	}
	switch args[0] {
	case "-h", "--help", "/?", "-?":
		usage()
		return
	case "--hide":
		// Verstecktes Fenster (z.B. fuer Aufrufe aus GUI-Programmen).
		nShow = 0 // SW_HIDE
		args = args[1:]
		if len(args) == 0 {
			usage()
			os.Exit(1)
		}
	case "--":
		args = args[1:]
		if len(args) == 0 {
			usage()
			os.Exit(1)
		}
	}

	program := args[0]
	rest := args[1:]

	// .bat/.cmd kann ShellExecuteEx nicht direkt mit dem runas-Verb
	// starten – daher über cmd.exe /c schleifen.
	ext := strings.ToLower(filepath.Ext(program))
	if ext == ".bat" || ext == ".cmd" {
		rest = append([]string{"/c", quoteArg(program)}, rest...)
		program = filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	}

	dir, err := os.Getwd()
	if err != nil {
		dir = ""
	}

	exitCode, err := runElevated(program, rest, dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sudo: %v\n", err)
		os.Exit(1)
	}
	os.Exit(int(exitCode))
}
