package main

import (
	"embed"
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	"net/http"
)

//go:embed all:frontend/dist
var assets embed.FS
var accent = func() string { return "" }

func main() {
	mux := http.NewServeMux()
	mux.Handle("/", application.BundledAssetFileServer(assets))
	mux.HandleFunc("/accent.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(accent()))
	})
	app := application.New(application.Options{Name: "CircuitCraft", Assets: application.AssetOptions{Handler: mux}})
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "CircuitCraft", Width: 1400, Height: 900, MinWidth: 900, MinHeight: 600})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
