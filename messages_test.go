// File: "messages_test.go"
// Проверка кодинг-стандарта: рантайм-сообщения cdialog (справка, ошибки,
// подсказки) - только на английском языке (doc/CODING-STANDARD.md §1).

package cdialog

import (
	"strings"
	"testing"
)

// hasCyrillic сообщает, есть ли в строке кириллические буквы.
func hasCyrillic(s string) bool {
	for _, r := range s {
		if (r >= 'А' && r <= 'я') || r == 'Ё' || r == 'ё' {
			return true
		}
	}
	return false
}

// Test_Messages_English проверяет, что справка и тексты ошибок разбора
// не содержат кириллицы.
// spec: REQ-DOC-001
func Test_Messages_English(t *testing.T) {
	if hasCyrillic(helpText) {
		t.Fatal("help text must be English-only")
	}

	cases := [][]string{
		nil,
		{"--menu", "x", "10", "40", "3", "a"},
		{"--inputbox", "x", "bad", "40"},
		{"--checklist", "x", "10", "40", "3", "a", "one", "bad"},
		{"--unknown-positional"},
		{"--title"},
	}
	for _, args := range cases {
		_, err := Parse(args)
		if err == nil {
			t.Fatalf("Parse(%v): expected error", args)
		}
		if hasCyrillic(err.Error()) {
			t.Fatalf("error %q must be English-only", err.Error())
		}
		if strings.HasPrefix(err.Error(), " ") {
			t.Fatalf("error %q must not start with a space", err.Error())
		}
	}
}

// EOF: "messages_test.go"
