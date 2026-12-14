// File: "cdialog.go"
// cdialog - Clear Dialog: функциональная Go-альтернатива dialog для
// shell-скриптов и небольших TUI-приложений (tcell, pure Go, без CGO).

package cdialog

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"golang.org/x/term"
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

var helpText = `cdialog ` + Version + ` - Clear Dialog (functional dialog(1) 1.3 parity)

Usage:
  cdialog [common-options] BOX [arguments] [--and-widget [options] BOX ...]
  cdialog --help | --version | --print-version | --print-maxsize
  cdialog --print-text-only TEXT [H [W]] | --print-text-size TEXT [H [W]]
  cdialog --create-rc FILE

Boxes:
  --menu        TEXT H W LIST_H [TAG ITEM]...
  --checklist   TEXT H W LIST_H [TAG ITEM ON|OFF]...
  --radiolist   TEXT H W LIST_H [TAG ITEM ON|OFF]...
  --inputmenu   TEXT H W LIST_H [TAG ITEM]...
  --buildlist   TEXT H W LIST_H [TAG ITEM STATUS]...
  --treeview    TEXT H W LIST_H [TAG ITEM STATUS DEPTH]...
  --inputbox    TEXT H W [INIT]
  --passwordbox TEXT H W [INIT]          (alias: --password)
  --form        TEXT H W FORM_H [LABEL LY LX ITEM IY IX FLEN ILEN]...
  --mixedform   ... ITYPE (1 hidden, 2 readonly)
  --passwordform ...
  --textbox     FILE H W                --editbox FILE H W
  --tailbox     FILE H W                --tailboxbg FILE H W
  --fselect     PATH H W                --dselect DIR H W
  --calendar    TEXT H W [DAY [MONTH [YEAR]]]
  --timebox     TEXT H W [HOUR [MINUTE [SECOND]]]
  --rangebox    TEXT H W MIN MAX DEFAULT
  --pause       TEXT H W SECONDS        --gauge TEXT H W [PERCENT]
  --mixedgauge  TEXT H W PERCENT [TAG ITEM]...
  --programbox  [TEXT] H W              --progressbox [TEXT] H W
  --prgbox      [TEXT] COMMAND H W
  --yesno       TEXT H W                --msgbox TEXT H W
  --infobox     TEXT H W

Special options:
  --help, -h              print this help and exit
  --version               print version and exit
  --print-version         print version to output and continue
  --print-maxsize         print "MaxSize: H, W" and exit
  --print-size            print "Size: H, W" per box
  --print-text-only T [H [W]]   print wrapped text and exit
  --print-text-size T [H [W]]   print wrapped size and exit
  --create-rc FILE        write a sample configuration
  --args                  print parsed arguments to stderr
  --file FILE             read arguments from FILE
  --ignore                ignore unknown options
  --and-widget            start the next box in a chain
  --                      next token is not an option

Common options:
  --title T --backtitle T --begin Y X --aspect R --clear --keep-window
  --erase-on-exit --keep-tite --size-err --cursor-off-label
  --ascii-lines --no-lines --colors --color-mode N --column-separator T
  --hline T --hfile F --scrollbar --no-shadow/--shadow
  --stdout --stderr --output-fd FD --input-fd FD
  --separate-output --output-separator T --separate-widget T
  --quoted --single-quoted --last-key
  --ok-label T --cancel-label T --yes-label T --no-label T --exit-label T
  --extra-button --extra-label T --help-button --help-label T --help-status
  --help-tags --default-button B --default-item TAG --defaultno
  --no-ok --no-cancel --no-items --no-tags --no-hot-list --item-help
  --visit-items --max-input N --insecure
  --cr-wrap --trim --no-collapse --no-nl-expand --tab-correct --tab-len N
  --date-format F --time-format F --week-start D --iso-week
  --timeout S --sleep S --trace F --reorder
  --no-mouse --no-kill

Aliases:
  --guage --nocancel --noitem --notags --ok-button --cancel-button
  --yes-button --no-button --topleft --scrolltext --separator
  --beep --beep-after (ignored)

Output: stderr by default, stdout with --stdout, FD with --output-fd.
Chain results are joined by --separate-widget (TAB by default).
Exit codes: 0 OK/Yes, 1 Cancel/No, 2 Help, 3 Extra, 5 timeout
(DIALOG_TIMEOUT), 130 Ctrl+C, 255 Esc/no TTY/error.
Environment: DIALOGOPTS, DIALOG_* exit codes, DIALOG_TTY, TERM.
See cdialog(1) for details.
`

