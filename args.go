// File: "args.go"
// Разбор dialog-совместимого CLI: все виджеты и все опции dialog 1.3.

package cdialog

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// Kind - виджет.
type Kind int

// Виджеты cdialog (значения сохранены для совместимости API).
const (
	KindMenu Kind = iota
	KindInput
	KindYesNo
	KindMsg
	KindChecklist
	KindRadio
	KindPassword
	KindGauge
	KindInfo
	KindForm
	KindMixedForm
	KindPasswordForm
	KindTextbox
	KindTailbox
	KindTailboxBG
	KindPause
	KindProgramBox
	KindProgressBox
	KindPrgBox
	KindRangeBox
	KindTimeBox
	KindCalendar
	KindBuildList
	KindInputMenu
	KindTreeView
	KindEditBox
	KindFSelect
	KindDSelect
	KindMixedGauge
	// KindNone - команда без виджета (--help/--version/--print-*).
	KindNone
)

// FormField - поле --form/--mixedform/--passwordform.
type FormField struct {
	Label string
	LY    int
	LX    int
	Value string
	IY    int
	IX    int
	FLen  int
	ILen  int
	Type  int // 0 text, 1 hidden, 2 readonly
}

// Item - пункт списка.
type Item struct {
	Tag   string
	Desc  string
	Help  string
	On    bool
	Depth int
	Ord   int
}

// Command - разобранная команда cdialog.
type Command struct {
	Kind                 Kind
	Title                string
	Text                 string
	Height               int
	Width                int
	MenuHeight           int
	Items                []Item
	Fields               []FormField
	FormHeight           int
	File                 string
	Cmd                  string
	Seconds              int
	Min, Max, Def        int
	Hour, Minute, Second int
	Day, Month, Year     int
	Input                interface{ Read([]byte) (int, error) }
	Init                 string
	DefaultItem          string
	DefaultNo            bool
	Stdout               bool
	Clear                bool
	Separate             bool
	Insecure             bool
	BackTitle            string
	ExtraButton          bool
	ExtraLabel           string
	Gauge                int
	OKLabel              string
	CancelLabel          string
	Help                 bool
	Version              bool

	// Цепочка --and-widget.
	Next *Command

	// Общие опции dialog.
	BeginY, BeginX     int
	BeginSet           bool
	Aspect             int
	Colors             bool
	ColorMode          int
	ColumnSep          string
	CrWrap             bool
	CursorOffLabel     bool
	DateFmt            string
	DefaultButton      string
	EraseOnExit        bool
	ExitLabel          string
	HelpButton         bool
	HelpLabel          string
	HelpStatus         bool
	HelpTags           bool
	HFile              string
	HLine              string
	Ignore             bool
	InputFD            int
	ISOWeek            bool
	ItemHelp           bool
	KeepTite           bool
	KeepWindow         bool
	LastKey            bool
	MaxInput           int
	NoCancel           bool
	NoCollapse         bool
	NoHotList          bool
	NoItems            bool
	NoKill             bool
	NoLabel            string
	NoLines            bool
	NoMouse            bool
	NoNlExpand         bool
	NoOK               bool
	NoShadow           bool
	NoTags             bool
	OutputFD           int
	OutputSeparator    string
	OutputSeparatorSet bool
	PrintMaxSize       bool
	PrintSize          bool
	PrintTextOnly      bool
	PrintTextSize      bool
	PrintText          string
	PrintTextH         int
	PrintTextW         int
	PrintVersion       bool
	Quoted             bool
	Reorder            bool
	Scrollbar          bool
	SeparateWidget     string
	SingleQuoted       bool
	SizeErr            bool
	Sleep              int
	TabCorrect         bool
	TabLen             int
	Timeout            int
	TimeFmt            string
	TraceFile          string
	Trim               bool
	VisitItems         bool
	WeekStart          string
	YesLabel           string
	CreateRC           string
	Args               bool
	RawArgs            []string

	// Состояние выполнения (не входной контракт).
	TimeoutHit bool
	BoxW, BoxH int
}

// newCommand возвращает команду со значениями dialog по умолчанию.
func newCommand() *Command {
	return &Command{
		OKLabel:        "OK",
		CancelLabel:    "Cancel",
		YesLabel:       "Yes",
		NoLabel:        "No",
		HelpLabel:      "Help",
		ExitLabel:      "Exit",
		ExtraLabel:     "Extra",
		Aspect:         9,
		InputFD:        0,
		MaxInput:       2048,
		OutputFD:       2,
		SeparateWidget: "\t",
		TabLen:         8,
	}
}

// token - токен командной строки; esc означает результат "--".
type token struct {
	s   string
	esc bool
}

// scanner разбирает argv, раскрывая --file.
type scanner struct {
	toks []token
	pos  int
}

