package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	// Separates Kontextmenü-Verwaltungsfenster: WinTweak.exe --ctxwindow
	if len(os.Args) >= 2 && os.Args[1] == "--ctxwindow" {
		runApp(true)
		return
	}

	// Elevated-Einzelaufrufe: WinTweak.exe --on <id> | --off <id> | --run <id>
	// Die Elevated-Instanz fuehrt die Skripte direkt aus und loggt in log.txt.
	if len(os.Args) >= 3 {
		switch os.Args[1] {
		case "--on", "--off", "--run":
			app := NewApp(false)
			code := 1
			if os.Args[1] == "--run" {
				code = app.applyRun(os.Args[2])
			} else {
				code = app.applyTweak(os.Args[2], os.Args[1] == "--on")
			}
			os.Exit(code)
		}
	}

	runApp(false)
}

// runApp startet die Wails-Oberflaeche; ctxWindow bestimmt Titel und Groesse.
func runApp(ctxWindow bool) {
	app := NewApp(ctxWindow)

	title := "WinTweak"
	width, height := 920, 700
	if ctxWindow {
		title = ctxWindowTitle
		width, height = 760, 660
	}

	err := wails.Run(&options.App{
		Title:            title,
		Width:            width,
		Height:           height,
		MinWidth:         480,
		MinHeight:        360,
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 1},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
