// File: "execute_test.go"

package cdialog

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Test_Execute_DumbTERM проверяет отказ без терминала.
// spec: REQ-API-001
func Test_Execute_DumbTERM(t *testing.T) {
	t.Setenv("TERM", "dumb")
	_, code, err := Execute(&Command{Kind: KindYesNo})
	if code != 255 || !errors.Is(err, ErrNoTTY) {
		t.Fatalf("Execute dumb = (%d,%v), want (255,ErrNoTTY)", code, err)
	}
}

// Test_Execute_HelpVersion проверяет, что help/version не виджет.
func Test_Execute_HelpVersion(t *testing.T) {
	for _, c := range []*Command{{Help: true}, {Version: true}} {
		if _, code, err := Execute(c); code != 2 ||
			!errors.Is(err, ErrNotWidget) {
			t.Fatalf("Execute help = (%d,%v), want (2,ErrNotWidget)",
				code, err)
		}
	}
	if _, code, err := Execute(nil); code != 255 ||
		!errors.Is(err, ErrNilCommand) {
		t.Fatalf("Execute nil = (%d,%v), want (255,ErrNilCommand)",
			code, err)
	}
}

// progressSim запускает шкалу на SimulationScreen.
func progressSim(t *testing.T, ctx context.Context, c *Command,
	updates <-chan int, inject func(tcell.SimulationScreen)) int {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	s.SetSize(80, 25)
	if inject != nil {
		go func() {
			time.Sleep(40 * time.Millisecond)
			inject(s)
		}()
	}
	code := progressOn(ctx, c, s, updates)
	s.Fini()
	return code
}

// Test_Progress_Updates проверяет обновления и штатное завершение.
func Test_Progress_Updates(t *testing.T) {
	updates := make(chan int, 3)
	go func() {
		time.Sleep(20 * time.Millisecond)
		updates <- 10
		updates <- 55
		close(updates)
	}()
	c := &Command{Kind: KindGauge, Title: "Mining", Text: "working"}
	if code := progressSim(t, context.Background(), c, updates, nil); code != 0 {
		t.Fatalf("Progress updates code = %d, want 0", code)
	}
}

// Test_Progress_Cancel проверяет отмену через context.
func Test_Progress_Cancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	updates := make(chan int)
	c := &Command{Kind: KindGauge, Title: "Mining", Text: "working"}
	if code := progressSim(t, ctx, c, updates, nil); code != CodeInterrupt {
		t.Fatalf("Progress cancel code = %d, want %d", code, CodeInterrupt)
	}
}

// Test_Progress_Esc проверяет отмену клавишей Esc.
func Test_Progress_Esc(t *testing.T) {
	updates := make(chan int)
	c := &Command{Kind: KindGauge, Title: "Mining", Text: "working"}
	code := progressSim(t, context.Background(), c, updates,
		func(s tcell.SimulationScreen) {
			s.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
		})
	if code != 255 {
		t.Fatalf("Progress Esc code = %d, want 255", code)
	}
}

// EOF: "execute_test.go"
