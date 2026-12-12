// File: "main_test.go"

package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestHelperProcess запускает main в дочернем процессе: main вызывает
// os.Exit, поэтому в том же процессе его не проверить.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("CDIALOG_MAIN_HELPER") != "1" {
		return
	}
	args := strings.Split(os.Getenv("CDIALOG_MAIN_ARGS"), "\x1f")
	if len(args) == 1 && args[0] == "" {
		args = nil
	}
	os.Args = append([]string{"cdialog"}, args...)
	main()
}

func runMain(t *testing.T, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=TestHelperProcess")
	cmd.Env = append(os.Environ(),
		"CDIALOG_MAIN_HELPER=1",
		"CDIALOG_MAIN_ARGS="+strings.Join(args, "\x1f"))
	out, err := cmd.CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run main: %v", err)
	}
	return string(out), code
}

func Test_Main_NoArgs(t *testing.T) {
	out, code := runMain(t)
	if code != 2 || !strings.Contains(out, "specify a widget") {
		t.Fatalf("no args: code=%d out=%q", code, out)
	}
}

func Test_Main_HelpVersion(t *testing.T) {
	out, code := runMain(t, "--help")
	if code != 0 || !strings.Contains(out, "Usage:") {
		t.Fatalf("--help: code=%d out=%q", code, out)
	}
	out, code = runMain(t, "--version")
	if code != 0 || !strings.Contains(out, "cdialog ") {
		t.Fatalf("--version: code=%d out=%q", code, out)
	}
}

func Test_Main_BadArgs(t *testing.T) {
	out, code := runMain(t, "--no-such-widget")
	if code != 2 || !strings.Contains(out, "cdialog:") {
		t.Fatalf("bad args: code=%d out=%q", code, out)
	}
}