func newScanner(args []string) *scanner {
	toks := make([]token, len(args))
	for i, a := range args {
		toks[i] = token{s: a}
	}
	return &scanner{toks: toks}
}

// next возвращает следующий токен, раскрывая --file.
func (p *scanner) next() (token, bool) {
	for p.pos < len(p.toks) {
		t := p.toks[p.pos]
		p.pos++
		if !t.esc && t.s == "--" {
			if p.pos < len(p.toks) {
				n := p.toks[p.pos]
				p.pos++
				n.esc = true
				return n, true
			}
			return token{}, false
		}
		if !t.esc && t.s == "--file" {
			if p.pos >= len(p.toks) {
				return token{}, false
			}
			name := p.toks[p.pos].s
			p.pos++
			var data []byte
			var err error
			if strings.HasPrefix(name, "&") {
				fd, e := strconv.Atoi(strings.TrimPrefix(name, "&"))
				if e != nil {
					err = e
				} else if f := os.NewFile(uintptr(fd), name); f != nil {
					data, err = io.ReadAll(f)
				} else {
					err = errors.New("bad file descriptor")
				}
			} else {
				data, err = os.ReadFile(name)
			}
			if err != nil {
				return token{s: "\x00file:" + name}, true
			}
			extra := splitFileArgs(string(data))
			ins := make([]token, len(extra))
			for i, s := range extra {
				ins[i] = token{s: s}
			}
			p.toks = append(p.toks[:p.pos],
				append(ins, p.toks[p.pos:]...)...)
			continue
		}
		return t, true
	}
	return token{}, false
}

// peek возвращает следующий токен без извлечения.
func (p *scanner) peek() (token, bool) {
	save := p.pos
	t, ok := p.next()
	p.pos = save
	return t, ok
}

// splitFileArgs разбирает файл параметров как dialog: пробелы разделяют,
// двойные кавычки и обратный слэш защищают символы.
func splitFileArgs(s string) []string {
	var out []string
	var cur strings.Builder
	inQuote, have := false, false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == '\\' && i+1 < len(s):
			i++
			cur.WriteByte(s[i])
			have = true
		case ch == '"':
			inQuote = !inQuote
			have = true
		case !inQuote && (ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'):
			if have {
				out = append(out, cur.String())
				cur.Reset()
				have = false
			}
		default:
			cur.WriteByte(ch)
			have = true
		}
	}
	if have {
		out = append(out, cur.String())
	}
	return out
}

// parseScanner разбирает все виджеты и цепочки.
type parser struct {
	sc *scanner
}

// Parse разбирает аргументы (без имени программы) в Command.
// Если виджетов несколько, возвращается первый, остальные - через Next.
func Parse(args []string) (*Command, error) {
	list, err := ParseAll(args)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.New("no widget specified")
	}
	for i := 0; i+1 < len(list); i++ {
		list[i].Next = list[i+1]
	}
	return list[0], nil
}

// ParseAll разбирает argv в список виджетов цепочки.
func ParseAll(args []string) ([]*Command, error) {
	p := &parser{sc: newScanner(args)}
	base := newCommand()
	applyDialogOpts(base)
	p.sc = newScanner(prependTokens(os.Getenv("DIALOGOPTS"), args))
	var out []*Command
	for {
		// Общие опции до виджета.
		c := base.clone()
		c.RawArgs = append([]string(nil), args...)
		widget := false
		for {
			t, ok := p.sc.next()
			if !ok {
				if len(out) == 0 && !hasMode(c) {
					return nil, errors.New("no widget specified")
				}
				if !widget && hasMode(c) {
					c.Kind = KindNone
					out = append(out, c)
				}
				return out, nil
			}
			if strings.HasPrefix(t.s, "\x00file:") && !t.esc {
				return nil, fmt.Errorf("cannot read file %q", strings.TrimPrefix(t.s, "\x00file:"))
			}
			if t.esc {
				return nil, fmt.Errorf("unexpected argument %q", t.s)
			}
			if t.s == "--and-widget" {
				if len(out) == 0 {
					return nil, errors.New("--and-widget: no previous widget")
				}
				break
			}
			if isWidgetName(t.s) {
				if err := p.parseWidget(c, t.s); err != nil {
					return nil, err
				}
				widget = true
				out = append(out, c)
				break
			}
			okOpt, err := p.applyOption(c, t.s)
			if err != nil {
				return nil, err
			}
			if okOpt {
				continue
			}
			return nil, fmt.Errorf("unknown option %q", t.s)
		}
		_ = widget
	}
}

// prependTokens добавляет токены DIALOGOPTS перед argv.
func prependTokens(env string, args []string) []string {
	if strings.TrimSpace(env) == "" {
		return args
	}
	out := splitFileArgs(env)
	return append(out, args...)
}

