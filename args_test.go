// File: "args_test.go"

package cdialog

import "testing"

// spec: REQ-CLI-001
func Test_Parse_Menu(t *testing.T) {
	c, err := Parse([]string{"--title", "T", "--stdout", "--default-item", "b",
		"--menu", "pick", "10", "40", "3", "a", "one", "b", "two"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if c.Kind != KindMenu || c.Title != "T" || !c.Stdout ||
		c.DefaultItem != "b" || c.Width != 40 || c.MenuHeight != 3 {
		t.Fatalf("parsed: %+v", c)
	}
	if len(c.Items) != 2 || c.Items[1].Tag != "b" || c.Items[1].Desc != "two" {
		t.Fatalf("items: %+v", c.Items)
	}
}

func Test_Parse_Input(t *testing.T) {
	c, err := Parse([]string{"--inputbox", "name?", "10", "50", "init"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if c.Kind != KindInput || c.Init != "init" || c.Width != 50 {
		t.Fatalf("parsed: %+v", c)
	}
}

func Test_Parse_YesNo_Msg(t *testing.T) {
	c, err := Parse([]string{"--defaultno", "--yesno", "ok?", "8", "40"})
	if err != nil || c.Kind != KindYesNo || !c.DefaultNo {
		t.Fatalf("yesno: %+v err=%v", c, err)
	}
	c, err = Parse([]string{"--msgbox", "hi", "8", "40"})
	if err != nil || c.Kind != KindMsg {
		t.Fatalf("msgbox: %+v err=%v", c, err)
	}
}

func Test_Parse_HelpVersion(t *testing.T) {
	c, err := Parse([]string{"--version"})
	if err != nil || !c.Version {
		t.Fatalf("version: %+v err=%v", c, err)
	}
	c, err = Parse([]string{"--help"})
	if err != nil || !c.Help {
		t.Fatalf("help: %+v err=%v", c, err)
	}
}

func Test_Parse_Errors(t *testing.T) {
	if _, err := Parse(nil); err == nil {
		t.Fatal("no widget: expected error")
	}
	if _, err := Parse([]string{"--menu", "x", "10", "40", "3", "a"}); err == nil {
		t.Fatal("odd menu items: expected error")
	}
	if _, err := Parse([]string{"--inputbox", "x", "bad", "40"}); err == nil {
		t.Fatal("bad height: expected error")
	}
}

func Test_Parse_List(t *testing.T) {
	c, err := Parse([]string{"--separate-output", "--checklist", "pick",
		"10", "40", "3", "a", "one", "on", "b", "two", "off"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if c.Kind != KindChecklist || !c.Separate || len(c.Items) != 2 ||
		!c.Items[0].On || c.Items[1].On {
		t.Fatalf("parsed: %+v", c)
	}
	c, err = Parse([]string{"--radiolist", "pick", "10", "40", "3",
		"a", "one", "on", "b", "two", "off"})
	if err != nil || c.Kind != KindRadio {
		t.Fatalf("radio: %+v err=%v", c, err)
	}
}

func Test_Parse_PasswordInfoGauge(t *testing.T) {
	c, err := Parse([]string{"--insecure", "--password", "pw", "8", "40", "x"})
	if err != nil || c.Kind != KindPassword || !c.Insecure || c.Init != "x" {
		t.Fatalf("password: %+v err=%v", c, err)
	}
	c, err = Parse([]string{"--infobox", "hi", "8", "40"})
	if err != nil || c.Kind != KindInfo {
		t.Fatalf("infobox: %+v err=%v", c, err)
	}
	c, err = Parse([]string{"--gauge", "wait", "8", "40", "150"})
	if err != nil || c.Kind != KindGauge || c.Gauge != 100 {
		t.Fatalf("gauge: %+v err=%v", c, err)
	}
}

func Test_Parse_BackTitle(t *testing.T) {
	c, err := Parse([]string{"--backtitle", "Installer", "--msgbox", "hi", "8", "40"})
	if err != nil || c.BackTitle != "Installer" {
		t.Fatalf("backtitle: %+v err=%v", c, err)
	}
}

func Test_Parse_ExtraButton(t *testing.T) {
	c, err := Parse([]string{"--extra-button", "--extra-label", "Back",
		"--menu", "pick", "10", "40", "2", "a", "one", "b", "two"})
	if err != nil || !c.ExtraButton || c.ExtraLabel != "Back" {
		t.Fatalf("extra: %+v err=%v", c, err)
	}
	// --extra-label подразумевает дополнительную кнопку.
	c, err = Parse([]string{"--extra-label", "Back",
		"--inputbox", "name?", "8", "40", "x"})
	if err != nil || !c.ExtraButton || c.ExtraLabel != "Back" {
		t.Fatalf("extra-label: %+v err=%v", c, err)
	}
	// --extra-button без метки - умолчание "Extra" (как в dialog).
	c, err = Parse([]string{"--extra-button", "--yesno", "ok?", "8", "40"})
	if err != nil || c.ExtraLabel != "Extra" {
		t.Fatalf("extra default label: %+v err=%v", c, err)
	}
}

// EOF: "args_test.go"
