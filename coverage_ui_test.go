// File: "coverage_ui_test.go"
// Покрытие клавиатурных веток всех виджетов.

package cdialog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func runCode(t *testing.T, want int, args []string, keys ...func(tcell.SimulationScreen)) {
	t.Helper()
	c, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse(%v): %v", args, err)
	}
	_, code := runSim(t, c, keys...)
	if code != want {
		t.Fatalf("%v: code=%d, want %d", args, code, want)
	}
}

func Test_Cover_MenuKeys(t *testing.T) {
	base := []string{"--menu", "m", "0", "0", "0", "a", "one", "b", "two", "c", "three"}
	seqs := [][]func(tcell.SimulationScreen){
		{key(tcell.KeyUp), key(tcell.KeyDown), key(tcell.KeyHome), key(tcell.KeyEnd), key(tcell.KeyEnter)},
		{key(tcell.KeyPgUp), key(tcell.KeyPgDn), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyEnter)},
		{runeKey('b'), key(tcell.KeyEnter)},
		{runeKey('2'), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	}
	for _, s := range seqs {
		if len(s) == 0 || (s[len(s)-1] != nil) {
			// просто выполняем
		}
		c, _ := Parse(base)
		_, code := runSim(t, c, s...)
		if code != 0 && code != 130 && code != 255 {
			t.Fatalf("menu code=%d", code)
		}
	}
	for _, extra := range [][]string{
		{"--item-help"}, {"--no-items"}, {"--no-tags"}, {"--no-items", "--no-tags"},
		{"--help-button", "--help-status"},
		{"--help-tags", "--help-button", "--item-help"},
		{"--extra-button", "--default-button", "extra"},
		{"--defaultno"}, {"--no-cancel"}, {"--no-ok"}, {"--visit-items"},
		{"--quoted"}, {"--single-quoted"}, {"--quoted", "--single-quoted"},
	} {
		args := append(append([]string{}, extra...), base...)
		if strings.Contains(strings.Join(extra, " "), "--item-help") {
			args = append(append([]string{}, extra...),
				"--menu", "m", "0", "0", "0", "a", "one", "help")
		}
		runCodeAllow(t, args, []func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	}
	runCode(t, 2, []string{"--help-button", "--default-button", "help",
		"--menu", "m", "0", "0", "0", "a", "one"}, key(tcell.KeyEnter))
}

func Test_Cover_ListKeys(t *testing.T) {
	for _, kind := range []string{"--checklist", "--radiolist"} {
		base := []string{kind, "l", "0", "0", "0",
			"a", "one", "on", "b", "two", "off"}
		seqs := [][]func(tcell.SimulationScreen){
			{key(tcell.KeyDown), runeKey(' '), key(tcell.KeyEnter)},
			{key(tcell.KeyUp), key(tcell.KeyHome), key(tcell.KeyEnd), key(tcell.KeyEnter)},
			{key(tcell.KeyTab), key(tcell.KeyBacktab), key(tcell.KeyEnter)},
			{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyEnter)},
			{runeKey('b'), runeKey(' '), key(tcell.KeyEnter)},
			{key(tcell.KeyEscape)},
			{key(tcell.KeyCtrlC)},
		}
		for _, s := range seqs {
			c, _ := Parse(base)
			_, code := runSim(t, c, s...)
			if code != 0 && code != 1 && code != 130 && code != 255 {
				t.Fatalf("%s code=%d", kind, code)
			}
		}
	}
	runCode(t, 0, []string{"--no-items", "--checklist", "l", "0", "0", "0",
		"a", "on", "b", "off"}, key(tcell.KeyEnter))
	for _, extra := range [][]string{
		{"--no-tags"}, {"--item-help"}, {"--help-button"},
		{"--help-status"}, {"--help-tags"}, {"--no-cancel"}, {"--no-ok"},
		{"--defaultno"}, {"--visit-items"}, {"--separate-output"},
		{"--output-separator", ","}, {"--quoted"}, {"--single-quoted"},
	} {
		args := append(append([]string{}, extra...), "--checklist", "l",
			"0", "0", "0", "a", "one", "on", "b", "two", "off")
		if strings.Contains(strings.Join(extra, " "), "--item-help") {
			args = append(append([]string{}, extra...), "--checklist", "l",
				"0", "0", "0", "a", "one", "on", "help")
		}
		runCodeAllow(t, args, []func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	}
	runCode(t, 1, []string{"--defaultno", "--radiolist", "l", "0", "0", "0", "a", "one", "on"}, key(tcell.KeyEnter))
}

func Test_Cover_InputKeys(t *testing.T) {
	base := []string{"--inputbox", "i", "0", "0", "abc"}
	seqs := [][]func(tcell.SimulationScreen){
		{runeKey('x'), key(tcell.KeyLeft), runeKey('y'), key(tcell.KeyRight),
			key(tcell.KeyHome), key(tcell.KeyEnd), key(tcell.KeyEnter)},
		{key(tcell.KeyBackspace), key(tcell.KeyDelete), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	}
	for _, s := range seqs {
		c, _ := Parse(base)
		_, code := runSim(t, c, s...)
		if code != 0 && code != 1 && code != 130 && code != 255 {
			t.Fatalf("input code=%d", code)
		}
	}
	for _, args := range [][]string{
		{"--max-input", "1", "--inputbox", "i", "0", "0"},
		{"--insecure", "--password", "p", "0", "0"},
		{"--password", "p", "0", "0"},
		{"--extra-button", "--inputbox", "i", "0", "0"},
		{"--help-button", "--default-button", "help", "--inputbox", "i", "0", "0"},
		{"--defaultno", "--inputbox", "i", "0", "0"},
		{"--no-cancel", "--inputbox", "i", "0", "0"},
		{"--no-ok", "--inputbox", "i", "0", "0"},
		{"--quoted", "--inputbox", "i", "0", "0", "a b"},
	} {
		runCodeAllow(t, args, []func(tcell.SimulationScreen){runeKey('x'), key(tcell.KeyEnter)})
	}
	runCode(t, 2, []string{"--help-button", "--default-button", "help",
		"--inputbox", "i", "0", "0"}, key(tcell.KeyEnter))
}

func Test_Cover_FormKeys(t *testing.T) {
	base := []string{"--form", "f", "0", "0", "0",
		"A:", "1", "1", "aa", "1", "10", "10", "10",
		"B:", "2", "1", "bb", "2", "10", "10", "10"}
	seqs := [][]func(tcell.SimulationScreen){
		{key(tcell.KeyDown), key(tcell.KeyUp), key(tcell.KeyEnter)},
		{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyHome),
			key(tcell.KeyEnd), runeKey('x'), key(tcell.KeyEnter)},
		{key(tcell.KeyBackspace), key(tcell.KeyDelete), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	}
	for _, s := range seqs {
		c, _ := Parse(base)
		_, code := runSim(t, c, s...)
		if code != 0 && code != 1 && code != 130 && code != 255 {
			t.Fatalf("form code=%d", code)
		}
	}
	for _, args := range [][]string{
		{"--form", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "0", "10"},
		{"--form", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "-5", "10"},
		{"--mixedform", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "10", "10", "1",
			"B:", "2", "1", "bb", "2", "10", "10", "10", "2"},
		{"--passwordform", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "10", "10"},
		{"--output-separator", ",", "--form", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "10", "10"},
		{"--quoted", "--form", "f", "0", "0", "0", "A:", "1", "1", "a a", "1", "10", "10", "10"},
		{"--help-button", "--default-button", "help", "--form", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "10", "10"},
		{"--defaultno", "--form", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "10", "10"},
		{"--no-cancel", "--form", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "10", "10"},
	} {
		runCodeAllow(t, args, []func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	}
	runCode(t, 2, []string{"--help-button", "--default-button", "help",
		"--form", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "10", "10"},
		key(tcell.KeyEnter))
}

func Test_Cover_ExtraWidgets(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f.txt")
	_ = os.WriteFile(file, []byte("one\ntwo\nthree\n"), 0o600)
	_ = os.Mkdir(filepath.Join(dir, "sub"), 0o700)
	_ = os.WriteFile(filepath.Join(dir, "x.txt"), []byte("x"), 0o600)

	edit := []string{"--editbox", file, "0", "0"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{runeKey('X'), key(tcell.KeyBackspace), key(tcell.KeyDelete),
			key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyHome),
			key(tcell.KeyEnd), key(tcell.KeyTab), key(tcell.KeyBacktab),
			key(tcell.KeyEnter), key(tcell.KeyEnter)},
		{key(tcell.KeyUp), key(tcell.KeyDown), key(tcell.KeyPgUp),
			key(tcell.KeyPgDn), key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, edit, s)
	}
	fs := []string{"--fselect", dir + "/", "0", "0"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyDown), key(tcell.KeyUp), key(tcell.KeyTab),
			key(tcell.KeyBacktab), runeKey(' '), key(tcell.KeyBackspace),
			runeKey('x'), key(tcell.KeyEnter)},
		{key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, fs, s)
	}
	runCodeAllow(t, []string{"--dselect", dir, "0", "0"}, []func(tcell.SimulationScreen){key(tcell.KeyEnter)})

	im := []string{"--inputmenu", "m", "0", "0", "0", "a", "one", "b", "two"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyF2), runeKey('X'), key(tcell.KeyBackspace),
			key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyHome),
			key(tcell.KeyEnd), key(tcell.KeyDelete), key(tcell.KeyEnter)},
		{key(tcell.KeyF2), key(tcell.KeyEscape), key(tcell.KeyEnter)},
		{key(tcell.KeyDown), key(tcell.KeyUp), key(tcell.KeyTab),
			key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, im, s)
	}

	bl := []string{"--buildlist", "b", "0", "0", "0",
		"a", "one", "on", "b", "two", "off", "c", "three", "off"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyDown), key(tcell.KeyUp), runeKey(' '), runeKey('$'),
			runeKey('^'), key(tcell.KeyTab), key(tcell.KeyBacktab),
			key(tcell.KeyEnter)},
		{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, bl, s)
	}
	runCodeAllow(t, []string{"--visit-items", "--reorder", "--buildlist", "b",
		"0", "0", "0", "a", "one", "off", "b", "two", "on"},
		[]func(tcell.SimulationScreen){key(tcell.KeyTab), key(tcell.KeyEnter)})

	tv := []string{"--treeview", "t", "0", "0", "0",
		"a", "root", "on", "0", "b", "child", "off", "1"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyDown), key(tcell.KeyUp), key(tcell.KeyLeft),
			key(tcell.KeyRight), runeKey(' '), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, tv, s)
	}
}

