// File: "ui.go"
// Экран и виджеты cdialog (tcell). Рамка - ASCII для максимальной
// переносимости; UTF-8 текст поддерживается.

package cdialog

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type ui struct {
	s          tcell.Screen
	cmd        *Command
	inHelp     bool
	colors     bool
	noLines    bool
	lastKey    int
	timeoutHit bool
	trace      *os.File
}

func (u *ui) set(x, y int, r rune, st tcell.Style) {
	if x < 0 || y < 0 {
		return
	}
	w, h := u.s.Size()
	if x >= w || y >= h {
		return
	}
	u.s.SetContent(x, y, r, nil, st)
}

// runeWidth возвращает ширину руны в терминальных ячейках (0 -> 1,
// чтобы не потерять комбинирующие символы).
func runeWidth(r rune) int {
	w := uniseg.StringWidth(string(r))
	if w < 1 {
		return 1
	}
	return w
}

// dispWidth возвращает ширину строки в терминальных ячейках.
func dispWidth(s string) int { return uniseg.StringWidth(s) }

// truncate обрезает строку до w ячеек, не разрывая руны.
func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		rw := runeWidth(r)
		if used+rw > w {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	return b.String()
}

// splitWidth делит строку на две части: не длиннее w ячеек и остаток.
func splitWidth(s string, w int) (head, tail string) {
	used := 0
	idx := 0
	for i, r := range s {
		rw := runeWidth(r)
		if used+rw > w {
			idx = i
			return s[:idx], s[idx:]
		}
		used += rw
	}
	return s, ""
}

// text рисует строку с учётом ширины рун (UTF-8/кириллица/широкие).
// При --colors разбирает \Z-последовательности цвета/атрибутов.
func (u *ui) text(x, y int, s string, st tcell.Style) {
	if !u.colors {
		for _, r := range s {
			u.set(x, y, r, st)
			x += runeWidth(r)
		}
		return
	}
	cur := st
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && s[i+1] == 'Z' && i+2 < len(s) {
			switch s[i+2] {
			case '0', '1', '2', '3', '4', '5', '6', '7':
				cur = cur.Foreground(tcell.PaletteColor(int(s[i+2] - '0')))
			case 'b':
				cur = cur.Bold(true)
			case 'B':
				cur = cur.Bold(false)
			case 'r':
				cur = cur.Reverse(true)
			case 'R':
				cur = cur.Reverse(false)
			case 'u':
				cur = cur.Underline(true)
			case 'U':
				cur = cur.Underline(false)
			case 'n':
				cur = st
			default:
				r, size := utf8.DecodeRuneInString(s[i:])
				u.set(x, y, r, cur)
				x += runeWidth(r)
				i += size - 1
				continue
			}
			i += 2
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		u.set(x, y, r, cur)
		x += runeWidth(r)
		i += size - 1
	}
}

// backtitle рисует общий заголовок экрана (--backtitle).
func (u *ui) backtitle(c *Command) {
	if c.BackTitle != "" {
		u.text(0, 0, " "+c.BackTitle, tcell.StyleDefault.Bold(true))
	}
}

// frame рисует рамку с заголовком.
func (u *ui) frame(x, y, w, h int, title string, st tcell.Style) {
	if w < 2 || h < 2 {
		return
	}
	if u.noLines {
		for i := 0; i < w; i++ {
			u.set(x+i, y, ' ', st)
			u.set(x+i, y+h-1, ' ', st)
		}
		for j := 0; j < h; j++ {
			u.set(x, y+j, ' ', st)
			u.set(x+w-1, y+j, ' ', st)
		}
	} else {
		for i := 0; i < w; i++ {
			u.set(x+i, y, '-', st)
			u.set(x+i, y+h-1, '-', st)
		}
		for j := 0; j < h; j++ {
			u.set(x, y+j, '|', st)
			u.set(x+w-1, y+j, '|', st)
		}
		for _, p := range [][2]int{{x, y}, {x + w - 1, y}, {x, y + h - 1}, {x + w - 1, y + h - 1}} {
			u.set(p[0], p[1], '+', st)
		}
	}
	if title != "" {
		// Заголовок не должен выходить за рамку.
		t := truncate(" "+title+" ", w-2)
		off := (w - dispWidth(t)) / 2
		if off < 1 {
			off = 1
		}
		u.text(x+off, y, t, st.Bold(true))
	}
}

