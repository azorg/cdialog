// File: "menu_test.go"
// Регресс-тесты строк пунктов меню cdialog: тег пункта - ключ для
// вызывающего, а не часть текста. Если описание уже содержит тег
// (списки вызывающего приложения передают в Tag тот же uid.ID), тег не печатается:
// иначе строка «<uid> - <время>  (<uid>)» удваивала ширину окна и на
// узком терминале обрезала описание (долг 016).

package cdialog

import (
	"strings"
	"testing"
)

// uidRow - реалистичная строка списка с длинным uid в описании.
const uidRow = "fd005d19fb012860886f1d1116d0356d - node x509+jwt exp=2027-11-30T17:10:33Z"

const uidTag = "fd005d19fb012860886f1d1116d0356d"

// Test_Menu_TagInDescPrintedOnce: тег, который уже есть в описании, не
// дублируется, и описание целиком помещается в окно.
// spec: REQ-UI-002
func Test_Menu_TagInDescPrintedOnce(t *testing.T) {
	rows := drawWidget(t, 100, 12, []string{"--menu", "Passports", "0",
		"0", "0", uidTag, uidRow})
	text := joinRows(rows)
	if !strings.Contains(text, uidRow) {
		t.Fatalf("row is truncated, want full %q:\n%s", uidRow, text)
	}
	if strings.Contains(text, "("+uidTag+")") {
		t.Fatalf("tag is printed twice in %q:\n%s", uidRow, text)
	}
	if got := strings.Count(text, uidTag); got != 1 {
		t.Fatalf("uid appears %d times, want 1:\n%s", got, text)
	}
	if x0, _, x1, _, ok := findFrame(rows); !ok || x1-x0 > len(uidRow)+6 {
		t.Fatalf("window is wider than the row (x0=%d,x1=%d,ok=%v):\n%s",
			x0, x1, ok, text)
	}
}

// Test_Menu_TagShownWhenDistinct: для пункта, где тег не входит в
// описание, поведение прежнее - тег печатается в скобках (по нему
// видно, какой ключ вернёт виджет).
func Test_Menu_TagShownWhenDistinct(t *testing.T) {
	rows := drawWidget(t, 60, 12, []string{"--menu", "Pick", "0", "0",
		"0", "trust", "Trust material"})
	text := joinRows(rows)
	if !strings.Contains(text, "Trust material  (trust)") {
		t.Fatalf("tag is not printed:\n%s", text)
	}
}

// Test_Menu_TagSubstringOfWordPrinted: тег, который лишь входит в
// слово описания, не считается дублированием (ключ «diag» и пункт
// «Export diagnostics» - разные слова): скобки остаются. Проверка
// подстрокой ошибочно прятала тег и здесь.
func Test_Menu_TagSubstringOfWordPrinted(t *testing.T) {
	rows := drawWidget(t, 60, 12, []string{"--menu", "Pick", "0", "0",
		"0", "diag", "Export diagnostics"})
	text := joinRows(rows)
	if !strings.Contains(text, "Export diagnostics  (diag)") {
		t.Fatalf("tag is hidden inside a longer word:\n%s", text)
	}
}

// Test_Menu_ScrollIndicatorNotOverwritten: в прокручиваемом списке
// строка не затирает столбец индикаторов «^»/«v», а рамка цела.
func Test_Menu_ScrollIndicatorNotOverwritten(t *testing.T) {
	args := []string{"--menu", "Pick", "0", "0", "0"}
	for _, it := range []string{"a", "b", "c", "d", "e", "f"} {
		args = append(args, it, uidRow) // длинный пункт + прокрутка
	}
	rows := drawWidget(t, 40, 10, args)
	text := joinRows(rows)
	if !strings.Contains(text, "v") {
		t.Fatalf("scroll indicator is missing:\n%s", text)
	}
	x0, y0, x1, y1, ok := findFrame(rows)
	if !ok {
		t.Fatalf("frame not found:\n%s", text)
	}
	for y := y0 + 1; y < y1; y++ {
		r := []rune(rows[y])
		if r[x0] != '|' || r[x1] != '|' {
			t.Fatalf("border broken at row %d:\n%s", y, text)
		}
	}
}

// Test_Menu_EmptyTagNotPrinted: пустой тег не превращается в «()».
func Test_Menu_EmptyTagNotPrinted(t *testing.T) {
	rows := drawWidget(t, 60, 12, []string{"--menu", "Pick", "0", "0",
		"0", "", "Refresh"})
	text := joinRows(rows)
	if !strings.Contains(text, "Refresh") {
		t.Fatalf("row is missing:\n%s", text)
	}
	if strings.Contains(text, "()") {
		t.Fatalf("empty tag is printed:\n%s", text)
	}
}

// EOF: "menu_test.go"
