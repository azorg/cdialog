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
		fmt.Print(`cdialog ` + cdialog.Version + `: specify a widget (--menu/--inputbox/--yesno/--msgbox); see --help
`)
		os.Exit(2)
	}
	cmd, err := cdialog.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "cdialog: %v\n", err)
		os.Exit(2)
	}
	os.Exit(cdialog.Run(cmd))
}

// EOF: "main.go"