// wrap разбивает текст по ширине w.
func wrap(s string, w int) []string {
	if w < 1 {
		w = 1
	}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		if para == "" {
			out = append(out, "")
			continue
		}
		cur := ""
		for _, wd := range strings.Fields(para) {
			// Слишком длинное слово рвём по ширине, а не обрезаем.
			for dispWidth(wd) > w {
				head, tail := splitWidth(wd, w)
				if cur != "" {
					out = append(out, cur)
					cur = ""
				}
				out = append(out, head)
				wd = tail
			}
			switch {
			case cur == "":
				cur = wd
			case dispWidth(cur)+1+dispWidth(wd) <= w:
				cur += " " + wd
			default:
				out = append(out, cur)
				cur = wd
			}
		}
		if cur != "" {
			out = append(out, cur)
		}
	}
	return out
}

// TEXT_MAX_WIDTH - предел ширины окна, вычисляемой по тексту (длинный
// текст переносится, а не растягивает окно на весь экран).
const TEXT_MAX_WIDTH = 72

// textMinWidth возвращает желаемую ширину окна по тексту: ширина самой
// длинной строки + поля, но не более TEXT_MAX_WIDTH.
func textMinWidth(s string) int {
	w := 0
	for _, line := range strings.Split(s, "\n") {
		if lw := dispWidth(line); lw > w {
			w = lw
		}
	}
	if w > TEXT_MAX_WIDTH {
		w = TEXT_MAX_WIDTH
	}
	return w + 4
}

// geom вычисляет геометрию окна по запросу (0 - авто, <0 - экран).
func (u *ui) geom(c *Command, minW, minH int) (x, y, w, h int) {
	sw, sh := u.s.Size()
	w, h = c.Width, c.Height
	if w < 0 {
		w = sw - 2
	}
	if h < 0 {
		h = sh - 2
	}
	// Авторазмер по соотношению --aspect, если задана только высота.
	if w == 0 && h > 0 && c.Aspect > 0 {
		w = h * c.Aspect
	}
	if w == 0 && h == 0 && c.Aspect > 0 {
		w = minW
	}
	// Явно заданный размер - нижняя граница: окно не должно оказаться
	// меньше содержимого (иначе кнопки/поле ввода не помещаются).
	if w < minW {
		w = minW
	}
	if w > sw-2 {
		w = sw - 2
	}
	if w < 16 {
		w = 20
	}
	if h < minH {
		h = minH
	}
	if h > sh-2 {
		h = sh - 2
	}
	if h < 5 {
		h = 5
	}
	x = (sw - w) / 2
	y = (sh - h) / 2
	if c.BeginSet {
		x, y = c.BeginX, c.BeginY
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		if x+w > sw {
			w = sw - x
		}
		if y+h > sh {
			h = sh - y
		}
	}
	c.BoxW, c.BoxH = w, h
	return
}

// buttonSpec - подписи кнопок виджета и их коды возврата.
type buttonSpec struct {
	labels []string
	codes  []int
}

// buttonsFor строит набор кнопок в порядке dialog: OK (0), Extra (3),
// Cancel (1), Help (2). --no-ok/--no-cancel убирают кнопки.
func buttonsFor(c *Command, okLabel, cancelLabel string) buttonSpec {
	var bs buttonSpec
	if !c.NoOK && okLabel != "" {
		bs.labels = append(bs.labels, okLabel)
		bs.codes = append(bs.codes, 0)
	}
	if c.ExtraButton {
		label := c.ExtraLabel
		if label == "" {
			label = "Extra"
		}
		bs.labels = append(bs.labels, label)
		bs.codes = append(bs.codes, 3)
	}
	if !c.NoCancel && cancelLabel != "" {
		bs.labels = append(bs.labels, cancelLabel)
		bs.codes = append(bs.codes, 1)
	}
	if c.HelpButton {
		label := c.HelpLabel
		if label == "" {
			label = "Help"
		}
		bs.labels = append(bs.labels, label)
		bs.codes = append(bs.codes, 2)
	}
	return bs
}

// codeIndex возвращает индекс кнопки с заданным кодом (или 0).
func codeIndex(bs buttonSpec, code int) int {
	for i, c := range bs.codes {
		if c == code {
			return i
		}
	}
	return 0
}

// width возвращает ширину ряда кнопок в ячейках (с разделителями).
func (bs buttonSpec) width() int {
	total := len(bs.labels) - 1
	for _, l := range bs.labels {
		total += dispWidth("[ " + l + " ]")
	}
	if total < 0 {
		return 0
	}
	return total
}

