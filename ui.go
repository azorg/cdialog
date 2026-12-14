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

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type ui struct {
	s tcell.Screen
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
func (u *ui) text(x, y int, s string, st tcell.Style) {
	for _, r := range s {
		u.set(x, y, r, st)
		x += runeWidth(r)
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

// geom вычисляет геометрию окна по запросу (0 - авто).
func (u *ui) geom(c *Command, minW, minH int) (x, y, w, h int) {
	sw, sh := u.s.Size()
	// Явно заданный размер - нижняя граница: окно не должно оказаться
	// меньше содержимого (иначе кнопки/поле ввода не помещаются).
	w = c.Width
	if w < minW {
		w = minW
	}
	if w > sw-2 {
		w = sw - 2
	}
	if w < 20 {
		w = 20
	}
	h = c.Height
	if h < minH {
		h = minH
	}
	if h > sh-2 {
		h = sh - 2
	}
	if h < 7 {
		h = 7
	}
	x = (sw - w) / 2
	y = (sh - h) / 2
	return
}

// buttonSpec - подписи кнопок виджета и их коды возврата.
type buttonSpec struct {
	labels []string
	codes  []int
}

// buttonsFor строит набор кнопок в порядке dialog(1): OK (0), Extra
// (--extra-button, код 3), Cancel (1; кроме --msgbox, где Cancel нет).
func buttonsFor(c *Command, okLabel, cancelLabel string) buttonSpec {
	var bs buttonSpec
	if c.ExtraButton {
		// Порядок трёх кнопок: Back, Cancel, Next (коды 3/1/0).
		bs.labels = []string{c.ExtraLabel}
		bs.codes = []int{3}
		if cancelLabel != "" {
			bs.labels = append(bs.labels, cancelLabel)
			bs.codes = append(bs.codes, 1)
		}
		bs.labels = append(bs.labels, okLabel)
		bs.codes = append(bs.codes, 0)
		return bs
	}
	bs = buttonSpec{labels: []string{okLabel}, codes: []int{0}}
	if cancelLabel != "" {
		bs.labels = append(bs.labels, cancelLabel)
		bs.codes = append(bs.codes, 1)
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

// wait очищает экран и ждёт событие.
func (u *ui) wait() tcell.Event {
	u.s.Show()
	return u.s.PollEvent()
}

// --- --menu ---------------------------------------------------------------

// menuLabel возвращает строку пункта меню: описание и, если он не
// повторяет описание, тег в скобках.
//
// Зачем: тег - это ключ, который виджет вернёт вызывающему, а не
// часть текста. Когда он уже входит в описание (списки вызывающего
// приложения передают в Tag тот же uid.ID, что и в Desc), печать «<uid>  (<uid>)»
// удваивала ширину окна, а на узком терминале описание обрезалось
// (долг 016). Для остальных пунктов вид не менялся.
func menuLabel(desc, tag string) string {
	if tag == "" || menuTagInDesc(desc, tag) {
		return desc
	}
	return desc + "  (" + tag + ")"
}

// menuTagInDesc сообщает, входит ли тег в описание отдельным словом
// (через пробелы по обе стороны). Проверка подстрокой не годится:
// ключи - короткие слова, и тег «diag» есть внутри «Export
// diagnostics» - дублирования там нет, скобки остаются.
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

func (u *ui) menu(c *Command) (string, int) {
	if len(c.Items) == 0 {
		return "", 1
	}
	sel := 0
	for i, it := range c.Items {
		if it.Tag == c.DefaultItem {
			sel = i
		}
	}
	focusBtn := -1 // -1: список, иначе кнопка
	top := 0
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)

	// Минимальная ширина с учётом текста, пунктов и кнопок.
	minW := 50
	if w := textMinWidth(c.Text); w > minW {
		minW = w
	}
	for _, it := range c.Items {
		if w := dispWidth("> "+menuLabel(it.Desc, it.Tag)) + 4; w > minW {
			minW = w
		}
	}
	if w := bs.width() + 4; w > minW {
		minW = w
	}

	draw := func() {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, minW, len(c.Items)+7)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		// Текст-подсказка.
		lines := wrap(c.Text, bw-4)
		ty := by + 1
		for i, l := range lines {
			if ty+i >= by+bh-4 {
				break
			}
			u.text(bx+2, ty+i, l, tcell.StyleDefault)
		}
		listY := ty + len(lines) + 1
		listH := by + bh - 2 - listY
		if listH < 1 {
			listH = 1
		}
		// menu-height (последний аргумент --menu) задаёт число ВИДИМЫХ
		// пунктов. 0 - сколько помещается в окно (как было).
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
			st := tcell.StyleDefault
			prefix := "  "
			if idx == sel {
				prefix = "> "
				if focusBtn < 0 {
					st = st.Reverse(true)
				} else {
					st = st.Bold(true)
				}
			}
			// bw-4, а не bw-6: minW даёт ровно «> »+пункт+4, и
			// прежний запас в 6 ячеек гарантированно обрезал
			// последние 2 символа самого длинного пункта (долг 016,
			// критерий 4.1: строка списка видна целиком). Когда
			// рисуются индикаторы прокрутки (столбец bx+bw-4),
			// запас в 2 ячейки сохраняется - им нечего затирать.
			avail := bw - 4
			if len(c.Items) > listH {
				avail = bw - 6
			}
			line := prefix + menuLabel(it.Desc, it.Tag)
			u.text(bx+2, listY+row, truncate(line, avail), st)
		}
		// Индикаторы прокрутки: без них оператор не видит, что в списке
		// есть ещё пункты (дефект: список обрезался без подсказки).
		// Индикаторы прокрутки рисуем ASCII-символами: в окружениях
		// с LANG=C tcell не может отрисовать Unicode-стрелки, а подсказка
		// о скрытых пунктах нужна всегда.
		if len(c.Items) > listH {
			dim := tcell.StyleDefault.Dim(true)
			if top > 0 {
				u.text(bx+bw-4, listY, "^", dim)
			}
			if top+listH < len(c.Items) {
				u.text(bx+bw-4, listY+listH-1, "v", dim)
			}
		}
		u.buttons(bs.labels, focusBtn, bx, by+bh-2, bw, tcell.StyleDefault)
	}

	for {
		draw()
		ev := u.wait()
		switch e := ev.(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				// Ctrl+C - прервать весь сценарий, не только
				// текущий виджет (Esc остаётся отменой).
				return "", CodeInterrupt
			case tcell.KeyEscape:
				return "", 255
			case tcell.KeyUp:
				if sel > 0 {
					sel--
				}
			case tcell.KeyDown:
				if sel < len(c.Items)-1 {
					sel++
				}
			case tcell.KeyHome:
				sel = 0
			case tcell.KeyEnd:
				sel = len(c.Items) - 1
			case tcell.KeyTab:
				// Обход по кругу: список -> кнопки -> список.
				if focusBtn < 0 {
					focusBtn = 0
				} else if focusBtn+1 >= len(bs.labels) {
					focusBtn = -1
				} else {
					focusBtn++
				}
			case tcell.KeyBacktab:
				if focusBtn < 0 {
					focusBtn = len(bs.labels) - 1
				} else if focusBtn == 0 {
					focusBtn = -1
				} else {
					focusBtn--
				}
			case tcell.KeyLeft:
				if focusBtn >= 0 {
					focusBtn = (focusBtn - 1 + len(bs.labels)) %
						len(bs.labels)
				}
			case tcell.KeyRight:
				if focusBtn >= 0 {
					focusBtn = (focusBtn + 1) % len(bs.labels)
				}
			case tcell.KeyEnter:
				if focusBtn >= 0 {
					code := bs.codes[focusBtn]
					// Enter на OK/extra подтверждает подсвеченный
					// пункт: пустой тег превращался в молчаливый
					// default у вызывающего (баг 0028).
					if code == 0 || code == 3 {
						return c.Items[sel].Tag, code
					}
					return "", code
				}
				return c.Items[sel].Tag, 0
			}
		}
	}
}

// --- --inputbox / --password ---------------------------------------------
func (u *ui) input(c *Command) (string, int) {
	return u.inputValue(c, c.Kind == KindPassword && !c.Insecure)
}

// inputValue - общий редактор строки (mask - скрывать ввод).
func (u *ui) inputValue(c *Command, mask bool) (string, int) {
	val := []rune(c.Init)
	cur := len(val)
	focusBtn := -1
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)

	minW := 50
	if w := textMinWidth(c.Text); w > minW {
		minW = w
	}
	if w := dispWidth(string(val)) + 6; w > minW {
		minW = w
	}
	if w := bs.width() + 4; w > minW {
		minW = w
	}

	draw := func() {
		u.s.Clear()
		u.backtitle(c)
		// Высота окна - с учётом числа строк подсказки (не менее 9).
		minH := len(wrap(c.Text, 40)) + 7
		if minH < 9 {
			minH = 9
		}
		bx, by, bw, bh := u.geom(c, minW, minH)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		fy := by + bh - 4
		if fy < by+1 {
			fy = by + 1
		}
		// Подсказка не должна заезжать на поле ввода.
		lines := wrap(c.Text, bw-4)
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
		shown := val
		if mask {
			shown = []rune(strings.Repeat("*", len(val)))
		}
		off := 0
		if len(shown) > w {
			off = len(shown) - w
			shown = shown[off:]
		}
		u.text(bx+2, fy, strings.Repeat(" ", w), tcell.StyleDefault.Underline(true))
		u.text(bx+2, fy, string(shown), tcell.StyleDefault)
		cx := bx + 2 + (cur - off)
		u.set(cx, fy, '_', tcell.StyleDefault.Reverse(true))
		u.buttons(bs.labels, focusBtn, bx, by+bh-2, bw, tcell.StyleDefault)
	}

	for {
		draw()
		ev := u.wait()
		switch e := ev.(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				// Ctrl+C - прервать весь сценарий, не только
				// текущий виджет (Esc остаётся отменой).
				return "", CodeInterrupt
			case tcell.KeyEscape:
				return "", 255
			case tcell.KeyEnter:
				if focusBtn >= 0 {
					code := bs.codes[focusBtn]
					// Enter на OK/extra подтверждает введённое
					// значение: пустой результат вызывающий читает
					// как отказ и сообщает "неверный пароль"
					// (баг 0028, регресс-тест ui_test.go).
					if code == 0 || code == 3 {
						return string(val), code
					}
					return "", code
				}
				return string(val), 0
			case tcell.KeyTab:
				// Tab обходит поле ввода и все кнопки по кругу:
				// после последней кнопки фокус возвращается в строку,
				// иначе из режима кнопок нельзя вернуться к правке.
				if focusBtn < 0 {
					focusBtn = 0
				} else if focusBtn+1 >= len(bs.labels) {
					focusBtn = -1
				} else {
					focusBtn++
				}
			case tcell.KeyBacktab:
				if focusBtn < 0 {
					focusBtn = len(bs.labels) - 1
				} else if focusBtn == 0 {
					focusBtn = -1
				} else {
					focusBtn--
				}
			case tcell.KeyLeft:
				if focusBtn >= 0 {
					// Стрелки перебирают ВСЕ кнопки по порядку (а не
					// прыгают между крайними): средняя тоже доступна.
					focusBtn = (focusBtn - 1 + len(bs.labels)) %
						len(bs.labels)
				} else if cur > 0 {
					cur--
				}
			case tcell.KeyRight:
				if focusBtn >= 0 {
					focusBtn = (focusBtn + 1) % len(bs.labels)
				} else if cur < len(val) {
					cur++
				}
			case tcell.KeyHome:
				cur = 0
			case tcell.KeyEnd:
				cur = len(val)
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if focusBtn < 0 && cur > 0 {
					val = append(val[:cur-1], val[cur:]...)
					cur--
				}
			case tcell.KeyDelete:
				if focusBtn < 0 && cur < len(val) {
					val = append(val[:cur], val[cur+1:]...)
				}
			case tcell.KeyRune:
				if focusBtn < 0 {
					r := e.Rune()
					val = append(val[:cur], append([]rune{r}, val[cur:]...)...)
					cur++
				}
			}
		}
	}
}

