// Pfad kopieren: nimmt einen Dateipfad als Parameter entgegen und
// legt ihn als Unicode-Text (CF_UNICODETEXT) in die Windows-Zwischenablage.
//
// Zweck: Eintrag im Windows-Explorer-Kontextmenue, z.B. registriert via:
//
//	HKEY_CLASSES_ROOT\*\shell\PfadKopieren\command
//	    = "C:\Pfad\zur\pfadkopieren.exe" "%1"
//
// Build (wichtig: windowsgui, damit kein Konsolenfenster aufblitzt):
//
//	go build -ldflags "-H windowsgui" -o pfadkopieren.exe .
package main

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pOpenClipboard   = user32.NewProc("OpenClipboard")
	pCloseClipboard  = user32.NewProc("CloseClipboard")
	pEmptyClipboard  = user32.NewProc("EmptyClipboard")
	pSetClipboardData = user32.NewProc("SetClipboardData")

	pGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	pGlobalLock   = kernel32.NewProc("GlobalLock")
	pGlobalUnlock = kernel32.NewProc("GlobalUnlock")
)

const (
	// CF_UNICODETEXT: Clipboard-Format für Breitzeichen-Text (UTF-16)
	cfUnicodeText = 13
	// GMEM_MOVEABLE: Handle darf vom Clipboard verschoben/kompaktiert werden
	gmemMoveable = 0x0002
	// Anzahl Versuche, das Clipboard zu oeffnen (kann kurzzeitig blockiert sein)
	openRetries = 10
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: replaceslop-gocopypath.exe <pfad>")
		os.Exit(1)
	}

	// Alle Argumente wieder zusammensetzen (Falls der Aufrufer den Pfad
	// ungequotet mit Leerzeichen uebergibt), fuehrende/trailing Spaces weg.
	text := strings.TrimSpace(strings.Join(os.Args[1:], " "))
	if text == "" {
		fmt.Fprintln(os.Stderr, "Fehler: Leerer Pfad.")
		os.Exit(1)
	}

	if err := setClipboardText(text); err != nil {
		fmt.Fprintln(os.Stderr, "Fehler:", err)
		os.Exit(1)
	}
}

// setClipboardText oeffnet die Zwischenablage, leert sie und legt text
// als CF_UNICODETEXT ab. Bei Erfolg geht das Speicher-Handle in den
// Besitz der Zwischenablage ueber und darf NICHT mehr freigegeben werden.
func setClipboardText(text string) error {
	// UTF-16 inkl. abschliessendem NUL-Zeichen (wird von UTF16FromString geliefert)
	utf16, err := syscall.UTF16FromString(text)
	if err != nil {
		return fmt.Errorf("UTF-16-Konvertierung fehlgeschlagen: %w", err)
	}
	size := uintptr(len(utf16) * 2) // Groesse in Bytes

	// Zwischenablage oeffnen - mit Retry, weil sie z.B. durch ein
	// gerade offenes Kontextmenue kurzzeitig gesperrt sein kann.
	var r uintptr
	for i := 0; i < openRetries; i++ {
		r, _, _ = pOpenClipboard.Call(0)
		if r != 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if r == 0 {
		return fmt.Errorf("Zwischenablage konnte nicht geoeffnet werden")
	}
	defer pCloseClipboard.Call()

	// Alten Inhalt verwerfen
	if r, _, _ = pEmptyClipboard.Call(); r == 0 {
		return fmt.Errorf("Zwischenablage konnte nicht geleert werden")
	}

	// Movebaren globalen Speicher anlegen und mit dem Text fuellen
	hMem, _, _ := pGlobalAlloc.Call(gmemMoveable, size)
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc fehlgeschlagen")
	}

	lpMem, _, _ := pGlobalLock.Call(hMem)
	if lpMem == 0 {
		return fmt.Errorf("GlobalLock fehlgeschlagen")
	}
	dst := (*[1 << 30]uint16)(unsafe.Pointer(lpMem))[:len(utf16):len(utf16)]
	copy(dst, utf16)
	pGlobalUnlock.Call(hMem)

	// Dem Clipboard das Handle uebergeben. Rueckgabewert 0 = Fehler.
	// Achtung: Ab hier gehoert hMem der Zwischenablage -> nicht freigeben!
	if r, _, _ = pSetClipboardData.Call(cfUnicodeText, hMem); r == 0 {
		return fmt.Errorf("SetClipboardData fehlgeschlagen")
	}

	return nil
}
