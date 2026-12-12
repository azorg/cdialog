// File: "boxes_test.go"

package cdialog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// spec: REQ-API-001
func Test_Parse_TextboxPause(t *testing.T) {
	c, err := Parse([]string{"--textbox", "f.txt", "10", "40"})
	if err != nil || c.Kind != KindTextbox || c.File != "f.txt" {
		t.Fatalf("textbox = %+v,%v", c, err)
	}
	c, err = Parse([]string{"--tailbox", "f.txt", "10", "40"})
	if err != nil || c.Kind != KindTailbox {
		t.Fatalf("tailbox = %+v,%v", c, err)
	}
	c, err = Parse([]string{"--pause", "wait", "0", "0", "1"})
	if err != nil || c.Kind != KindPause || c.Seconds != 1 {
		t.Fatalf("pause = %+v,%v", c, err)
	}
	if _, err := Parse([]string{"--pause", "wait", "0", "0"}); err == nil {
		t.Fatal("short pause: want error")
	}
}

// spec: REQ-UI-006
func Test_UI_Textbox_Scroll(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "text.txt")
	if err := os.WriteFile(file, []byte("one\ntwo\nthree\nfour\nfive\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Parse([]string{"--textbox", file, "8", "30"})
	if err != nil {
		t.Fatal(err)
	}
	_, code := runSim(t, c, key(tcell.KeyDown), key(tcell.KeyEnd), key(tcell.KeyHome), key(tcell.KeyEnter))
	if code != 0 {
		t.Fatalf("textbox code = %d, want 0", code)
	}
}

// spec: REQ-UI-006
func Test_UI_Textbox_MissingFile(t *testing.T) {
	c, err := Parse([]string{"--textbox", "/nonexistent/cdialog.txt", "8", "30"})
	if err != nil {
		t.Fatal(err)
	}
	_, code := runSim(t, c)
	if code != 255 {
		t.Fatalf("missing textbox code = %d, want 255", code)
	}
}

// spec: REQ-UI-006
func Test_UI_Pause_AutoAndKeys(t *testing.T) {
	c, err := Parse([]string{"--pause", "wait", "0", "0", "0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, code := runSim(t, c); code != 0 {
		t.Fatalf("pause auto code = %d, want 0", code)
	}
	c, err = Parse([]string{"--pause", "wait", "0", "0", "10"})
	if err != nil {
		t.Fatal(err)
	}
	if _, code := runSim(t, c, key(tcell.KeyEscape)); code != 255 {
		t.Fatalf("pause Esc code = %d, want 255", code)
	}
	if _, code := runSim(t, c, key(tcell.KeyEnter)); code != 0 {
		t.Fatalf("pause Enter code = %d, want 0", code)
	}
}
