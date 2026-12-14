// File: "form_test.go"

package cdialog

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

// spec: REQ-API-001
func Test_Parse_Form(t *testing.T) {
	c, err := Parse([]string{"--form", "f", "0", "0", "3",
		"A:", "1", "1", "one", "1", "10", "10", "10",
		"B:", "2", "1", "two", "2", "10", "10", "10"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Kind != KindForm || len(c.Fields) != 2 || c.FormHeight != 3 {
		t.Fatalf("form = kind=%v fields=%d fh=%d", c.Kind, len(c.Fields), c.FormHeight)
	}
	if c.Fields[0].Label != "A:" || c.Fields[0].Value != "one" || c.Fields[0].IX != 10 {
		t.Fatalf("field0 = %+v", c.Fields[0])
	}
	if _, err := Parse([]string{"--form", "f", "0", "0", "3", "bad"}); err == nil {
		t.Fatal("short form: want error")
	}
}

// spec: REQ-UI-004
// spec: REQ-UI-005
func Test_UI_Form_TextAndTab(t *testing.T) {
	c, err := Parse([]string{"--stdout", "--form", "f", "0", "0", "3",
		"A:", "1", "1", "", "1", "10", "10", "10",
		"B:", "2", "1", "", "2", "10", "10", "10"})
	if err != nil {
		t.Fatal(err)
	}
	evs := []func(tcell.SimulationScreen){}
	for _, r := range "one" {
		evs = append(evs, runeKey(r))
	}
	evs = append(evs, key(tcell.KeyDown))
	for _, r := range "two" {
		evs = append(evs, runeKey(r))
	}
	evs = append(evs, key(tcell.KeyEnter))
	res, code := runSim(t, c, evs...)
	if code != 0 || res != "one\ntwo\n" {
		t.Fatalf("form = (%q,%d), want (one\\ntwo,0)", res, code)
	}
}

// spec: REQ-UI-004
func Test_UI_PasswordForm_HiddenValue(t *testing.T) {
	c, err := Parse([]string{"--stdout", "--passwordform", "f", "0", "0", "3",
		"A:", "1", "1", "", "1", "10", "10", "10"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Kind != KindPasswordForm || c.Fields[0].Type != 1 {
		t.Fatalf("passwordform kind=%v type=%d", c.Kind, c.Fields[0].Type)
	}
	evs := []func(tcell.SimulationScreen){}
	for _, r := range "abc" {
		evs = append(evs, runeKey(r))
	}
	evs = append(evs, key(tcell.KeyEnter))
	res, code := runSim(t, c, evs...)
	if code != 0 || res != "abc\n" {
		t.Fatalf("passwordform = (%q,%d), want (abc\n,0)", res, code)
	}
}
