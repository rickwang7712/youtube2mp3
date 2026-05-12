//go:build ui || dev || production
// +build ui dev production

package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/rickwang7712/youtube2mp3/internal/config"
	"github.com/rickwang7712/youtube2mp3/internal/converter"
	"github.com/rickwang7712/youtube2mp3/internal/downloader"
	"github.com/rickwang7712/youtube2mp3/internal/processor"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"gopkg.in/yaml.v3"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// LoadConfig reads config.yaml
func (a *App) LoadConfig() (*config.Config, error) {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		// If it doesn't exist, return a default empty config instead of an error
		if os.IsNotExist(err) {
			return &config.Config{
				ConcurrentJobs: 3,
				OutputDir:      "output",
				List:           []config.ListItem{},
			}, nil
		}
		return nil, err
	}
	return cfg, nil
}

// SaveConfig saves data to config.yaml
func (a *App) SaveConfig(cfg config.Config) error {
	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return err
	}
	return os.WriteFile("config.yaml", data, 0644)
}

// StartDownload triggers the download processor
func (a *App) StartDownload() error {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		return err
	}

	dl := downloader.NewDefaultYoutubeDownloader()
	conv := converter.NewFFMPEGConverter()
	
	proc := processor.NewProcessor(dl, conv)

	err = proc.ProcessWithEvents(cfg, func(name, status string) {
		runtime.EventsEmit(a.ctx, "download-status", map[string]string{
			"name": name,
			"status": status,
		})
	})
	
	if err != nil {
		return err
	}
	return nil
}

type MP3File struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// GetDownloadedFiles returns a list of mp3 files in the output directory
func (a *App) GetDownloadedFiles() ([]MP3File, error) {
	cfg, err := a.LoadConfig()
	if err != nil {
		return nil, err
	}

	outDir := cfg.OutputDir
	if outDir == "" {
		outDir = "output"
	}

	files, err := os.ReadDir(outDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []MP3File{}, nil
		}
		return nil, err
	}

	var results []MP3File
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".mp3") {
			results = append(results, MP3File{
				Name: f.Name(),
				URL:  fmt.Sprintf("/mp3/%s", f.Name()), // Handled by Custom AssetServer
			})
		}
	}
	return results, nil
}