// applyDialogOpts применяет DIALOGOPTS к базовой команде.
func applyDialogOpts(c *Command) {
	env := strings.TrimSpace(os.Getenv("DIALOGOPTS"))
	if env == "" {
		return
	}
	p := &parser{sc: newScanner(splitFileArgs(env))}
	for {
		t, ok := p.sc.next()
		if !ok {
			return
		}
		_, _ = p.applyOption(c, t.s)
	}
}

// clone возвращает копию команды без цепочки и состояния выполнения.
func (c *Command) clone() *Command {
	n := *c
	n.Next = nil
	n.Items = append([]Item(nil), c.Items...)
	n.Fields = append([]FormField(nil), c.Fields...)
	n.TimeoutHit = false
	n.BoxW, n.BoxH = 0, 0
	return &n
}

// hasMode сообщает, что команда - специальный режим без виджета.
func hasMode(c *Command) bool {
	return c.Help || c.Version || c.PrintMaxSize || c.PrintVersion ||
		c.PrintSize || c.PrintTextOnly || c.PrintTextSize ||
		c.CreateRC != "" || c.Args
}

// value извлекает обязательное значение опции.
func (p *parser) value(opt string) (string, error) {
	t, ok := p.sc.next()
	if !ok {
		return "", fmt.Errorf("%s: missing argument", opt)
	}
	return t.s, nil
}

func (p *parser) intValue(opt string) (int, error) {
	s, err := p.value(opt)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s: bad number %q", opt, s)
	}
	return n, nil
}

// boundaryToken сообщает, что токен начинает следующую опцию/виджет.
func boundaryToken(t token) bool {
	return !t.esc && (t.s == "--and-widget" || isKnownOption(t.s) ||
		isWidgetName(t.s))
}

// rest забирает токены до границы следующей опции/виджета.
func (p *parser) rest() []token {
	var out []token
	for {
		t, ok := p.sc.peek()
		if !ok || boundaryToken(t) {
			return out
		}
		p.sc.next()
		out = append(out, t)
	}
}

func atoi(opt, s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s: bad number %q", opt, s)
	}
	return n, nil
}

