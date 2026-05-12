package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type ListItem struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type Config struct {
	ConcurrentJobs int        `yaml:"concurrent_jobs"`
	OutputDir      string     `yaml:"output_dir"`
	List           []ListItem `yaml:"list"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
