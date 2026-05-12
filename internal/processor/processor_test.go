package processor

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/rickwang7712/youtube2mp3/internal/config"
)

type mockDownloader struct {
	err error
}

func (m *mockDownloader) DownloadAudioStream(url string) (io.ReadCloser, error) {
	if m.err != nil {
		return nil, m.err
	}
	return io.NopCloser(bytes.NewReader([]byte("dummy audio data"))), nil
}

type mockConverter struct {
	err error
}

func (m *mockConverter) ConvertToMP3(input io.Reader, outputPath string) error {
	if m.err != nil {
		return m.err
	}
	// simulate writing to output path
	return os.WriteFile(outputPath, []byte("mp3 data"), 0644)
}

func TestProcessor_Process_Success(t *testing.T) {
	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "output")

	cfg := &config.Config{
		ConcurrentJobs: 3,
		OutputDir:      outputDir,
		List: []config.ListItem{
			{Name: "track1", URL: "url1"},
			{Name: "track2", URL: "url2"},
		},
	}

	p := NewProcessor(&mockDownloader{}, &mockConverter{})
	err := p.Process(cfg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify files were created
	for _, item := range cfg.List {
		path := filepath.Join(outputDir, item.Name+".mp3")
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", path)
		}
	}
}

func TestProcessor_Process_OutputDirExists(t *testing.T) {
	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "output")
	
	// Create it first
	err := os.Mkdir(outputDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		OutputDir: outputDir,
		List:      []config.ListItem{},
	}

	p := NewProcessor(&mockDownloader{}, &mockConverter{})
	err = p.Process(cfg)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "output directory '"+outputDir+"' already exists" {
		t.Errorf("unexpected error message: %s", err.Error())
	}
}

func TestProcessor_Process_DownloaderError(t *testing.T) {
	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "output")

	cfg := &config.Config{
		OutputDir: outputDir,
		List: []config.ListItem{
			{Name: "track1", URL: "url1"},
		},
	}

	dlErr := errors.New("download failed")
	p := NewProcessor(&mockDownloader{err: dlErr}, &mockConverter{})
	err := p.Process(cfg)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestProcessor_Process_ConverterError(t *testing.T) {
	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "output")

	cfg := &config.Config{
		OutputDir: outputDir,
		List: []config.ListItem{
			{Name: "track1", URL: "url1"},
		},
	}

	convErr := errors.New("conversion failed")
	p := NewProcessor(&mockDownloader{}, &mockConverter{err: convErr})
	err := p.Process(cfg)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
