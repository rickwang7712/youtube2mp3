package processor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rickwang7712/youtube2mp3/internal/config"
	"github.com/rickwang7712/youtube2mp3/internal/converter"
	"github.com/rickwang7712/youtube2mp3/internal/downloader"
	"golang.org/x/sync/errgroup"
)

type Processor struct {
	downloader downloader.YoutubeDownloader
	converter  converter.AudioConverter
}

func NewProcessor(dl downloader.YoutubeDownloader, conv converter.AudioConverter) *Processor {
	return &Processor{
		downloader: dl,
		converter:  conv,
	}
}

func (p *Processor) Process(cfg *config.Config) error {
	// Check if output_dir exists
	if _, err := os.Stat(cfg.OutputDir); !os.IsNotExist(err) {
		return fmt.Errorf("output directory '%s' already exists", cfg.OutputDir)
	}

	// Create output_dir
	err := os.MkdirAll(cfg.OutputDir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	g, _ := errgroup.WithContext(context.Background())
	if cfg.ConcurrentJobs > 0 {
		g.SetLimit(cfg.ConcurrentJobs)
	}

	for _, item := range cfg.List {
		item := item // capture loop variable
		g.Go(func() error {
			return p.processItem(item, cfg.OutputDir)
		})
	}

	return g.Wait()
}

func (p *Processor) processItem(item config.ListItem, outputDir string) error {
	fmt.Printf("Starting download for: %s\n", item.Name)
	stream, err := p.downloader.DownloadAudioStream(item.URL)
	if err != nil {
		return fmt.Errorf("failed to download '%s': %w", item.Name, err)
	}
	defer stream.Close()

	outputPath := filepath.Join(outputDir, fmt.Sprintf("%s.mp3", item.Name))
	err = p.converter.ConvertToMP3(stream, outputPath)
	if err != nil {
		return fmt.Errorf("failed to convert '%s': %w", item.Name, err)
	}

	fmt.Printf("Finished processing: %s\n", item.Name)
	return nil
}
