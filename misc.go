// File: "misc.go"
// rangebox/timebox/calendar/mixedgauge/programbox/progressbox/prgbox.

package cdialog

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

func (u *ui) centeredText(c *Command, minW, minH int) (int, int, int, int) {
	if minW < 20 {
		minW = 20
	}
	if minH < 6 {
		minH = 6
	}
	u.s.Clear()
	u.backtitle(c)
	bx, by, bw, bh := u.geom(c, minW, minH)
	u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
	for i, l := range wrap(prepareText(c, c.Text), bw-4) {
		if by+1+i >= by+bh-1 {
			break
		}
		u.text(bx+2, by+1+i, l, tcell.StyleDefault)
	}
	u.hline(c, bx, by, bw, bh)
	return bx, by, bw, bh
}

func (u *ui) hline(c *Command, bx, by, bw, bh int) {
	if c.HLine == "" || bh < 3 {
		return
	}
	s := truncate(c.HLine, bw-2)
	x := bx + (bw-dispWidth(s))/2
	u.text(x, by+bh-1, s, tcell.StyleDefault)
}

func (u *ui) rangeBox(c *Command) (string, int) {
	v := c.Def
	if v < c.Min {
		v = c.Min
	}
	if v > c.Max {
		v = c.Max
	}
	digits := 1
	for m := c.Max; m >= 10; m /= 10 {
		digits++
	}
	pos := 0
	for {
		bx, by, bw, bh := u.centeredText(c, 30, 7)
		width := bw - 4
		if width < 1 {
			width = 1
		}
		fill := 0
		if c.Max > c.Min {
			fill = (v - c.Min) * width / (c.Max - c.Min)
		}
		bar := strings.Repeat("=", fill) + strings.Repeat("-", width-fill)
		u.text(bx+2, by+bh-3, bar, tcell.StyleDefault)
		val := strconv.Itoa(v)
		st := tcell.StyleDefault.Reverse(true)
		u.text(bx+2, by+bh-2, "["+val+"]", st)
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
				return strconv.Itoa(v), 0
			case tcell.KeyLeft:
				if pos > 0 {
					pos--
				}
			case tcell.KeyRight:
				if pos+1 < digits {
					pos++
				}
			case tcell.KeyUp:
				v = clampInt(v-pow10(pos), c.Min, c.Max)
			case tcell.KeyDown:
				v = clampInt(v+pow10(pos), c.Min, c.Max)
			case tcell.KeyPgUp:
				v = clampInt(v+width/10, c.Min, c.Max)
			case tcell.KeyPgDn:
				v = clampInt(v-width/10, c.Min, c.Max)
			case tcell.KeyHome:
				v = c.Min
			case tcell.KeyEnd:
				v = c.Max
			case tcell.KeyRune:
				switch r := e.Rune(); {
				case r >= '0' && r <= '9':
					p := pow10(pos)
					v = (v/p)*p + int(r-'0')*p
					v = clampInt(v, c.Min, c.Max)
				case r == '+':
					v = clampInt(v+pow10(pos), c.Min, c.Max)
				case r == '-':
					v = clampInt(v-pow10(pos), c.Min, c.Max)
				}
			}
		}
	}
}

func pow10(n int) int {
	v := 1
	for i := 0; i < n; i++ {
		v *= 10
	}
	return v
}

func wrapInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (u *ui) timeBox(c *Command) (string, int) {
	now := time.Now()
	h, m, sec := c.Hour, c.Minute, c.Second
	if h < 0 {
		h = now.Hour()
	}
	if m < 0 {
		m = now.Minute()
	}
	if sec < 0 {
		sec = now.Second()
	}
	h, m, sec = wrapInt(h, 0, 23), wrapInt(m, 0, 59), wrapInt(sec, 0, 59)
	f := 0
	for {
		bx, by, _, bh := u.centeredText(c, 30, 7)
		val := fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
		u.text(bx+2, by+bh-3, "[ "+val+" ]", tcell.StyleDefault.Reverse(true))
		u.hline(c, bx, by, 0, bh)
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
				tm := time.Date(now.Year(), now.Month(), now.Day(), h, m, sec, 0, time.Local)
				if c.TimeFmt != "" {
					return strftime(c.TimeFmt, tm), 0
				}
				return val, 0
			case tcell.KeyLeft:
				f = (f + 2) % 3
			case tcell.KeyRight:
				f = (f + 1) % 3
			case tcell.KeyTab, tcell.KeyBacktab:
				f = (f + 1) % 3
			case tcell.KeyUp, tcell.KeyDown:
				d := 1
				if e.Key() == tcell.KeyDown {
					d = -1
				}
				switch f {
				case 0:
					h = (h + d + 24) % 24
				case 1:
					m = (m + d + 60) % 60
				default:
					sec = (sec + d + 60) % 60
				}
			case tcell.KeyRune:
				if e.Rune() >= '0' && e.Rune() <= '9' {
					n := int(e.Rune() - '0')
					switch f {
					case 0:
						h = (h*10 + n) % 24
					case 1:
						m = (m*10 + n) % 60
					default:
						sec = (sec*10 + n) % 60
					}
				}
			}
		}
	}
}