// buttons рисует кнопки по центру прямоугольника рамки (x, w) на строке
// y; ряд обрезается по границам рамки, чтобы не «вылезать» за неё.
func (u *ui) buttons(labels []string, focus, x, y, w int, style tcell.Style) []int {
	if w < 5 || len(labels) == 0 {
		return nil
	}
	rendered := make([]string, len(labels))
	for i, l := range labels {
		rendered[i] = "[ " + l + " ]"
	}
	total := len(labels) - 1
	for _, r := range rendered {
		total += dispWidth(r)
	}
	// Сжать подписи, если ряд шире доступной области рамки.
	if avail := w - 2; total > avail {
		per := (avail - (len(labels) - 1)) / len(labels)
		if per < 4 {
			per = 4
		}
		for i, l := range labels {
			rendered[i] = "[ " + truncate(l, per-4) + " ]"
		}
		total = len(labels) - 1
		for _, r := range rendered {
			total += dispWidth(r)
		}
	}
	bx := x + (w-total)/2
	if bx < x+1 {
		bx = x + 1
	}
	spans := make([]int, len(labels))
	for i, r := range rendered {
		st := style
		if i == focus {
			st = style.Reverse(true)
		}
		u.text(bx, y, truncate(r, x+w-1-bx), st)
		spans[i] = bx
		bx += dispWidth(r) + 1
	}
	return spans
}

// wait показывает экран и ждёт событие.
func (u *ui) wait() tcell.Event {
	u.s.Show()
	return u.poll()
}

// poll читает событие, запоминает последнюю клавишу и пишет trace.
func (u *ui) poll() tcell.Event {
	ev := u.s.PollEvent()
	if ke, ok := ev.(*tcell.EventKey); ok {
		u.lastKey = keyCode(ke)
		u.tracef("key %d %s", u.lastKey, ke.Name())
		if ke.Key() == tcell.KeyF1 && u.cmd != nil && u.cmd.HFile != "" && !u.inHelp {
			u.inHelp = true
			h := newCommand()
			h.Kind = KindTextbox
			h.File = u.cmd.HFile
			h.Title = "Help"
			h.BackTitle = u.cmd.BackTitle
			h.OutputFD = u.cmd.OutputFD
			u.textbox(h)
			u.inHelp = false
		}
	}
	return ev
}

// --- --menu ---------------------------------------------------------------

// menuLabel возвращает строку пункта меню: описание и, если он не
// повторяет описание, тег в скобках.
func menuLabel(desc, tag string) string {
	if tag == "" || menuTagInDesc(desc, tag) {
		return desc
	}
	return desc + "  (" + tag + ")"
}

// menuTagInDesc сообщает, входит ли тег в описание отдельным словом.
func menuTagInDesc(desc, tag string) bool {
	if tag == "" {
		return false
	}
	for _, f := range strings.Fields(desc) {
		if f == tag {
			return true
		}
	}
	return false
}

// defaultFocus возвращает индекс кнопки по --default-button (или -1).
func defaultFocus(c *Command, bs buttonSpec) int {
	name := strings.ToLower(c.DefaultButton)
	if name == "" {
		if c.NoOK || len(bs.codes) == 0 {
			return -1
		}
		if c.DefaultNo && !c.NoCancel && !c.VisitItems {
			return codeIndex(bs, 1)
		}
		return 0
	}
	code := 0
	switch name {
	case "ok", "yes":
		code = 0
	case "cancel", "no":
		code = 1
	case "help":
		code = 2
	case "extra":
		code = 3
	default:
		return -1
	}
	for i, cd := range bs.codes {
		if cd == code {
			return i
		}
	}
	return -1
}

// moveFocus переключает фокус по кругу, включая состояние "список" (-1).
func moveFocus(focus, n int, back bool) int {
	if n == 0 {
		return -1
	}
	if back {
		if focus < 0 {
			return n - 1
		}
		if focus == 0 {
			return -1
		}
		return focus - 1
	}
	if focus < 0 {
		return 0
	}
	if focus+1 >= n {
		return -1
	}
	return focus + 1
}

// moveButtons переключает фокус только по кнопкам (без списка).
func moveButtons(focus, n int, back bool) int {
	if n == 0 {
		return -1
	}
	if focus < 0 {
		if back {
			return n - 1
		}
		return 0
	}
	if back {
		return (focus - 1 + n) % n
	}
	return (focus + 1) % n
}

// itemText возвращает отображаемый текст пункта с учётом --no-items/no-tags.
// Для меню сохраняется привычный вид "описание  (тег)".
func itemText(c *Command, it Item, check bool) string {
	var b strings.Builder
	if check {
		if it.On {
			b.WriteString("[X] ")
		} else {
			b.WriteString("[ ] ")
		}
	}
	switch {
	case c.NoTags:
		return b.String() + it.Desc
	case c.NoItems:
		return b.String() + it.Tag
	case !check:
		return b.String() + menuLabel(it.Desc, it.Tag)
	}
	b.WriteString(it.Tag)
	b.WriteString("  ")
	b.WriteString(it.Desc)
	return b.String()
}