// applyOption обрабатывает общую опцию; false - не опция.
func (p *parser) applyOption(c *Command, name string) (bool, error) {
	name = canonicalOption(name)
	switch name {
	case "--help", "-h":
		c.Help = true
	case "--version":
		c.Version = true
	case "--print-version":
		c.PrintVersion = true
	case "--print-maxsize":
		c.PrintMaxSize = true
	case "--print-size":
		c.PrintSize = true
	case "--print-text-only", "--print-text-size":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.PrintText = s
		c.PrintTextOnly = name == "--print-text-only"
		c.PrintTextSize = name == "--print-text-size"
		// Необязательные H W.
		for i := 0; i < 2; i++ {
			t, ok := p.sc.peek()
			if !ok || boundaryToken(t) {
				break
			}
			n, err := strconv.Atoi(t.s)
			if err != nil {
				break
			}
			p.sc.next()
			if i == 0 {
				c.PrintTextH = n
			} else {
				c.PrintTextW = n
			}
		}
	case "--create-rc":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.CreateRC = s
	case "--args":
		c.Args = true
	case "--ignore":
		c.Ignore = true
	case "--and-widget":
		return true, nil
	case "--title":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.Title = s
	case "--backtitle":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.BackTitle = s
	case "--begin":
		y, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		x, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.BeginY, c.BeginX, c.BeginSet = y, x, true
	case "--aspect":
		n, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.Aspect = n
	case "--ok-label":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.OKLabel = s
	case "--cancel-label":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.CancelLabel = s
	case "--yes-label":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.YesLabel = s
	case "--no-label":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.NoLabel = s
	case "--exit-label":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.ExitLabel = s
	case "--extra-label":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.ExtraLabel = s
		c.ExtraButton = true
	case "--extra-button":
		c.ExtraButton = true
	case "--help-label":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.HelpLabel = s
	case "--help-button":
		c.HelpButton = true
	case "--help-status":
		c.HelpStatus = true
	case "--help-tags":
		c.HelpTags = true
	case "--hfile":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.HFile = s
	case "--hline":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.HLine = s
	case "--default-item":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.DefaultItem = s
	case "--default-button":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.DefaultButton = strings.ToLower(s)
	case "--defaultno":
		c.DefaultNo = true
	case "--date-format":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.DateFmt = s
	case "--time-format":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.TimeFmt = s
	case "--week-start":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.WeekStart = s
	case "--iso-week":
		c.ISOWeek = true
	case "--max-input":
		n, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.MaxInput = n
	case "--insecure":
		c.Insecure = true
	case "--item-help":
		c.ItemHelp = true
	case "--no-items":
		c.NoItems = true
	case "--no-tags":
		c.NoTags = true
	case "--no-hot-list":
		c.NoHotList = true
	case "--visit-items":
		c.VisitItems = true
	case "--no-ok":
		c.NoOK = true
	case "--no-cancel":
		c.NoCancel = true
	case "--no-collapse":
		c.NoCollapse = true
	case "--cr-wrap":
		c.CrWrap = true
	case "--no-nl-expand":
		c.NoNlExpand = true
	case "--trim":
		c.Trim = true
	case "--tab-correct":
		c.TabCorrect = true
	case "--tab-len":
		n, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.TabLen = n
	case "--colors":
		c.Colors = true
	case "--color-mode":
		n, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.ColorMode = n
	case "--column-separator":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.ColumnSep = s
	case "--ascii-lines":
		// Рамка cdialog всегда ASCII.
	case "--no-lines":
		c.NoLines = true
	case "--scrollbar":
		c.Scrollbar = true
	case "--cursor-off-label":
		c.CursorOffLabel = true
	case "--erase-on-exit":
		c.EraseOnExit = true
	case "--keep-tite":
		c.KeepTite = true
	case "--keep-window":
		c.KeepWindow = true
	case "--no-mouse":
		c.NoMouse = true
	case "--no-kill":
		c.NoKill = true
	case "--no-shadow", "--shadow":
		c.NoShadow = name == "--no-shadow"
	case "--size-err":
		c.SizeErr = true
	case "--clear":
		c.Clear = true
	case "--sleep":
		n, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.Sleep = n
	case "--timeout":
		n, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.Timeout = n
	case "--last-key":
		c.LastKey = true
	case "--trace":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.TraceFile = s
	case "--stdout":
		c.Stdout, c.OutputFD = true, 1
	case "--stderr":
		c.Stdout, c.OutputFD = false, 2
	case "--output-fd":
		n, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.OutputFD = n
		c.Stdout = n == 1
	case "--input-fd":
		n, err := p.intValue(name)
		if err != nil {
			return true, err
		}
		c.InputFD = n
	case "--separate-output":
		c.Separate = true
	case "--output-separator":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.OutputSeparator, c.OutputSeparatorSet = s, true
	case "--separate-widget":
		s, err := p.value(name)
		if err != nil {
			return true, err
		}
		c.SeparateWidget = s
	case "--quoted":
		c.Quoted = true
	case "--single-quoted":
		c.SingleQuoted = true
	case "--reorder":
		c.Reorder = true
	case "--beep", "--beep-after", "--fb", "--fullbutton", "--fixed-font",
		"--icon", "--screen-center", "--auto-placement", "--allow-close",
		"--no-close", "--under-mouse", "--wmclass", "--keep-colors",
		"--smooth", "--no-cr-wrap", "--cancel", "--collapse",
		"--hot-list", "--items", "--kill", "--lines", "--mouse",
		"--nl-expand", "--ok", "--tags":
		// Совместимость: не влияет на результат.
	default:
		if strings.HasPrefix(name, "--") && c.Ignore {
			return true, nil
		}
		return false, nil
	}
	return true, nil
}

// canonicalOption переводит синонимы dialog/whiptail в канонические имена.
func canonicalOption(s string) string {
	switch s {
	case "--guage":
		return "--gauge"
	case "--nocancel":
		return "--no-cancel"
	case "--noitem":
		return "--no-items"
	case "--notags":
		return "--no-tags"
	case "--ok-button":
		return "--ok-label"
	case "--cancel-button":
		return "--cancel-label"
	case "--yes-button":
		return "--yes-label"
	case "--no-button":
		return "--no-label"
	case "--topleft":
		return "--begin"
	case "--scrolltext":
		return "--scrollbar"
	case "--separator":
		return "--separate-output"
	}
	return s
}

// isKnownOption сообщает, что токен - известная общая опция.
func isKnownOption(s string) bool {
	if s == "-h" {
		return true
	}
	if !strings.HasPrefix(s, "--") {
		return false
	}
	switch canonicalOption(s) {
	case "--help", "--version", "--print-version", "--print-maxsize",
		"--print-size", "--print-text-only", "--print-text-size",
		"--create-rc", "--args", "--ignore", "--and-widget", "--title",
		"--backtitle", "--begin", "--aspect", "--ok-label",
		"--cancel-label", "--yes-label", "--no-label", "--exit-label",
		"--extra-label", "--extra-button", "--help-label", "--help-button",
		"--help-status", "--help-tags", "--hfile", "--hline",
		"--default-item", "--default-button", "--defaultno",
		"--date-format", "--time-format", "--week-start", "--iso-week",
		"--max-input", "--insecure", "--item-help", "--no-items",
		"--no-tags", "--no-hot-list", "--visit-items", "--no-ok",
		"--no-cancel", "--no-collapse", "--cr-wrap", "--no-nl-expand",
		"--trim", "--tab-correct", "--tab-len", "--colors",
		"--color-mode", "--column-separator", "--ascii-lines",
		"--no-lines", "--scrollbar", "--cursor-off-label",
		"--erase-on-exit", "--keep-tite", "--keep-window", "--no-mouse",
		"--no-kill",
		"--no-shadow", "--shadow", "--size-err", "--clear", "--sleep",
		"--timeout", "--last-key", "--trace", "--stdout", "--stderr",
		"--output-fd", "--input-fd", "--separate-output",
		"--output-separator", "--separate-widget", "--quoted",
		"--single-quoted", "--reorder", "--beep", "--beep-after", "--fb",
		"--fullbutton", "--fixed-font", "--icon", "--screen-center",
		"--auto-placement", "--allow-close", "--no-close", "--under-mouse",
		"--wmclass", "--keep-colors", "--smooth", "--no-cr-wrap",
		"--cancel", "--collapse", "--hot-list", "--items", "--kill",
		"--lines", "--mouse", "--nl-expand", "--ok", "--tags":
		return true
	}
	return false
}

