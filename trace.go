// File: "trace.go"
// --trace и --last-key: журнал и коды клавиш.

package cdialog

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
)

// startTrace открывает файл --trace и пишет аргументы виджета.
func (u *ui) startTrace(c *Command) {
	if c == nil || c.TraceFile == "" {
		return
	}
	f, err := os.Create(c.TraceFile)
	if err != nil {
		return
	}
	u.trace = f
	fmt.Fprintf(f, "# cdialog trace\nwidget %s\n", widgetName(c.Kind))
	fmt.Fprintf(f, "args %q\n", c.RawArgs)
}

func (u *ui) stopTrace() {
	if u.trace != nil {
		_ = u.trace.Close()
		u.trace = nil
	}
}

func (u *ui) tracef(format string, args ...interface{}) {
	if u.trace != nil {
		fmt.Fprintf(u.trace, format+"\n", args...)
	}
}

// keyCode переводит клавишу tcell в код curses-совместимого вида.
func keyCode(e *tcell.EventKey) int {
	switch e.Key() {
	case tcell.KeyEnter:
		return 10
	case tcell.KeyTab:
		return 9
	case tcell.KeyEscape:
		return 27
	case tcell.KeyCtrlC:
		return 3
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return 8
	case tcell.KeyUp:
		return 259
	case tcell.KeyDown:
		return 258
	case tcell.KeyLeft:
		return 260
	case tcell.KeyRight:
		return 261
	case tcell.KeyHome:
		return 262
	case tcell.KeyEnd:
		return 360
	case tcell.KeyPgUp:
		return 339
	case tcell.KeyPgDn:
		return 338
	case tcell.KeyDelete:
		return 330
	case tcell.KeyInsert:
		return 331
	case tcell.KeyBacktab:
		return 353
	case tcell.KeyF1:
		return 265
	case tcell.KeyF2:
		return 266
	case tcell.KeyF3:
		return 267
	case tcell.KeyF4:
		return 268
	case tcell.KeyF5:
		return 269
	case tcell.KeyF6:
		return 270
	case tcell.KeyF7:
		return 271
	case tcell.KeyF8:
		return 272
	case tcell.KeyF9:
		return 273
	case tcell.KeyF10:
		return 274
	case tcell.KeyRune:
		return int(e.Rune())
	}
	return int(e.Key())
}