// hotItems ищет пункт по горячей клавише: цифра 1..9 или первый символ
// тега (описания при --no-tags).
func hotItems(c *Command, r rune) int {
	if r >= '1' && r <= '9' {
		i := int(r - '1')
		if i < len(c.Items) {
			return i
		}
		return -1
	}
	if c.NoHotList {
		return -1
	}
	lr := unicode.ToLower(r)
	for i, it := range c.Items {
		s := it.Tag
		if c.NoTags {
			s = it.Desc
		}
		for _, ch := range s {
			if unicode.IsLetter(ch) && unicode.ToLower(ch) == lr {
				return i
			}
			if unicode.IsUpper(ch) {
				break
			}
		}
	}
	return -1
}

// itemHelpText возвращает help-текст текущего пункта.
func itemHelpText(c *Command, idx int) string {
	if !c.ItemHelp || idx < 0 || idx >= len(c.Items) {
		return ""
	}
	return c.Items[idx].Help
}

// helpOutput формирует результат кнопки Help.
func helpOutput(c *Command, idx int, status string) string {
	text := ""
	if idx >= 0 && idx < len(c.Items) {
		if c.ItemHelp && !c.HelpTags {
			text = c.Items[idx].Help
			if text == "" {
				text = c.Items[idx].Tag
			}
		} else {
			text = c.Items[idx].Tag
		}
	}
	out := "HELP " + text
	if c.HelpStatus && status != "" {
		out += " " + status
	}
	return out
}

// drawMenu рисует список и кнопки.
func (u *ui) drawMenu(c *Command, items []Item, sel, top, listY, listH, bw int,
	focus int, bs buttonSpec, check bool) {
	for row := 0; row < listH; row++ {
		idx := top + row
		if idx >= len(items) {
			break
		}
		st := tcell.StyleDefault
		prefix := "  "
		if idx == sel {
			prefix = "> "
			if focus < 0 {
				st = st.Reverse(true)
			} else {
				st = st.Bold(true)
			}
		}
		line := prefix + itemText(c, items[idx], check)
		u.text(c.BeginX, listY+row, truncate(line, bw-4), st)
	}
	if len(items) > listH {
		dim := tcell.StyleDefault.Dim(true)
		if top > 0 {
			u.text(c.BeginX+bw-6, listY, "^", dim)
		}
		if top+listH < len(items) {
			u.text(c.BeginX+bw-6, listY+listH-1, "v", dim)
		}
	}
}

