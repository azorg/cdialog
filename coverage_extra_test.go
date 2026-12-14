// File: "coverage_extra_test.go"

package cdialog

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// capture перехватывает stdout/stderr вокруг fn.
func capture(t *testing.T, fn func()) (string, string) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = wOut, wErr
	defer func() { os.Stdout, os.Stderr = oldOut, oldErr }()
	fn()
	_ = wOut.Close()
	_ = wErr.Close()
	out, _ := io.ReadAll(rOut)
	errb, _ := io.ReadAll(rErr)
	_ = rOut.Close()
	_ = rErr.Close()
	return string(out), string(errb)
}

// spec: REQ-CLI-002
func Test_Run_Help(t *testing.T) {
	var code int
	out, _ := capture(t, func() { code = Run(&Command{Help: true}) })
	if code != 0 {
		t.Fatalf("Run(help) code = %d, want 0", code)
	}
	if !strings.Contains(out, "Usage:") {
		t.Fatalf("help output missing Usage: %q", out)
	}
}

// spec: REQ-CLI-002
func Test_Run_Version(t *testing.T) {
	var code int
	out, _ := capture(t, func() { code = Run(&Command{Version: true}) })
	if code != 0 {
		t.Fatalf("Run(version) code = %d, want 0", code)
	}
	if !strings.Contains(out, "Version: ") {
		t.Fatalf("version output = %q", out)
	}
}

// spec: REQ-CLI-003, INV-003
func Test_Run_DumbTERM_Extra(t *testing.T) {
	t.Setenv("TERM", "dumb")
	var code int
	_, errb := capture(t, func() {
		code = Run(&Command{Kind: KindYesNo, Text: "x", Height: 5, Width: 20})
	})
	if code != 255 {
		t.Fatalf("Run(dumb) code = %d, want 255", code)
	}
	if !strings.Contains(errb, ErrNoTTY.Error()) {
		t.Fatalf("stderr = %q, want ErrNoTTY", errb)
	}
}

// spec: REQ-API-001
func Test_Progress_PublicErrors(t *testing.T) {
	if code, err := Progress(context.Background(), nil, nil); code != 255 || !errors.Is(err, ErrNilCommand) {
		t.Fatalf("Progress(nil) = %d,%v; want 255,ErrNilCommand", code, err)
	}
	c := &Command{Kind: KindGauge, Text: "x", Height: 5, Width: 20}
	if code, err := Progress(context.Background(), c, nil); code != 0 || err != nil {
		t.Fatalf("Progress(nil updates) = %d,%v; want 0,nil", code, err)
	}
	t.Setenv("TERM", "dumb")
	if code, err := Progress(context.Background(), c, make(chan int)); code != 255 || !errors.Is(err, ErrNoTTY) {
		t.Fatalf("Progress(dumb) = %d,%v; want 255,ErrNoTTY", code, err)
	}
}

// spec: REQ-UI-004
func Test_ReadGauge_ClampsAndSkipsBadLines(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	u := &ui{s: s}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString("50\nbad\n-3\n140\n\n"); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	u.readGauge(r)
	_ = r.Close()

	want := []int{50, 0, 100}
	got := make([]int, 0, 3)
	for i := 0; i < 4; i++ {
		ev := s.PollEvent()
		ge, ok := ev.(gaugeEvent)
		if !ok {
			t.Fatalf("event %d = %T, want gaugeEvent", i, ev)
		}
		if ge.done {
			if i != 3 {
				t.Fatalf("done at event %d, want 3", i)
			}
			break
		}
		got = append(got, ge.pct)
	}
	if len(got) != len(want) {
		t.Fatalf("pcts = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pcts = %v, want %v", got, want)
		}
	}
}

// spec: REQ-API-001
func Test_Execute_ErrorBranches(t *testing.T) {
	if _, code, err := Execute(nil); code != 255 || !errors.Is(err, ErrNilCommand) {
		t.Fatalf("Execute(nil) = %d,%v", code, err)
	}
	if _, code, err := Execute(&Command{Help: true}); code != 2 || !errors.Is(err, ErrNotWidget) {
		t.Fatalf("Execute(help) = %d,%v", code, err)
	}
	t.Setenv("TERM", "dumb")
	if _, code, err := Execute(&Command{Kind: KindYesNo, Text: "x", Height: 5, Width: 20}); code != 255 || !errors.Is(err, ErrNoTTY) {
		t.Fatalf("Execute(dumb) = %d,%v", code, err)
	}
}

// spec: REQ-API-001
func Test_Progress_ScreenUnavailable(t *testing.T) {
	t.Setenv("TERM", "definitely-not-a-terminal")
	c := &Command{Kind: KindGauge, Text: "x", Height: 5, Width: 20}
	u := make(chan int)
	defer close(u)
	code, err := Progress(context.Background(), c, u)
	if code != 255 || err == nil {
		t.Fatalf("Progress(bad TERM) = %d,%v; want 255,error", code, err)
	}
}

// spec: REQ-API-001
func Test_Run_ScreenUnavailable(t *testing.T) {
	t.Setenv("TERM", "definitely-not-a-terminal")
	var code int
	_, errb := capture(t, func() {
		code = Run(&Command{Kind: KindYesNo, Text: "x", Height: 5, Width: 20})
	})
	if code != 255 {
		t.Fatalf("Run(bad TERM) code = %d, want 255", code)
	}
	if !strings.Contains(errb, "cdialog:") {
		t.Fatalf("stderr = %q", errb)
	}
}

// spec: REQ-UI-004
func Test_GaugeEvent_When(t *testing.T) {
	now := time.Now()
	if got := (gaugeEvent{when: now}).When(); !got.Equal(now) {
		t.Fatalf("When() = %v, want %v", got, now)
	}
}