// --- --yesno / --msgbox ---------------------------------------------------
func (u *ui) yesno(c *Command) int {
	var bs buttonSpec
	if c.Kind == KindMsg {
		bs = buttonsFor(c, "OK", "")
	} else {
		bs = buttonsFor(c, "Yes", "No")
	}
	// Фокус: --defaultno - Cancel/No (код 1), иначе Next/Yes (код 0).
	focus := codeIndex(bs, 0)
	if c.DefaultNo && c.Kind != KindMsg {
		focus = codeIndex(bs, 1)
	}
	// Минимальные размеры окна с учётом текста и ряда кнопок.
	minW := 50
	if w := textMinWidth(c.Text); w > minW {
		minW = w
	}
	if w := bs.width() + 4; w > minW {
		minW = w
	}
	minH := len(wrap(c.Text, 40)) + 6
	if minH < 8 {
		minH = 8
	}
	top := 0
	var bodyH, maxTop int
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, minW, minH)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		lines := wrap(c.Text, bw-4)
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
			u.text(bx+2, by+1+i,
				truncate(lines[top+i], bw-4), tcell.StyleDefault)
		}
		u.buttons(bs.labels, focus, bx, by+bh-2, bw, tcell.StyleDefault)
		ev := u.wait()
		switch e := ev.(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return CodeInterrupt
			case tcell.KeyEscape:
				return 255
			case tcell.KeyEnter:
				return bs.codes[focus]
			case tcell.KeyUp:
				if c.Kind == KindMsg && top > 0 {
					top--
				}
			case tcell.KeyDown:
				if c.Kind == KindMsg {
					top++
					if top > maxTop {
						top = maxTop
					}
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
					focus = (focus - 1 + len(bs.labels)) %
						len(bs.labels)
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
					focus = (focus - 1 + len(bs.labels)) %
						len(bs.labels)
				}
			}
		}
	}
}

