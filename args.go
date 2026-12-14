// File: "args.go"
// Разбор dialog-совместимого CLI для cdialog (подмножество).

package cdialog

import (
	"fmt"
	"strconv"
	"strings"
)

// Kind - виджет.
type Kind int

// Виджеты cdialog.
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

// Item - пункт списка (tag - возвращаемое значение, desc - отображение,
// On - отмеченный пункт для --checklist/--radiolist).
type Item struct {
	Tag   string
	Desc  string
	On    bool
	Depth int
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
}

// Parse разбирает аргументы (без имени программы) в Command.
func Parse(args []string) (*Command, error) {
	c := &Command{OKLabel: "OK", CancelLabel: "Cancel", ExtraLabel: "Back"}
	i := 0
	nextVal := func(opt string) (string, error) {
		if i+1 >= len(args) {
			return "", fmt.Errorf("%s: missing argument", opt)
		}
		i++
		return args[i], nil
	}
	atoi := func(opt, v string) (int, error) {
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("%s: bad number %q", opt, v)
		}
		return n, nil
	}

	for ; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--title":
			v, err := nextVal(a)
			if err != nil {
				return nil, err
			}
			c.Title = v
		case "--backtitle":
			v, err := nextVal(a)
			if err != nil {
				return nil, err
			}
			c.BackTitle = v
		case "--ok-label", "--cancel-label", "--extra-label":
			v, err := nextVal(a)
			if err != nil {
				return nil, err
			}
			switch a {
			case "--ok-label":
				c.OKLabel = v
			case "--cancel-label":
				c.CancelLabel = v
			default:
				c.ExtraLabel = v
				c.ExtraButton = true
			}
		case "--extra-button":
			c.ExtraButton = true
		case "--default-item":
			v, err := nextVal(a)
			if err != nil {
				return nil, err
			}
			c.DefaultItem = v
		case "--stdout":
			c.Stdout = true
		case "--defaultno":
			c.DefaultNo = true
		case "--separate-output":
			c.Separate = true
		case "--insecure":
			c.Insecure = true
		case "--clear", "--no-shadow", "--no-cancel",
			"--nocancel", "--no-collapse", "--keep-tite", "--keepwindow",
			"--cr-wrap", "--scrollbar":
			if a == "--clear" {
				c.Clear = true
			}
		case "--help", "-h":
			c.Help = true
		case "--version":
			c.Version = true
		case "--menu":
			return parseMenu(c, args, i, atoi)
		case "--inputbox":
			return parse3(c, args, i, KindInput, atoi)
		case "--yesno":
			return parse3(c, args, i, KindYesNo, atoi)
		case "--msgbox":
			return parse3(c, args, i, KindMsg, atoi)
		case "--password", "--passwordbox":
			return parse3(c, args, i, KindPassword, atoi)
		case "--infobox":
			return parse3(c, args, i, KindInfo, atoi)
		case "--checklist":
			return parseList(c, args, i, KindChecklist, atoi)
		case "--radiolist":
			return parseList(c, args, i, KindRadio, atoi)
		case "--gauge":
			return parseGauge(c, args, i, atoi)
		case "--textbox":
			return parseFileBox(c, args, i, atoi, KindTextbox)
		case "--tailbox":
			return parseFileBox(c, args, i, atoi, KindTailbox)
		case "--tailboxbg":
			return parseFileBox(c, args, i, atoi, KindTailboxBG)
		case "--pause":
			return parsePause(c, args, i, atoi)
		case "--programbox":
			return parse3(c, args, i, KindProgramBox, atoi)
		case "--progressbox":
			return parse3(c, args, i, KindProgressBox, atoi)
		case "--prgbox":
			return parsePrgBox(c, args, i, atoi)
		case "--rangebox":
			return parseRangeBox(c, args, i, atoi)
		case "--timebox":
			return parseTimeBox(c, args, i, atoi)
		case "--calendar":
			return parseCalendar(c, args, i, atoi)
		case "--mixedgauge":
			return parseMixedGauge(c, args, i, atoi)
		case "--buildlist":
			return parseBuildList(c, args, i, atoi)
		case "--inputmenu":
			_, err := parseMenu(c, args, i, atoi)
			if err == nil {
				c.Kind = KindInputMenu
			}
			return c, err
		case "--treeview":
			return parseTreeView(c, args, i, atoi)
		case "--editbox":
			return parseFileBox(c, args, i, atoi, KindEditBox)
		case "--fselect":
			return parseFileBox(c, args, i, atoi, KindFSelect)
		case "--dselect":
			return parseFileBox(c, args, i, atoi, KindDSelect)
		case "--form":
			return parseForm(c, args, i, atoi, 0)
		case "--mixedform":
			return parseForm(c, args, i, atoi, 1)
		case "--passwordform":
			return parseForm(c, args, i, atoi, 2)
		default:
			if strings.HasPrefix(a, "--") {
				// Неизвестный флаг: пропускаем без значения (толерантно).
				continue
			}
			return nil, fmt.Errorf("unexpected argument %q", a)
		}
	}
	if c.Help || c.Version {
		return c, nil
	}
	return nil, fmt.Errorf("no widget specified (use --menu/--inputbox/--yesno/--msgbox/--checklist/--radiolist/--passwordbox/--infobox/--gauge)")
}