// Run выполняет команду и возвращает код возврата dialog.
func Run(c *Command) (code int) {
	if c == nil {
		return 255
	}
	if c.Args {
		printArgs(c)
	}
	switch {
	case c.Help:
		fmt.Print(helpText)
		return 0
	case c.Version:
		fmt.Printf("Version: %s\n", Version)
		return 0
	case c.PrintMaxSize:
		mh, mw := maxSize()
		emitRaw(c, fmt.Sprintf("MaxSize: %d, %d\n", mh, mw))
		return 0
	case c.PrintTextOnly:
		emitRaw(c, printText(c, false))
		return 0
	case c.PrintTextSize:
		emitRaw(c, printText(c, true))
		return 0
	case c.CreateRC != "":
		if err := os.WriteFile(c.CreateRC, []byte(sampleRC), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "cdialog: %v\n", err)
			return 255
		}
		return 0
	case c.PrintVersion:
		emitRaw(c, fmt.Sprintf("Version: %s\n", Version))
	}
	if c.Kind == KindNone {
		return 0
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb") {
		fmt.Fprintln(os.Stderr, ErrNoTTY.Error()+" (TERM=dumb)")
		return 255
	}
	restore := prepareInputFD(c.InputFD)
	if restore != nil {
		defer restore()
	}
	s, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cdialog: %v\n", err)
		return 255
	}
	if err := s.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "cdialog: %v\n", err)
		return 255
	}
	var out []string
	sep := ""
	code = 0
	for w := c; w != nil; w = w.Next {
		if sep == "" {
			sep = w.SeparateWidget
		}
		res, rc := runWidget(w, s)
		code = rc
		if w.PrintSize {
			res = fmt.Sprintf("Size: %d, %d\n", w.BoxH, w.BoxW) + res
		}
		if res != "" {
			out = append(out, res)
		}
		if w.Sleep > 0 {
			time.Sleep(time.Duration(w.Sleep) * time.Second)
		}
		if rc != 0 {
			break
		}
		if w.Clear {
			s.Clear()
			s.Show()
		}
	}
	code = envCode(c, code)
	// Результат печатается до Fini: терминал ещё в raw-режиме.
	if os.Getenv("DIALOG_TTY") == "1" && c.OutputFD == 2 &&
		!term.IsTerminal(int(os.Stdout.Fd())) {
		c.OutputFD = 1
	}
	emitRaw(c, strings.Join(out, sep))
	if c.EraseOnExit {
		s.Clear()
		s.Show()
	}
	s.Fini()
	return code
}

// Execute выполняет команду в текущем процессе и возвращает результат
// без печати. Для цепочки возвращает объединённый результат.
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
	restore := prepareInputFD(c.InputFD)
	if restore != nil {
		defer restore()
	}
	s, err := tcell.NewScreen()
	if err != nil {
		return "", 255, err
	}
	if err := s.Init(); err != nil {
		return "", 255, err
	}
	out, code := executeOn(c, s)
	s.Fini()
	return out, envCode(c, code), nil
}

// executeOn выполняет виджет/цепочку на инициализированном экране.
func executeOn(c *Command, s tcell.Screen) (string, int) {
	var out []string
	sep := c.SeparateWidget
	code := 0
	for w := c; w != nil; w = w.Next {
		res, rc := runWidget(w, s)
		code = rc
		if res != "" {
			out = append(out, res)
		}
		if rc != 0 {
			break
		}
	}
	return strings.Join(out, sep), code
}

// runWidget выполняет один виджет на инициализированном экране.
func runWidget(c *Command, s tcell.Screen) (res string, code int) {
	u := &ui{s: s, colors: c.Colors, noLines: c.NoLines, cmd: c}
	u.startTrace(c)
	defer u.stopTrace()
	stop := u.armTimeout(c)
	defer stop()
	res, code = u.dispatch(c)
	if c.LastKey && u.lastKey != 0 &&
		(code == 0 || code == 2 || code == 3) {
		if res != "" {
			res += " "
		}
		res += fmt.Sprintf("%d ", u.lastKey)
	}
	if u.timeoutHit {
		c.TimeoutHit = true
	}
	return res, code
}

// dispatch выбирает реализацию виджета.
func (u *ui) dispatch(c *Command) (string, int) {
	switch c.Kind {
	case KindMenu:
		return u.menu(c)
	case KindInput, KindPassword:
		return u.input(c)
	case KindChecklist, KindRadio:
		return u.list(c)
	case KindYesNo:
		return "", u.yesno(c)
	case KindMsg:
		return "", u.msg(c)
	case KindInfo:
		return "", u.infobox(c)
	case KindGauge:
		return "", u.gauge(c)
	case KindForm, KindMixedForm, KindPasswordForm:
		return u.form(c)
	case KindTextbox:
		return "", u.textbox(c)
	case KindPause:
		return "", u.pause(c)
	case KindTailbox:
		return "", u.tailbox(c)
	case KindTailboxBG:
		return "", u.tailboxBG(c)
	case KindProgramBox, KindProgressBox:
		return "", u.streamBox(c)
	case KindPrgBox:
		return "", u.prgBox(c)
	case KindRangeBox:
		return u.rangeBox(c)
	case KindTimeBox:
		return u.timeBox(c)
	case KindCalendar:
		return u.calendar(c)
	case KindMixedGauge:
		return "", u.mixedGauge(c)
	case KindBuildList:
		return u.buildList(c)
	case KindInputMenu:
		return u.inputMenu(c)
	case KindTreeView:
		return u.treeView(c)
	case KindFSelect, KindDSelect:
		return u.fileSelect(c)
	case KindEditBox:
		return u.editBox(c)
	}
	return "", 255
}

