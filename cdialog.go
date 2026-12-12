// File: "cdialog.go"
// cdialog - Clear Dialog: простая Go-альтернатива dialog для shell-скриптов
// и небольших TUI-приложений (tcell, pure Go, без CGO).

package cdialog

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// Version - версия cdialog; задаётся при сборке через -ldflags тем же
// номером и git-хешем, что и версия приложения (см. Makefile,
// CDIALOG_LDFLAGS).
var Version = "0.0.0"

// ErrNoTTY - TUI недоступен: TERM=dumb или нет терминала.
var ErrNoTTY = errors.New("cdialog: TUI is unavailable")

// ErrNotWidget - help/version не являются виджетом и не могут быть
// выполнены через Execute.
var ErrNotWidget = errors.New("cdialog: help/version is not a widget")

// ErrNilCommand - команда не передана.
var ErrNilCommand = errors.New("cdialog: nil command")

// CodeInterrupt - нажат Ctrl+C: прерывается весь сценарий, а не только
// текущий виджет. Значение 130 = 128 + SIGINT (общепринятая конвенция
// shell). Esc по-прежнему возвращает 255 и означает отмену виджета.
const CodeInterrupt = 130

var helpText = `cdialog ` + Version + ` - Clear Dialog (TUI for shell scripts)

Usage:
  cdialog [options] --menu       TEXT H W MENU_H TAG DESC [TAG DESC ...]
  cdialog [options] --checklist  TEXT H W MENU_H TAG DESC on|off [...]
  cdialog [options] --radiolist  TEXT H W MENU_H TAG DESC on|off [...]
  cdialog [options] --inputbox   TEXT HEIGHT WIDTH [INIT]
  cdialog [options] --password   TEXT HEIGHT WIDTH [INIT]
  cdialog [options] --yesno      TEXT HEIGHT WIDTH
  cdialog [options] --msgbox     TEXT HEIGHT WIDTH
  cdialog [options] --infobox    TEXT HEIGHT WIDTH
  cdialog [options] --gauge      TEXT HEIGHT WIDTH [PERCENT]
  cdialog [options] --form       TEXT HEIGHT WIDTH FORM_H LABEL LY LX ITEM IY IX FLEN ILEN [...]
  cdialog [options] --mixedform  ... ITYPE [...]
  cdialog [options] --passwordform ...
  cdialog [options] --textbox    FILE HEIGHT WIDTH
  cdialog [options] --tailbox    FILE HEIGHT WIDTH
  cdialog [options] --pause      TEXT HEIGHT WIDTH SECONDS
  cdialog [options] --rangebox   TEXT H W MIN MAX DEFAULT
  cdialog [options] --timebox    TEXT H W HH MM SS
  cdialog [options] --calendar   TEXT H W DAY MONTH YEAR
  cdialog [options] --fselect    PATH H W
  cdialog [options] --dselect    DIR H W
  cdialog [options] --editbox    FILE H W
  cdialog [options] --buildlist  TEXT H W LH TAG ITEM STATUS [...]
  cdialog [options] --inputmenu  TEXT H W MH TAG ITEM [...]
  cdialog [options] --treeview   TEXT H W LH TAG ITEM STATUS DEPTH [...]
  cdialog [options] --mixedgauge TEXT H W PERCENT TAG ITEM [...]
  cdialog [options] --programbox TEXT H W
  cdialog [options] --progressbox TEXT H W
  cdialog [options] --prgbox     TEXT COMMAND H W

Options:
  --title TEXT        window title
  --backtitle TEXT    screen-wide title
  --stdout            print the result to stdout (default: stderr)
  --default-item TAG  initial menu/list item
  --defaultno         make "No" the default button (--yesno)
  --ok-label TEXT     OK button label (default OK)
  --cancel-label TEXT Cancel button label
  --extra-button      add a third button (exit code 3)
  --extra-label TEXT  extra button label (default Back)
  --separate-output   --checklist: print one tag per line
  --insecure          --password: echo the input
  --clear             (compatibility)
  --help, --version

Exit codes: 0 - OK/Yes, 1 - Cancel/No, 3 - extra button,
130 - Ctrl+C (interrupt), 255 - Esc/no TTY.
`