// daysInMonth возвращает число дней месяца с учётом leap year.
func daysInMonth(y int, m time.Month) int {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.Local).Day()
}

func (u *ui) calendar(c *Command) (string, int) {
	now := time.Now()
	d, m, y := c.Day, c.Month, c.Year
	if d <= 0 {
		d = now.Day()
	}
	if m <= 0 {
		m = int(now.Month())
	}
	if y <= 0 {
		y = now.Year()
	}
	d = clampInt(d, 1, 31)
	m = clampInt(m, 1, 12)
	field := 0
	for {
		d = clampInt(d, 1, daysInMonth(y, time.Month(m)))
		bx, by, bw, bh := u.centeredText(c, 34, 9)
		val := fmt.Sprintf("%02d/%02d/%04d", d, m, y)
		u.text(bx+2, by+bh-4, "[ "+val+" ]", tcell.StyleDefault.Reverse(true))
		// Мини-календарь текущего месяца.
		first := time.Date(y, time.Month(m), 1, 0, 0, 0, 0, time.Local)
		start := int(first.Weekday())
		if ws := weekStart(c); ws >= 0 {
			start = (start - ws + 7) % 7
		}
		u.text(bx+2, by+bh-3, "Su Mo Tu We Th Fr Sa", tcell.StyleDefault.Dim(true))
		for day := 1; day <= daysInMonth(y, time.Month(m)); day++ {
			cell := (start + day - 1) % 7
			row := (start + day - 1) / 7
			if by+bh-2+row >= by+bh-1 {
				break
			}
			st := tcell.StyleDefault
			if day == d {
				st = st.Reverse(true)
			}
			u.text(bx+2+cell*3, by+bh-2+row, fmt.Sprintf("%2d", day), st)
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
			case tcell.KeyEnter:
				tm := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local)
				if c.DateFmt != "" {
					return strftime(c.DateFmt, tm), 0
				}
				return val, 0
			case tcell.KeyTab, tcell.KeyRight:
				field = (field + 1) % 3
			case tcell.KeyBacktab, tcell.KeyLeft:
				if e.Key() == tcell.KeyLeft && field == 0 {
					d--
					if d < 1 {
						m--
						if m < 1 {
							m, y = 12, y-1
						}
						d = daysInMonth(y, time.Month(m))
					}
				} else {
					field = (field + 2) % 3
				}
			case tcell.KeyUp, tcell.KeyDown:
				delta := 1
				if e.Key() == tcell.KeyDown {
					delta = -1
				}
				switch field {
				case 0:
					d += delta
					if d < 1 {
						m--
						if m < 1 {
							m, y = 12, y-1
						}
						d = daysInMonth(y, time.Month(m))
					}
					if d > daysInMonth(y, time.Month(m)) {
						d = 1
						m++
						if m > 12 {
							m, y = 1, y+1
						}
					}
				case 1:
					m += delta
					if m < 1 {
						m, y = 12, y-1
					}
					if m > 12 {
						m, y = 1, y+1
					}
				default:
					y += delta
				}
			case tcell.KeyRune:
				if e.Rune() >= '0' && e.Rune() <= '9' {
					n := int(e.Rune() - '0')
					switch field {
					case 0:
						d = d*10 + n
					case 1:
						m = m*10 + n
					default:
						y = y*10 + n
					}
					if d > 31 {
						d %= 10
					}
					if m > 12 {
						m %= 10
					}
				}
			}
		}
	}
}

