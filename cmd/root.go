/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/rickwang7712/youtube2mp3/internal/config"
	"github.com/rickwang7712/youtube2mp3/internal/converter"
	"github.com/rickwang7712/youtube2mp3/internal/downloader"
	"github.com/rickwang7712/youtube2mp3/internal/processor"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "youtube2mp3",
	Short: "A tool to convert a list of YouTube videos to MP3 files",
	Long: `A tool that reads a configuration YAML file containing an output directory and a list of YouTube videos, 
and downloads/converts them concurrently to MP3 files using ffmpeg.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig(cfgFile)
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		dl := downloader.NewDefaultYoutubeDownloader()
		conv := converter.NewFFMPEGConverter()
		proc := processor.NewProcessor(dl, conv)

		err = proc.Process(cfg)
		if err != nil {
			fmt.Printf("Error processing videos: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("All downloads finished successfully.")
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "config.yaml", "config file (default is config.yaml)")
}
