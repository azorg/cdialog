// File: "main.go"

package main

import (
	"fmt"
	"os"

	"github.com/azorg/cdialog"
)

// main - точка входа cdialog (Clear Dialog).
func main() {
	if len(os.Args) < 2 {
		os.Exit(cdialog.Run(&cdialog.Command{Help: true}))
	}
	cmd, err := cdialog.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "cdialog: %v\n", err)
		os.Exit(255)
	}
	os.Exit(cdialog.Run(cmd))
}

// EOF: "main.go"