// armTimeout запускает таймер --timeout. По истечении публикуется Esc:
// виджеты обрабатывают его как обычную отмену, код остаётся 255.
func (u *ui) armTimeout(c *Command) func() {
	if c.Timeout <= 0 {
		return func() {}
	}
	t := time.AfterFunc(time.Duration(c.Timeout)*time.Second, func() {
		u.timeoutHit = true
		_ = u.s.PostEvent(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	})
	return func() { t.Stop() }
}

// envCode применяет переопределения кодов dialog из окружения.
func envCode(c *Command, code int) int {
	if c == nil {
		return code
	}
	if c.TimeoutHit {
		if v := os.Getenv("DIALOG_TIMEOUT"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
		return 255
	}
	name := ""
	switch code {
	case 0:
		name = "DIALOG_OK"
	case 1:
		name = "DIALOG_CANCEL"
	case 2:
		if c.ItemHelp {
			if v := os.Getenv("DIALOG_ITEM_HELP"); v != "" {
				if n, err := strconv.Atoi(v); err == nil {
					return n
				}
			}
		}
		name = "DIALOG_HELP"
	case 3:
		name = "DIALOG_EXTRA"
	case 5:
		name = "DIALOG_TIMEOUT"
	case 255:
		name = "DIALOG_ESC"
	}
	if name != "" {
		if v := os.Getenv(name); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
	}
	return code
}

// emitRaw пишет результат в выходной поток без добавления перевода строки.
func emitRaw(c *Command, s string) {
	if s == "" {
		return
	}
	fd := c.OutputFD
	if fd <= 0 {
		fd = 2
	}
	f := os.NewFile(uintptr(fd), "cdialog-output")
	if f == nil {
		f = os.Stderr
	}
	_, _ = f.WriteString(s)
}

// printArgs печатает разобранные аргументы (--args).
func printArgs(c *Command) {
	fmt.Fprintf(os.Stderr, "Showing arguments at arg1\n")
	fmt.Fprintf(os.Stderr, " arg0:cdialog\n")
	for i, a := range c.RawArgs {
		fmt.Fprintf(os.Stderr, " arg%d:%s\n", i+1, a)
	}
}

// maxSize возвращает размер терминала.
func maxSize() (int, int) {
	if w, h, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 && h > 0 {
		return h, w
	}
	return 24, 80
}

// printText реализует --print-text-only/--print-text-size.
// Формат совместим с dialog: печатается перенос, затем исходный текст
// с заменами переводов строк на пробелы (для --print-text-only).
func printText(c *Command, sizeOnly bool) string {
	w := c.PrintTextW
	if w <= 0 {
		_, sw := maxSize()
		w = sw - 4
	} else if w > 4 {
		w -= 4
	}
	text := prepareText(c, c.PrintText)
	lines := wrap(text, w)
	if sizeOnly {
		maxW := 0
		for _, l := range lines {
			if dw := dispWidth(l); dw > maxW {
				maxW = dw
			}
		}
		return fmt.Sprintf("%d %d\n", len(lines), maxW+2)
	}
	flat := strings.ReplaceAll(text, "\n", " ")
	return strings.Join(lines, "\n") + "\n" + flat
}

const sampleRC = `# cdialog configuration sample
# Keys and colors are configured via DIALOGRC; this build supports the
# command-line options documented in SPEC.md.

screen_color = (CYAN,BLUE,ON)
shadow_color = (BLACK,BLACK,ON)
dialog_color = (BLACK,WHITE,OFF)
title_color = (BLUE,WHITE,ON)
border_color = (WHITE,WHITE,ON)
button_active_color = (WHITE,BLUE,ON)
button_inactive_color = (BLACK,WHITE,OFF)
`

// EOF: "cdialog.go"

// runOn выполняет виджет на уже инициализированном экране (для тестов).
func runOn(c *Command, s tcell.Screen) (string, int) {
	return runWidget(c, s)
}

// emitResult - совместимый помощник: печатает результат с переводом строки.
// Рабочий путь Run использует emitRaw без добавления перевода строки.
func emitResult(c *Command, res string) {
	if res == "" {
		return
	}
	if c != nil && c.Stdout {
		fmt.Fprintln(os.Stdout, res)
		return
	}
	fmt.Fprintln(os.Stderr, res)
}

// EOF: "cdialog.go"
