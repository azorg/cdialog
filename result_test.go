// File: "result_test.go"
// Проверка вывода результата cdialog: как dialog(1), результат
// печатается при OK (0) и при extra-кнопке (3), но не при Cancel/Esc.

package cdialog

import (
	"io"
	"os"
	"testing"
)

// captureFile перехватывает запись в file и возвращает прочитанное.
func captureFile(t *testing.T, file **os.File, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	old := *file
	*file = w
	defer func() { *file = old }()

	f()
	if err := w.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	_ = r.Close()
	return string(data)
}

// spec: REQ-CLI-003
// spec: INV-002
func Test_EmitResult_Stdout(t *testing.T) {
	out := captureFile(t, &os.Stdout, func() {
		emitResult(&Command{Stdout: true}, "chosen-tag")
	})
	if out != "chosen-tag\n" {
		t.Fatalf("stdout = %q, want %q", out, "chosen-tag\n")
	}
}

func Test_EmitResult_Stderr(t *testing.T) {
	out := captureFile(t, &os.Stderr, func() {
		emitResult(&Command{}, "chosen-tag")
	})
	if out != "chosen-tag\n" {
		t.Fatalf("stderr = %q, want %q", out, "chosen-tag\n")
	}
}

// EOF: "result_test.go"
