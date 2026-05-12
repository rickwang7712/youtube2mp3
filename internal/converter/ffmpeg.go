package converter

import (
	"fmt"
	"io"
	"os/exec"
)

type AudioConverter interface {
	ConvertToMP3(input io.Reader, outputPath string) error
}

type FFMPEGConverter struct{}

func NewFFMPEGConverter() *FFMPEGConverter {
	return &FFMPEGConverter{}
}

func (c *FFMPEGConverter) ConvertToMP3(input io.Reader, outputPath string) error {
	// ffmpeg -i pipe:0 -q:a 0 -map a outputPath
	cmd := exec.Command("ffmpeg", "-y", "-i", "pipe:0", "-q:a", "0", "-map", "a", outputPath)
	cmd.Stdin = input

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg error: %v, output: %s", err, string(output))
	}

	return nil
}
