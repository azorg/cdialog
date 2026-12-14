// File: "coverage_more_test.go"
// Дополнительное покрытие: текст, время, кавычки, аргументы, ключи.

package cdialog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func Test_Text_Prepare(t *testing.T) {
	cases := []struct {
		name string
		c    Command
		in   string
		want string
	}{
		{"plain", Command{}, "a  b", "a b"},
		{"no-collapse", Command{NoCollapse: true}, "a  b", "a  b"},
		{"trim", Command{Trim: true}, "  a  b  ", "a b"},
		{"cr-wrap", Command{CrWrap: true}, "a\\nb", "a\nb"},
		{"no-nl", Command{NoNlExpand: true}, "a\\nb", "a\\nb"},
		{"real-nl", Command{}, "a\nb", "a b"},
		{"real-nl-cr", Command{CrWrap: true}, "a\nb", "a\nb"},
		{"trim-cr", Command{Trim: true, CrWrap: true}, " a\nb ", "a\nb"},
	}
	for _, tc := range cases {
		if got := prepareText(&tc.c, tc.in); got != tc.want {
			t.Errorf("%s: prepareText(%q)=%q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
	if got := expandTabs(&Command{TabCorrect: true, TabLen: 4}, "a\tb"); got != "a   b" {
		t.Errorf("expandTabs = %q", got)
	}
	if got := expandTabs(&Command{}, "a\tb"); got != "a\tb" {
		t.Errorf("expandTabs off = %q", got)
	}
}

func Test_Text_Strftime(t *testing.T) {
	tm := time.Date(2026, 12, 14, 13, 5, 7, 0, time.Local)
	cases := map[string]string{
		"%Y": "2026", "%y": "26", "%m": "12", "%d": "14", "%e": "14",
		"%H": "13", "%I": "01", "%M": "05", "%S": "07", "%p": "PM",
		"%a": "Mon", "%A": "Monday", "%b": "Dec", "%B": "December",
		"%j": "348", "%w": "1", "%u": "1", "%F": "2026-12-14",
		"%T": "13:05:07", "%R": "13:05", "%D": "12/14/26",
		"%%": "%", "%n": "\n", "%t": "\t", "%Q": "%Q",
	}
	for f, want := range cases {
		if got := strftime(f, tm); got != want {
			t.Errorf("strftime(%q)=%q, want %q", f, got, want)
		}
	}
	if got := strftime("", tm); got != "" {
		t.Errorf("empty format = %q", got)
	}
	for _, f := range []string{"%V", "%U", "%W", "%c", "%x", "%X"} {
		if strftime(f, tm) == "" {
			t.Errorf("strftime(%q) empty", f)
		}
	}
}

func Test_Text_Quotes(t *testing.T) {
	c := &Command{}
	if got := quoteItem(c, "a b"); got != "a b" {
		t.Errorf("quoteItem default = %q", got)
	}
	c.Quoted = true
	if got := quoteItem(c, `a"b`); got != `"a\"b"` {
		t.Errorf("quoteItem quoted = %q", got)
	}
	c.SingleQuoted = true
	if got := quoteItem(c, "a'b"); got != `'a'\''b'` {
		t.Errorf("quoteItem single = %q", got)
	}
	if got := quoteOne(&Command{}, "x"); got != "x" {
		t.Errorf("quoteOne default = %q", got)
	}
	if got := quoteForm(&Command{Quoted: true}, "a b"); got != `"a b"` {
		t.Errorf("quoteForm = %q", got)
	}
	if got := quoteForm(&Command{SingleQuoted: true}, "a b"); got != "a b" {
		t.Errorf("quoteForm single = %q", got)
	}
}

func Test_Helpers(t *testing.T) {
	if hotItems(&Command{Items: []Item{{Tag: "alpha"}, {Tag: "beta"}}}, 'b') != 1 {
		t.Error("hotItems letter")
	}
	if hotItems(&Command{Items: []Item{{Tag: "a"}}}, '2') != -1 {
		t.Error("hotItems digit out of range")
	}
	if hotItems(&Command{NoHotList: true, Items: []Item{{Tag: "a"}}}, 'a') != -1 {
		t.Error("hotItems disabled")
	}
	if hotItems(&Command{NoTags: true, Items: []Item{{Tag: "t", Desc: "desc"}}}, 'd') != 0 {
		t.Error("hotItems no-tags")
	}
	if moveFocus(-1, 2, false) != 0 || moveFocus(0, 2, false) != 1 ||
		moveFocus(1, 2, false) != -1 || moveFocus(-1, 2, true) != 1 ||
		moveFocus(0, 2, true) != -1 {
		t.Error("moveFocus")
	}
	if moveButtons(0, 3, false) != 1 || moveButtons(0, 3, true) != 2 ||
		moveButtons(-1, 0, false) != -1 {
		t.Error("moveButtons")
	}
	if statusPart(&Command{}, "x") != "" || statusPart(&Command{HelpStatus: true}, "x") != " x" {
		t.Error("statusPart")
	}
	if abs(-3) != 3 || abs(2) != 2 {
		t.Error("abs")
	}
	if sliceRunes("abc", 1) != "bc" || sliceRunes("abc", 0) != "abc" ||
		sliceRunes("abc", 9) != "abc" {
		t.Error("sliceRunes")
	}
	if scrollTop(5, 0, 3) != 3 || scrollTop(0, 5, 3) != 0 {
		t.Error("scrollTop")
	}
	if weekStart(&Command{}) != 0 || weekStart(&Command{WeekStart: "Mo"}) != 1 ||
		weekStart(&Command{WeekStart: "3"}) != 3 ||
		weekStart(&Command{WeekStart: "locale"}) != 0 {
		t.Error("weekStart")
	}
	if findLine([]string{"a", "B", "c"}, "b", 0, 1) != 1 {
		t.Error("findLine")
	}
	if findLine([]string{"a"}, "z", 0, 1) != -1 {
		t.Error("findLine miss")
	}
	if sliceCells("abcdef", 2) != "cdef" || sliceCells("a", 2) != "" {
		t.Error("sliceCells")
	}
}

func Test_Trace_And_KeyCode(t *testing.T) {
	keys := []tcell.Key{tcell.KeyEnter, tcell.KeyTab, tcell.KeyEscape,
		tcell.KeyCtrlC, tcell.KeyBackspace, tcell.KeyBackspace2,
		tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight,
		tcell.KeyHome, tcell.KeyEnd, tcell.KeyPgUp, tcell.KeyPgDn,
		tcell.KeyDelete, tcell.KeyInsert, tcell.KeyBacktab,
		tcell.KeyF1, tcell.KeyF2, tcell.KeyF3, tcell.KeyF4, tcell.KeyF5,
		tcell.KeyF6, tcell.KeyF7, tcell.KeyF8, tcell.KeyF9, tcell.KeyF10}
	for _, k := range keys {
		if keyCode(tcell.NewEventKey(k, 0, tcell.ModNone)) == 0 {
			t.Errorf("keyCode(%v)=0", k)
		}
	}
	if keyCode(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone)) != 'x' {
		t.Error("keyCode rune")
	}
	dir := t.TempDir()
	f := filepath.Join(dir, "trace")
	c := &Command{TraceFile: f, RawArgs: []string{"--menu", "m"}}
	u := &ui{}
	u.startTrace(c)
	u.tracef("test %d", 1)
	u.stopTrace()
	data, err := os.ReadFile(f)
	if err != nil || !strings.Contains(string(data), "test 1") {
		t.Fatalf("trace: %v %q", err, data)
	}
	u.startTrace(&Command{})
	u.stopTrace()
}

func Test_Args_Errors(t *testing.T) {
	bad := [][]string{
		{"--menu", "m", "0", "0"},
		{"--checklist", "c", "0", "0", "0", "a"},
		{"--radiolist", "r", "0", "0", "0", "a", "b", "bad"},
		{"--inputbox", "i", "0"},
		{"--inputbox", "i", "x", "0"},
		{"--yesno", "y", "0"},
		{"--form", "f", "0", "0", "0", "a"},
		{"--mixedform", "f", "0", "0", "0", "a", "1", "1", "v", "1", "1", "1", "1", "x"},
		{"--textbox", "f", "0"},
		{"--gauge", "g", "0"},
		{"--pause", "p", "0", "0"},
		{"--rangebox", "r", "0", "0", "0", "1"},
		{"--calendar", "c", "0"},
		{"--timebox", "t", "0"},
		{"--programbox", "0"},
		{"--prgbox", "cmd", "0"},
		{"--buildlist", "b", "0", "0", "0", "a"},
		{"--treeview", "t", "0", "0", "0", "a"},
		{"--mixedgauge", "m", "0", "0"},
		{"--title"},
		{"--begin", "1"},
		{"--badopt"},
	}
	for _, args := range bad {
		if _, err := Parse(args); err == nil {
			t.Errorf("Parse(%v) must fail", args)
		}
	}
	if _, err := Parse([]string{}); err == nil {
		t.Error("empty args must fail")
	}
	if _, err := Parse([]string{"--"}); err == nil {
		t.Error("lone -- must fail")
	}
	if _, err := Parse([]string{"--and-widget", "--menu", "m", "0", "0", "0", "a", "b"}); err == nil {
		t.Error("leading --and-widget must fail")
	}
}

func Test_Args_OptionalForms(t *testing.T) {
	c := parseOne(t, "--calendar", "c", "0", "0", "-1", "-1", "-1")
	if c.Day != -1 || c.Month != -1 || c.Year != -1 {
		t.Fatalf("calendar negatives: %+v", c)
	}
	c = parseOne(t, "--timebox", "t", "0", "0", "-1", "-1", "-1")
	if c.Hour != -1 {
		t.Fatalf("timebox negatives: %+v", c)
	}
	c = parseOne(t, "--inputbox", "i", "0", "0", "--strange")
	if c.Init != "--strange" {
		t.Fatalf("init option-like: %q", c.Init)
	}
	c = parseOne(t, "--menu", "m", "0", "0", "0", "--", "--tag", "desc")
	if len(c.Items) != 1 || c.Items[0].Tag != "--tag" {
		t.Fatalf("-- escape item: %+v", c.Items)
	}
}

func Test_PrintText_Variants(t *testing.T) {
	for _, w := range []int{0, 5, 20} {
		c := &Command{PrintText: "a b c", PrintTextW: w}
		if printText(c, false) == "" || printText(c, true) == "" {
			t.Errorf("printText width %d empty", w)
		}
	}
}
