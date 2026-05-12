//go:build ui || dev || production
// +build ui dev production

package main

import (
	"embed"
	"net/http"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

type FileLoader struct {
	http.Handler
}

func NewFileLoader() *FileLoader {
	return &FileLoader{}
}

func (h *FileLoader) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	// Simple handler to serve local mp3 files securely
	// URL will look like: /mp3/filename.mp3
	path := req.URL.Path
	if len(path) > 5 && path[:5] == "/mp3/" {
		filename := path[5:]
		// Read from output directory
		fileData, err := os.ReadFile("output/" + filename)
		if err == nil {
			res.Header().Set("Content-Type", "audio/mpeg")
			res.Write(fileData)
			return
		}
	}
	res.WriteHeader(http.StatusNotFound)
}

func runUI() {
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "YouTube to MP3",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: NewFileLoader(),
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
