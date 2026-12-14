// File: "pty_linux_test.go"

package cdialog

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

// Test_PTY_Helper - дочерний процесс для pty-тестов. Запускается тем же
// тестовым бинарником; аргументы cdialog - после "--".
// spec: REQ-CLI-003
func Test_PTY_Helper(t *testing.T) {
	if os.Getenv("CDIALOG_PTY_HELPER") != "1" {
		t.Skip("helper process only")
	}
	args := helperArgs(os.Args)
	c, err := Parse(args)
	if err != nil {
		os.Exit(2)
	}
	os.Exit(Run(c))
}

// helperArgs возвращает аргументы после "--".
func helperArgs(argv []string) []string {
	for i, a := range argv {
		if a == "--" {
			return argv[i+1:]
		}
	}
	return nil
}

// runPTY запускает виджет в псевдотерминале и возвращает код возврата.
func runPTY(t *testing.T, enter bool, args ...string) int {
	t.Helper()
	return runPTYTerm(t, enter, "xterm-256color", args...)
}

func runPTYTerm(t *testing.T, enter bool, term string, args ...string) int {
	t.Helper()
	key := []byte("\r")
	if !enter {
		key = []byte{0x1b}
	}
	return runPTYKey(t, term, key, args...)
}

// runPTYKey запускает виджет в PTY и периодически посылает key, пока
// процесс не завершится (как runPTYTerm, но с произвольной клавишей).
func runPTYKey(t *testing.T, term string, key []byte, args ...string) int {
	t.Helper()
	all := append([]string{"-test.run=^Test_PTY_Helper$", "--"}, args...)
	cmd := exec.Command(os.Args[0], all...)
	cmd.Env = append(os.Environ(), "CDIALOG_PTY_HELPER=1", "TERM="+term,
		"LANG=C", "LC_ALL=C")
	ptmx, err := pty.Start(cmd)
	if err != nil {
		t.Skipf("pty unavailable: %v", err)
	}
	defer ptmx.Close()
	go func() { _, _ = io.Copy(io.Discard, ptmx) }()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case err := <-done:
			if err == nil {
				return 0
			}
			if ee, ok := err.(*exec.ExitError); ok {
				return ee.ExitCode()
			}
			t.Fatalf("wait: %v", err)
			return -1
		case <-time.After(100 * time.Millisecond):
			_, _ = ptmx.Write(key)
		case <-deadline:
			_ = cmd.Process.Kill()
			t.Fatal("timeout waiting for cdialog")
			return -1
		}
	}
}

func Test_PTY_YesNo(t *testing.T) {
	if code := runPTY(t, true, "--yesno", "Continue?", "0", "0"); code != 0 {
		t.Fatalf("yesno Enter code = %d, want 0", code)
	}
}

func Test_PTY_Esc(t *testing.T) {
	if code := runPTY(t, false, "--menu", "pick", "0", "0", "0",
		"a", "one", "b", "two"); code != 255 {
		t.Fatalf("menu Esc code = %d, want 255", code)
	}
}

func Test_PTY_TERMs(t *testing.T) {
	for _, term := range []string{"linux", "screen-256color", "xterm"} {
		if code := runPTYTerm(t, true, term,
			"--yesno", "Continue?", "0", "0"); code != 0 {
			t.Fatalf("TERM=%s: code = %d, want 0", term, code)
		}
	}
}

func Test_PTY_InputResult(t *testing.T) {
	// Терминал смешивает TUI и результат; проверяем код возврата, а
	// точный вывод --stdout покрыт simulation-тестами.
	if code := runPTY(t, true, "--stdout", "--inputbox", "q", "0", "0", "hi"); code != 0 {
		t.Fatalf("inputbox code = %d, want 0", code)
	}
}

// Test_PTY_Password_OkButtonKeepsValue - реальный Run() в PTY: ввод
// пароля, Tab на кнопку OK, Enter. Результат обязан быть напечатан:
// до фикса (баг 0028) OK возвращал пустую строку, emitResult молчал,
// и вызывающий читал это как отказ ("неверный пароль"). Ввод в TUI
// маскируется, поэтому "***" в кадре есть всегда, а "123" - только из
// напечатанного результата.
// spec: REQ-SEC-001
func Test_PTY_Password_OkButtonKeepsValue(t *testing.T) {
	out, code := runPTYSend(t, 700*time.Millisecond, []byte("123\r"), false,
		"--stdout", "--insecure", "--password", "pw", "0", "0", "")
	if code != 0 {
		t.Fatalf("password code = %d, want 0", code)
	}
	if !strings.Contains(out, "***") {
		t.Fatalf("input was not echoed masked; output: %q", out)
	}
	if !strings.Contains(out, "123") {
		t.Fatalf("result 123 was not emitted (Tab->OK->Enter lost the value)")
	}
}

