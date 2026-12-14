// File: "layout_test.go"
// Регресс-тесты геометрии окна cdialog: содержимое (текст, кнопки, поле
// ввода) не должно выходить за рамку и перекрывать её.

package cdialog

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// screenText возвращает снимок экрана в виде строк.
func screenText(s tcell.SimulationScreen) []string {
	w, h := s.Size()
	rows := make([]string, h)
	for y := 0; y < h; y++ {
		runes := make([]rune, 0, w)
		for x := 0; x < w; x++ {
			r, _, _, _ := s.GetContent(x, y)
			if r == 0 {
				r = ' '
			}
			runes = append(runes, r)
		}
		rows[y] = string(runes)
	}
	return rows
}

// findFrame находит координаты рамки (первый и последний '+').
func findFrame(rows []string) (x0, y0, x1, y1 int, ok bool) {
	x0, y0, x1, y1 = -1, -1, -1, -1
	for y, row := range rows {
		for x, r := range []rune(row) {
			if r != '+' {
				continue
			}
			if x0 < 0 || x < x0 {
				x0 = x
			}
			if x > x1 {
				x1 = x
			}
			if y0 < 0 || y < y0 {
				y0 = y
			}
			if y > y1 {
				y1 = y
			}
		}
	}
	return x0, y0, x1, y1, x0 >= 0 && x1 > x0 && y1 > y0
}

// drawWidget рисует виджет на экране w x h и возвращает снимок экрана.
func drawWidget(t *testing.T, w, h int, args []string) []string {
	t.Helper()
	c, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse(%v): %v", args, err)
	}
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	s.SetSize(w, h)
	done := make(chan struct{})
	go func() {
		runOn(c, s)
		close(done)
	}()
	time.Sleep(60 * time.Millisecond)
	rows := screenText(s)
	s.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for widget")
	}
	return rows
}

// Test_Layout_FrameIntact проверяет, что текст и кнопки не перекрывают
// рамку и не выходят за неё ни при каких размерах окна.
// spec: REQ-UI-001
func Test_Layout_FrameIntact(t *testing.T) {
	cases := []struct {
		name string
		w, h int
		args []string
	}{
		{"input", 60, 16, []string{"--inputbox",
			"This is a long prompt that used to overflow the frame", "0", "0", "/usr/local"}},
		{"input-extra-narrow", 60, 16, []string{"--extra-button",
			"--extra-label", "Back", "--inputbox", "Path to install:", "0", "24", "/usr/local/bin"}},
		{"yesno-extra-narrow", 60, 16, []string{"--extra-button",
			"--extra-label", "Back", "--yesno", "Continue with installation?", "0", "24"}},
		{"menu-extra", 60, 16, []string{"--extra-button", "--extra-label",
			"Back", "--menu", "Pick a component", "0", "0", "0",
			"client", "Client tools", "server", "Server daemon"}},
		{"checklist", 60, 16, []string{"--checklist", "Components", "0",
			"0", "0", "client", "Client", "on", "server", "Server", "off"}},
		{"msgbox-long-word", 60, 16, []string{"--msgbox",
			"Supercalifragilisticexpialidocious_and_more_text_here", "0", "0"}},
		{"tiny-yesno", 30, 8, []string{"--extra-button", "--yesno",
			"Continue installation now?", "0", "0"}},
		{"tiny-menu", 30, 8, []string{"--menu", "Pick", "0", "0", "0",
			"a", "one", "b", "two"}},
		{"tiny-input", 30, 8, []string{"--inputbox", "Path to install:",
			"0", "0", "/usr/local"}},
		{"cyrillic", 44, 12, []string{"--menu", "Выберите компонент:",
			"0", "0", "0", "client", "Клиент", "server", "Сервер"}},
		{"explicit-narrow", 60, 16, []string{"--extra-button",
			"--inputbox", "Path:", "0", "20", "/usr/local/bin"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows := drawWidget(t, tc.w, tc.h, tc.args)
			x0, y0, x1, y1, ok := findFrame(rows)
			if !ok {
				t.Fatalf("frame not found:\n%s", joinRows(rows))
			}
			// Боковые границы рамки должны быть целы на всех внутренних
			// строках: содержимое не должно их перекрывать.
			for y := y0 + 1; y < y1; y++ {
				r := []rune(rows[y])
				if r[x0] != '|' {
					t.Fatalf("left border broken at row %d:\n%s",
						y, joinRows(rows))
				}
				if r[x1] != '|' {
					t.Fatalf("right border broken at row %d:\n%s",
						y, joinRows(rows))
				}
			}
			// Верхняя и нижняя границы - только '-' и '+' между углами.
			for x := x0 + 1; x < x1; x++ {
				for _, y := range []int{y0, y1} {
					r := []rune(rows[y])[x]
					if r != '-' && r != '+' {
						t.Fatalf("horizontal border broken at (%d,%d):\n%s",
							x, y, joinRows(rows))
					}
				}
			}
		})
	}
}

// joinRows склеивает строки экрана для диагностики.
func joinRows(rows []string) string {
	out := ""
	for _, r := range rows {
		out += r + "\n"
	}
	return out
}

// Test_Layout_ExplicitSizeIsLowerBound проверяет, что заданный в CLI
// размер не делает окно меньше содержимого (поле ввода и кнопки
// помещаются внутрь рамки).
// spec: INV-001
func Test_Layout_ExplicitSizeIsLowerBound(t *testing.T) {
	rows := drawWidget(t, 80, 24, []string{"--extra-button",
		"--extra-label", "Back", "--inputbox", "Path:", "0", "20",
		"/usr/local/bin"})
	x0, y0, x1, _, ok := findFrame(rows)
	if !ok {
		t.Fatalf("frame not found:\n%s", joinRows(rows))
	}
	// Кнопки целиком внутри рамки: между x0 и x1 на строке кнопок.
	for _, row := range rows[y0:] {
		if !strings.Contains(row, "Back") {
			continue
		}
		for i, r := range []rune(row) {
			if (r == '[' || r == ']') && (i <= x0 || i >= x1) {
				t.Fatalf("button outside frame:\n%s", joinRows(rows))
			}
		}
		return
	}
	t.Fatalf("buttons not found:\n%s", joinRows(rows))
}

// EOF: "layout_test.go"