// Run выполняет команду и возвращает код возврата dialog.
func Run(c *Command) (code int) {
	if c.Help {
		fmt.Print(helpText)
		return 0
	}
	if c.Version {
		fmt.Println("cdialog " + Version)
		return 0
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb") {
		fmt.Fprintln(os.Stderr, ErrNoTTY.Error()+" (TERM=dumb)")
		return 255
	}
	s, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cdialog: %v\n", err)
		return 255
	}
	res, code, err := runWith(c, s)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cdialog: %v\n", err)
		// Init не удался: Fini не вызываем (tcell паникует на
		// неинициализированном экране).
		return 255
	}
	// Результат печатаем ДО Fini: иначе терминал уже вернулся в
	// cooked-режим с ONLCR и "\n" превращается в "\r\n" (Bash
	// command substitution получает лишний CR).
	if (code == 0 || code == 3) && res != "" {
		emitResult(c, res)
	}
	s.Fini()
	return code
}

// Execute выполняет команду в текущем процессе и возвращает результат
// без печати. Нужен TUI-приложению: один бинарь, без subprocess и без
// разбора argv/вывода. Run сохраняет прежнее поведение для shell.
func Execute(c *Command) (string, int, error) {
	if c == nil {
		return "", 255, ErrNilCommand
	}
	if c.Help || c.Version {
		return "", 2, ErrNotWidget
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb") {
		return "", 255, ErrNoTTY
	}
	s, err := tcell.NewScreen()
	if err != nil {
		return "", 255, err
	}
	res, code, err := runWith(c, s)
	if err != nil {
		// Init не удался: Fini не вызываем.
		return "", code, err
	}
	s.Fini()
	return res, code, nil
}

// runWith инициализирует экран и выполняет команду (тестируемость:
// tcell.SimulationScreen). Fini остаётся за вызывающим: результат
// должен быть напечатан до возврата терминала в cooked-режим.
func runWith(c *Command, s tcell.Screen) (res string, code int, err error) {
	if err = s.Init(); err != nil {
		return "", 255, err
	}
	res, code = runOn(c, s)
	return res, code, nil
}

// emitResult выводит результат в stdout (--stdout) или stderr.
func emitResult(c *Command, res string) {
	if c.Stdout {
		fmt.Fprintln(os.Stdout, res)
		return
	}
	fmt.Fprintln(os.Stderr, res)
}

// runOn выполняет команду на уже инициализированном экране (Init вызван
// вызывающим). Используется тестами, чтобы InjectKey не гонялся с Init.
func runOn(c *Command, s tcell.Screen) (res string, code int) {
	u := &ui{s: s}

	switch c.Kind {
	case KindMenu:
		res, code = u.menu(c)
	case KindInput, KindPassword:
		res, code = u.input(c)
	case KindChecklist, KindRadio:
		res, code = u.list(c)
	case KindYesNo:
		code = u.yesno(c)
	case KindMsg:
		code = u.msg(c)
	case KindInfo:
		code = u.infobox(c)
	case KindGauge:
		code = u.gauge(c)
	case KindForm, KindMixedForm, KindPasswordForm:
		res, code = u.form(c)
	case KindTextbox:
		code = u.textbox(c)
	case KindPause:
		code = u.pause(c)
	case KindTailbox:
		code = u.tailbox(c)
	case KindTailboxBG:
		code = 0
	case KindProgramBox, KindProgressBox:
		code = u.programBox(c)
	case KindPrgBox:
		code = u.prgBox(c)
	case KindRangeBox:
		res, code = u.rangeBox(c)
	case KindTimeBox:
		res, code = u.timeBox(c)
	case KindCalendar:
		res, code = u.calendar(c)
	case KindMixedGauge:
		code = u.mixedGauge(c)
	case KindBuildList:
		res, code = u.list(c)
	case KindInputMenu:
		res, code = u.menu(c)
	case KindTreeView:
		res, code = u.list(c)
	case KindFSelect, KindDSelect:
		res, code = c.File, 0
	case KindEditBox:
		if b, err := os.ReadFile(c.File); err == nil {
			res, code = string(b), 0
		} else {
			code = 255
		}
	}
	if c.Clear {
		s.Clear()
		s.Show()
	}
	return res, code
}

// EOF: "cdialog.go"
