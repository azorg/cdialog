// File: "options_test.go"
// Разбор всех общих опций dialog и совместимых синонимов.

package cdialog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func parseOne(t *testing.T, args ...string) *Command {
	t.Helper()
	c, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse(%v): %v", args, err)
	}
	return c
}

// spec: REQ-CLI-001, INV-006
func Test_Options_Values(t *testing.T) {
	base := []string{"--menu", "m", "0", "0", "0", "a", "one"}
	cases := []struct {
		name string
		args []string
		ok   func(*Command) bool
	}{
		{"title", []string{"--title", "T"}, func(c *Command) bool { return c.Title == "T" }},
		{"backtitle", []string{"--backtitle", "B"}, func(c *Command) bool { return c.BackTitle == "B" }},
		{"begin", []string{"--begin", "3", "4"}, func(c *Command) bool { return c.BeginY == 3 && c.BeginX == 4 && c.BeginSet }},
		{"aspect", []string{"--aspect", "7"}, func(c *Command) bool { return c.Aspect == 7 }},
		{"ok-label", []string{"--ok-label", "Next"}, func(c *Command) bool { return c.OKLabel == "Next" }},
		{"cancel-label", []string{"--cancel-label", "Back"}, func(c *Command) bool { return c.CancelLabel == "Back" }},
		{"yes-label", []string{"--yes-label", "Y"}, func(c *Command) bool { return c.YesLabel == "Y" }},
		{"no-label", []string{"--no-label", "N"}, func(c *Command) bool { return c.NoLabel == "N" }},
		{"exit-label", []string{"--exit-label", "Quit"}, func(c *Command) bool { return c.ExitLabel == "Quit" }},
		{"extra", []string{"--extra-button", "--extra-label", "More"}, func(c *Command) bool { return c.ExtraButton && c.ExtraLabel == "More" }},
		{"extra-implies", []string{"--extra-label", "More"}, func(c *Command) bool { return c.ExtraButton && c.ExtraLabel == "More" }},
		{"help-button", []string{"--help-button", "--help-label", "?"}, func(c *Command) bool { return c.HelpButton && c.HelpLabel == "?" }},
		{"help-status", []string{"--help-status"}, func(c *Command) bool { return c.HelpStatus }},
		{"help-tags", []string{"--help-tags"}, func(c *Command) bool { return c.HelpTags }},
		{"hfile", []string{"--hfile", "f"}, func(c *Command) bool { return c.HFile == "f" }},
		{"hline", []string{"--hline", "h"}, func(c *Command) bool { return c.HLine == "h" }},
		{"default-item", []string{"--default-item", "a"}, func(c *Command) bool { return c.DefaultItem == "a" }},
		{"default-button", []string{"--default-button", "Help"}, func(c *Command) bool { return c.DefaultButton == "help" }},
		{"defaultno", []string{"--defaultno"}, func(c *Command) bool { return c.DefaultNo }},
		{"date-format", []string{"--date-format", "%Y"}, func(c *Command) bool { return c.DateFmt == "%Y" }},
		{"time-format", []string{"--time-format", "%H"}, func(c *Command) bool { return c.TimeFmt == "%H" }},
		{"week-start", []string{"--week-start", "Mo"}, func(c *Command) bool { return c.WeekStart == "Mo" }},
		{"iso-week", []string{"--iso-week"}, func(c *Command) bool { return c.ISOWeek }},
		{"max-input", []string{"--max-input", "7"}, func(c *Command) bool { return c.MaxInput == 7 }},
		{"insecure", []string{"--insecure"}, func(c *Command) bool { return c.Insecure }},
		{"no-items", []string{"--no-items"}, func(c *Command) bool { return c.NoItems }},
		{"no-tags", []string{"--no-tags"}, func(c *Command) bool { return c.NoTags }},
		{"no-hot-list", []string{"--no-hot-list"}, func(c *Command) bool { return c.NoHotList }},
		{"visit-items", []string{"--visit-items"}, func(c *Command) bool { return c.VisitItems }},
		{"no-ok", []string{"--no-ok"}, func(c *Command) bool { return c.NoOK }},
		{"no-cancel", []string{"--no-cancel"}, func(c *Command) bool { return c.NoCancel }},
		{"no-collapse", []string{"--no-collapse"}, func(c *Command) bool { return c.NoCollapse }},
		{"cr-wrap", []string{"--cr-wrap"}, func(c *Command) bool { return c.CrWrap }},
		{"no-nl-expand", []string{"--no-nl-expand"}, func(c *Command) bool { return c.NoNlExpand }},
		{"trim", []string{"--trim"}, func(c *Command) bool { return c.Trim }},
		{"tab-correct", []string{"--tab-correct"}, func(c *Command) bool { return c.TabCorrect }},
		{"tab-len", []string{"--tab-len", "4"}, func(c *Command) bool { return c.TabLen == 4 }},
		{"colors", []string{"--colors"}, func(c *Command) bool { return c.Colors }},
		{"color-mode", []string{"--color-mode", "2"}, func(c *Command) bool { return c.ColorMode == 2 }},
		{"column-separator", []string{"--column-separator", ":"}, func(c *Command) bool { return c.ColumnSep == ":" }},
		{"no-lines", []string{"--no-lines"}, func(c *Command) bool { return c.NoLines }},
		{"scrollbar", []string{"--scrollbar"}, func(c *Command) bool { return c.Scrollbar }},
		{"cursor-off-label", []string{"--cursor-off-label"}, func(c *Command) bool { return c.CursorOffLabel }},
		{"erase-on-exit", []string{"--erase-on-exit"}, func(c *Command) bool { return c.EraseOnExit }},
		{"keep-tite", []string{"--keep-tite"}, func(c *Command) bool { return c.KeepTite }},
		{"keep-window", []string{"--keep-window"}, func(c *Command) bool { return c.KeepWindow }},
		{"no-mouse", []string{"--no-mouse"}, func(c *Command) bool { return c.NoMouse }},
		{"no-shadow", []string{"--no-shadow"}, func(c *Command) bool { return c.NoShadow }},
		{"size-err", []string{"--size-err"}, func(c *Command) bool { return c.SizeErr }},
		{"clear", []string{"--clear"}, func(c *Command) bool { return c.Clear }},
		{"sleep", []string{"--sleep", "2"}, func(c *Command) bool { return c.Sleep == 2 }},
		{"timeout", []string{"--timeout", "3"}, func(c *Command) bool { return c.Timeout == 3 }},
		{"last-key", []string{"--last-key"}, func(c *Command) bool { return c.LastKey }},
		{"trace", []string{"--trace", "tr"}, func(c *Command) bool { return c.TraceFile == "tr" }},
		{"stdout", []string{"--stdout"}, func(c *Command) bool { return c.Stdout && c.OutputFD == 1 }},
		{"stderr", []string{"--stderr"}, func(c *Command) bool { return !c.Stdout && c.OutputFD == 2 }},
		{"output-fd", []string{"--output-fd", "3"}, func(c *Command) bool { return c.OutputFD == 3 }},
		{"input-fd", []string{"--input-fd", "4"}, func(c *Command) bool { return c.InputFD == 4 }},
		{"separate", []string{"--separate-output"}, func(c *Command) bool { return c.Separate }},
		{"output-separator", []string{"--output-separator", ":"}, func(c *Command) bool { return c.OutputSeparator == ":" && c.OutputSeparatorSet }},
		{"separate-widget", []string{"--separate-widget", "::"}, func(c *Command) bool { return c.SeparateWidget == "::" }},
		{"quoted", []string{"--quoted"}, func(c *Command) bool { return c.Quoted }},
		{"single-quoted", []string{"--single-quoted"}, func(c *Command) bool { return c.SingleQuoted }},
		{"reorder", []string{"--reorder"}, func(c *Command) bool { return c.Reorder }},
		{"ignore", []string{"--ignore"}, func(c *Command) bool { return c.Ignore }},
		{"args", []string{"--args"}, func(c *Command) bool { return c.Args }},
	}
	for _, tc := range cases {
		args := append(append([]string{}, tc.args...), base...)
		c := parseOne(t, args...)
		if !tc.ok(c) {
			t.Errorf("%s: option not applied", tc.name)
		}
	}
}

