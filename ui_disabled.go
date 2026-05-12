//go:build !ui && !dev && !production
// +build !ui,!dev,!production

package main

import (
	"fmt"
	"os"
)

func runUI() {
	fmt.Println("Error: The UI was not compiled into this binary.")
	fmt.Println("To run the UI, you must include the correct build tags:")
	fmt.Println("  go run -tags dev . ui")
	os.Exit(1)
}