// msg - --msgbox (отдельная обёртка для читаемости).
func (u *ui) msg(c *Command) int {
	return u.yesno(c)
}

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
		// Ровно один выбранный пункт.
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
	focusBtn := -1
	top := 0
	// buildlist: две стороны (невыбранные/выбранные). Tab меняет сторону,
	// Enter на стороне выбранных — отмена (паритет dialog: код 1).
	build := c.Kind == KindBuildList
	rightSide := false
	if build {
		// Фокус — на первом невыбранном (левая сторона dialog).
		for i := range on {
			if !on[i] {
				sel = i
				break
			}
		}
	}
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)

	minW := 50
	if w := textMinWidth(c.Text); w > minW {
		minW = w
	}
	for _, it := range c.Items {
		if w := dispWidth("> [X] "+it.Desc) + 4; w > minW {
			minW = w
		}
	}
	if w := bs.width() + 4; w > minW {
		minW = w
	}

	draw := func() {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, minW, len(c.Items)+7)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		lines := wrap(c.Text, bw-4)
		ty := by + 1
		for i, l := range lines {
			if ty+i >= by+bh-4 {
				break
			}
			u.text(bx+2, ty+i, l, tcell.StyleDefault)
		}
		listY := ty + len(lines) + 1
		listH := by + bh - 2 - listY
		if listH < 1 {
			listH = 1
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
			st := tcell.StyleDefault
			prefix := "  "
			if idx == sel {
				prefix = "> "
				if focusBtn < 0 {
					st = st.Reverse(true)
				} else {
					st = st.Bold(true)
				}
			}
			mark := "[ ]"
			if c.Kind == KindRadio {
				mark = "( )"
				if on[idx] {
					mark = "(*)"
				}
			} else if on[idx] {
				mark = "[X]"
			}
			line := prefix + mark + " " + it.Desc
			if c.Kind == KindTreeView && it.Depth > 0 {
				line = strings.Repeat("  ", it.Depth) + line
			}
			u.text(bx+2, listY+row, truncate(line, bw-4), st)
		}
		u.buttons(bs.labels, focusBtn, bx, by+bh-2, bw, tcell.StyleDefault)
	}

	for {
		draw()
		ev := u.wait()
		switch e := ev.(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				// Ctrl+C - прервать весь сценарий, не только
				// текущий виджет (Esc остаётся отменой).
				return "", CodeInterrupt
			case tcell.KeyEscape:
				return "", 255
			case tcell.KeyUp:
				if sel > 0 {
					sel--
				}
			case tcell.KeyDown:
				if sel < len(c.Items)-1 {
					sel++
				}
			case tcell.KeyHome:
				sel = 0
			case tcell.KeyEnd:
				sel = len(c.Items) - 1
			case tcell.KeyTab:
				if build {
					rightSide = !rightSide
					continue
				}
				// Обход по кругу: список -> кнопки -> список.
				if focusBtn < 0 {
					focusBtn = 0
				} else if focusBtn+1 >= len(bs.labels) {
					focusBtn = -1
				} else {
					focusBtn++
				}
			case tcell.KeyBacktab:
				if focusBtn < 0 {
					focusBtn = len(bs.labels) - 1
				} else if focusBtn == 0 {
					focusBtn = -1
				} else {
					focusBtn--
				}
			case tcell.KeyLeft:
				if focusBtn >= 0 {
					focusBtn = (focusBtn - 1 + len(bs.labels)) %
						len(bs.labels)
				}
			case tcell.KeyRight:
				if focusBtn >= 0 {
					focusBtn = (focusBtn + 1) % len(bs.labels)
				}
			case tcell.KeyEnter:
				if build && rightSide && focusBtn < 0 {
					return "", 1
				}
				if focusBtn >= 0 {
					code := bs.codes[focusBtn]
					if code == 0 || code == 3 {
						if c.Kind == KindRadio {
							return c.Items[sel].Tag, code
						}
						return u.checked(c, on), code
					}
					return "", code
				}
				if c.Kind == KindRadio {
					// Паритет dialog: стрелки двигают подсветку,
					// Enter возвращает выбранный (Space) пункт.
					return u.checked(c, on), 0
				}
				return u.checked(c, on), 0
			case tcell.KeyRune:
				if focusBtn < 0 && (e.Rune() == ' ') {
					if build {
						on[sel] = !on[sel]
						continue
					}
					u.toggle(c, on, sel)
				}
			}
		}
	}
}