func weekStart(c *Command) int {
	s := strings.ToLower(strings.TrimSpace(c.WeekStart))
	if s == "" {
		return int(time.Sunday)
	}
	if s == "locale" {
		return int(time.Sunday)
	}
	if n, err := strconv.Atoi(s); err == nil && n >= 0 && n <= 6 {
		return n
	}
	days := []string{"su", "mo", "tu", "we", "th", "fr", "sa"}
	for i, d := range days {
		if strings.HasPrefix(s, d) {
			return i
		}
	}
	return int(time.Sunday)
}

func (u *ui) mixedGauge(c *Command) int {
	bx, by, bw, bh := u.centeredText(c, 40, 8)
	pct := clampPercent(c.Gauge)
	inner := bw - 4
	if inner < 1 {
		inner = 1
	}
	filled := pct * inner / 100
	u.text(bx+2, by+2, strings.Repeat("#", filled)+
		strings.Repeat("-", inner-filled), tcell.StyleDefault)
	u.text(bx+2, by+3, fmt.Sprintf("%3d%%", pct), tcell.StyleDefault)
	for i, it := range c.Items {
		if by+4+i >= by+bh-1 {
			break
		}
		u.text(bx+2, by+4+i, truncate(it.Tag+"  "+it.Desc, bw-4),
			tcell.StyleDefault)
	}
	u.hline(c, bx, by, bw, bh)
	u.s.Show()
	return 0
}

// streamData - строка потока или его завершение.
type streamData struct {
	when time.Time
	line string
	done bool
}

func (e streamData) When() time.Time { return e.when }

// streamBox показывает поток stdin (programbox/progressbox).
func (u *ui) streamBox(c *Command) int {
	r := c.Input
	var in io.Reader
	if r != nil {
		in = r
	} else {
		in = os.Stdin
	}
	return u.runStream(c, in)
}

// prgBox выполняет команду через shell и показывает объединённый вывод.
func (u *ui) prgBox(c *Command) int {
	cmd := exec.Command("sh", "-c", c.Cmd) // safe-go-scan:ignore D-014: prgBox по контракту выполняет команду через shell
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		return 255
	}
	go func() {
		_ = cmd.Wait()
		_ = pw.Close()
	}()
	return u.runStream(c, pr)
}

// runStream читает поток и обновляет окно.
func (u *ui) runStream(c *Command, in io.Reader) int {
	go func() {
		sc := bufio.NewScanner(in)
		for sc.Scan() {
			_ = u.s.PostEvent(streamData{when: time.Now(), line: sc.Text()})
		}
		_ = u.s.PostEvent(streamData{when: time.Now(), done: true})
	}()
	var lines []string
	done := false
	top := 0
	auto := c.Kind == KindProgressBox
	for {
		bx, by, bw, bh := u.centeredText(c, 50, 12)
		h := bh - 2
		if h < 1 {
			h = 1
		}
		maxTop := len(lines) - h
		if maxTop < 0 {
			maxTop = 0
		}
		if top > maxTop {
			top = maxTop
		}
		if top < 0 {
			top = 0
		}
		for i := 0; i < h && top+i < len(lines); i++ {
			u.text(bx+1, by+1+i, truncate(lines[top+i], bw-2),
				tcell.StyleDefault)
		}
		if done && !auto {
			u.buttons([]string{c.OKLabel}, 0, bx, by+bh-2, bw,
				tcell.StyleDefault)
		}
		u.hline(c, bx, by, bw, bh)
		u.s.Show()
		switch e := u.poll().(type) {
		case streamData:
			if e.done {
				done = true
				if auto {
					return 0
				}
				continue
			}
			lines = append(lines, e.line)
			top = len(lines) - h
			if top < 0 {
				top = 0
			}
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return CodeInterrupt
			case tcell.KeyEscape:
				return 255
			case tcell.KeyEnter:
				if done {
					return 0
				}
			case tcell.KeyUp:
				if top > 0 {
					top--
				}
			case tcell.KeyDown:
				if top < maxTop {
					top++
				}
			case tcell.KeyPgUp:
				top -= h
				if top < 0 {
					top = 0
				}
			case tcell.KeyPgDn:
				top += h
				if top > maxTop {
					top = maxTop
				}
			}
		}
	}
}

// EOF: "misc.go"
