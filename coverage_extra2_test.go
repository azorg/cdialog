// File: "coverage_extra2_test.go"
// Покрытие Run/Execute/спецрежимов, gauge, потоков и разбора.

package cdialog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func captureOut(t *testing.T, file **os.File, out **os.File, f func()) (string, string) {
	t.Helper()
	r1, w1, _ := os.Pipe()
	r2, w2, _ := os.Pipe()
	old1, old2 := *file, *out
	*file, *out = w1, w2
	f()
	*file, *out = old1, old2
	_ = w1.Close()
	_ = w2.Close()
	b1, _ := ioReadAll(r1)
	b2, _ := ioReadAll(r2)
	_ = r1.Close()
	_ = r2.Close()
	return string(b1), string(b2)
}

func ioReadAll(r *os.File) ([]byte, error) {
	var b []byte
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		b = append(b, buf[:n]...)
		if err != nil {
			return b, nil
		}
	}
}

func Test_Cover_RunSpecialModes(t *testing.T) {
	if code := Run(nil); code != 255 {
		t.Fatalf("Run(nil)=%d", code)
	}
	stdout, _ := captureOut(t, &os.Stdout, &os.Stderr, func() {
		if code := Run(&Command{Help: true}); code != 0 {
			t.Fatalf("help code=%d", code)
		}
	})
	if !strings.Contains(stdout, "Usage:") {
		t.Fatalf("help output: %q", stdout)
	}
	stdout, _ = captureOut(t, &os.Stdout, &os.Stderr, func() {
		Run(&Command{Version: true})
	})
	if !strings.Contains(stdout, "Version:") {
		t.Fatalf("version output: %q", stdout)
	}
	stdout, stderr := captureOut(t, &os.Stdout, &os.Stderr, func() {
		Run(&Command{Kind: KindNone})
	})
	if stdout != "" || stderr != "" {
		t.Fatalf("none output: %q %q", stdout, stderr)
	}
	dir := t.TempDir()
	outFile := func() (*os.File, func() string) {
		f, err := os.CreateTemp(dir, "out")
		if err != nil {
			t.Fatal(err)
		}
		return f, func() string {
			_ = f.Close()
			b, _ := os.ReadFile(f.Name())
			return string(b)
		}
	}
	f1, read1 := outFile()
	Run(&Command{PrintVersion: true, Kind: KindNone, OutputFD: int(f1.Fd())})
	if out := read1(); !strings.Contains(out, "Version:") {
		t.Fatalf("print-version output: %q", out)
	}
	f2, read2 := outFile()
	Run(&Command{PrintMaxSize: true, OutputFD: int(f2.Fd())})
	if out := read2(); !strings.Contains(out, "MaxSize:") {
		t.Fatalf("maxsize output: %q", out)
	}
	f3, read3 := outFile()
	Run(&Command{PrintTextOnly: true, PrintText: "a b", PrintTextW: 10, OutputFD: int(f3.Fd())})
	if out := read3(); !strings.Contains(out, "a b") {
		t.Fatalf("print-text output: %q", out)
	}
	f4, read4 := outFile()
	Run(&Command{PrintTextSize: true, PrintText: "a b", PrintTextW: 10, OutputFD: int(f4.Fd())})
	if out := read4(); out == "" {
		t.Fatal("print-text-size empty")
	}
	rc := filepath.Join(dir, "rc")
	if code := Run(&Command{CreateRC: rc}); code != 0 {
		t.Fatalf("create-rc code=%d", code)
	}
	if _, err := os.Stat(rc); err != nil {
		t.Fatalf("create-rc: %v", err)
	}
	_, stderr = captureOut(t, &os.Stdout, &os.Stderr, func() {
		Run(&Command{Args: true, Kind: KindNone, RawArgs: []string{"--help"}})
	})
	if !strings.Contains(stderr, "Showing arguments") {
		t.Fatalf("args output: %q", stderr)
	}
	if code := Run(&Command{CreateRC: filepath.Join(dir, "missing", "rc")}); code != 255 {
		t.Fatalf("bad create-rc code=%d", code)
	}
}

func Test_Cover_ExecuteAndEnv(t *testing.T) {
	if _, code, err := Execute(nil); code != 255 || err == nil {
		t.Fatal("Execute(nil)")
	}
	if _, code, err := Execute(&Command{Help: true}); code != 2 || err == nil {
		t.Fatal("Execute(help)")
	}
	t.Setenv("TERM", "dumb")
	if _, code, err := Execute(&Command{Kind: KindMenu}); code != 255 || err == nil {
		t.Fatal("Execute(dumb)")
	}
	for code, name := range map[int]string{0: "DIALOG_OK", 1: "DIALOG_CANCEL",
		2: "DIALOG_HELP", 3: "DIALOG_EXTRA", 255: "DIALOG_ESC"} {
		t.Setenv(name, "77")
		if got := envCode(&Command{}, code); got != 77 {
			t.Errorf("env %s: %d", name, got)
		}
	}
	t.Setenv("DIALOG_TIMEOUT", "88")
	if got := envCode(&Command{}, 5); got != 88 {
		t.Errorf("env timeout: %d", got)
	}
}