func (u *ui) menu(c *Command) (string, int) {
	if len(c.Items) == 0 {
		if c.NoOK {
			return "", 0
		}
		return "", 1
	}
	sel := 0
	for i, it := range c.Items {
		if it.Tag == c.DefaultItem {
			sel = i
		}
	}
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	focus := defaultFocus(c, bs)
	if c.VisitItems {
		focus = -1
	}
	top := 0
	for {
		u.s.Clear()
		u.backtitle(c)
		minW := 30
		if w := textMinWidth(prepareText(c, c.Text)); w > minW {
			minW = w
		}
		for _, it := range c.Items {
			if w := dispWidth("> "+itemText(c, it, false)) + 4; w > minW {
				minW = w
			}
		}
		if w := bs.width() + 4; w > minW {
			minW = w
		}
		bx, by, bw, bh := u.geom(c, minW, len(c.Items)+9)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		lines := wrap(prepareText(c, c.Text), bw-4)
		ty := by + 1
		for i, l := range lines {
			if ty+i >= by+bh-4 {
				break
			}
			u.text(bx+2, ty+i, l, tcell.StyleDefault)
		}
		listY := ty + len(lines) + 1
		listH := by + bh - 4 - listY
		if listH < 1 {
			listH = 1
		}
		if c.MenuHeight > 0 && listH > c.MenuHeight {
			listH = c.MenuHeight
		}
		if sel < top {
			top = sel
		}
		if sel >= top+listH {
			top = sel - listH + 1
		}
		c.BeginX, c.BeginY = bx+2, listY
		u.drawMenu(c, c.Items, sel, top, listY, listH, bw, focus, bs, false)
		u.buttons(bs.labels, focus, bx, by+bh-2, bw, tcell.StyleDefault)
		if h := itemHelpText(c, sel); h != "" && bh > 8 {
			u.text(bx+2, by+bh-4, truncate(h, bw-4),
				tcell.StyleDefault.Dim(true))
		}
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
			case tcell.KeyUp:
				if true && sel > 0 {
					sel--
				}
			case tcell.KeyDown:
				if true && sel+1 < len(c.Items) {
					sel++
				}
			case tcell.KeyHome:
				if true {
					sel = 0
				}
			case tcell.KeyEnd:
				if true {
					sel = len(c.Items) - 1
				}
			case tcell.KeyPgUp:
				if true {
					sel -= listH
					if sel < 0 {
						sel = 0
					}
				}
			case tcell.KeyPgDn:
				if true {
					sel += listH
					if sel >= len(c.Items) {
						sel = len(c.Items) - 1
					}
				}
			case tcell.KeyTab:
				if c.VisitItems {
					focus = moveFocus(focus, len(bs.labels), false)
				} else {
					focus = moveButtons(focus, len(bs.labels), false)
				}
			case tcell.KeyBacktab:
				if c.VisitItems {
					focus = moveFocus(focus, len(bs.labels), true)
				} else {
					focus = moveButtons(focus, len(bs.labels), true)
				}
			case tcell.KeyLeft:
				if focus >= 0 && len(bs.labels) > 1 {
					focus = (focus - 1 + len(bs.labels)) % len(bs.labels)
				}
			case tcell.KeyRight:
				if focus >= 0 && len(bs.labels) > 1 {
					focus = (focus + 1) % len(bs.labels)
				}
			case tcell.KeyEnter:
				if focus >= 0 {
					code := bs.codes[focus]
					switch code {
					case 0, 3:
						return quoteOne(c, c.Items[sel].Tag), code
					case 2:
						return helpOutput(c, sel, ""), 2
					default:
						return "", code
					}
				}
				if c.DefaultNo && !c.NoCancel && !c.VisitItems {
					return "", 1
				}
				return quoteOne(c, c.Items[sel].Tag), 0
			case tcell.KeyRune:
				if i := hotItems(c, e.Rune()); i >= 0 {
					sel = i
				}
			}
		}
	}
}

// --- --inputbox / --password ---------------------------------------------

func (u *ui) input(c *Command) (string, int) {
	return u.inputValue(c, c.Kind == KindPassword)
}

// inputValue - общий редактор строки.
func (u *ui) inputValue(c *Command, password bool) (string, int) {
	val := []rune(c.Init)
	cur := len(val)
	off := 0
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	focus := defaultFocus(c, bs)
	for {
		u.s.Clear()
		u.backtitle(c)
		minW := 30
		if w := textMinWidth(prepareText(c, c.Text)); w > minW {
			minW = w
		}
		if w := dispWidth(string(val)) + 6; w > minW {
			minW = w
		}
		if w := bs.width() + 4; w > minW {
			minW = w
		}
		minH := len(wrap(prepareText(c, c.Text), 40)) + 6
		if minH < 8 {
			minH = 8
		}
		bx, by, bw, bh := u.geom(c, minW, minH)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		fy := by + bh - 4
		if fy < by+1 {
			fy = by + 1
		}
		lines := wrap(prepareText(c, c.Text), bw-4)
		maxLines := fy - (by + 1)
		if maxLines < 0 {
			maxLines = 0
		}
		for i, l := range lines {
			if i >= maxLines {
				break
			}
			u.text(bx+2, by+1+i, truncate(l, bw-4), tcell.StyleDefault)
		}
		w := bw - 4
		var shown string
		if password {
			if c.Insecure {
				shown = strings.Repeat("*", len(val))
			} else {
				shown = strings.Repeat(" ", len(val))
			}
		} else {
			shown = string(val)
		}
		if len(shown) > w {
			off = len(shown) - w
		}
		if off > len(shown) {
			off = 0
		}
		if off > 0 {
			shown = shown[off:]
		}
		u.text(bx+2, fy, strings.Repeat(" ", w), tcell.StyleDefault.Underline(true))
		u.text(bx+2, fy, truncate(shown, w), tcell.StyleDefault)
		if focus < 0 {
			cx := bx + 2 + cur - off
			if cx >= bx+2 && cx < bx+2+w {
				u.set(cx, fy, '_', tcell.StyleDefault.Reverse(true))
			}
		}
		u.buttons(bs.labels, focus, bx, by+bh-2, bw, tcell.StyleDefault)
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
			case tcell.KeyEnter:
				if focus >= 0 {
					code := bs.codes[focus]
					switch code {
					case 0, 3:
						return quoteOne(c, string(val)), code
					case 2:
						return "", 2
					default:
						return "", code
					}
				}
				if c.DefaultNo && !c.NoCancel && !c.VisitItems {
					return "", 1
				}
				return quoteOne(c, string(val)), 0
			case tcell.KeyTab:
				if c.VisitItems {
					focus = moveFocus(focus, len(bs.labels), false)
				} else {
					focus = moveButtons(focus, len(bs.labels), false)
				}
			case tcell.KeyBacktab:
				if c.VisitItems {
					focus = moveFocus(focus, len(bs.labels), true)
				} else {
					focus = moveButtons(focus, len(bs.labels), true)
				}
			case tcell.KeyLeft:
				if cur > 0 {
					cur--
				}
			case tcell.KeyRight:
				if cur < len(val) {
					cur++
				}
			case tcell.KeyHome:
				if true {
					cur = 0
					off = 0
				}
			case tcell.KeyEnd:
				if true {
					cur = len(val)
				}
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if cur > 0 {
					val = append(val[:cur-1], val[cur:]...)
					cur--
				}
			case tcell.KeyDelete:
				if cur < len(val) {
					val = append(val[:cur], val[cur+1:]...)
				}
			case tcell.KeyRune:
				if len(val) < c.MaxInput {
					val = append(val[:cur],
						append([]rune{e.Rune()}, val[cur:]...)...)
					cur++
				}
			}
		}
	}
}

