/*
Copyright © 2026 Rick Wang <rick7712@gmail.com>
*/
package main

import (
	"github.com/rickwang7712/youtube2mp3/cmd"
)

func main() {
	cmd.UIRunner = runUI
	cmd.Execute()
}
