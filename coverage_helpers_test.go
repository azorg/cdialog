// File: "coverage_helpers_test.go"
// Покрытие отрисовки, геометрии, цепочек и вспомогательных функций.

package cdialog

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func simScreen(t *testing.T, w, h int) tcell.SimulationScreen {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(w, h)
	return s
}

func Test_Cover_TextColors(t *testing.T) {
	s := simScreen(t, 40, 5)
	u := &ui{s: s, colors: true}
	u.text(0, 0, "a\\Z1red\\Zb bold\\ZR\\Zu u\\ZU\\Z9\\Zn end", tcell.StyleDefault)
	u.text(0, 1, "plain", tcell.StyleDefault)
	u.colors = false
	u.text(0, 2, "a\\Z1b", tcell.StyleDefault)
}

func Test_Cover_PollF1(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "help")
	_ = os.WriteFile(f, []byte("help\n"), 0o600)
	s := simScreen(t, 40, 10)
	u := &ui{s: s, cmd: &Command{HFile: f}}
	s.InjectKey(tcell.KeyF1, 0, tcell.ModNone)
	s.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	ev := u.poll()
	if ke, ok := ev.(*tcell.EventKey); !ok || ke.Key() != tcell.KeyF1 {
		t.Fatalf("poll event = %v", ev)
	}
	u.cmd = nil
	s.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	if ev := u.poll(); ev == nil {
		t.Fatal("poll nil")
	}
}

func Test_Cover_Geom(t *testing.T) {
	s := simScreen(t, 80, 24)
	u := &ui{s: s}
	cases := []struct {
		c     Command
		wantW int
		wantH int
	}{
		{Command{}, 20, 6},
		{Command{Width: 40, Height: 10}, 40, 10},
		{Command{Width: -1, Height: -1}, 78, 22},
		{Command{Width: 0, Height: 10, Aspect: 2}, 20, 10},
		{Command{Width: 10, Height: 2}, 20, 6},
		{Command{Width: 200, Height: 100}, 78, 22},
		{Command{BeginSet: true, BeginY: 2, BeginX: 3}, 20, 6},
		{Command{BeginSet: true, BeginY: 20, BeginX: 70, Width: 20, Height: 10}, 10, 4},
	}
	for _, tc := range cases {
		_, _, w, h := u.geom(&tc.c, 20, 6)
		if w != tc.wantW || h != tc.wantH {
			t.Errorf("geom(%+v)=%dx%d, want %dx%d", tc.c, w, h, tc.wantW, tc.wantH)
		}
	}
}

func Test_Cover_FrameAndHline(t *testing.T) {
	s := simScreen(t, 40, 10)
	u := &ui{s: s}
	u.frame(0, 0, 30, 8, "title", tcell.StyleDefault)
	u.noLines = true
	u.frame(0, 0, 30, 8, "title", tcell.StyleDefault)
	u.frame(0, 0, 1, 1, "", tcell.StyleDefault)
	u.backtitle(&Command{BackTitle: "back"})
	u.backtitle(&Command{})
	u.hline(&Command{HLine: "line"}, 0, 0, 40, 10)
	u.hline(&Command{HLine: "x"}, 0, 0, 40, 2)
}

func Test_Cover_WrapSplit(t *testing.T) {
	if got := wrap("supercalifragilistic", 5); len(got) < 3 {
		t.Errorf("wrap long word: %v", got)
	}
	if got := wrap("a\n\nb", 5); len(got) != 3 {
		t.Errorf("wrap paragraphs: %v", got)
	}
	if got := wrap("", 5); len(got) != 1 || got[0] != "" {
		t.Errorf("wrap empty: %v", got)
	}
	head, tail := splitWidth("abcdef", 3)
	if head != "abc" || tail != "def" {
		t.Errorf("splitWidth = %q %q", head, tail)
	}
	if runeWidth(0) < 1 {
		t.Error("runeWidth zero")
	}
	if menuTagInDesc("a b", "") || !menuTagInDesc("a b", "a") || menuTagInDesc("ab", "a") {
		t.Error("menuTagInDesc")
	}
}

