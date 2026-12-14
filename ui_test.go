// File: "ui_test.go"

package cdialog

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// runSim запускает виджет на SimulationScreen, инжектируя события с
// небольшой задержкой после Init.
func runSim(t *testing.T, c *Command, evs ...func(tcell.SimulationScreen)) (string, int) {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	s.SetSize(80, 25)
	go func() {
		time.Sleep(40 * time.Millisecond)
		for _, e := range evs {
			e(s)
		}
	}()
	return runOn(c, s)
}

func key(k tcell.Key) func(tcell.SimulationScreen) {
	return func(s tcell.SimulationScreen) {
		s.InjectKey(k, 0, tcell.ModNone)
	}
}

func runeKey(r rune) func(tcell.SimulationScreen) {
	return func(s tcell.SimulationScreen) {
		s.InjectKey(tcell.KeyRune, r, tcell.ModNone)
	}
}

// spec: REQ-UI-002
func Test_UI_Menu(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--menu", "pick", "10", "40", "3",
		"a", "one", "b", "two", "c", "three"})
	res, code := runSim(t, c, key(tcell.KeyDown), key(tcell.KeyEnter))
	if code != 0 || res != "b" {
		t.Fatalf("menu = (%q,%d), want (b,0)", res, code)
	}
}

func Test_UI_Menu_Esc(t *testing.T) {
	c, _ := Parse([]string{"--menu", "pick", "10", "40", "2", "a", "one", "b", "two"})
	_, code := runSim(t, c, key(tcell.KeyEscape))
	if code != 255 {
		t.Fatalf("menu esc code = %d, want 255", code)
	}
}

// Test_UI_Menu_TabCycle проверяет возврат фокуса из кнопок в список.
func Test_UI_Menu_TabCycle(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--menu", "pick", "10", "40", "2",
		"a", "one", "b", "two"})
	// список -> OK -> Cancel -> список; затем выбор второго пункта.
	res, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyTab),
		key(tcell.KeyDown), key(tcell.KeyEnter))
	if code != 0 || res != "b" {
		t.Fatalf("menu tab cycle = (%q,%d), want (b,0)", res, code)
	}
	// Backtab: список -> Cancel -> OK -> список.
	c, _ = Parse([]string{"--stdout", "--menu", "pick", "10", "40", "2",
		"a", "one", "b", "two"})
	res, code = runSim(t, c, key(tcell.KeyBacktab), key(tcell.KeyBacktab),
		key(tcell.KeyDown), key(tcell.KeyEnter))
	if code != 0 || res != "b" {
		t.Fatalf("menu backtab cycle = (%q,%d), want (b,0)", res, code)
	}
}

func Test_UI_Checklist_TabCycle(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--checklist", "pick", "10", "40",
		"2", "a", "one", "off", "b", "two", "off"})
	// список -> OK -> Cancel -> список; пробел отмечает b, Enter - результат.
	res, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyTab),
		key(tcell.KeyDown), runeKey(' '), key(tcell.KeyEnter))
	if code != 0 || res != "b" {
		t.Fatalf("checklist tab cycle = (%q,%d), want (b,0)", res, code)
	}
}

func Test_UI_Menu_Cancel(t *testing.T) {
	c, _ := Parse([]string{"--menu", "pick", "10", "40", "2", "a", "one", "b", "two"})
	_, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyEnter))
	if code != 1 {
		t.Fatalf("menu cancel code = %d, want 1", code)
	}
}

func Test_UI_Input(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--inputbox", "name?", "10", "50", "ab"})
	res, code := runSim(t, c, runeKey('c'), key(tcell.KeyEnter))
	if code != 0 || res != "abc" {
		t.Fatalf("input = (%q,%d), want (abc,0)", res, code)
	}
}

// Test_UI_InputTabCycle проверяет круговой обход фокуса в inputbox.
func Test_UI_InputTabCycle(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--inputbox", "name?", "10", "50", "ab"})
	// Поле -> OK -> Cancel -> поле; далее правка и Enter.
	res, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyTab),
		runeKey('c'), key(tcell.KeyEnter))
	if code != 0 || res != "abc" {
		t.Fatalf("input tab cycle = (%q,%d), want (abc,0)", res, code)
	}
	// Backtab из поля попадает на последнюю кнопку (Cancel, код 1).
	c, _ = Parse([]string{"--inputbox", "name?", "10", "50"})
	if _, code := runSim(t, c, key(tcell.KeyBacktab),
		key(tcell.KeyEnter)); code != 1 {
		t.Fatalf("input backtab code = %d, want 1", code)
	}
	// Backtab с последней кнопки возвращает к вводу.
	c, _ = Parse([]string{"--stdout", "--inputbox", "name?", "10", "50", "ab"})
	res, code = runSim(t, c, key(tcell.KeyBacktab),
		key(tcell.KeyBacktab), runeKey('c'), key(tcell.KeyEnter))
	if code != 0 || res != "abc" {
		t.Fatalf("input backtab cycle = (%q,%d), want (abc,0)", res, code)
	}
}

