// File: "coverage_final_test.go"
// Финальное покрытие редких веток и граничных случаев.

package cdialog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func Test_Cover_ReadGaugeAll(t *testing.T) {
	r, w, _ := os.Pipe()
	s := simScreen(t, 40, 10)
	u := &ui{s: s}
	go func() {
		_, _ = w.WriteString("bad\n\n10\nXXX\nline1\nline2\nXXX\n50\n70\n")
		_ = w.Close()
	}()
	u.readGauge(r)
	_ = r.Close()
}

func Test_Cover_GaugeEvents(t *testing.T) {
	s := simScreen(t, 50, 10)
	u := &ui{s: s}
	c, _ := Parse([]string{"--gauge", "g", "0", "0", "10"})
	s.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	_ = u.gaugeLoop(c, 10)
	// Событие с текстом и завершением.
	s2 := simScreen(t, 50, 10)
	u2 := &ui{s: s2}
	go func() {
		_ = s2.PostEvent(gaugeEvent{text: "txt", set: true})
		_ = s2.PostEvent(gaugeEvent{done: true})
	}()
	_ = u2.gaugeLoop(c, 10)
}

func Test_Cover_EmptyWidgets(t *testing.T) {
	runCodeAllow(t, []string{"--menu", "m", "0", "0", "0"}, nil)
	runCodeAllow(t, []string{"--checklist", "c", "0", "0", "0"}, nil)
	runCodeAllow(t, []string{"--radiolist", "r", "0", "0", "0"}, nil)
	runCodeAllow(t, []string{"--inputmenu", "i", "0", "0", "0"}, nil)
	runCodeAllow(t, []string{"--buildlist", "b", "0", "0", "0"}, nil)
	runCodeAllow(t, []string{"--treeview", "t", "0", "0", "0"}, nil)
	runCodeAllow(t, []string{"--form", "f", "0", "0", "0"}, nil)
}

func Test_Cover_CalendarEdges(t *testing.T) {
	cal := []string{"--calendar", "c", "0", "0", "1", "1", "2026"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyLeft), key(tcell.KeyEnter)},
		{key(tcell.KeyRight), key(tcell.KeyTab), key(tcell.KeyRight),
			key(tcell.KeyTab), key(tcell.KeyRight), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyUp), key(tcell.KeyTab),
			key(tcell.KeyDown), key(tcell.KeyTab), key(tcell.KeyUp),
			key(tcell.KeyEnter)},
		{runeKey('9'), runeKey('9'), key(tcell.KeyEnter)},
		{key(tcell.KeyPgUp), key(tcell.KeyPgDn), key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
	} {
		runCodeAllow(t, cal, s)
	}
	runCodeAllow(t, []string{"--calendar", "c", "0", "0", "29", "2", "2024"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--calendar", "c", "0", "0", "1", "1", "2026"},
		[]func(tcell.SimulationScreen){key(tcell.KeyCtrlC)})
}

func Test_Cover_FileSelectEdges(t *testing.T) {
	empty := t.TempDir()
	runCodeAllow(t, []string{"--fselect", empty + "/", "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter), key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--dselect", empty, "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	// Нет каталога: путь не существует -> dirname.
	runCodeAllow(t, []string{"--fselect", "/no/such/dir/file", "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
}

func Test_Cover_EditBoxEdges(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	_ = os.WriteFile(file, []byte("abc\ndef\n"), 0o600)
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyHome), key(tcell.KeyBackspace), key(tcell.KeyEnd),
			key(tcell.KeyDelete), key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyDown), key(tcell.KeyHome), key(tcell.KeyBackspace),
			key(tcell.KeyEnd), key(tcell.KeyDelete), key(tcell.KeyTab),
			key(tcell.KeyEnter)},
		{key(tcell.KeyPgDn), key(tcell.KeyPgDn), key(tcell.KeyPgUp),
			key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyCtrlC)},
	} {
		runCodeAllow(t, []string{"--editbox", file, "0", "0"}, s)
	}
}

func Test_Cover_BuildTreeEdges(t *testing.T) {
	bl := []string{"--buildlist", "b", "0", "0", "0",
		"a", "one", "on", "b", "two", "off", "c", "three", "off"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{runeKey('$'), key(tcell.KeyDown), runeKey(' '), runeKey(' '),
			runeKey('^'), key(tcell.KeyDown), runeKey(' '), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyTab), key(tcell.KeyTab),
			key(tcell.KeyEnter)},
		{key(tcell.KeyBacktab), key(tcell.KeyBacktab), key(tcell.KeyEnter)},
		{key(tcell.KeyHome), key(tcell.KeyEnd), key(tcell.KeyEnter)},
	} {
		runCodeAllow(t, bl, s)
	}
	tv := []string{"--treeview", "t", "0", "0", "0",
		"a", "root", "off", "0", "b", "child", "off", "1",
		"c", "leaf", "off", "1", "d", "other", "off", "0"}
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyDown),
			key(tcell.KeyLeft), key(tcell.KeyDown), key(tcell.KeyEnter)},
		{key(tcell.KeyTab), key(tcell.KeyTab), key(tcell.KeyEnter)},
		{key(tcell.KeyBacktab), key(tcell.KeyEnter)},
	} {
		runCodeAllow(t, tv, s)
	}
}

