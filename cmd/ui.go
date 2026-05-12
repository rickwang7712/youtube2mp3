package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
)

// UIRunner is injected by the main package so we don't have to deal with 
// circular dependencies or embed limitations across packages.
var UIRunner func()

var uiCmd = &cobra.Command{
	Use:   "ui",
	Short: "Start the graphical user interface",
	Run: func(cmd *cobra.Command, args []string) {
		if UIRunner != nil {
			UIRunner()
		} else {
			fmt.Println("Error: UI function is not mapped.")
		}
	},
}

func init() {
	rootCmd.AddCommand(uiCmd)
}