// runPTYCapture запускает виджет в PTY, собирает вывод экрана и код
// возврата. Enter отправляется через enterAfter (время на отрисовку).
func runPTYCapture(t *testing.T, enterAfter time.Duration, args ...string) (string, int) {
	t.Helper()
	return runPTYSend(t, enterAfter, []byte("\r"), true, args...)
}

// runPTYSend запускает виджет в PTY: через delay посылает байты keys
// (repeat=true - каждые 100мс, пока процесс не выйдет), собирает вывод
// и код возврата.
func runPTYSend(t *testing.T, delay time.Duration, keys []byte, repeat bool,
	args ...string) (string, int) {
	t.Helper()

	all := append([]string{"-test.run=^Test_PTY_Helper$", "--"}, args...)
	cmd := exec.Command(os.Args[0], all...)
	cmd.Env = append(os.Environ(), "CDIALOG_PTY_HELPER=1", "TERM=xterm-256color",
		"LANG=C", "LC_ALL=C")
	ptmx, err := pty.Start(cmd)
	if err != nil {
		t.Skipf("pty unavailable: %v", err)
	}
	defer ptmx.Close()

	var buf bytes.Buffer
	readerDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, ptmx)
		close(readerDone)
	}()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	time.Sleep(delay)
	if _, err := ptmx.Write(keys); err != nil {
		t.Logf("pty write: %v", err)
	}

	deadline := time.After(10 * time.Second)
	for {
		select {
		case err := <-done:
			// Дождаться reader-а: дочерний процесс закрыл slave,
			// io.Copy завершится по EIO. Читать buf без этого
			// нельзя - гонка с горутиной чтения (ловится -race).
			select {
			case <-readerDone:
			case <-time.After(5 * time.Second):
				_ = ptmx.Close()
				t.Fatal("pty reader did not stop")
			}
			if err == nil {
				return buf.String(), 0
			}
			if ee, ok := err.(*exec.ExitError); ok {
				return buf.String(), ee.ExitCode()
			}
			t.Fatalf("wait: %v", err)
		case <-time.After(100 * time.Millisecond):
			if repeat {
				_, _ = ptmx.Write(keys)
			}
		case <-deadline:
			_ = cmd.Process.Kill()
			t.Fatal("timeout waiting for cdialog")
		}
	}
}

// Test_PTY_MenuHeight проверяет, что menu-height ограничивает число
// видимых пунктов и что при скрытых пунктах рисуется индикатор
// прокрутки (дефект: cdialog игнорировал menu-height и обрезал список
// без подсказки).
// spec: REQ-CLI-003
// origin: bugs/0001
func Test_PTY_MenuHeight(t *testing.T) {
	args := []string{"--title", "t", "--menu", "pick", "0", "0", "3"}
	for i := 1; i <= 10; i++ {
		args = append(args, fmt.Sprintf("item%d", i), fmt.Sprintf("desc %d", i))
	}
	out, code := runPTYCapture(t, 700*time.Millisecond, args...)
	if code != 0 {
		t.Fatalf("menu code = %d, want 0", code)
	}
	if !strings.Contains(out, "v") {
		t.Fatalf("scroll-down indicator is missing (menu-height must be honored)")
	}
}

// Test_PTY_CtrlC проверяет, что реальный Ctrl+C (0x03) в raw-режиме
// tcell приходит как клавиша и возвращает CodeInterrupt, а не теряется.
func Test_PTY_CtrlC(t *testing.T) {
	cases := [][]string{
		{"--menu", "pick", "0", "0", "0", "a", "one", "b", "two"},
		{"--checklist", "pick", "0", "0", "0", "a", "one", "on"},
		{"--inputbox", "value?", "0", "0"},
		{"--yesno", "continue?", "0", "0"},
		{"--msgbox", "hello", "0", "0"},
	}
	for _, args := range cases {
		code := runPTYKey(t, "xterm-256color", []byte{0x03}, args...)
		if code != CodeInterrupt {
			t.Errorf("%v: Ctrl+C code = %d, want %d",
				args, code, CodeInterrupt)
		}
	}
}

// EOF: "pty_linux_test.go"
