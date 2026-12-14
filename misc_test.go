// File: "misc_test.go"

package cdialog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// spec: REQ-UI-006
func Test_UI_RangeBox(t *testing.T) {
	c, err := Parse([]string{"--rangebox", "r", "0", "0", "0", "10", "5"})
	if err != nil {
		t.Fatal(err)
	}
	res, code := runSim(t, c, key(tcell.KeyDown), key(tcell.KeyEnter))
	if code != 0 || res != "6" {
		t.Fatalf("range = %q,%d", res, code)
	}
	c, _ = Parse([]string{"--rangebox", "r", "0", "0", "0", "10", "5"})
	res, code = runSim(t, c, key(tcell.KeyEnd), key(tcell.KeyEnter))
	if code != 0 || res != "10" {
		t.Fatalf("range end = %q,%d", res, code)
	}
}

// spec: REQ-UI-006
func Test_UI_TimeBox(t *testing.T) {
	c, err := Parse([]string{"--timebox", "t", "0", "0", "1", "2", "3"})
	if err != nil {
		t.Fatal(err)
	}
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "01:02:03" {
		t.Fatalf("time = %q,%d", res, code)
	}
}

// spec: REQ-UI-006
func Test_UI_Calendar(t *testing.T) {
	c, err := Parse([]string{"--calendar", "c", "0", "0", "1", "1", "2026"})
	if err != nil {
		t.Fatal(err)
	}
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "01/01/2026" {
		t.Fatalf("calendar = %q,%d", res, code)
	}
}

// spec: REQ-UI-006
func Test_UI_FileSelect(t *testing.T) {
	c, err := Parse([]string{"--fselect", "/tmp/x", "0", "0"})
	if err != nil {
		t.Fatal(err)
	}
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "/tmp/x" {
		t.Fatalf("fselect = %q,%d", res, code)
	}
	c, _ = Parse([]string{"--dselect", "/tmp", "0", "0"})
	res, code = runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "/tmp" {
		t.Fatalf("dselect = %q,%d", res, code)
	}
}

// spec: REQ-UI-006
func Test_UI_EditBox(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "e.txt")
	_ = os.WriteFile(file, []byte("hello\n"), 0o600)
	c, err := Parse([]string{"--editbox", file, "0", "0"})
	if err != nil {
		t.Fatal(err)
	}
	res, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyEnter))
	if code != 0 || res != "hello" {
		t.Fatalf("editbox = %q,%d", res, code)
	}
}

// spec: REQ-UI-006
func Test_UI_ProgramBox(t *testing.T) {
	c, err := Parse([]string{"--programbox", "p", "0", "0"})
	if err != nil {
		t.Fatal(err)
	}
	c.Input = strings.NewReader("one\ntwo\n")
	if _, code := runSim(t, c, key(tcell.KeyEnter)); code != 0 {
		t.Fatalf("programbox code=%d", code)
	}
}

// spec: REQ-UI-006
func Test_UI_PrgBox(t *testing.T) {
	c, err := Parse([]string{"--prgbox", "p", "printf hi", "0", "0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, code := runSim(t, c, key(tcell.KeyEnter)); code != 0 {
		t.Fatalf("prgbox code=%d", code)
	}
}

// spec: REQ-UI-006
func Test_UI_MixedGauge(t *testing.T) {
	c, err := Parse([]string{"--mixedgauge", "m", "0", "0", "50", "a", "one"})
	if err != nil {
		t.Fatal(err)
	}
	if _, code := runSim(t, c, key(tcell.KeyEnter)); code != 0 {
		t.Fatalf("mixedgauge code=%d", code)
	}
}

// spec: REQ-UI-007
func Test_Parse_BuildTreeInputMenu(t *testing.T) {
	c, err := Parse([]string{"--buildlist", "b", "0", "0", "0", "a", "one", "1", "b", "two", "0"})
	if err != nil || c.Kind != KindBuildList || len(c.Items) != 2 || !c.Items[0].On {
		t.Fatalf("buildlist = %+v,%v", c, err)
	}
	c, err = Parse([]string{"--buildlist", "b", "0", "0", "0", "a", "one", "on", "b", "two", "off"})
	if err != nil || !c.Items[0].On || c.Items[1].On {
		t.Fatalf("buildlist on/off = %+v,%v", c, err)
	}
	c, err = Parse([]string{"--treeview", "t", "0", "0", "0", "a", "one", "1", "0", "b", "two", "0", "1"})
	if err != nil || c.Kind != KindTreeView || len(c.Items) != 2 || c.Items[1].Depth != 1 {
		t.Fatalf("treeview = %+v,%v", c, err)
	}
	c, err = Parse([]string{"--inputmenu", "m", "0", "0", "0", "a", "one", "b", "two"})
	if err != nil || c.Kind != KindInputMenu || len(c.Items) != 2 {
		t.Fatalf("inputmenu = %+v,%v", c, err)
	}
}

// spec: REQ-UI-007
func Test_UI_InputMenu_Enter(t *testing.T) {
	c, err := Parse([]string{"--stdout", "--inputmenu", "m", "0", "0", "0", "a", "one", "b", "two"})
	if err != nil {
		t.Fatal(err)
	}
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "a" {
		t.Fatalf("inputmenu = %q,%d", res, code)
	}
}