func Test_Cover_InputEdges(t *testing.T) {
	for _, args := range [][]string{
		{"--help-button", "--default-button", "help", "--inputbox", "i", "0", "0"},
		{"--help-button", "--default-button", "extra", "--inputbox", "i", "0", "0"},
		{"--extra-button", "--default-button", "extra", "--inputbox", "i", "0", "0"},
		{"--no-ok", "--inputbox", "i", "0", "0"},
		{"--no-cancel", "--inputbox", "i", "0", "0"},
		{"--defaultno", "--inputbox", "i", "0", "0"},
		{"--password", "p", "0", "0", "abc"},
		{"--insecure", "--password", "p", "0", "0", "abc"},
	} {
		runCodeAllow(t, args, []func(tcell.SimulationScreen){
			runeKey('x'), key(tcell.KeyLeft), key(tcell.KeyRight),
			key(tcell.KeyHome), key(tcell.KeyEnd), key(tcell.KeyBackspace),
			key(tcell.KeyDelete), key(tcell.KeyEnter)})
	}
}

func Test_Cover_MenuListEdges(t *testing.T) {
	base := []string{"--menu", "m", "0", "0", "0", "a", "one", "b", "two"}
	for _, extra := range [][]string{
		{"--help-button", "--help-tags", "--default-button", "help"},
		{"--help-button", "--help-status", "--default-button", "help"},
		{"--help-button", "--item-help", "--default-button", "help"},
		{"--no-items"}, {"--no-tags"}, {"--no-items", "--no-tags"},
		{"--visit-items"}, {"--defaultno"}, {"--no-cancel"}, {"--no-ok"},
	} {
		args := append(append([]string{}, extra...), base...)
		if strings.Contains(strings.Join(extra, " "), "--item-help") {
			args = append(append([]string{}, extra...), "--menu", "m", "0", "0", "0",
				"a", "one", "help")
		}
		if strings.Contains(strings.Join(extra, " "), "--no-items") {
			args = append(append([]string{}, extra...), "--menu", "m", "0", "0", "0", "a", "b")
		}
		runCodeAllow(t, args, []func(tcell.SimulationScreen){
			key(tcell.KeyDown), key(tcell.KeyEnter)})
	}
	for _, extra := range [][]string{
		{"--help-button", "--help-tags", "--default-button", "help"},
		{"--help-button", "--help-status", "--default-button", "help"},
		{"--visit-items"}, {"--defaultno"}, {"--no-cancel"}, {"--no-ok"},
	} {
		args := append(append([]string{}, extra...), "--checklist", "c",
			"0", "0", "0", "a", "one", "on", "b", "two", "off")
		runCodeAllow(t, args, []func(tcell.SimulationScreen){
			key(tcell.KeyDown), runeKey(' '), key(tcell.KeyEnter)})
	}
}

func Test_Cover_YesNoEdges(t *testing.T) {
	for _, extra := range [][]string{
		{"--help-button", "--default-button", "help"},
		{"--extra-button", "--default-button", "extra"},
		{"--defaultno"}, {"--no-ok"}, {"--no-cancel"},
		{"--yes-label", "Y", "--no-label", "N"},
	} {
		args := append(append([]string{}, extra...), "--yesno", "q", "0", "0")
		runCodeAllow(t, args, []func(tcell.SimulationScreen){
			key(tcell.KeyLeft), key(tcell.KeyRight), key(tcell.KeyTab),
			key(tcell.KeyBacktab), key(tcell.KeyEnter)})
	}
}

func Test_Cover_MiscHelpers(t *testing.T) {
	if moveFocus(0, 0, false) != -1 || moveButtons(0, 0, true) != -1 {
		t.Error("focus empty")
	}
	if hotItems(&Command{Items: []Item{{Tag: "a"}}}, '1') != 0 {
		t.Error("hot digit")
	}
	if (&buttonSpec{}).width() != 0 {
		t.Error("button width empty")
	}
	if got := prepareText(nil, "a"); got != "a" {
		t.Errorf("prepareText nil = %q", got)
	}
	if got := expandTabs(&Command{TabCorrect: true, TabLen: 0}, "\t"); got != "        " {
		t.Errorf("tab len 0 = %q", got)
	}
	_, _ = maxSize()
}