func runCodeAllow(t *testing.T, args []string, keys []func(tcell.SimulationScreen)) {
	t.Helper()
	c, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse(%v): %v", args, err)
	}
	_, code := runSim(t, c, keys...)
	if code != 0 && code != 1 && code != 2 && code != 3 && code != 130 && code != 255 {
		t.Fatalf("%v: code=%d", args, code)
	}
}

func Test_Cover_BoxesAndMisc(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f.txt")
	_ = os.WriteFile(file, []byte("one\ntwo\nthree\nfour\n"), 0o600)

	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyDown), key(tcell.KeyUp), key(tcell.KeyPgUp), key(tcell.KeyPgDn),
			key(tcell.KeyHome), key(tcell.KeyEnd), key(tcell.KeyLeft), key(tcell.KeyRight),
			key(tcell.KeyEnter)},
		{runeKey('h'), runeKey('l'), runeKey('j'), runeKey('k'), runeKey('0'),
			runeKey('B'), runeKey('N'), runeKey('/'), runeKey('t'), key(tcell.KeyEnter),
			key(tcell.KeyEnter)},
		{runeKey('?'), runeKey('t'), key(tcell.KeyEnter), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, []string{"--textbox", file, "0", "0"}, s)
	}
	runCodeAllow(t, []string{"--tab-correct", "--textbox", file, "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--textbox", filepath.Join(dir, "no"), "0", "0"},
		[]func(tcell.SimulationScreen){})

	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyDown), key(tcell.KeyUp), key(tcell.KeyLeft), key(tcell.KeyRight),
			runeKey('h'), runeKey('l'), runeKey('j'), runeKey('k'), runeKey('0'),
			key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, []string{"--tailbox", file, "0", "0"}, s)
	}
	runCodeAllow(t, []string{"--tailboxbg", file, "0", "0"}, nil)
	runCodeAllow(t, []string{"--no-kill", "--tailboxbg", file, "0", "0"}, nil)

	runCodeAllow(t, []string{"--pause", "p", "0", "0", "0"}, nil)
	runCodeAllow(t, []string{"--pause", "p", "0", "0", "5"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEscape)})
	runCodeAllow(t, []string{"--pause", "p", "0", "0", "5"},
		[]func(tcell.SimulationScreen){key(tcell.KeyCtrlC)})

	cal := []string{"--calendar", "c", "0", "0", "14", "12", "2026"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyTab), key(tcell.KeyBacktab), key(tcell.KeyUp),
			key(tcell.KeyDown), key(tcell.KeyLeft), key(tcell.KeyRight),
			key(tcell.KeyPgUp), key(tcell.KeyPgDn), runeKey('1'),
			key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, cal, s)
	}
	runCodeAllow(t, []string{"--date-format", "%Y-%m-%d", "--calendar", "c", "0", "0", "1", "1", "2026"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--week-start", "Mo", "--iso-week", "--calendar", "c", "0", "0", "1", "1", "2026"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})

	tb := []string{"--timebox", "t", "0", "0", "1", "2", "3"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyTab), key(tcell.KeyLeft), key(tcell.KeyRight),
			key(tcell.KeyUp), key(tcell.KeyDown), runeKey('1'), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, tb, s)
	}
	runCodeAllow(t, []string{"--time-format", "%H.%M", "--timebox", "t", "0", "0", "1", "2", "3"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})

	rb := []string{"--rangebox", "r", "0", "0", "0", "99", "50"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyUp), key(tcell.KeyDown),
			key(tcell.KeyPgUp), key(tcell.KeyPgDn), key(tcell.KeyHome), key(tcell.KeyEnd),
			runeKey('+'), runeKey('-'), runeKey('5'), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, rb, s)
	}
}