// --- --yesno / --msgbox ---------------------------------------------------

func (u *ui) yesno(c *Command) int {
	var bs buttonSpec
	switch c.Kind {
	case KindMsg:
		bs = buttonsFor(c, c.OKLabel, "")
	case KindYesNo:
		bs = buttonsFor(c, c.YesLabel, c.NoLabel)
	default:
		bs = buttonsFor(c, c.OKLabel, c.CancelLabel)
	}
	focus := defaultFocus(c, bs)
	if focus < 0 {
		focus = codeIndex(bs, 0)
		if c.DefaultNo && c.Kind == KindYesNo {
			focus = codeIndex(bs, 1)
		}
	}
	minW := 16
	if c.Kind == KindYesNo {
		minW = 29
	}
	if w := textMinWidth(prepareText(c, c.Text)); w > minW {
		minW = w
	}
	if w := bs.width() + 4; w > minW {
		minW = w
	}
	minH := len(wrap(prepareText(c, c.Text), 40)) + 4
	if minH < 5 {
		minH = 5
	}
	top := 0
	var bodyH, maxTop int
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, minW, minH)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		lines := wrap(prepareText(c, c.Text), bw-4)
		bodyH = bh - 3
		if bodyH < 1 {
			bodyH = 1
		}
		maxTop = len(lines) - bodyH
		if maxTop < 0 {
			maxTop = 0
		}
		if top > maxTop {
			top = maxTop
		}
		if top < 0 {
			top = 0
		}
		for i := 0; i < bodyH && top+i < len(lines); i++ {
			u.text(bx+2, by+1+i, truncate(lines[top+i], bw-4),
				tcell.StyleDefault)
		}
		u.buttons(bs.labels, focus, bx, by+bh-2, bw, tcell.StyleDefault)
		u.hline(c, bx, by, bw, bh)
		u.s.Show()
		switch e := u.poll().(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return CodeInterrupt
			case tcell.KeyEscape:
				return 255
			case tcell.KeyEnter:
				if len(bs.codes) == 0 {
					return 0
				}
				return bs.codes[focus]
			case tcell.KeyUp:
				if c.Kind == KindMsg && top > 0 {
					top--
				}
			case tcell.KeyDown:
				if c.Kind == KindMsg && top < maxTop {
					top++
				}
			case tcell.KeyPgUp:
				if c.Kind == KindMsg {
					top -= bodyH
					if top < 0 {
						top = 0
					}
				}
			case tcell.KeyPgDn:
				if c.Kind == KindMsg {
					top += bodyH
					if top > maxTop {
						top = maxTop
					}
				}
			case tcell.KeyHome:
				if c.Kind == KindMsg {
					top = 0
				}
			case tcell.KeyEnd:
				if c.Kind == KindMsg {
					top = maxTop
				}
			case tcell.KeyLeft:
				if len(bs.labels) > 1 {
					focus = (focus - 1 + len(bs.labels)) % len(bs.labels)
				}
			case tcell.KeyRight:
				if len(bs.labels) > 1 {
					focus = (focus + 1) % len(bs.labels)
				}
			case tcell.KeyTab:
				if len(bs.labels) > 1 {
					focus = (focus + 1) % len(bs.labels)
				}
			case tcell.KeyBacktab:
				if len(bs.labels) > 1 {
					focus = (focus - 1 + len(bs.labels)) % len(bs.labels)
				}
			}
		}
	}
}