// isWidgetName сообщает, что токен - виджет.
func isWidgetName(s string) bool {
	switch s {
	case "--menu", "--checklist", "--radiolist", "--inputmenu",
		"--buildlist", "--treeview", "--inputbox", "--passwordbox",
		"--password", "--form", "--mixedform", "--passwordform",
		"--textbox", "--editbox", "--tailbox", "--tailboxbg",
		"--fselect", "--dselect", "--calendar", "--timebox",
		"--rangebox", "--pause", "--gauge", "--mixedgauge",
		"--programbox", "--progressbox", "--prgbox", "--yesno",
		"--msgbox", "--infobox":
		return true
	}
	return false
}

// parseWidget разбирает аргументы виджета.
func (p *parser) parseWidget(c *Command, name string) error {
	switch name {
	case "--menu":
		return p.parseListWidget(c, KindMenu)
	case "--checklist":
		return p.parseListWidget(c, KindChecklist)
	case "--radiolist":
		return p.parseListWidget(c, KindRadio)
	case "--inputmenu":
		return p.parseListWidget(c, KindInputMenu)
	case "--buildlist":
		return p.parseBuildList(c)
	case "--treeview":
		return p.parseTreeView(c)
	case "--inputbox":
		return p.parseInput(c, KindInput)
	case "--passwordbox", "--password":
		return p.parseInput(c, KindPassword)
	case "--form":
		return p.parseForm(c, 0)
	case "--mixedform":
		return p.parseForm(c, 1)
	case "--passwordform":
		return p.parseForm(c, 2)
	case "--textbox":
		return p.parseFileBox(c, KindTextbox)
	case "--editbox":
		return p.parseFileBox(c, KindEditBox)
	case "--tailbox":
		return p.parseFileBox(c, KindTailbox)
	case "--tailboxbg":
		return p.parseFileBox(c, KindTailboxBG)
	case "--fselect":
		return p.parseFileBox(c, KindFSelect)
	case "--dselect":
		return p.parseFileBox(c, KindDSelect)
	case "--calendar":
		return p.parseCalendar(c)
	case "--timebox":
		return p.parseTimeBox(c)
	case "--rangebox":
		return p.parseRangeBox(c)
	case "--pause":
		return p.parsePause(c)
	case "--gauge":
		return p.parseGauge(c)
	case "--mixedgauge":
		return p.parseMixedGauge(c)
	case "--programbox":
		return p.parseStreamBox(c, KindProgramBox)
	case "--progressbox":
		return p.parseStreamBox(c, KindProgressBox)
	case "--prgbox":
		return p.parsePrgBox(c)
	case "--yesno":
		return p.parseBasic(c, KindYesNo)
	case "--msgbox":
		return p.parseBasic(c, KindMsg)
	case "--infobox":
		return p.parseBasic(c, KindInfo)
	}
	return fmt.Errorf("unknown widget %q", name)
}