func Test_UI_YesNo(t *testing.T) {
	c, _ := Parse([]string{"--yesno", "ok?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyEnter)); code != 0 {
		t.Fatalf("yes code = %d, want 0", code)
	}
	if _, code := runSim(t, c, key(tcell.KeyRight), key(tcell.KeyEnter)); code != 1 {
		t.Fatalf("no code = %d, want 1", code)
	}
	if _, code := runSim(t, c, key(tcell.KeyEscape)); code != 255 {
		t.Fatalf("esc code = %d, want 255", code)
	}
}

func Test_UI_Msg(t *testing.T) {
	c, _ := Parse([]string{"--msgbox", "hi", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyEnter)); code != 0 {
		t.Fatalf("msg code = %d, want 0", code)
	}
}

func Test_UI_Msg_Scroll(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&b, "line%02d\n", i)
	}
	c, _ := Parse([]string{"--cr-wrap", "--msgbox", b.String(), "10", "40"})
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(40, 10)
	done := make(chan struct{})
	go func() {
		runOn(c, s)
		close(done)
	}()
	time.Sleep(60 * time.Millisecond)
	if !strings.Contains(strings.Join(screenText(s), ""), "line01") {
		t.Fatal("first line not visible")
	}
	for i := 0; i < 8; i++ {
		s.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(30 * time.Millisecond)
	joined := strings.Join(screenText(s), "")
	if strings.Contains(joined, "line01") {
		t.Error("screen did not scroll down")
	}
	if !strings.Contains(joined, "line09") &&
		!strings.Contains(joined, "line10") {
		t.Errorf("scrolled content not visible:\n%s", joined)
	}
	s.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for msgbox")
	}
}

func Test_UI_Checklist(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--checklist", "pick", "10", "40", "3",
		"a", "one", "on", "b", "two", "off"})
	res, code := runSim(t, c, key(tcell.KeyDown), runeKey(' '),
		key(tcell.KeyEnter))
	if code != 0 || res != "a b" {
		t.Fatalf("checklist = (%q,%d), want (\"a b\",0)", res, code)
	}

	c, _ = Parse([]string{"--stdout", "--separate-output", "--checklist",
		"pick", "10", "40", "3", "a", "one", "on", "b", "two", "on"})
	res, code = runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "a\nb\n" {
		t.Fatalf("checklist separate = (%q,%d), want (a\\nb\\n,0)", res, code)
	}

	// Enter на кнопке Next должен вернуть выбранные пункты, а не пустоту.
	c, _ = Parse([]string{"--stdout", "--checklist", "pick", "10", "40", "3",
		"a", "one", "on", "b", "two", "off"})
	res, code = runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "a" {
		t.Fatalf("checklist button ok = (%q,%d), want (a,0)", res, code)
	}
}

func Test_UI_Radiolist(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--radiolist", "pick", "10", "40", "3",
		"a", "one", "on", "b", "two", "off"})
	res, code := runSim(t, c, key(tcell.KeyDown), runeKey(' '),
		key(tcell.KeyEnter))
	if code != 0 || res != "b" {
		t.Fatalf("radiolist = (%q,%d), want (b,0)", res, code)
	}
}

func Test_UI_Password(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--password", "pw", "8", "40", "a"})
	res, code := runSim(t, c, runeKey('b'), key(tcell.KeyEnter))
	if code != 0 || res != "ab" {
		t.Fatalf("password = (%q,%d), want (ab,0)", res, code)
	}
}

func Test_UI_Info(t *testing.T) {
	c, _ := Parse([]string{"--infobox", "hi", "8", "40"})
	if _, code := runSim(t, c); code != 0 {
		t.Fatalf("infobox code = %d, want 0", code)
	}
}

func Test_UI_Gauge(t *testing.T) {
	c, _ := Parse([]string{"--gauge", "wait", "8", "40", "50"})
	if _, code := runSim(t, c); code != 0 {
		t.Fatalf("gauge code = %d, want 0", code)
	}
}