// msg - --msgbox.
func (u *ui) msg(c *Command) int { return u.yesno(c) }

// --- --checklist / --radiolist -------------------------------------------

func (u *ui) list(c *Command) (string, int) {
	if len(c.Items) == 0 {
		return "", 1
	}
	sel := 0
	for i, it := range c.Items {
		if c.DefaultItem != "" && it.Tag == c.DefaultItem {
			sel = i
		}
	}
	on := make([]bool, len(c.Items))
	for i, it := range c.Items {
		on[i] = it.On
	}
	if c.Kind == KindRadio {
		first := -1
		for i := range on {
			if on[i] {
				if first < 0 {
					first = i
				} else {
					on[i] = false
				}
			}
		}
		if first >= 0 {
			sel = first
		}
	}
	syncOn := func() {
		for i := range c.Items {
			c.Items[i].On = on[i]
		}
	}
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	focus := defaultFocus(c, bs)
	if c.VisitItems {
		focus = -1
	}
	top := 0
	for {
		u.s.Clear()
		u.backtitle(c)
		minW := 50
		if w := textMinWidth(prepareText(c, c.Text)); w > minW {
			minW = w
		}
		for i, it := range c.Items {
			it.On = on[i]
			if w := dispWidth("> "+itemText(c, it, true)) + 4; w > minW {
				minW = w
			}
		}
		if w := bs.width() + 4; w > minW {
			minW = w
		}
		bx, by, bw, bh := u.geom(c, minW, len(c.Items)+9)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		lines := wrap(prepareText(c, c.Text), bw-4)
		ty := by + 1
		for i, l := range lines {
			if ty+i >= by+bh-4 {
				break
			}
			u.text(bx+2, ty+i, l, tcell.StyleDefault)
		}
		listY := ty + len(lines) + 1
		listH := by + bh - 4 - listY
		if listH < 1 {
			listH = 1
		}
		if c.MenuHeight > 0 && listH > c.MenuHeight {
			listH = c.MenuHeight
		}
		if sel < top {
			top = sel
		}
		if sel >= top+listH {
			top = sel - listH + 1
		}
		for row := 0; row < listH; row++ {
			idx := top + row
			if idx >= len(c.Items) {
				break
			}
			it := c.Items[idx]
			it.On = on[idx]
			st := tcell.StyleDefault
			prefix := "  "
			if idx == sel {
				prefix = "> "
				if focus < 0 {
					st = st.Reverse(true)
				} else {
					st = st.Bold(true)
				}
			}
			u.text(bx+2, listY+row, truncate(prefix+itemText(c, it, true), bw-4), st)
		}
		if h := itemHelpText(c, sel); h != "" && bh > 8 {
			u.text(bx+2, by+bh-4, truncate(h, bw-4),
				tcell.StyleDefault.Dim(true))
		}
		u.buttons(bs.labels, focus, bx, by+bh-2, bw, tcell.StyleDefault)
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
			case tcell.KeyUp:
				if true && sel > 0 {
					sel--
				}
			case tcell.KeyDown:
				if true && sel+1 < len(c.Items) {
					sel++
				}
			case tcell.KeyHome:
				if true {
					sel = 0
				}
			case tcell.KeyEnd:
				if true {
					sel = len(c.Items) - 1
				}
			case tcell.KeyTab:
				focus = moveButtons(focus, len(bs.labels), false)
			case tcell.KeyBacktab:
				focus = moveButtons(focus, len(bs.labels), true)
			case tcell.KeyLeft:
				if focus >= 0 && len(bs.labels) > 1 {
					focus = (focus - 1 + len(bs.labels)) % len(bs.labels)
				}
			case tcell.KeyRight:
				if focus >= 0 && len(bs.labels) > 1 {
					focus = (focus + 1) % len(bs.labels)
				}
			case tcell.KeyEnter:
				syncOn()
				var status string
				var tags []string
				for i, it := range c.Items {
					if on[i] {
						tags = append(tags, it.Tag)
					}
				}
				if len(tags) > 0 {
					status = strings.Join(tags, " ")
				}
				if focus >= 0 {
					code := bs.codes[focus]
					switch code {
					case 0, 3:
						if c.Kind == KindRadio {
							return quoteOne(c, c.Items[sel].Tag), code
						}
						return formatTags(c, tags, true), code
					case 2:
						return helpOutput(c, sel, status), 2
					default:
						return "", code
					}
				}
				if c.DefaultNo && !c.NoCancel && !c.VisitItems {
					return "", 1
				}
				if c.Kind == KindRadio {
					return quoteOne(c, c.Items[sel].Tag), 0
				}
				return formatTags(c, tags, true), 0
			case tcell.KeyRune:
				if e.Rune() == ' ' {
					if c.Kind == KindRadio {
						for i := range on {
							on[i] = i == sel
						}
					} else {
						on[sel] = !on[sel]
					}
				} else {
					if i := hotItems(c, e.Rune()); i >= 0 {
						sel = i
					}
				}
			}
		}
	}
}

