// File: "form.go"
// Виджеты --form/--mixedform/--passwordform.

package cdialog

import (
	"strings"

	"github.com/gdamore/tcell/v2"
)

// form выполняет форму: поля, Tab/Enter, кнопки, результат по строке
// на поле. Паритет dialog: Enter на последнем поле/OK возвращает значения;
// Esc - 255, Ctrl+C - 130; type 1 (hidden) показывает '*', type 2 readonly.
func (u *ui) form(c *Command) (string, int) {
	if c == nil || len(c.Fields) == 0 {
		return "", 1
	}
	vals := make([]string, len(c.Fields))
	for i, f := range c.Fields {
		vals[i] = f.Value
	}
	focus := 0
	focusBtn := -1
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)

	minW := 50
	if w := textMinWidth(c.Text); w > minW {
		minW = w
	}
	for _, f := range c.Fields {
		w := f.LX + f.FLen + 4
		if w > minW {
			minW = w
		}
	}
	if w := bs.width() + 4; w > minW {
		minW = w
	}
	minH := c.FormHeight + 6
	if minH < len(c.Fields)+6 {
		minH = len(c.Fields) + 6
	}
	if minH < 8 {
		minH = 8
	}

	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, minW, minH)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		text := wrap(c.Text, bw-4)
		ty := by + 1
		for i, l := range text {
			if ty+i >= by+bh-3 {
				break
			}
			u.text(bx+2, ty+i, l, tcell.StyleDefault)
		}
		formTop := ty + len(text)
		if formTop < by+2 {
			formTop = by + 2
		}
		for i, f := range c.Fields {
			y := formTop + f.IY - 1
			if y < by+1 || y >= by+bh-2 {
				y = formTop + i
			}
			lx := bx + 2 + f.LX - 1
			if lx < bx+1 {
				lx = bx + 1
			}
			u.text(lx, y, truncate(f.Label, bw-2), tcell.StyleDefault)
			v := vals[i]
			if f.Type == 1 {
				v = strings.Repeat("*", len([]rune(v)))
			}
			fieldX := bx + 2 + f.IX - 1
			if fieldX < bx+1 {
				fieldX = bx + 1
			}
			w := f.FLen
			if w <= 0 {
				w = bw - (fieldX - bx) - 2
			}
			if max := bx + bw - 2 - fieldX; w > max {
				w = max
			}
			if w < 1 {
				w = 1
			}
			st := tcell.StyleDefault
			if focus == i && focusBtn < 0 {
				st = st.Reverse(true)
			}
			u.text(fieldX, y, truncate(v, w), st)
		}
		u.buttons(bs.labels, focusBtn, bx, by+bh-2, bw, tcell.StyleDefault)
		u.s.Show()

		ev := u.s.PollEvent()
		switch e := ev.(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return "", CodeInterrupt
			case tcell.KeyEscape:
				return "", 255
			case tcell.KeyTab:
				// Паритет dialog: Tab уходит на кнопки, поля - Up/Down.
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
			case tcell.KeyUp:
				if focusBtn < 0 && focus > 0 {
					focus--
				}
			case tcell.KeyDown:
				if focusBtn < 0 && focus+1 < len(c.Fields) {
					focus++
				}
			case tcell.KeyEnter:
				if focusBtn >= 0 {
					code := bs.codes[focusBtn]
					if code == 0 || code == 3 {
						return strings.Join(vals, "\n"), code
					}
					return "", code
				}
				// Паритет dialog: Enter в поле завершает форму (OK).
				return strings.Join(vals, "\n"), 0
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if focusBtn < 0 && c.Fields[focus].Type != 2 {
					r := []rune(vals[focus])
					if len(r) > 0 {
						vals[focus] = string(r[:len(r)-1])
					}
				}
			case tcell.KeyRune:
				if focusBtn < 0 && c.Fields[focus].Type != 2 {
					f := c.Fields[focus]
					r := []rune(vals[focus])
					if f.ILen <= 0 || len(r) < f.ILen {
						vals[focus] = string(append(r, e.Rune()))
					}
				}
			}
		}
	}
}