func Test_Cover_Helpers2(t *testing.T) {
	if got := formatTags(&Command{}, nil, true); got != "" {
		t.Errorf("empty tags = %q", got)
	}
	if got := formatTags(&Command{Separate: true}, []string{"a"}, true); got != "a\n" {
		t.Errorf("sep tags = %q", got)
	}
	if got := formatTags(&Command{OutputSeparatorSet: true, OutputSeparator: ":"},
		[]string{"a", "b"}, true); got != ":a:b" {
		t.Errorf("outsep tags = %q", got)
	}
	if got := treeResult(&Command{}, []Item{{Tag: "a"}}, []bool{false}); got != "" {
		t.Errorf("treeResult none = %q", got)
	}
	if got := treeResult(&Command{Quoted: true}, []Item{{Tag: "a b"}}, []bool{true}); got != `"a b"` {
		t.Errorf("treeResult quote = %q", got)
	}
	if got := editResult(&Command{OutputSeparatorSet: true, OutputSeparator: ","},
		[][]rune{[]rune("a"), []rune("b")}); got != "a,b," {
		t.Errorf("editResult = %q", got)
	}
	if got := (&ui{}).fsResult(&Command{}, "/tmp", ""); got != "/tmp" {
		t.Errorf("fsResult empty = %q", got)
	}
	if got := (&ui{}).fsResult(&Command{}, "/tmp", "/etc/hosts"); got != "/etc/hosts" {
		t.Errorf("fsResult abs = %q", got)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	_ = os.WriteFile(file, []byte("x"), 0o600)
	if got := (&ui{}).fsResult(&Command{Kind: KindDSelect}, dir, "f"); got != dir {
		t.Errorf("fsResult dselect file = %q", got)
	}
	if got := (&ui{}).fsResult(&Command{Kind: KindFSelect}, dir, "f"); got != file {
		t.Errorf("fsResult fselect = %q", got)
	}
	if codeIndex(buttonSpec{labels: []string{"a"}, codes: []int{0}}, 9) != 0 {
		t.Error("codeIndex missing")
	}
	bs := buttonsFor(&Command{NoOK: true, NoCancel: true, HelpButton: true}, "OK", "Cancel")
	if len(bs.labels) != 1 || bs.codes[0] != 2 {
		t.Errorf("buttonsFor no ok/cancel: %+v", bs)
	}
	bs = buttonsFor(&Command{ExtraButton: true, HelpButton: true}, "OK", "Cancel")
	if len(bs.labels) != 4 || bs.width() == 0 {
		t.Errorf("buttonsFor extra/help: %+v", bs)
	}
	for _, name := range []string{"ok", "yes", "cancel", "no", "help", "extra", "bad"} {
		_ = defaultFocus(&Command{DefaultButton: name}, bs)
	}
	if defaultFocus(&Command{NoOK: true}, bs) != -1 {
		t.Error("defaultFocus no-ok")
	}
	if defaultFocus(&Command{DefaultNo: true}, bs) != codeIndex(bs, 1) {
		t.Error("defaultFocus defaultno")
	}
	for _, tc := range []struct {
		c    Command
		idx  int
		want string
	}{
		{Command{ItemHelp: true}, 0, "HELP help-a"},
		{Command{ItemHelp: true, HelpTags: true}, 0, "HELP a"},
		{Command{HelpStatus: true}, 0, "HELP a st"},
	} {
		tc.c.Items = []Item{{Tag: "a", Help: "help-a"}}
		if got := helpOutput(&tc.c, tc.idx, "st"); got != tc.want {
			t.Errorf("helpOutput(%+v)=%q, want %q", tc.c, got, tc.want)
		}
	}
	if wrapInt(5, 0, 3) != 3 || wrapInt(-1, 0, 3) != 0 || clampInt(5, 0, 3) != 3 {
		t.Error("wrap/clamp")
	}
}

func Test_Cover_ExecuteOn(t *testing.T) {
	s := simScreen(t, 60, 20)
	c, _ := Parse([]string{"--stdout", "--menu", "m", "0", "0", "0", "a", "one",
		"--and-widget", "--inputbox", "i", "0", "0", "x"})
	done := make(chan struct{})
	var res string
	var code int
	go func() {
		res, code = executeOn(c, s)
		close(done)
	}()
	s.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	s.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("executeOn timeout")
	}
	if code != 0 || res != "a\tx" {
		t.Fatalf("executeOn = %q,%d", res, code)
	}
	c2, _ := Parse([]string{"--menu", "m", "0", "0", "0", "a", "one"})
	go func() {
		s.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	}()
	if _, code := executeOn(c2, s); code != 255 {
		t.Fatalf("executeOn esc=%d", code)
	}
}
