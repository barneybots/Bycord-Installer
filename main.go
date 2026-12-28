package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	// Com vidro, quem pinta o fundo é a interface (preto translúcido por cima do acrílico).
	glass := glassSupported()
	background := &options.RGBA{R: 8, G: 8, B: 8, A: 255}
	backdrop := windows.None
	if glass {
		background.A = 0
		backdrop = windows.Acrylic
	}

	err := wails.Run(&options.App{
		Title:            "Bycord Installer",
		Width:            920,
		Height:           600,
		DisableResize:    true,
		Frameless:        true,
		BackgroundColour: background,
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		Windows: &windows.Options{
			Theme:                windows.Dark,
			WebviewIsTransparent: glass,
			WindowIsTranslucent:  glass,
			BackdropType:         backdrop,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
