// File: "widgets_parity_test.go"
// Поведение виджетов, которые раньше были заглушками, и опций dialog.

package cdialog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// spec: REQ-UI-006
func Test_Parity_FileSelectTyping(t *testing.T) {
	dir := t.TempDir()
	name := "chosen.txt"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Parse([]string{"--stdout", "--fselect", dir + "/", "0", "0"})
	if err != nil {
		t.Fatal(err)
	}
	evs := []func(tcell.SimulationScreen){}
	for _, r := range name {
		evs = append(evs, runeKey(r))
	}
	evs = append(evs, key(tcell.KeyEnter))
	res, code := runSim(t, c, evs...)
	if code != 0 || res != filepath.Join(dir, name) {
		t.Fatalf("fselect = (%q,%d), want (%q,0)", res, code,
			filepath.Join(dir, name))
	}
}

// spec: REQ-UI-006
func Test_Parity_DSelect(t *testing.T) {
	dir := t.TempDir()
	c, _ := Parse([]string{"--stdout", "--dselect", dir, "0", "0"})
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != dir {
		t.Fatalf("dselect = (%q,%d), want (%q,0)", res, code, dir)
	}
}

// spec: REQ-UI-006
func Test_Parity_EditBoxEdits(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "e.txt")
	_ = os.WriteFile(f, []byte("abc\n"), 0o600)
	c, _ := Parse([]string{"--stdout", "--editbox", f, "0", "0"})
	res, code := runSim(t, c, key(tcell.KeyEnd), runeKey('X'),
		key(tcell.KeyTab), key(tcell.KeyEnter))
	if code != 0 || res != "abcX" {
		t.Fatalf("editbox = (%q,%d), want (abcX,0)", res, code)
	}
}

// spec: REQ-UI-003
func Test_Parity_InputMenuRename(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--default-button", "extra",
		"--inputmenu", "m", "0", "0", "0", "a", "one"})
	evs := []func(tcell.SimulationScreen){key(tcell.KeyEnter)}
	for _, r := range "new" {
		evs = append(evs, runeKey(r))
	}
	evs = append(evs, key(tcell.KeyEnter))
	res, code := runSim(t, c, evs...)
	if code != 3 || res != "RENAMED a newone" {
		t.Fatalf("inputmenu = (%q,%d), want (RENAMED a newone,3)", res, code)
	}
}

// spec: REQ-UI-003
func Test_Parity_BuildList(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--buildlist", "b", "0", "0", "0",
		"a", "one", "off", "b", "two", "off"})
	res, code := runSim(t, c, runeKey(' '),
		key(tcell.KeyDown), runeKey(' '), key(tcell.KeyEnter))
	if code != 0 || res != "a b" {
		t.Fatalf("buildlist = (%q,%d), want (a b,0)", res, code)
	}
}

// spec: REQ-UI-003
func Test_Parity_TreeView(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--treeview", "t", "0", "0", "0",
		"a", "root", "on", "0", "b", "child", "off", "1"})
	res, code := runSim(t, c, key(tcell.KeyDown), runeKey(' '), key(tcell.KeyEnter))
	if code != 0 || res != "b" {
		t.Fatalf("treeview = (%q,%d), want (b,0)", res, code)
	}
}

// spec: REQ-UI-006
func Test_Parity_CalendarLeap(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--calendar", "c", "0", "0",
		"31", "2", "2024"})
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "29/02/2024" {
		t.Fatalf("calendar leap = (%q,%d), want (29/02/2024,0)", res, code)
	}
}

// spec: REQ-UI-006
func Test_Parity_RangeBoxDigits(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--rangebox", "r", "0", "0",
		"0", "99", "0"})
	res, code := runSim(t, c, runeKey('5'), key(tcell.KeyEnter))
	if code != 0 || res != "5" {
		t.Fatalf("range digit = (%q,%d), want (5,0)", res, code)
	}
}

// spec: REQ-UI-007
func Test_Parity_ProgramBoxStreams(t *testing.T) {
	c, _ := Parse([]string{"--programbox", "cap", "0", "0"})
	c.Input = strings.NewReader("one\ntwo\n")
	if _, code := runSim(t, c, key(tcell.KeyEnter)); code != 0 {
		t.Fatalf("programbox code = %d, want 0", code)
	}
}

// spec: REQ-UI-007
func Test_Parity_ProgressBoxEOF(t *testing.T) {
	c, _ := Parse([]string{"--progressbox", "cap", "0", "0"})
	c.Input = strings.NewReader("one\n")
	if _, code := runSim(t, c); code != 0 {
		t.Fatalf("progressbox code = %d, want 0", code)
	}
}

// spec: REQ-UI-008
func Test_Parity_ButtonsAndLabels(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--ok-label", "Next",
		"--no-cancel", "--menu", "m", "0", "0", "0", "a", "one"})
	if res, code := runSim(t, c, key(tcell.KeyEnter)); code != 0 || res != "a" {
		t.Fatalf("no-cancel ok = (%q,%d)", res, code)
	}
	c, _ = Parse([]string{"--stdout", "--defaultno", "--menu", "m", "0", "0", "0", "a", "one"})
	if res, code := runSim(t, c, key(tcell.KeyEnter)); code != 1 || res != "" {
		t.Fatalf("defaultno = (%q,%d), want (\"\",1)", res, code)
	}
}

// spec: REQ-UI-008
func Test_Parity_HelpButtonOutput(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--help-button", "--item-help",
		"--default-button", "help", "--menu", "m", "0", "0", "0",
		"a", "one", "help-a"})
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 2 || res != "HELP help-a" {
		t.Fatalf("help = (%q,%d), want (HELP help-a,2)", res, code)
	}
}

// spec: REQ-CLI-004
// spec: REQ-COMPAT-001
func Test_Parity_QuotedChecklist(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--quoted", "--checklist", "c",
		"0", "0", "0", "a a", "one", "on"})
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != `"a a"` {
		t.Fatalf("quoted checklist = (%q,%d)", res, code)
	}
}

// EOF: "widgets_parity_test.go"
