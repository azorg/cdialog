// File: "ui_extra_test.go"

package cdialog

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// spec: REQ-UI-004
func Test_UI_YesNo_DefaultNo(t *testing.T) {
	c, err := Parse([]string{"--defaultno", "--yesno", "continue?", "5", "20"})
	if err != nil {
		t.Fatal(err)
	}
	_, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 1 {
		t.Fatalf("defaultno Enter code = %d, want 1", code)
	}
}

// spec: REQ-UI-004
func Test_UI_YesNo_ExtraButton(t *testing.T) {
	c, err := Parse([]string{"--extra-button", "--yesno", "continue?", "5", "20"})
	if err != nil {
		t.Fatal(err)
	}
	// Next -> Back (extra); Enter возвращает 3.
	_, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyEnter))
	if code != 3 {
		t.Fatalf("extra Enter code = %d, want 3", code)
	}
	// Right/Left тоже обходят кнопки.
	_, code = runSim(t, c, key(tcell.KeyRight), key(tcell.KeyEnter))
	if code != 3 {
		t.Fatalf("extra Right code = %d, want 3", code)
	}
}

// spec: REQ-UI-001
func Test_UI_Message_ScrollKeys(t *testing.T) {
	text := strings.Repeat("long message line\n", 20)
	c, err := Parse([]string{"--msgbox", text, "8", "30"})
	if err != nil {
		t.Fatal(err)
	}
	_, code := runSim(t, c, key(tcell.KeyPgDn), key(tcell.KeyEnd),
		key(tcell.KeyHome), key(tcell.KeyDown), key(tcell.KeyUp),
		key(tcell.KeyEnter))
	if code != 0 {
		t.Fatalf("msgbox code = %d, want 0", code)
	}
}

// spec: REQ-UI-001
func Test_UI_Buttons_NarrowAndSetBounds(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(80, 25)
	u := &ui{s: s}
	// set за границами не должен паниковать.
	u.set(-1, 0, 'x', tcell.StyleDefault)
	u.set(0, -1, 'x', tcell.StyleDefault)
	u.set(1000, 0, 'x', tcell.StyleDefault)
	u.set(0, 1000, 'x', tcell.StyleDefault)
	// Слишком узкая область - кнопок нет.
	if got := u.buttons([]string{"OK"}, 0, 0, 0, 4, tcell.StyleDefault); got != nil {
		t.Fatalf("buttons width 4 = %v, want nil", got)
	}
	// Узкая область - подписи сжимаются, но не выходят за рамку.
	got := u.buttons([]string{"OK", "Cancel"}, 0, 0, 0, 12, tcell.StyleDefault)
	if len(got) != 2 {
		t.Fatalf("buttons narrow spans = %v, want 2", got)
	}
}
