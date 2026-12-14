// File: "coverage_more2_test.go"
// Дополнительные ветки виджетов: прокрутка, поиск, формы, списки.

package cdialog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func Test_Cover_YesNoScroll(t *testing.T) {
	var text string
	for i := 0; i < 20; i++ {
		text += "line\n"
	}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyDown), key(tcell.KeyUp), key(tcell.KeyPgDn),
			key(tcell.KeyPgUp), key(tcell.KeyHome), key(tcell.KeyEnd),
			key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, []string{"--cr-wrap", "--msgbox", text, "0", "0"}, s)
	}
	runCodeAllow(t, []string{"--help-button", "--default-button", "help", "--yesno", "q", "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--no-ok", "--yesno", "q", "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--no-cancel", "--yesno", "q", "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--defaultno", "--yesno", "q", "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyBacktab), key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--msgbox", "m", "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyTab), key(tcell.KeyEnter)})
}

func Test_Cover_TimeCalendarMore(t *testing.T) {
	tb := []string{"--timebox", "t", "0", "0", "-1", "-1", "-1"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyBacktab), key(tcell.KeyRight), key(tcell.KeyRight),
			key(tcell.KeyUp), key(tcell.KeyDown), runeKey('9'),
			key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, tb, s)
	}
	cal := []string{"--calendar", "c", "0", "0", "-1", "-1", "-1"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyLeft),
			key(tcell.KeyUp), key(tcell.KeyDown), key(tcell.KeyDown),
			key(tcell.KeyTab), key(tcell.KeyUp), key(tcell.KeyTab),
			key(tcell.KeyUp), runeKey('9'), key(tcell.KeyEnter)},
		{key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, cal, s)
	}
	runCodeAllow(t, []string{"--calendar", "c", "0", "0", "31", "2", "2023"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
}

func Test_Cover_FileSelectMore(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	_ = os.Mkdir(sub, 0o700)
	_ = os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600)
	_ = os.WriteFile(filepath.Join(sub, "b.txt"), []byte("b"), 0o600)

	fs := []string{"--fselect", dir + "/", "0", "0"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyDown), key(tcell.KeyDown), key(tcell.KeyEnter)},  // войти в sub
		{key(tcell.KeyDown), key(tcell.KeyEnter), key(tcell.KeyEnter)}, // файл
		{key(tcell.KeyTab), key(tcell.KeyTab), key(tcell.KeyTab),
			key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyRight), key(tcell.KeyLeft), key(tcell.KeyEnter)},
		{runeKey(' '), key(tcell.KeyEnter)},
		{key(tcell.KeyBackspace), key(tcell.KeyEnter)},
		{runeKey('a'), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, fs, s)
	}
	runCodeAllow(t, []string{"--dselect", dir, "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyDown), key(tcell.KeyEnter),
			key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--fselect", filepath.Join(dir, "no"), "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
}

func Test_Cover_EditBoxMore(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	_ = os.WriteFile(file, []byte("abc\ndef\n"), 0o600)
	eb := []string{"--editbox", file, "0", "0"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyEnter), runeKey('X'), key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyDown), key(tcell.KeyBackspace), key(tcell.KeyBackspace),
			key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyDown), key(tcell.KeyEnd), key(tcell.KeyDelete),
			key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyPgDn), key(tcell.KeyPgUp), key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, eb, s)
	}
	runCodeAllow(t, []string{"--output-separator", ",", "--editbox", file, "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyTab), key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--editbox", filepath.Join(dir, "no"), "0", "0"}, nil)
}

func Test_Cover_ListsMore(t *testing.T) {
	bl := []string{"--buildlist", "b", "0", "0", "0",
		"a", "one", "on", "b", "two", "off"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{runeKey('$'), key(tcell.KeyDown), runeKey(' '), runeKey('^'),
			key(tcell.KeyDown), runeKey(' '), key(tcell.KeyEnter)},
		{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, bl, s)
	}
	runCodeAllow(t, []string{"--visit-items", "--buildlist", "b", "0", "0", "0",
		"a", "one", "on", "b", "two", "off"},
		[]func(tcell.SimulationScreen){key(tcell.KeyTab), key(tcell.KeyDown),
			key(tcell.KeyTab), key(tcell.KeyEnter)})

	tv := []string{"--treeview", "t", "0", "0", "0",
		"a", "root", "off", "0", "b", "child", "off", "1", "c", "leaf", "off", "1"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyDown),
			runeKey(' '), key(tcell.KeyEnter)},
		{key(tcell.KeyDown), key(tcell.KeyDown), key(tcell.KeyLeft),
			key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, tv, s)
	}
}

func Test_Cover_TextboxSearch(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	_ = os.WriteFile(file, []byte("one\ntwo\nthree\n"), 0o600)
	tb := []string{"--textbox", file, "0", "0"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{runeKey('/'), runeKey('t'), key(tcell.KeyEnter), key(tcell.KeyEnter)},
		{runeKey('?'), runeKey('o'), key(tcell.KeyEnter), key(tcell.KeyEscape),
			key(tcell.KeyEnter)},
		{runeKey('B'), runeKey('N'), runeKey('h'), runeKey('l'), runeKey('j'),
			runeKey('k'), runeKey('0'), key(tcell.KeyEnter)},
		{key(tcell.KeyPgUp), key(tcell.KeyPgDn), key(tcell.KeyHome),
			key(tcell.KeyEnd), key(tcell.KeyLeft), key(tcell.KeyRight),
			key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, tb, s)
	}
}

func Test_Cover_FormMore(t *testing.T) {
	f := []string{"--form", "f", "0", "0", "0",
		"A:", "1", "1", "aa", "1", "10", "10", "10",
		"B:", "2", "1", "bb", "2", "10", "10", "10"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyTab), key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyDown), key(tcell.KeyLeft), key(tcell.KeyRight),
			key(tcell.KeyHome), key(tcell.KeyEnd), key(tcell.KeyBackspace),
			key(tcell.KeyDelete), runeKey('x'), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, f, s)
	}
	runCodeAllow(t, []string{"--help-button", "--help-status", "--default-button", "help",
		"--form", "f", "0", "0", "0", "A:", "1", "1", "aa", "1", "10", "10", "10"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--no-ok", "--form", "f", "0", "0", "0",
		"A:", "1", "1", "aa", "1", "10", "10", "10"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
}