// parse3 разбирает виджеты с форматом: TEXT HEIGHT WIDTH [INIT].
func parse3(c *Command, args []string, i int, k Kind,
	atoi func(string, string) (int, error)) (*Command, error) {

	c.Kind = k
	pos := args[i+1:]
	if len(pos) < 3 {
		return nil, fmt.Errorf("%s: need TEXT HEIGHT WIDTH", args[i])
	}
	c.Text = pos[0]
	h, err := atoi(args[i], pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi(args[i], pos[2])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width = h, w
	if (k == KindInput || k == KindPassword) && len(pos) >= 4 {
		c.Init = pos[3]
	}
	return c, nil
}

// parseMenu разбирает --menu TEXT H W MENU_H TAG DESC [TAG DESC ...].
func parseMenu(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {

	c.Kind = KindMenu
	pos := args[i+1:]
	if len(pos) < 5 {
		return nil, fmt.Errorf("--menu: need TEXT HEIGHT WIDTH MENU_HEIGHT TAG DESC ...")
	}
	c.Text = pos[0]
	h, err := atoi("--menu", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--menu", pos[2])
	if err != nil {
		return nil, err
	}
	mh, err := atoi("--menu", pos[3])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.MenuHeight = h, w, mh
	rest := pos[4:]
	if len(rest) == 0 || len(rest)%2 != 0 {
		return nil, fmt.Errorf("--menu: items must be TAG DESC pairs")
	}
	for j := 0; j < len(rest); j += 2 {
		c.Items = append(c.Items, Item{Tag: rest[j], Desc: rest[j+1]})
	}
	return c, nil
}

// parseList разбирает --checklist/--radiolist:
// TEXT H W MENU_H TAG DESC STATUS [TAG DESC STATUS ...].
func parseList(c *Command, args []string, i int, k Kind,
	atoi func(string, string) (int, error)) (*Command, error) {

	c.Kind = k
	pos := args[i+1:]
	if len(pos) < 7 {
		return nil, fmt.Errorf("%s: need TEXT HEIGHT WIDTH MENU_HEIGHT TAG DESC STATUS ...", args[i])
	}
	c.Text = pos[0]
	h, err := atoi(args[i], pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi(args[i], pos[2])
	if err != nil {
		return nil, err
	}
	mh, err := atoi(args[i], pos[3])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.MenuHeight = h, w, mh
	rest := pos[4:]
	if len(rest)%3 != 0 {
		return nil, fmt.Errorf("%s: items must be TAG DESC STATUS triples", args[i])
	}
	for j := 0; j < len(rest); j += 3 {
		on, err := parseOn(rest[j+2])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", args[i], err)
		}
		c.Items = append(c.Items, Item{Tag: rest[j], Desc: rest[j+1], On: on})
	}
	return c, nil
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

// parseBuildList разбирает TEXT H W LH TAG ITEM STATUS [...]
func parseBuildList(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {
	pos := args[i+1:]
	if len(pos) < 4 {
		return nil, fmt.Errorf("--buildlist: need TEXT H W LH TAG ITEM STATUS ...")
	}
	c.Kind = KindBuildList
	c.Text = pos[0]
	h, err := atoi("--buildlist", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--buildlist", pos[2])
	if err != nil {
		return nil, err
	}
	lh, err := atoi("--buildlist", pos[3])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.MenuHeight = h, w, lh
	rest := pos[4:]
	if len(rest)%3 != 0 {
		return nil, fmt.Errorf("--buildlist: groups of TAG ITEM STATUS")
	}
	for j := 0; j < len(rest); j += 3 {
		on, err := parseOn(rest[j+2])
		if err != nil {
			return nil, fmt.Errorf("--buildlist: %w", err)
		}
		c.Items = append(c.Items, Item{Tag: rest[j], Desc: rest[j+1], On: on})
	}
	return c, nil
}

// parseTreeView разбирает TEXT H W LH TAG ITEM STATUS DEPTH [...]
func parseTreeView(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {
	pos := args[i+1:]
	if len(pos) < 4 {
		return nil, fmt.Errorf("--treeview: need TEXT H W LH TAG ITEM STATUS DEPTH ...")
	}
	c.Kind = KindTreeView
	c.Text = pos[0]
	h, err := atoi("--treeview", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--treeview", pos[2])
	if err != nil {
		return nil, err
	}
	lh, err := atoi("--treeview", pos[3])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.MenuHeight = h, w, lh
	rest := pos[4:]
	if len(rest)%4 != 0 {
		return nil, fmt.Errorf("--treeview: groups of TAG ITEM STATUS DEPTH")
	}
	for j := 0; j < len(rest); j += 4 {
		st, err := atoi("--treeview", rest[j+2])
		if err != nil {
			return nil, err
		}
		d, err := atoi("--treeview", rest[j+3])
		if err != nil {
			return nil, err
		}
		c.Items = append(c.Items, Item{Tag: rest[j], Desc: rest[j+1], On: st != 0, Depth: d})
	}
	return c, nil
}

// parsePrgBox разбирает --prgbox TEXT CMD HEIGHT WIDTH.
func parsePrgBox(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {
	pos := args[i+1:]
	if len(pos) < 4 {
		return nil, fmt.Errorf("--prgbox: need TEXT COMMAND HEIGHT WIDTH")
	}
	c.Kind = KindPrgBox
	c.Text, c.Cmd = pos[0], pos[1]
	h, err := atoi("--prgbox", pos[2])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--prgbox", pos[3])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width = h, w
	return c, nil
}

func parseRangeBox(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {
	pos := args[i+1:]
	if len(pos) < 6 {
		return nil, fmt.Errorf("--rangebox: need TEXT H W MIN MAX DEFAULT")
	}
	c.Kind = KindRangeBox
	c.Text = pos[0]
	h, err := atoi("--rangebox", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--rangebox", pos[2])
	if err != nil {
		return nil, err
	}
	mn, err := atoi("--rangebox", pos[3])
	if err != nil {
		return nil, err
	}
	mx, err := atoi("--rangebox", pos[4])
	if err != nil {
		return nil, err
	}
	df, err := atoi("--rangebox", pos[5])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.Min, c.Max, c.Def = h, w, mn, mx, df
	return c, nil
}

func parseTimeBox(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {
	pos := args[i+1:]
	if len(pos) < 6 {
		return nil, fmt.Errorf("--timebox: need TEXT H W HH MM SS")
	}
	c.Kind = KindTimeBox
	c.Text = pos[0]
	h, err := atoi("--timebox", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--timebox", pos[2])
	if err != nil {
		return nil, err
	}
	hh, err := atoi("--timebox", pos[3])
	if err != nil {
		return nil, err
	}
	mm, err := atoi("--timebox", pos[4])
	if err != nil {
		return nil, err
	}
	ss, err := atoi("--timebox", pos[5])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.Hour, c.Minute, c.Second = h, w, hh, mm, ss
	return c, nil
}

func parseCalendar(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {
	pos := args[i+1:]
	if len(pos) < 5 {
		return nil, fmt.Errorf("--calendar: need TEXT H W DAY MONTH YEAR")
	}
	c.Kind = KindCalendar
	c.Text = pos[0]
	h, err := atoi("--calendar", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--calendar", pos[2])
	if err != nil {
		return nil, err
	}
	d, err := atoi("--calendar", pos[3])
	if err != nil {
		return nil, err
	}
	m, err := atoi("--calendar", pos[4])
	if err != nil {
		return nil, err
	}
	y, err := atoi("--calendar", pos[5])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.Day, c.Month, c.Year = h, w, d, m, y
	return c, nil
}

func parseMixedGauge(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {
	pos := args[i+1:]
	if len(pos) < 4 {
		return nil, fmt.Errorf("--mixedgauge: need TEXT H W PERCENT")
	}
	c.Kind = KindMixedGauge
	c.Text = pos[0]
	h, err := atoi("--mixedgauge", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--mixedgauge", pos[2])
	if err != nil {
		return nil, err
	}
	p, err := atoi("--mixedgauge", pos[3])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.Gauge = h, w, p
	rest := pos[4:]
	for j := 0; j+1 < len(rest); j += 2 {
		c.Items = append(c.Items, Item{Tag: rest[j], Desc: rest[j+1]})
	}
	return c, nil
}

// parseFileBox разбирает --textbox/--tailbox/--tailboxbg FILE H W.
func parseFileBox(c *Command, args []string, i int,
	atoi func(string, string) (int, error), k Kind) (*Command, error) {

	pos := args[i+1:]
	if len(pos) < 3 {
		return nil, fmt.Errorf("%s: need FILE HEIGHT WIDTH", args[i])
	}
	c.Kind = k
	c.File = pos[0]
	h, err := atoi(args[i], pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi(args[i], pos[2])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width = h, w
	return c, nil
}

// parsePause разбирает --pause TEXT H W SECONDS.
func parsePause(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {

	c.Kind = KindPause
	pos := args[i+1:]
	if len(pos) < 4 {
		return nil, fmt.Errorf("--pause: need TEXT HEIGHT WIDTH SECONDS")
	}
	c.Text = pos[0]
	h, err := atoi("--pause", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--pause", pos[2])
	if err != nil {
		return nil, err
	}
	sec, err := atoi("--pause", pos[3])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.Seconds = h, w, sec
	return c, nil
}

// parseForm разбирает --form/--mixedform/--passwordform:
// TEXT H W FORM_H [LABEL LY LX ITEM IY IX FLEN ILEN [ITYPE]]...
// mixed: itype у каждого поля; password: все поля скрытые (type=1).
func parseForm(c *Command, args []string, i int,
	atoi func(string, string) (int, error), mode int) (*Command, error) {

	pos := args[i+1:]
	if len(pos) < 4 {
		return nil, fmt.Errorf("%s: need TEXT HEIGHT WIDTH FORM_HEIGHT", args[i])
	}
	c.Text = pos[0]
	h, err := atoi(args[i], pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi(args[i], pos[2])
	if err != nil {
		return nil, err
	}
	fh, err := atoi(args[i], pos[3])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width, c.FormHeight = h, w, fh
	switch mode {
	case 0:
		c.Kind = KindForm
	case 1:
		c.Kind = KindMixedForm
	default:
		c.Kind = KindPasswordForm
	}
	rest := pos[4:]
	step := 8
	if mode == 1 {
		step = 9
	}
	if len(rest) == 0 || len(rest)%step != 0 {
		return nil, fmt.Errorf("%s: fields must be groups of %d values", args[i], step)
	}
	for j := 0; j < len(rest); j += step {
		f := FormField{Label: rest[j]}
		nums := []*int{&f.LY, &f.LX, &f.IY, &f.IX, &f.FLen, &f.ILen}
		vals := []string{rest[j+1], rest[j+2], rest[j+4], rest[j+5], rest[j+6], rest[j+7]}
		for k := range nums {
			n, err := atoi(args[i], vals[k])
			if err != nil {
				return nil, err
			}
			*nums[k] = n
		}
		f.Value = rest[j+3]
		f.Type = 0
		if mode == 2 {
			f.Type = 1
		} else if mode == 1 {
			n, err := atoi(args[i], rest[j+8])
			if err != nil {
				return nil, err
			}
			f.Type = n
		}
		c.Fields = append(c.Fields, f)
	}
	return c, nil
}

// parseGauge разбирает --gauge TEXT H W [PERCENT].
func parseGauge(c *Command, args []string, i int,
	atoi func(string, string) (int, error)) (*Command, error) {

	c.Kind = KindGauge
	pos := args[i+1:]
	if len(pos) < 3 {
		return nil, fmt.Errorf("--gauge: need TEXT HEIGHT WIDTH [PERCENT]")
	}
	c.Text = pos[0]
	h, err := atoi("--gauge", pos[1])
	if err != nil {
		return nil, err
	}
	w, err := atoi("--gauge", pos[2])
	if err != nil {
		return nil, err
	}
	c.Height, c.Width = h, w
	if len(pos) >= 4 {
		n, err := atoi("--gauge", pos[3])
		if err != nil {
			return nil, err
		}
		c.Gauge = clampPercent(n)
	}
	return c, nil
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
