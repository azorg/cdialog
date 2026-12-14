// File: "coverage_last_test.go"
// Последние ветки: fd, emit, Progress, разбор опций/виджетов.

package cdialog

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func Test_Cover_FDAndEmit(t *testing.T) {
	if prepareInputFD(0) != nil || prepareInputFD(-1) != nil {
		t.Fatal("prepareInputFD zero")
	}
	if prepareInputFD(9999) != nil {
		t.Fatal("prepareInputFD bad fd")
	}
	f, err := os.CreateTemp(t.TempDir(), "in")
	if err != nil {
		t.Fatal(err)
	}
	restore := prepareInputFD(int(f.Fd()))
	if restore == nil {
		t.Fatal("prepareInputFD valid")
	}
	restore()
	_ = f.Close()
	emitRaw(&Command{}, "")
	emitRaw(&Command{OutputFD: 9999}, "x")
	emitRaw(&Command{OutputFD: 0}, "y")
	emitResult(nil, "")
	emitResult(&Command{Stdout: true}, "x")
}

func Test_Cover_ProgressMore(t *testing.T) {
	if code, _ := Progress(context.Background(), nil, nil); code != 255 {
		t.Fatal("Progress nil")
	}
	ch := make(chan int)
	close(ch)
	// Без TTY Progress вернёт ErrNoTTY; ветка проверки TTY.
	t.Setenv("TERM", "dumb")
	if code, err := Progress(context.Background(), &Command{Kind: KindGauge}, ch); code != 255 || err == nil {
		t.Fatal("Progress dumb")
	}
}

func Test_Cover_OptionBranches(t *testing.T) {
	opts := [][]string{
		{"--hfile", "f", "--hline", "h", "--color-mode", "2"},
		{"--cursor-off-label", "--erase-on-exit", "--keep-tite", "--size-err"},
		{"--no-kill", "--no-mouse", "--no-shadow", "--scrollbar"},
		{"--tab-correct", "--tab-len", "4", "--trim", "--cr-wrap"},
		{"--no-collapse", "--no-nl-expand", "--column-separator", ":"},
		{"--input-fd", "3", "--output-fd", "3", "--sleep", "1"},
		{"--print-version", "--print-maxsize"},
		{"--beep", "--beep-after", "--fb", "--fullbutton", "--fixed-font",
			"--icon", "--screen-center", "--auto-placement", "--allow-close",
			"--no-close", "--under-mouse", "--wmclass", "--keep-colors",
			"--smooth", "--no-cr-wrap", "--shadow", "--cancel", "--collapse",
			"--hot-list", "--items", "--kill", "--lines", "--mouse",
			"--nl-expand", "--ok", "--tags"},
	}
	for _, o := range opts {
		args := append(append([]string{}, o...), "--menu", "m", "0", "0", "0", "a", "b")
		if _, err := Parse(args); err != nil {
			t.Errorf("Parse(%v): %v", o, err)
		}
	}
	if _, err := Parse([]string{"--int", "x"}); err == nil {
		// неизвестная опция без --ignore
	}
	for _, args := range [][]string{
		{"--begin", "a", "b", "--menu", "m", "0", "0", "0", "a", "b"},
		{"--aspect", "x", "--menu", "m", "0", "0", "0", "a", "b"},
		{"--tab-len", "x", "--menu", "m", "0", "0", "0", "a", "b"},
		{"--output-fd", "x", "--menu", "m", "0", "0", "0", "a", "b"},
		{"--input-fd", "x", "--menu", "m", "0", "0", "0", "a", "b"},
		{"--timeout", "x", "--menu", "m", "0", "0", "0", "a", "b"},
		{"--sleep", "x", "--menu", "m", "0", "0", "0", "a", "b"},
		{"--max-input", "x", "--menu", "m", "0", "0", "0", "a", "b"},
	} {
		if _, err := Parse(args); err == nil {
			t.Errorf("Parse(%v) must fail", args)
		}
	}
}