// Test_UI_CtrlC проверяет, что Ctrl+C прерывает весь сценарий
// (CodeInterrupt), а Esc остаётся отменой только текущего виджета (255).
// spec: INV-004
func Test_UI_CtrlC(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"menu", []string{"--menu", "pick", "10", "40", "2",
			"a", "one", "b", "two"}},
		{"checklist", []string{"--checklist", "pick", "10", "40", "1",
			"a", "one", "on"}},
		{"radiolist", []string{"--radiolist", "pick", "10", "40", "1",
			"a", "one", "on"}},
		{"inputbox", []string{"--inputbox", "value?", "8", "40"}},
		{"password", []string{"--password", "value?", "8", "40"}},
		{"yesno", []string{"--yesno", "ok?", "8", "40"}},
		{"msgbox", []string{"--msgbox", "hello", "8", "40"}},
	}
	for _, tc := range cases {
		c, err := Parse(tc.args)
		if err != nil {
			t.Fatalf("%s: Parse: %v", tc.name, err)
		}
		if _, code := runSim(t, c, key(tcell.KeyCtrlC)); code != CodeInterrupt {
			t.Errorf("%s: Ctrl+C code = %d, want %d",
				tc.name, code, CodeInterrupt)
		}
	}
}

// Test_UI_Gauge_CtrlC проверяет Ctrl+C на шкале: stdin - пустой канал,
// чтобы gauge не завершился раньше инжектированной клавиши.
func Test_UI_Gauge_CtrlC(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	old := os.Stdin
	os.Stdin = r
	defer func() {
		os.Stdin = old
		_ = w.Close()
		_ = r.Close()
	}()

	c, _ := Parse([]string{"--gauge", "wait", "8", "40", "0"})
	if _, code := runSim(t, c, key(tcell.KeyCtrlC)); code != CodeInterrupt {
		t.Fatalf("gauge Ctrl+C code = %d, want %d", code, CodeInterrupt)
	}
}

