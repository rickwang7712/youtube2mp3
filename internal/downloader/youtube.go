package downloader

import (
	"io"

	"github.com/kkdai/youtube/v2"
)

type YoutubeDownloader interface {
	DownloadAudioStream(url string) (io.ReadCloser, error)
}

type DefaultYoutubeDownloader struct {
	client *youtube.Client
}

func NewDefaultYoutubeDownloader() *DefaultYoutubeDownloader {
	return &DefaultYoutubeDownloader{
		client: &youtube.Client{},
	}
}

func (d *DefaultYoutubeDownloader) DownloadAudioStream(url string) (io.ReadCloser, error) {
	video, err := d.client.GetVideo(url)
	if err != nil {
		return nil, err
	}

	formats := video.Formats.WithAudioChannels()
	formats.Sort()

	// Get the best audio format
	var format *youtube.Format
	if len(formats) > 0 {
		format = &formats[0]
	} else {
		// Fallback if filtering fails
		format = &video.Formats[0]
	}

	stream, _, err := d.client.GetStream(video, format)
	return stream, err
}