// --- --infobox -------------------------------------------------------------
func (u *ui) infobox(c *Command) int {
	u.s.Clear()
	u.backtitle(c)
	bx, by, bw, bh := u.geom(c, 50, 8)
	u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
	for i, l := range wrap(prepareText(c, c.Text), bw-4) {
		if by+1+i >= by+bh-1 {
			break
		}
		u.text(bx+2, by+1+i, truncate(l, bw-4), tcell.StyleDefault)
	}
	u.hline(c, bx, by, bw, bh)
	u.s.Show()
	return 0
}

// gaugeEvent - обновление шкалы --gauge (из stdin или канала TUI).
type gaugeEvent struct {
	when time.Time
	pct  int
	text string
	set  bool
	done bool
	code int
}

func (e gaugeEvent) When() time.Time { return e.when }

// readGauge читает проценты из in и публикует события экрана.
// Поддержан протокол "XXX": после него идёт процент, затем строки
// подписи до следующего "XXX".
func (u *ui) readGauge(in *os.File) {
	sc := bufio.NewScanner(in)
	proto := false
	var text []string
	for sc.Scan() {
		line := sc.Text()
		if line == "XXX" {
			if proto && len(text) > 0 {
				_ = u.s.PostEvent(gaugeEvent{when: time.Now(),
					text: strings.Join(text, "\n"), set: true})
				text = nil
			}
			proto = !proto
			continue
		}
		if proto {
			if n, err := strconv.Atoi(strings.TrimSpace(line)); err == nil {
				_ = u.s.PostEvent(gaugeEvent{when: time.Now(),
					pct: clampPercent(n)})
			} else {
				text = append(text, line)
			}
			continue
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if n, err := strconv.Atoi(f[0]); err == nil {
			_ = u.s.PostEvent(gaugeEvent{when: time.Now(),
				pct: clampPercent(n)})
		}
	}
	_ = u.s.PostEvent(gaugeEvent{when: time.Now(), done: true})
}

// --- --gauge ---------------------------------------------------------------
func (u *ui) gauge(c *Command) int {
	pct := clampPercent(c.Gauge)
	in := os.Stdin
	if fi, err := in.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
		go u.readGauge(in)
	} else {
		go func() {
			time.Sleep(150 * time.Millisecond)
			_ = u.s.PostEvent(gaugeEvent{when: time.Now(), done: true})
		}()
	}
	return u.gaugeLoop(c, pct)
}

// gaugeLoop рисует шкалу и ждёт событий экрана.
func (u *ui) gaugeLoop(c *Command, pct int) int {
	msg := prepareText(c, c.Text)
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, 8)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		lines := wrap(msg, bw-4)
		for i, l := range lines {
			if by+1+i >= by+bh-3 {
				break
			}
			u.text(bx+2, by+1+i, truncate(l, bw-4), tcell.StyleDefault)
		}
		barY := by + bh - 3
		inner := bw - 4
		if inner < 1 {
			inner = 1
		}
		filled := pct * inner / 100
		u.text(bx+2, barY, strings.Repeat("#", filled)+
			strings.Repeat("-", inner-filled), tcell.StyleDefault)
		u.text(bx+2, barY+1, fmt.Sprintf("%3d%%", pct), tcell.StyleDefault)
		u.hline(c, bx, by, bw, bh)
		switch e := u.wait().(type) {
		case gaugeEvent:
			if e.set {
				msg = e.text
			}
			if e.done {
				if e.code != 0 {
					return e.code
				}
				return 0
			}
			pct = e.pct
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			if e.Key() == tcell.KeyCtrlC {
				return CodeInterrupt
			}
			if e.Key() == tcell.KeyEscape {
				return 255
			}
			if e.Key() == tcell.KeyEnter {
				return 0
			}
		}
	}
}

// EOF: "ui.go"