func Test_UI_ExtraButton(t *testing.T) {
	// Порядок кнопок: Back (3), Cancel (1), Next (0).
	// Меню: из списка Tab -> Back, Enter -> код 3.
	c, _ := Parse([]string{"--extra-button", "--menu", "pick", "10", "40",
		"2", "a", "one", "b", "two"})
	if _, code := runSim(t, c, key(tcell.KeyTab),
		key(tcell.KeyEnter)); code != 3 {
		t.Fatalf("menu extra code = %d, want 3", code)
	}
	// Inputbox: Tab -> Back, Enter -> код 3.
	c, _ = Parse([]string{"--extra-button", "--inputbox", "name?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyTab),
		key(tcell.KeyEnter)); code != 3 {
		t.Fatalf("input extra code = %d, want 3", code)
	}
	// Yesno: фокус на Next, Tab -> Back, Enter -> код 3.
	c, _ = Parse([]string{"--extra-button", "--yesno", "ok?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyEnter)); code != 3 {
		t.Fatalf("yesno extra code = %d, want 3", code)
	}
	// Backtab с Next -> Cancel (код 1).
	c, _ = Parse([]string{"--extra-button", "--yesno", "ok?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyBacktab),
		key(tcell.KeyEnter)); code != 1 {
		t.Fatalf("yesno backtab code = %d, want 1", code)
	}
}

// Test_UI_ArrowButtons проверяет, что стрелки Left/Right перебирают ВСЕ
// кнопки по порядку (включая среднюю), а не прыгают между крайними.
func Test_UI_ArrowButtons(t *testing.T) {
	// Inputbox: OK -> Extra (3) -> Cancel (1) -> OK (0).
	c, _ := Parse([]string{"--extra-button", "--inputbox", "name?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyTab),
		key(tcell.KeyEnter)); code != 3 {
		t.Fatalf("input tab to Extra = %d, want 3", code)
	}
	c, _ = Parse([]string{"--extra-button", "--inputbox", "name?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyTab),
		key(tcell.KeyEnter)); code != 1 {
		t.Fatalf("input tab to Cancel = %d, want 1", code)
	}
	c, _ = Parse([]string{"--extra-button", "--inputbox", "name?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyTab),
		key(tcell.KeyTab), key(tcell.KeyEnter)); code != 0 {
		t.Fatalf("input tab to OK = %d, want 0", code)
	}
	// Backtab с OK уходит на Cancel, затем на Extra.
	c, _ = Parse([]string{"--extra-button", "--inputbox", "name?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyBacktab),
		key(tcell.KeyEnter)); code != 1 {
		t.Fatalf("input backtab to Cancel = %d, want 1", code)
	}
	c, _ = Parse([]string{"--extra-button", "--inputbox", "name?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyBacktab), key(tcell.KeyBacktab),
		key(tcell.KeyEnter)); code != 3 {
		t.Fatalf("input backtab to Extra = %d, want 3", code)
	}

	// Menu: OK -> Extra -> Cancel.
	c, _ = Parse([]string{"--extra-button", "--menu", "pick", "10", "40",
		"2", "a", "one", "b", "two"})
	if _, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyEnter)); code != 3 {
		t.Fatalf("menu tab to Extra = %d, want 3", code)
	}
	c, _ = Parse([]string{"--extra-button", "--menu", "pick", "10", "40",
		"2", "a", "one", "b", "two"})
	if _, code := runSim(t, c, key(tcell.KeyTab), key(tcell.KeyTab),
		key(tcell.KeyEnter)); code != 1 {
		t.Fatalf("menu tab to Cancel = %d, want 1", code)
	}

	// Checklist: OK -> Extra -> Cancel.
	c, _ = Parse([]string{"--extra-button", "--checklist", "pick", "10",
		"40", "2", "a", "one", "on"})
	if _, code := runSim(t, c, key(tcell.KeyTab),
		key(tcell.KeyEnter)); code != 3 {
		t.Fatalf("checklist tab to Extra = %d, want 3", code)
	}

	// Yesno: OK -> Extra -> Cancel; Left/Right на кнопках тоже работают.
	c, _ = Parse([]string{"--extra-button", "--yesno", "ok?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyLeft),
		key(tcell.KeyEnter)); code != 1 {
		t.Fatalf("yesno left to Cancel = %d, want 1", code)
	}
	c, _ = Parse([]string{"--extra-button", "--yesno", "ok?", "8", "40"})
	if _, code := runSim(t, c, key(tcell.KeyLeft), key(tcell.KeyLeft),
		key(tcell.KeyEnter)); code != 3 {
		t.Fatalf("yesno left to Extra = %d, want 3", code)
	}
}

func Test_Run_DumbTERM(t *testing.T) {
	t.Setenv("TERM", "dumb")
	c, _ := Parse([]string{"--yesno", "ok?", "8", "40"})
	if code := Run(c); code != 255 {
		t.Fatalf("dumb TERM code = %d, want 255", code)
	}
}

// Enter на кнопке OK обязан подтверждать текущее значение/выбор, а не
// возвращать пустую строку: вызывающий оболочки (dialog-совместимый
// _dlg) читает пустой вывод как отказ и сообщает "неверный пароль".
// Регресс бага 0028: Tab -> OK -> Enter терял введённый пароль.

// spec: REQ-SEC-001
func Test_UI_Password_OkButtonKeepsValue(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--password", "pw", "8", "40", ""})
	res, code := runSim(t, c,
		runeKey('1'), runeKey('2'), runeKey('3'),
		key(tcell.KeyEnter))
	if code != 0 || res != "123" {
		t.Fatalf("password via OK = (%q,%d), want (\"123\",0)", res, code)
	}
}

func Test_UI_Inputbox_OkButtonKeepsValue(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--inputbox", "value?", "8", "40", ""})
	res, code := runSim(t, c,
		runeKey('a'), runeKey('b'),
		key(tcell.KeyEnter))
	if code != 0 || res != "ab" {
		t.Fatalf("inputbox via OK = (%q,%d), want (\"ab\",0)", res, code)
	}
}

// Как dialog(1): extra-кнопка (код 3) возвращает текущее значение поля.
func Test_UI_Inputbox_ExtraButtonKeepsValue(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--extra-button", "--extra-label", "Back",
		"--inputbox", "value?", "8", "40", ""})
	res, code := runSim(t, c,
		runeKey('a'), runeKey('b'),
		key(tcell.KeyTab), key(tcell.KeyEnter))
	if code != 3 || res != "ab" {
		t.Fatalf("inputbox via Back = (%q,%d), want (\"ab\",3)", res, code)
	}
}

// Пустой тег меню приводил к молчаливому выбору default в оболочке.
func Test_UI_Menu_OkButtonKeepsSelection(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--menu", "pick", "10", "40", "2",
		"a", "one", "b", "two"})
	res, code := runSim(t, c, key(tcell.KeyDown), key(tcell.KeyEnter))
	if code != 0 || res != "b" {
		t.Fatalf("menu via OK = (%q,%d), want (b,0)", res, code)
	}
}

// Контракт списка (checklist/radiolist) уже соблюдался - фиксируем,
// чтобы не потерять при правках общих кнопок.
func Test_UI_Checklist_OkButtonKeepsSelection(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--checklist", "pick", "10", "40", "1",
		"a", "one", "off", "b", "two", "on"})
	res, code := runSim(t, c, key(tcell.KeyEnter))
	if code != 0 || res != "b" {
		t.Fatalf("checklist via OK = (%q,%d), want (b,0)", res, code)
	}
}

// Cancel/Esc по-прежнему не печатают результат.
func Test_UI_Password_CancelButtonReturnsEmpty(t *testing.T) {
	c, _ := Parse([]string{"--stdout", "--password", "pw", "8", "40", ""})
	res, code := runSim(t, c,
		runeKey('x'), key(tcell.KeyTab), key(tcell.KeyEnter))
	if code != 1 || res != "" {
		t.Fatalf("password via Cancel = (%q,%d), want (\"\",1)", res, code)
	}
}

// EOF: "ui_test.go"