// parseBasic разбирает TEXT H W.
func (p *parser) parseBasic(c *Command, k Kind) error {
	t := p.rest()
	if len(t) < 3 {
		return fmt.Errorf("%s: need TEXT HEIGHT WIDTH", widgetName(k))
	}
	c.Kind = k
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi(widgetName(k), t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi(widgetName(k), t[2].s); err != nil {
		return err
	}
	if len(t) > 3 {
		return fmt.Errorf("%s: unexpected argument %q", widgetName(k), t[3].s)
	}
	return nil
}

// parseInput разбирает TEXT H W [INIT].
func (p *parser) parseInput(c *Command, k Kind) error {
	t := p.rest()
	if len(t) < 3 {
		return fmt.Errorf("%s: need TEXT HEIGHT WIDTH [INIT]", widgetName(k))
	}
	c.Kind = k
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi(widgetName(k), t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi(widgetName(k), t[2].s); err != nil {
		return err
	}
	if len(t) >= 4 {
		c.Init = t[3].s
	}
	if len(t) > 4 {
		return fmt.Errorf("%s: unexpected argument %q", widgetName(k), t[4].s)
	}
	return nil
}

// parseListWidget разбирает меню/чеклист/радио/inputmenu.
func (p *parser) parseListWidget(c *Command, k Kind) error {
	t := p.rest()
	if len(t) < 4 {
		return fmt.Errorf("%s: need TEXT HEIGHT WIDTH LIST_HEIGHT ITEMS", widgetName(k))
	}
	c.Kind = k
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi(widgetName(k), t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi(widgetName(k), t[2].s); err != nil {
		return err
	}
	if c.MenuHeight, err = atoi(widgetName(k), t[3].s); err != nil {
		return err
	}
	rest := t[4:]
	noItems := c.NoItems && !c.NoTags
	step := 2
	if k == KindMenu || k == KindInputMenu {
		if noItems {
			step = 1
		}
	} else {
		step = 3
		if noItems {
			step = 2
		}
	}
	if c.ItemHelp {
		step++
	}
	if len(rest)%step != 0 {
		return fmt.Errorf("%s: items must be groups of %d values", widgetName(k), step)
	}
	for j := 0; j < len(rest); j += step {
		it := Item{Ord: j / step}
		pos := j
		it.Tag = rest[pos].s
		pos++
		if !noItems {
			if k == KindMenu || k == KindInputMenu {
				it.Desc = rest[pos].s
			} else {
				it.Desc = rest[pos].s
			}
			pos++
		}
		if k != KindMenu && k != KindInputMenu {
			on, err := parseOn(rest[pos].s)
			if err != nil {
				return fmt.Errorf("%s: %w", widgetName(k), err)
			}
			it.On = on
			pos++
		}
		if c.ItemHelp {
			it.Help = rest[pos].s
		}
		c.Items = append(c.Items, it)
	}
	return nil
}

// parseOn разбирает состояние пункта списка.
func parseOn(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "on", "1", "yes", "true":
		return true, nil
	case "off", "0", "no", "false":
		return false, nil
	}
	return false, fmt.Errorf("bad item status %q (on|off)", s)
}

// parseBuildList разбирает TEXT H W LH TAG ITEM STATUS [...].
func (p *parser) parseBuildList(c *Command) error {
	t := p.rest()
	if len(t) < 4 {
		return errors.New("--buildlist: need TEXT H W LH TAG ITEM STATUS ...")
	}
	c.Kind = KindBuildList
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi("--buildlist", t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi("--buildlist", t[2].s); err != nil {
		return err
	}
	if c.MenuHeight, err = atoi("--buildlist", t[3].s); err != nil {
		return err
	}
	rest := t[4:]
	if len(rest)%3 != 0 {
		return errors.New("--buildlist: groups of TAG ITEM STATUS")
	}
	for j := 0; j < len(rest); j += 3 {
		on, err := parseOn(rest[j+2].s)
		if err != nil {
			return fmt.Errorf("--buildlist: %w", err)
		}
		c.Items = append(c.Items, Item{Tag: rest[j].s, Desc: rest[j+1].s, On: on, Ord: j / 3})
	}
	return nil
}

// parseTreeView разбирает TEXT H W LH TAG ITEM STATUS DEPTH [...].
func (p *parser) parseTreeView(c *Command) error {
	t := p.rest()
	if len(t) < 4 {
		return errors.New("--treeview: need TEXT H W LH TAG ITEM STATUS DEPTH ...")
	}
	c.Kind = KindTreeView
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi("--treeview", t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi("--treeview", t[2].s); err != nil {
		return err
	}
	if c.MenuHeight, err = atoi("--treeview", t[3].s); err != nil {
		return err
	}
	rest := t[4:]
	if len(rest)%4 != 0 {
		return errors.New("--treeview: groups of TAG ITEM STATUS DEPTH")
	}
	for j := 0; j < len(rest); j += 4 {
		on, err := parseOn(rest[j+2].s)
		if err != nil {
			return fmt.Errorf("--treeview: %w", err)
		}
		d, err := atoi("--treeview", rest[j+3].s)
		if err != nil {
			return err
		}
		c.Items = append(c.Items, Item{Tag: rest[j].s, Desc: rest[j+1].s, On: on, Depth: d, Ord: j / 4})
	}
	return nil
}

// parseFileBox разбирает FILE H W.
func (p *parser) parseFileBox(c *Command, k Kind) error {
	t := p.rest()
	if len(t) < 3 {
		return fmt.Errorf("%s: need FILE HEIGHT WIDTH", widgetName(k))
	}
	c.Kind = k
	c.File = t[0].s
	var err error
	if c.Height, err = atoi(widgetName(k), t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi(widgetName(k), t[2].s); err != nil {
		return err
	}
	if len(t) > 3 {
		return fmt.Errorf("%s: unexpected argument %q", widgetName(k), t[3].s)
	}
	return nil
}

// parseStreamBox разбирает [TEXT] H W.
func (p *parser) parseStreamBox(c *Command, k Kind) error {
	t := p.rest()
	if len(t) < 2 {
		return fmt.Errorf("%s: need [TEXT] HEIGHT WIDTH", widgetName(k))
	}
	c.Kind = k
	var hw []token
	if len(t) >= 3 {
		c.Text = t[0].s
		hw = t[1:3]
		if len(t) > 3 {
			return fmt.Errorf("%s: unexpected argument %q", widgetName(k), t[3].s)
		}
	} else {
		hw = t[0:2]
	}
	var err error
	if c.Height, err = atoi(widgetName(k), hw[0].s); err != nil {
		return err
	}
	if c.Width, err = atoi(widgetName(k), hw[1].s); err != nil {
		return err
	}
	return nil
}

// parsePrgBox разбирает [TEXT] COMMAND H W.
func (p *parser) parsePrgBox(c *Command) error {
	t := p.rest()
	if len(t) < 3 {
		return errors.New("--prgbox: need [TEXT] COMMAND HEIGHT WIDTH")
	}
	c.Kind = KindPrgBox
	var hw []token
	if len(t) >= 4 {
		c.Text, c.Cmd = t[0].s, t[1].s
		hw = t[2:4]
		if len(t) > 4 {
			return fmt.Errorf("--prgbox: unexpected argument %q", t[4].s)
		}
	} else {
		c.Cmd = t[0].s
		hw = t[1:3]
	}
	var err error
	if c.Height, err = atoi("--prgbox", hw[0].s); err != nil {
		return err
	}
	if c.Width, err = atoi("--prgbox", hw[1].s); err != nil {
		return err
	}
	return nil
}

// parseForm разбирает TEXT H W FORM_H [LABEL LY LX ITEM IY IX FLEN ILEN [ITYPE]]...
func (p *parser) parseForm(c *Command, mode int) error {
	t := p.rest()
	if len(t) < 4 {
		return fmt.Errorf("%s: need TEXT HEIGHT WIDTH FORM_HEIGHT", widgetName(KindForm))
	}
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi("--form", t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi("--form", t[2].s); err != nil {
		return err
	}
	if c.FormHeight, err = atoi("--form", t[3].s); err != nil {
		return err
	}
	switch mode {
	case 0:
		c.Kind = KindForm
	case 1:
		c.Kind = KindMixedForm
	default:
		c.Kind = KindPasswordForm
	}
	rest := t[4:]
	step := 8
	if mode == 1 {
		step = 9
	}
	if len(rest)%step != 0 {
		return fmt.Errorf("--form: fields must be groups of %d values", step)
	}
	for j := 0; j < len(rest); j += step {
		f := FormField{Label: rest[j].s, Value: rest[j+3].s}
		nums := []struct {
			dst *int
			val string
		}{
			{&f.LY, rest[j+1].s}, {&f.LX, rest[j+2].s},
			{&f.IY, rest[j+4].s}, {&f.IX, rest[j+5].s},
			{&f.FLen, rest[j+6].s}, {&f.ILen, rest[j+7].s},
		}
		for _, n := range nums {
			v, err := atoi("--form", n.val)
			if err != nil {
				return err
			}
			*n.dst = v
		}
		if f.ILen == 0 {
			f.ILen = f.FLen
		}
		switch mode {
		case 2:
			f.Type = 1
		case 1:
			v, err := atoi("--mixedform", rest[j+8].s)
			if err != nil {
				return err
			}
			f.Type = v
		}
		c.Fields = append(c.Fields, f)
	}
	return nil
}

// parseCalendar разбирает TEXT H W [DAY [MONTH [YEAR]]].
func (p *parser) parseCalendar(c *Command) error {
	t := p.rest()
	if len(t) < 3 {
		return errors.New("--calendar: need TEXT HEIGHT WIDTH")
	}
	c.Kind = KindCalendar
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi("--calendar", t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi("--calendar", t[2].s); err != nil {
		return err
	}
	for i, dst := range []*int{&c.Day, &c.Month, &c.Year} {
		if 3+i >= len(t) {
			break
		}
		n, err := atoi("--calendar", t[3+i].s)
		if err != nil {
			return err
		}
		*dst = n
	}
	return nil
}

// parseTimeBox разбирает TEXT H W [HOUR [MINUTE [SECOND]]].
func (p *parser) parseTimeBox(c *Command) error {
	t := p.rest()
	if len(t) < 3 {
		return errors.New("--timebox: need TEXT HEIGHT WIDTH")
	}
	c.Kind = KindTimeBox
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi("--timebox", t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi("--timebox", t[2].s); err != nil {
		return err
	}
	for i, dst := range []*int{&c.Hour, &c.Minute, &c.Second} {
		if 3+i >= len(t) {
			break
		}
		n, err := atoi("--timebox", t[3+i].s)
		if err != nil {
			return err
		}
		*dst = n
	}
	return nil
}

// parseRangeBox разбирает TEXT H W MIN MAX DEFAULT.
func (p *parser) parseRangeBox(c *Command) error {
	t := p.rest()
	if len(t) < 6 {
		return errors.New("--rangebox: need TEXT H W MIN MAX DEFAULT")
	}
	c.Kind = KindRangeBox
	c.Text = t[0].s
	nums := []*int{&c.Height, &c.Width, &c.Min, &c.Max, &c.Def}
	for i, dst := range nums {
		n, err := atoi("--rangebox", t[1+i].s)
		if err != nil {
			return err
		}
		*dst = n
	}
	if len(t) > 6 {
		return fmt.Errorf("--rangebox: unexpected argument %q", t[6].s)
	}
	return nil
}

// parsePause разбирает TEXT H W SECONDS.
func (p *parser) parsePause(c *Command) error {
	t := p.rest()
	if len(t) < 4 {
		return errors.New("--pause: need TEXT HEIGHT WIDTH SECONDS")
	}
	c.Kind = KindPause
	c.Text = t[0].s
	for i, dst := range []*int{&c.Height, &c.Width, &c.Seconds} {
		n, err := atoi("--pause", t[1+i].s)
		if err != nil {
			return err
		}
		*dst = n
	}
	return nil
}

// parseGauge разбирает TEXT H W [PERCENT].
func (p *parser) parseGauge(c *Command) error {
	t := p.rest()
	if len(t) < 3 {
		return errors.New("--gauge: need TEXT HEIGHT WIDTH [PERCENT]")
	}
	c.Kind = KindGauge
	c.Text = t[0].s
	var err error
	if c.Height, err = atoi("--gauge", t[1].s); err != nil {
		return err
	}
	if c.Width, err = atoi("--gauge", t[2].s); err != nil {
		return err
	}
	if len(t) >= 4 {
		n, err := atoi("--gauge", t[3].s)
		if err != nil {
			return err
		}
		c.Gauge = clampPercent(n)
	}
	return nil
}

// parseMixedGauge разбирает TEXT H W PERCENT [TAG ITEM]...
func (p *parser) parseMixedGauge(c *Command) error {
	t := p.rest()
	if len(t) < 4 {
		return errors.New("--mixedgauge: need TEXT H W PERCENT [TAG ITEM]...")
	}
	c.Kind = KindMixedGauge
	c.Text = t[0].s
	for i, dst := range []*int{&c.Height, &c.Width, &c.Gauge} {
		n, err := atoi("--mixedgauge", t[1+i].s)
		if err != nil {
			return err
		}
		*dst = n
	}
	rest := t[4:]
	for j := 0; j+1 < len(rest); j += 2 {
		c.Items = append(c.Items, Item{Tag: rest[j].s, Desc: rest[j+1].s, Ord: j / 2})
	}
	return nil
}

// widgetName возвращает CLI-имя виджета.
func widgetName(k Kind) string {
	switch k {
	case KindMenu:
		return "--menu"
	case KindInput:
		return "--inputbox"
	case KindYesNo:
		return "--yesno"
	case KindMsg:
		return "--msgbox"
	case KindChecklist:
		return "--checklist"
	case KindRadio:
		return "--radiolist"
	case KindPassword:
		return "--passwordbox"
	case KindGauge:
		return "--gauge"
	case KindInfo:
		return "--infobox"
	case KindForm:
		return "--form"
	case KindMixedForm:
		return "--mixedform"
	case KindPasswordForm:
		return "--passwordform"
	case KindTextbox:
		return "--textbox"
	case KindTailbox:
		return "--tailbox"
	case KindTailboxBG:
		return "--tailboxbg"
	case KindPause:
		return "--pause"
	case KindProgramBox:
		return "--programbox"
	case KindProgressBox:
		return "--progressbox"
	case KindPrgBox:
		return "--prgbox"
	case KindRangeBox:
		return "--rangebox"
	case KindTimeBox:
		return "--timebox"
	case KindCalendar:
		return "--calendar"
	case KindBuildList:
		return "--buildlist"
	case KindInputMenu:
		return "--inputmenu"
	case KindTreeView:
		return "--treeview"
	case KindEditBox:
		return "--editbox"
	case KindFSelect:
		return "--fselect"
	case KindDSelect:
		return "--dselect"
	case KindMixedGauge:
		return "--mixedgauge"
	}
	return "--widget"
}

// clampPercent ограничивает значение шкалы диапазоном 0..100.
func clampPercent(n int) int {
	if n < 0 {
		return 0
	}
	if n > 100 {
		return 100
	}
	return n
}

// EOF: "args.go"