// spec: REQ-CLI-001, INV-006
func Test_Options_Aliases(t *testing.T) {
	c := parseOne(t, "--nocancel", "--noitem", "--notags", "--scrolltext",
		"--menu", "m", "0", "0", "0", "a", "one")
	if !c.NoCancel || !c.NoItems || !c.NoTags || !c.Scrollbar {
		t.Fatalf("aliases not applied: %+v", c)
	}
	c = parseOne(t, "--ok-button", "Y", "--cancel-button", "N",
		"--yes-button", "Yes2", "--no-button", "No2", "--menu", "m", "0", "0", "0", "a", "one")
	if c.OKLabel != "Y" || c.CancelLabel != "N" || c.YesLabel != "Yes2" || c.NoLabel != "No2" {
		t.Fatalf("button aliases: %+v", c)
	}
	c = parseOne(t, "--separator", "--menu", "m", "0", "0", "0", "a", "one")
	if !c.Separate {
		t.Fatal("--separator must map to --separate-output")
	}
}

// spec: INV-007
func Test_Parse_Chain(t *testing.T) {
	c, err := Parse([]string{"--stdout", "--menu", "m", "0", "0", "0", "a", "one",
		"--and-widget", "--inputbox", "i", "0", "0", "x"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Next == nil || c.Next.Kind != KindInput || c.Next.Init != "x" {
		t.Fatalf("chain = %+v next=%+v", c, c.Next)
	}
	// Неявная цепочка.
	c, err = Parse([]string{"--menu", "m", "0", "0", "0", "a", "one",
		"--yesno", "q", "0", "0"})
	if err != nil || c.Next == nil || c.Next.Kind != KindYesNo {
		t.Fatalf("implicit chain: %+v err=%v", c, err)
	}
}

// spec: REQ-CLI-002
func Test_Parse_Unknown(t *testing.T) {
	if _, err := Parse([]string{"--badopt", "--menu", "m", "0", "0", "0", "a", "one"}); err == nil {
		t.Fatal("unknown option must fail")
	}
	c := parseOne(t, "--ignore", "--badopt", "--menu", "m", "0", "0", "0", "a", "one")
	if c.Kind != KindMenu {
		t.Fatalf("ignore: kind=%v", c.Kind)
	}
}

// spec: REQ-CLI-005
func Test_Parse_File(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "args.txt")
	_ = os.WriteFile(f, []byte(`--stdout --menu "m m" 0 0 0 a "one two"`), 0o600)
	c := parseOne(t, "--file", f)
	if c.Kind != KindMenu || !c.Stdout || c.Text != "m m" || c.Items[0].Desc != "one two" {
		t.Fatalf("file: %+v", c)
	}
}

// spec: INV-006
func Test_Parse_ListForms(t *testing.T) {
	c := parseOne(t, "--no-items", "--menu", "m", "0", "0", "0", "a", "b")
	if len(c.Items) != 2 || c.Items[0].Tag != "a" || c.Items[1].Tag != "b" {
		t.Fatalf("no-items menu: %+v", c.Items)
	}
	c = parseOne(t, "--no-items", "--checklist", "c", "0", "0", "0", "a", "on")
	if len(c.Items) != 1 || !c.Items[0].On || c.Items[0].Desc != "" {
		t.Fatalf("no-items checklist: %+v", c.Items)
	}
	c = parseOne(t, "--item-help", "--menu", "m", "0", "0", "0", "a", "one", "help")
	if len(c.Items) != 1 || c.Items[0].Help != "help" {
		t.Fatalf("item-help menu: %+v", c.Items)
	}
	c = parseOne(t, "--item-help", "--checklist", "c", "0", "0", "0", "a", "one", "on", "help")
	if len(c.Items) != 1 || !c.Items[0].On || c.Items[0].Help != "help" {
		t.Fatalf("item-help checklist: %+v", c.Items)
	}
	// --no-items игнорируется, если задан --no-tags (как в dialog).
	c = parseOne(t, "--no-items", "--no-tags", "--menu", "m",
		"0", "0", "0", "t1", "one", "t2", "two")
	if len(c.Items) != 2 || c.Items[0].Tag != "t1" || c.Items[0].Desc != "one" {
		t.Fatalf("no-items+no-tags: %+v", c.Items)
	}
}

// spec: INV-006
func Test_Parse_BoxForms(t *testing.T) {
	c := parseOne(t, "--programbox", "0", "0")
	if c.Kind != KindProgramBox || c.Height != 0 || c.Width != 0 || c.Text != "" {
		t.Fatalf("programbox 2 args: %+v", c)
	}
	c = parseOne(t, "--programbox", "cap", "8", "40")
	if c.Text != "cap" || c.Height != 8 || c.Width != 40 {
		t.Fatalf("programbox 3 args: %+v", c)
	}
	c = parseOne(t, "--prgbox", "echo hi", "0", "0")
	if c.Cmd != "echo hi" || c.Text != "" {
		t.Fatalf("prgbox 3 args: %+v", c)
	}
	c = parseOne(t, "--prgbox", "cap", "echo hi", "0", "0")
	if c.Cmd != "echo hi" || c.Text != "cap" {
		t.Fatalf("prgbox 4 args: %+v", c)
	}
	c = parseOne(t, "--calendar", "c", "0", "0")
	if c.Day != 0 || c.Month != 0 || c.Year != 0 {
		t.Fatalf("calendar optional: %+v", c)
	}
	c = parseOne(t, "--timebox", "t", "0", "0")
	if c.Hour != 0 || c.Minute != 0 || c.Second != 0 {
		t.Fatalf("timebox optional: %+v", c)
	}
	c = parseOne(t, "--form", "f", "0", "0", "0", "A:", "1", "1", "x", "1", "10", "10", "0")
	if c.Fields[0].ILen != 10 {
		t.Fatalf("ilen=0 must become flen: %+v", c.Fields[0])
	}
}

// spec: INV-006
func Test_Parse_SpecialModes(t *testing.T) {
	for _, args := range [][]string{
		{"--help"}, {"--version"}, {"--print-maxsize"}, {"--print-version"},
		{"--print-text-only", "x", "0", "0"},
		{"--print-text-size", "x", "0", "0"},
		{"--create-rc", "f"}, {"--args"},
	} {
		c, err := Parse(args)
		if err != nil {
			t.Fatalf("Parse(%v): %v", args, err)
		}
		if c.Kind != KindNone {
			t.Fatalf("Parse(%v): kind=%v", args, c.Kind)
		}
	}
}

// spec: INV-006
func Test_Options_DIALOGOPTS(t *testing.T) {
	t.Setenv("DIALOGOPTS", "--title from-env --no-cancel")
	c := parseOne(t, "--menu", "m", "0", "0", "0", "a", "one")
	if c.Title != "from-env" || !c.NoCancel {
		t.Fatalf("DIALOGOPTS not applied: %+v", c)
	}
}

// spec: INV-008
func Test_EnvCode(t *testing.T) {
	t.Setenv("DIALOG_OK", "42")
	if got := envCode(&Command{}, 0); got != 42 {
		t.Fatalf("DIALOG_OK = %d, want 42", got)
	}
	t.Setenv("DIALOG_CANCEL", "43")
	if got := envCode(&Command{}, 1); got != 43 {
		t.Fatalf("DIALOG_CANCEL = %d, want 43", got)
	}
	t.Setenv("DIALOG_ITEM_HELP", "4")
	if got := envCode(&Command{ItemHelp: true}, 2); got != 4 {
		t.Fatalf("DIALOG_ITEM_HELP = %d, want 4", got)
	}
	t.Setenv("DIALOG_TIMEOUT", "5")
	if got := envCode(&Command{TimeoutHit: true}, 255); got != 5 {
		t.Fatalf("DIALOG_TIMEOUT = %d, want 5", got)
	}
}

func Test_FormatTags(t *testing.T) {
	c := &Command{}
	if got := formatTags(c, []string{"a", "b c"}, true); got != `a "b c"` {
		t.Fatalf("default tags = %q", got)
	}
	c.Separate = true
	if got := formatTags(c, []string{"a", "b c"}, true); got != "a\nb c\n" {
		t.Fatalf("separate tags = %q", got)
	}
	c.Separate, c.OutputSeparatorSet, c.OutputSeparator = false, true, ","
	if got := formatTags(c, []string{"a", "b"}, true); got != ",a,b" {
		t.Fatalf("output separator = %q", got)
	}
	c.SingleQuoted = true
	c.OutputSeparatorSet = false
	if got := formatTags(c, []string{"a b"}, true); got != "'a b'" {
		t.Fatalf("single quote = %q", got)
	}
}

func Test_PrintTextFormat(t *testing.T) {
	c := &Command{PrintText: "a b c", PrintTextW: 5}
	if got := printText(c, false); got != "a\nb\nc\na b c" {
		t.Fatalf("print-text-only = %q", got)
	}
	if got := printText(c, true); !strings.HasPrefix(got, "3 ") {
		t.Fatalf("print-text-size = %q", got)
	}
}

// EOF: "options_test.go"