func Test_Cover_GaugeProtocol(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	s := tcell.NewSimulationScreen("UTF-8")
	_ = s.Init()
	u := &ui{s: s}
	go func() {
		_, _ = w.WriteString("XXX\n20\nhello\nXXX\n80\n100\n")
		_ = w.Close()
	}()
	u.readGauge(r)
	_ = r.Close()
}

func Test_Cover_StreamKeys(t *testing.T) {
	for _, s := range [][]func(tcell.SimulationScreen){
		{key(tcell.KeyUp), key(tcell.KeyDown), key(tcell.KeyPgUp), key(tcell.KeyPgDn),
			key(tcell.KeyEnter)},
		{key(tcell.KeyEscape)},
		{key(tcell.KeyCtrlC)},
	} {
		c, _ := Parse([]string{"--programbox", "p", "0", "0"})
		c.Input = strings.NewReader("a\nb\nc\n")
		_, code := runSim(t, c, s...)
		if code != 0 && code != 130 && code != 255 {
			t.Fatalf("stream code=%d", code)
		}
	}
}

func Test_Cover_NamesAndAliases(t *testing.T) {
	for k := KindMenu; k <= KindNone; k++ {
		if widgetName(k) == "" {
			t.Fatalf("widgetName(%d) empty", k)
		}
	}
	for _, s := range []string{"--guage", "--nocancel", "--noitem", "--notags",
		"--ok-button", "--cancel-button", "--yes-button", "--no-button",
		"--topleft", "--scrolltext", "--separator"} {
		if canonicalOption(s) == s {
			t.Errorf("canonicalOption(%q) unchanged", s)
		}
	}
	for _, s := range []string{"--help", "--version", "--title", "--no-kill",
		"--shadow", "--cancel", "--collapse", "--hot-list", "--items",
		"--kill", "--lines", "--mouse", "--nl-expand", "--ok", "--tags",
		"--beep", "--beep-after", "--fb", "--fullbutton", "--fixed-font",
		"--icon", "--screen-center", "--auto-placement", "--allow-close",
		"--no-close", "--under-mouse", "--wmclass", "--keep-colors",
		"--smooth", "--no-cr-wrap"} {
		if !isKnownOption(s) {
			t.Errorf("isKnownOption(%q)=false", s)
		}
	}
	if isKnownOption("--badopt") || isKnownOption("-x") {
		t.Error("unknown option recognized")
	}
}

func Test_Cover_ShortsAndFiles(t *testing.T) {
	forms := [][]string{
		{"--programbox", "0", "0"},
		{"--progressbox", "cap", "0", "0"},
		{"--prgbox", "echo x", "0", "0"},
		{"--prgbox", "cap", "echo x", "0", "0"},
		{"--gauge", "g", "0", "0"},
		{"--calendar", "c", "0", "0"},
		{"--timebox", "t", "0", "0"},
		{"--inputbox", "i", "0", "0"},
		{"--passwordbox", "p", "0", "0"},
		{"--yesno", "y", "0", "0"},
		{"--infobox", "i", "0", "0"},
		{"--msgbox", "m", "0", "0"},
		{"--pause", "p", "0", "0", "0"},
	}
	for _, args := range forms {
		if _, err := Parse(args); err != nil {
			t.Errorf("Parse(%v): %v", args, err)
		}
	}
	dir := t.TempDir()
	f := filepath.Join(dir, "args")
	_ = os.WriteFile(f, []byte(`--menu "m m" 0 0 0 a "one two"`), 0o600)
	if c, err := Parse([]string{"--file", f}); err != nil || c.Text != "m m" {
		t.Fatalf("file: %v %+v", err, c)
	}
	if _, err := Parse([]string{"--file", filepath.Join(dir, "no")}); err == nil {
		t.Error("missing --file must fail")
	}
	// --file &FD
	pr, pw, _ := os.Pipe()
	fd := int(pr.Fd())
	_, _ = pw.WriteString("--menu m 0 0 0 a b\n")
	_ = pw.Close()
	if c, err := Parse([]string{"--file", "&" + itoa(fd)}); err != nil || c.Kind != KindMenu {
		t.Fatalf("file fd: %v %+v", err, c)
	}
	_ = pr.Close()
	// --print-text с необязательными числами и без них.
	if c, err := Parse([]string{"--print-text-only", "x"}); err != nil || c.PrintTextW != 0 {
		t.Fatalf("print-text no dims: %v", err)
	}
	if c, err := Parse([]string{"--print-text-size", "x", "2", "8"}); err != nil || c.PrintTextH != 2 {
		t.Fatalf("print-text dims: %v", err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func Test_Cover_TimeoutAndLastKey(t *testing.T) {
	c, _ := Parse([]string{"--timeout", "1", "--menu", "m", "0", "0", "0", "a", "one"})
	start := time.Now()
	_, code := runSim(t, c)
	if code != 255 {
		t.Fatalf("timeout code=%d", code)
	}
	if time.Since(start) < 900*time.Millisecond {
		t.Fatal("timeout fired too early")
	}
	c, _ = Parse([]string{"--last-key", "--menu", "m", "0", "0", "0", "a", "one"})
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || !strings.Contains(res, "10") {
		t.Fatalf("last-key = %q,%d", res, code)
	}
}
