// File: "extra.go"
// --editbox/--fselect/--dselect (базовый паритет).

package cdialog

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// editBox - простой многострочный редактор: Tab на кнопки, Enter - OK,
// Esc - отмена; результат - текст файла с правками.
func (u *ui) editBox(c *Command) (string, int) {
	b, err := os.ReadFile(c.File)
	if err != nil {
		return "", 255
	}
	text := []rune(strings.ReplaceAll(string(b), "\r\n", "\n"))
	cur := len(text)
	focusBtn := -1
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, 12)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		lines := strings.Split(string(text), "\n")
		for i := 0; i < len(lines) && by+1+i < by+bh-2; i++ {
			u.text(bx+1, by+1+i, truncate(lines[i], bw-2), tcell.StyleDefault)
		}
		u.buttons(bs.labels, focusBtn, bx, by+bh-2, bw, tcell.StyleDefault)
		u.s.Show()
		switch e := u.s.PollEvent().(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return "", CodeInterrupt
			case tcell.KeyEscape:
				return "", 255
			case tcell.KeyTab:
				if focusBtn < 0 {
					focusBtn = 0
				} else {
					focusBtn = (focusBtn + 1) % len(bs.labels)
				}
			case tcell.KeyBacktab:
				if focusBtn < 0 {
					focusBtn = len(bs.labels) - 1
				} else {
					focusBtn = (focusBtn - 1 + len(bs.labels)) % len(bs.labels)
				}
			case tcell.KeyEnter:
				if focusBtn >= 0 {
					return string(text), bs.codes[focusBtn]
				}
				text = append(text[:cur], append([]rune{'\n'}, text[cur:]...)...)
				cur++
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if focusBtn < 0 && cur > 0 {
					text = append(text[:cur-1], text[cur:]...)
					cur--
				}
			case tcell.KeyDelete:
				if focusBtn < 0 && cur < len(text) {
					text = append(text[:cur], text[cur+1:]...)
				}
			case tcell.KeyLeft:
				if cur > 0 {
					cur--
				}
			case tcell.KeyRight:
				if cur < len(text) {
					cur++
				}
			case tcell.KeyHome:
				cur = 0
			case tcell.KeyEnd:
				cur = len(text)
			case tcell.KeyRune:
				if focusBtn < 0 {
					text = append(text[:cur], append([]rune{e.Rune()}, text[cur:]...)...)
					cur++
				}
			}
		}
	}
}

// fileSelect - выбор файла/каталога: список, Up/Down, Enter; результат -
// выбранный путь. Без полноценного браузера (P4 базово).
func (u *ui) fileSelect(c *Command) (string, int) {
	path := c.File
	if path == "" {
		path = "."
	}
	if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
		// файл уже выбран; ждём подтверждения
	} else if err == nil {
		// каталог
	}
	sel := 0
	for {
		entries := []string{}
		if fi, err := os.Stat(path); err == nil && fi.IsDir() {
			if items, err := os.ReadDir(path); err == nil {
				for _, it := range items {
					entries = append(entries, it.Name())
				}
				sort.Strings(entries)
			}
		}
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, 12)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		u.text(bx+1, by+1, truncate(path, bw-2), tcell.StyleDefault)
		for i := 0; i < len(entries) && by+2+i < by+bh-1; i++ {
			st := tcell.StyleDefault
			if i == sel {
				st = st.Reverse(true)
			}
			u.text(bx+1, by+2+i, truncate(entries[i], bw-2), st)
		}
		u.s.Show()
		switch e := u.s.PollEvent().(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return "", CodeInterrupt
			case tcell.KeyEscape:
				return "", 255
			case tcell.KeyEnter:
				if c.Kind == KindDSelect {
					return path, 0
				}
				if len(entries) == 0 || sel < 0 {
					return path, 0
				}
				next := filepath.Join(path, entries[sel])
				if fi, err := os.Stat(next); err == nil && fi.IsDir() && c.Kind == KindFSelect {
					path = next
					sel = 0
					continue
				}
				return next, 0
			case tcell.KeyUp:
				if sel > 0 {
					sel--
				}
			case tcell.KeyDown:
				if sel+1 < len(entries) {
					sel++
				}
			}
		}
	}
}

// specString - отладочная строка (не используется в UI).
func specString(p string) string { return fmt.Sprintf("%s", p) }