// toggle переключает пункт (радио - снимает остальные).
func (u *ui) toggle(c *Command, on []bool, idx int) {
	if c.Kind == KindRadio {
		for i := range on {
			on[i] = i == idx
		}
		return
	}
	on[idx] = !on[idx]
}

// checked формирует результат checklist (пробелы или строки).
func (u *ui) checked(c *Command, on []bool) string {
	sep := " "
	if c.Separate {
		sep = "\n"
	}
	var tags []string
	for i, it := range c.Items {
		if on[i] {
			tags = append(tags, it.Tag)
		}
	}
	return strings.Join(tags, sep)
}

// --- --infobox -------------------------------------------------------------
func (u *ui) infobox(c *Command) int {
	u.s.Clear()
	u.backtitle(c)
	bx, by, bw, bh := u.geom(c, 50, 8)
	u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
	lines := wrap(c.Text, bw-4)
	for i, l := range lines {
		if by+1+i >= by+bh-1 {
			break
		}
		u.text(bx+2, by+1+i, truncate(l, bw-4), tcell.StyleDefault)
	}
	u.s.Show()
	return 0
}

// gaugeEvent - обновление шкалы --gauge (из stdin или канала TUI).
type gaugeEvent struct {
	when time.Time
	pct  int
	done bool
	code int // 0 - штатное завершение; иначе код возврата
}

func (e gaugeEvent) When() time.Time { return e.when }

// readGauge читает проценты из in и публикует события экрана. Файл
// передаётся явно: горутина не должна читать глобальный os.Stdin, пока
// тест или вызывающий код может его подменить.
func (u *ui) readGauge(in *os.File) {
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		n, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		_ = u.s.PostEvent(gaugeEvent{when: time.Now(), pct: clampPercent(n)})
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

// gaugeLoop рисует шкалу и ждёт событий экрана. Источник обновлений
// (stdin или канал) публикует gaugeEvent через PostEvent.
func (u *ui) gaugeLoop(c *Command, pct int) int {
	msg := ""
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, 8)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		lines := wrap(c.Text, bw-4)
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
		if msg != "" {
			u.text(bx+2, barY+2, msg, tcell.StyleDefault)
		}
		ev := u.wait()
		switch e := ev.(type) {
		case gaugeEvent:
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
