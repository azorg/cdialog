// File: "misc.go"
// --rangebox/--timebox/--calendar/--fselect/--dselect/--editbox/
// --buildlist/--inputmenu/--treeview/--mixedgauge/--programbox/
// --progressbox/--prgbox.

package cdialog

import (
	"bytes"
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
	for i, l := range wrap(c.Text, bw-4) {
		if by+1+i >= by+bh-1 {
			break
		}
		u.text(bx+2, by+1+i, l, tcell.StyleDefault)
	}
	return bx, by, bw, bh
}

func (u *ui) rangeBox(c *Command) (string, int) {
	v := c.Def
	if v < c.Min {
		v = c.Min
	}
	if v > c.Max {
		v = c.Max
	}
	for {
		bx, by, _, bh := u.centeredText(c, 30, 7)
		u.text(bx+2, by+bh-3, fmt.Sprintf("[ %d ]", v), tcell.StyleDefault.Reverse(true))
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
				return strconv.Itoa(v), 0
			case tcell.KeyUp, tcell.KeyRight:
				if v < c.Max {
					v++
				}
			case tcell.KeyDown, tcell.KeyLeft:
				if v > c.Min {
					v--
				}
			case tcell.KeyPgUp:
				v += 10
				if v > c.Max {
					v = c.Max
				}
			case tcell.KeyPgDn:
				v -= 10
				if v < c.Min {
					v = c.Min
				}
			case tcell.KeyHome:
				v = c.Min
			case tcell.KeyEnd:
				v = c.Max
			}
		}
	}
}

func wrapInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func (u *ui) timeBox(c *Command) (string, int) {
	h, m, sec := wrapInt(c.Hour, 0, 23), wrapInt(c.Minute, 0, 59), wrapInt(c.Second, 0, 59)
	f := 0
	for {
		bx, by, _, bh := u.centeredText(c, 30, 7)
		val := fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
		u.text(bx+2, by+bh-3, "[ "+val+" ]", tcell.StyleDefault.Reverse(true))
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
				return val, 0
			case tcell.KeyLeft:
				f = (f + 2) % 3
			case tcell.KeyRight:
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

func (u *ui) calendar(c *Command) (string, int) {
	d, m, y := wrapInt(c.Day, 1, 31), wrapInt(c.Month, 1, 12), c.Year
	if y == 0 {
		y = time.Now().Year()
	}
	for {
		bx, by, _, bh := u.centeredText(c, 30, 7)
		val := fmt.Sprintf("%02d/%02d/%04d", d, m, y)
		u.text(bx+2, by+bh-3, "[ "+val+" ]", tcell.StyleDefault.Reverse(true))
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
				return val, 0
			case tcell.KeyUp:
				y++
			case tcell.KeyDown:
				y--
			case tcell.KeyLeft:
				d--
			case tcell.KeyRight:
				d++
			case tcell.KeyPgUp:
				m++
				if m > 12 {
					m = 1
				}
			case tcell.KeyPgDn:
				m--
				if m < 1 {
					m = 12
				}
			}
			for d < 1 {
				d = 31
				m--
				if m < 1 {
					m = 12
					y--
				}
			}
			for d > 31 {
				d = 1
				m++
				if m > 12 {
					m = 1
					y++
				}
			}
		}
	}
}

func (u *ui) mixedGauge(c *Command) int {
	for {
		bx, by, bw, bh := u.centeredText(c, 40, 8)
		pct := clampPercent(c.Gauge)
		bar := strings.Repeat("#", pct*(bw-4)/100)
		u.text(bx+2, by+2, fmt.Sprintf("[%-*s] %3d%%", bw-4, bar, pct), tcell.StyleDefault)
		for i, it := range c.Items {
			if by+4+i >= by+bh-1 {
				break
			}
			u.text(bx+2, by+4+i, truncate(it.Tag+"  "+it.Desc, bw-4), tcell.StyleDefault)
		}
		u.s.Show()
		switch e := u.s.PollEvent().(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return CodeInterrupt
			case tcell.KeyEscape:
				return 255
			case tcell.KeyEnter:
				return 0
			}
		}
	}
}

func (u *ui) streamBox(c *Command, r io.Reader) int {
	data, _ := io.ReadAll(r)
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), "\n")
	top := 0
	for {
		bx, by, bw, bh := u.centeredText(c, 50, 12)
		h := bh - 2
		if h < 1 {
			h = 1
		}
		if top > len(lines)-1 {
			top = len(lines) - 1
		}
		if top < 0 {
			top = 0
		}
		for i := 0; i < h && top+i < len(lines); i++ {
			u.text(bx+1, by+1+i, truncate(lines[top+i], bw-2), tcell.StyleDefault)
		}
		u.s.Show()
		switch e := u.s.PollEvent().(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			switch e.Key() {
			case tcell.KeyCtrlC:
				return CodeInterrupt
			case tcell.KeyEscape:
				return 255
			case tcell.KeyEnter:
				return 0
			case tcell.KeyDown:
				if top+1 < len(lines) {
					top++
				}
			case tcell.KeyUp:
				if top > 0 {
					top--
				}
			case tcell.KeyPgDn:
				top += h
				if top >= len(lines) {
					top = len(lines) - 1
				}
			case tcell.KeyPgUp:
				top -= h
				if top < 0 {
					top = 0
				}
			}
		}
	}
}

func (u *ui) programBox(c *Command) int {
	r := c.Input
	if r == nil {
		r = os.Stdin
	}
	return u.streamBox(c, r)
}

func (u *ui) prgBox(c *Command) int {
	cmd := exec.Command("sh", "-c", c.Cmd)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	_ = cmd.Run()
	return u.streamBox(c, &buf)
}
