package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	yamlData := []byte(`
concurrent_jobs: 3
output_dir: output
list:
  - name: test1
    url: https://youtu.be/abc
`)
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "config.yaml")
	err := os.WriteFile(path, yamlData, 0644)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.OutputDir != "output" {
		t.Errorf("expected output_dir 'output', got %s", cfg.OutputDir)
	}
	if cfg.ConcurrentJobs != 3 {
		t.Errorf("expected concurrent_jobs 3, got %d", cfg.ConcurrentJobs)
	}
	if len(cfg.List) != 1 {
		t.Errorf("expected 1 item, got %d", len(cfg.List))
	}
	if cfg.List[0].Name != "test1" {
		t.Errorf("expected name 'test1', got %s", cfg.List[0].Name)
	}
}

func TestLoadConfig_NotFound(t *testing.T) {
	_, err := LoadConfig("nonexistent.yaml")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