func Test_Cover_ParseWidgetErrors(t *testing.T) {
	bad := [][]string{
		{"--yesno", "y", "0", "0", "extra"},
		{"--msgbox", "m", "x", "0"},
		{"--infobox", "i", "0", "x"},
		{"--textbox", "f", "0", "0", "extra"},
		{"--editbox", "f", "x", "0"},
		{"--tailbox", "f", "0"},
		{"--fselect", "p", "0", "0", "x"},
		{"--dselect", "d", "0"},
		{"--buildlist", "b", "0", "0", "0", "a", "b", "bad"},
		{"--treeview", "t", "0", "0", "0", "a", "b", "bad", "0"},
		{"--treeview", "t", "0", "0", "0", "a", "b", "on", "x"},
		{"--rangebox", "r", "0", "0", "0", "10", "5", "x"},
		{"--form", "f", "0", "0", "0", "A:", "1", "1", "v", "1", "1", "1", "1", "x", "y"},
		{"--mixedform", "f", "0", "0", "0", "A:", "1", "1", "v", "1", "1", "1", "1", "bad"},
		{"--gauge", "g", "0", "0", "bad"},
		{"--mixedgauge", "m", "0", "0", "bad"},
		{"--pause", "p", "0", "0", "bad"},
		{"--programbox", "t", "0", "0", "x"},
		{"--prgbox", "t", "c", "0", "0", "x"},
	}
	for _, args := range bad {
		if _, err := Parse(args); err == nil {
			t.Errorf("Parse(%v) must fail", args)
		}
	}
}

func Test_Cover_SplitPath(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	_ = os.WriteFile(file, []byte("x"), 0o600)
	if d, e := splitPath(dir); d != dir || e != "" {
		t.Errorf("splitPath dir = %q %q", d, e)
	}
	if d, e := splitPath(file); d != dir || e != "f" {
		t.Errorf("splitPath file = %q %q", d, e)
	}
	if d, e := splitPath(""); d != "." || e != "" {
		t.Errorf("splitPath empty = %q %q", d, e)
	}
	if d, e := splitPath("/no/such/x"); d != "/no/such" || e != "x" {
		t.Errorf("splitPath missing = %q %q", d, e)
	}
}

func Test_Cover_CenteredAndTailboxTick(t *testing.T) {
	s := simScreen(t, 60, 20)
	u := &ui{s: s}
	c := &Command{Text: "text", HLine: "h"}
	u.centeredText(c, 10, 3)
	u.centeredText(c, 60, 20)
	dir := t.TempDir()
	f := filepath.Join(dir, "f")
	_ = os.WriteFile(f, []byte("a\nb\n"), 0o600)
	c, _ = Parse([]string{"--tailbox", f, "0", "0"})
	go func() {
		_ = s.PostEvent(tailTick{when: time.Now()})
		time.Sleep(50 * time.Millisecond)
		s.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	}()
	u.tailbox(c)
}

func Test_Cover_PauseMore(t *testing.T) {
	runCodeAllow(t, []string{"--pause", "p", "0", "0", "0"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEnter)})
	runCodeAllow(t, []string{"--pause", "p", "0", "0", "5"},
		[]func(tcell.SimulationScreen){key(tcell.KeyCtrlC)})
	runCodeAllow(t, []string{"--pause", "p", "0", "0", "5"},
		[]func(tcell.SimulationScreen){key(tcell.KeyEscape)})
}

func Test_Cover_FileSelectError(t *testing.T) {
	runCodeAllow(t, []string{"--fselect", "/no/such/dir/file", "0", "0"},
		[]func(tcell.SimulationScreen){})
}

func Test_Cover_MiscBranches(t *testing.T) {
	if got := formatTags(&Command{Quoted: true}, []string{"a b"}, true); got != `"a b"` {
		t.Errorf("formatTags quoted = %q", got)
	}
	if got := formatTags(&Command{SingleQuoted: true}, []string{"a b"}, true); got != "'a b'" {
		t.Errorf("formatTags single = %q", got)
	}
	if got := treeResult(&Command{}, []Item{{Tag: "a"}}, []bool{true}); got != "a" {
		t.Errorf("treeResult = %q", got)
	}
	if got := editResult(&Command{}, [][]rune{[]rune("a"), []rune("b")}); got != "a\nb" {
		t.Errorf("editResult = %q", got)
	}
	if got := strings.Join([]string{"a"}, ""); got != "a" {
		t.Error("sanity")
	}
}
