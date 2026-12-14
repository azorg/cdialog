// File: "form.go"
// Виджеты --form/--mixedform/--passwordform.

package cdialog

import (
	"strings"

	"github.com/gdamore/tcell/v2"
)

// form выполняет форму: поля, Tab/Enter, кнопки, результат по строке
// на редактируемое поле. Паритет dialog: поля - Up/Down, Tab - кнопки,
// скрытые/readonly типы, FLEN/ILEN.
func (u *ui) form(c *Command) (string, int) {
	if c == nil || len(c.Fields) == 0 {
		return "", 1
	}
	vals := make([]string, len(c.Fields))
	cursors := make([]int, len(c.Fields))
	for i, f := range c.Fields {
		vals[i] = f.Value
		cursors[i] = len([]rune(f.Value))
	}
	focus := 0
	focusBtn := -1
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	if f := defaultFocus(c, bs); f >= 0 {
		focusBtn = f
	}
	editable := func(i int) bool {
		f := c.Fields[i]
		return f.Type != 2 && f.FLen > 0
	}
	result := func() string {
		var out []string
		for i, f := range c.Fields {
			if f.FLen <= 0 {
				continue
			}
			out = append(out, quoteForm(c, vals[i]))
		}
		if c.OutputSeparatorSet {
			if len(out) == 0 {
				return ""
			}
			return strings.Join(out, c.OutputSeparator) + c.OutputSeparator
		}
		if len(out) == 0 {
			return ""
		}
		return strings.Join(out, "\n") + "\n"
	}
	status := func() string {
		var out []string
		for i, f := range c.Fields {
			if f.FLen > 0 {
				out = append(out, quoteForm(c, vals[i]))
			}
		}
		return strings.Join(out, " ")
	}
	for {
		u.s.Clear()
		u.backtitle(c)
		minW := 30
		if w := textMinWidth(prepareText(c, c.Text)); w > minW {
			minW = w
		}
		for _, f := range c.Fields {
			if w := f.LX + max(4, abs(f.FLen)) + 4; w > minW {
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
		bx, by, bw, bh := u.geom(c, minW, minH)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		text := wrap(prepareText(c, c.Text), bw-4)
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
			lx := bx + 1 + f.LX
			if lx < bx+1 {
				lx = bx + 1
			}
			u.text(lx, y, truncate(f.Label, bx+bw-2-lx), tcell.StyleDefault)
			fieldX := bx + 1 + f.IX
			if fieldX < bx+1 {
				fieldX = bx + 1
			}
			w := f.FLen
			if w < 0 {
				w = -w
			}
			if w == 0 {
				w = dispWidth(vals[i])
			}
			if max := bx + bw - 2 - fieldX; w > max {
				w = max
			}
			if w < 1 {
				w = 1
			}
			shown := vals[i]
			if f.Type == 1 {
				shown = strings.Repeat("*", len([]rune(vals[i])))
			}
			off := 0
			if cursors[i] > w {
				off = cursors[i] - w
			}
			shown = truncate(sliceRunes(shown, off), w)
			st := tcell.StyleDefault
			if focus == i && focusBtn < 0 {
				st = st.Reverse(true)
			}
			u.text(fieldX, y, strings.Repeat(" ", w), tcell.StyleDefault.Underline(true))
			u.text(fieldX, y, shown, st)
		}
		u.buttons(bs.labels, focusBtn, bx, by+bh-2, bw, tcell.StyleDefault)
		u.hline(c, bx, by, bw, bh)
		u.s.Show()
		switch e := u.poll().(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return "", CodeInterrupt
			case tcell.KeyEscape:
				return "", 255
			case tcell.KeyTab:
				focusBtn = moveButtons(focusBtn, len(bs.labels), false)
			case tcell.KeyBacktab:
				focusBtn = moveButtons(focusBtn, len(bs.labels), true)
			case tcell.KeyUp:
				if focus > 0 {
					focus--
				}
			case tcell.KeyDown:
				if focus+1 < len(c.Fields) {
					focus++
				}
			case tcell.KeyEnter:
				if focusBtn >= 0 {
					code := bs.codes[focusBtn]
					switch code {
					case 0, 3:
						return result(), code
					case 2:
						return "HELP " + c.Fields[focus].Label +
							statusPart(c, status()), 2
					default:
						return "", code
					}
				}
				return result(), 0
			case tcell.KeyLeft:
				if cursors[focus] > 0 {
					cursors[focus]--
				}
			case tcell.KeyRight:
				if cursors[focus] < len([]rune(vals[focus])) {
					cursors[focus]++
				}
			case tcell.KeyHome:
				cursors[focus] = 0
			case tcell.KeyEnd:
				cursors[focus] = len([]rune(vals[focus]))
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if editable(focus) && cursors[focus] > 0 {
					r := []rune(vals[focus])
					cur := cursors[focus]
					vals[focus] = string(append(r[:cur-1], r[cur:]...))
					cursors[focus]--
				}
			case tcell.KeyDelete:
				if editable(focus) {
					r := []rune(vals[focus])
					cur := cursors[focus]
					if cur < len(r) {
						vals[focus] = string(append(r[:cur], r[cur+1:]...))
					}
				}
			case tcell.KeyRune:
				if editable(focus) {
					f := c.Fields[focus]
					r := []rune(vals[focus])
					if f.ILen <= 0 || len(r) < f.ILen {
						cur := cursors[focus]
						vals[focus] = string(append(r[:cur],
							append([]rune{e.Rune()}, r[cur:]...)...))
						cursors[focus]++
					}
				}
			}
		}
	}
}

// quoteForm квотирует значения формы при --quoted (как dialog).
func quoteForm(c *Command, s string) string {
	if !c.Quoted || c.SingleQuoted {
		return s
	}
	return quoteList(c, s)
}

func statusPart(c *Command, status string) string {
	if !c.HelpStatus || status == "" {
		return ""
	}
	return " " + status
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sliceRunes(s string, n int) string {
	r := []rune(s)
	if n <= 0 || n >= len(r) {
		return s
	}
	return string(r[n:])
}

// EOF: "form.go"
