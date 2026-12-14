// File: "boxes.go"
// textbox/tailbox/tailboxbg/pause.

package cdialog

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

type pauseDone struct{ when time.Time }

func (e pauseDone) When() time.Time { return e.when }

// readLines читает файл в строки (пустой файл - одна пустая строка).
func readLines(name string) ([]string, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n"), nil
}

// textbox показывает файл с прокруткой и поиском.
func (u *ui) textbox(c *Command) int {
	lines, err := readLines(c.File)
	if err != nil {
		return 255
	}
	top, left := 0, 0
	search := ""
	searching := false
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, 12)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		h := bh - 2
		if h < 1 {
			h = 1
		}
		for i := 0; i < h && top+i < len(lines); i++ {
			line := expandTabs(c, lines[top+i])
			if left < dispWidth(line) {
				line = sliceCells(line, left)
			} else {
				line = ""
			}
			u.text(bx+1, by+1+i, truncate(line, bw-2), tcell.StyleDefault)
		}
		if searching {
			u.text(bx+1, by+bh-1, "/"+search, tcell.StyleDefault.Reverse(true))
		}
		bs := buttonsFor(c, c.ExitLabel, "")
		u.buttons(bs.labels, -1, bx, by+bh-2, bw, tcell.StyleDefault)
		u.hline(c, bx, by, bw, bh)
		u.s.Show()
		switch e := u.poll().(type) {
		case *tcell.EventResize:
			u.s.Sync()
		case *tcell.EventKey:
			if searching {
				switch e.Key() {
				case tcell.KeyEnter:
					if search != "" {
						if i := findLine(lines, search, top+1, 1); i >= 0 {
							top = i
						}
					}
					searching = false
				case tcell.KeyEscape:
					searching = false
				case tcell.KeyBackspace, tcell.KeyBackspace2:
					if len(search) > 0 {
						search = search[:len(search)-1]
					}
				case tcell.KeyRune:
					search += string(e.Rune())
				}
				continue
			}
			switch e.Key() {
			case tcell.KeyCtrlC:
				return CodeInterrupt
			case tcell.KeyEscape:
				return 255
			case tcell.KeyEnter:
				return 0
			case tcell.KeyUp:
				if top > 0 {
					top--
				}
			case tcell.KeyDown:
				if top+1 < len(lines) {
					top++
				}
			case tcell.KeyPgUp:
				top -= h
				if top < 0 {
					top = 0
				}
			case tcell.KeyPgDn:
				top += h
				if top >= len(lines) {
					top = len(lines) - 1
				}
				if top < 0 {
					top = 0
				}
			case tcell.KeyHome:
				top = 0
			case tcell.KeyEnd:
				top = len(lines) - 1
				if top < 0 {
					top = 0
				}
			case tcell.KeyLeft:
				if left > 0 {
					left--
				}
			case tcell.KeyRight:
				left++
			case tcell.KeyRune:
				switch e.Rune() {
				case 'h':
					if left > 0 {
						left--
					}
				case 'l':
					left++
				case 'j':
					if top+1 < len(lines) {
						top++
					}
				case 'k':
					if top > 0 {
						top--
					}
				case '0':
					left = 0
				case '/':
					searching, search = true, ""
				case '?':
					searching, search = true, ""
				case 'B':
					top -= h
					if top < 0 {
						top = 0
					}
				case 'N':
					top += h
					if top >= len(lines) {
						top = len(lines) - 1
					}
				}
			}
		}
	}
}

func findLine(lines []string, q string, from, dir int) int {
	for i := from; i >= 0 && i < len(lines); i += dir {
		if strings.Contains(strings.ToLower(lines[i]), strings.ToLower(q)) {
			return i
		}
	}
	return -1
}

// sliceCells отбрасывает left ячеек слева.
func sliceCells(s string, left int) string {
	used := 0
	for i, r := range s {
		if used >= left {
			return s[i:]
		}
		used += runeWidth(r)
	}
	return ""
}

type tailTick struct{ when time.Time }

func (e tailTick) When() time.Time { return e.when }

// tailbox - показ файла с периодическим перечитыванием (follow).
func (u *ui) tailbox(c *Command) int {
	top, left := 0, 0
	timer := time.NewTicker(500 * time.Millisecond)
	defer timer.Stop()
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case <-timer.C:
				_ = u.s.PostEvent(tailTick{when: time.Now()})
			case <-done:
				return
			}
		}
	}()
	for {
		lines, err := readLines(c.File)
		if err != nil {
			return 255
		}
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, 12)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		h := bh - 2
		if h < 1 {
			h = 1
		}
		if len(lines) > h && top == 0 {
			top = len(lines) - h
		}
		if top > len(lines)-1 {
			top = len(lines) - 1
		}
		if top < 0 {
			top = 0
		}
		for i := 0; i < h && top+i < len(lines); i++ {
			line := expandTabs(c, lines[top+i])
			if left < dispWidth(line) {
				line = sliceCells(line, left)
			} else {
				line = ""
			}
			u.text(bx+1, by+1+i, truncate(line, bw-2), tcell.StyleDefault)
		}
		bs := buttonsFor(c, c.ExitLabel, "")
		u.buttons(bs.labels, -1, bx, by+bh-2, bw, tcell.StyleDefault)
		u.hline(c, bx, by, bw, bh)
		u.s.Show()
		switch e := u.poll().(type) {
		case tailTick:
			if len(lines) > h {
				top = len(lines) - h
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
				return 0
			case tcell.KeyUp:
				if top > 0 {
					top--
				}
			case tcell.KeyDown:
				if top+1 < len(lines) {
					top++
				}
			case tcell.KeyLeft:
				if left > 0 {
					left--
				}
			case tcell.KeyRight:
				left++
			case tcell.KeyRune:
				switch e.Rune() {
				case 'h':
					if left > 0 {
						left--
					}
				case 'l':
					left++
				case 'j':
					if top+1 < len(lines) {
						top++
					}
				case 'k':
					if top > 0 {
						top--
					}
				case '0':
					left = 0
				}
			}
		}
	}
}

// tailboxBG не блокирует сценарий; с --no-kill печатает PID.
// Окно рисуется один раз (как фоновый просмотр в dialog) и остаётся
// на экране до Fini; с --sleep его можно рассмотреть/снять.
func (u *ui) tailboxBG(c *Command) int {
	if c.NoKill {
		fmt.Fprintf(os.Stderr, "%d", os.Getpid())
	}
	lines, err := readLines(c.File)
	if err != nil {
		return 0
	}
	u.s.Clear()
	u.backtitle(c)
	bx, by, bw, bh := u.geom(c, 50, 12)
	u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
	h := bh - 2
	if h < 1 {
		h = 1
	}
	top := 0
	if len(lines) > h {
		top = len(lines) - h
	}
	for i := 0; i < h && top+i < len(lines); i++ {
		line := expandTabs(c, lines[top+i])
		u.text(bx+1, by+1+i, truncate(line, bw-2), tcell.StyleDefault)
	}
	bs := buttonsFor(c, c.ExitLabel, "")
	u.buttons(bs.labels, -1, bx, by+bh-2, bw, tcell.StyleDefault)
	u.hline(c, bx, by, bw, bh)
	u.s.Show()
	return 0
}

const pauseBarWidth = 20

// pause показывает текст и завершается через Seconds (Enter/Esc - раньше).
func (u *ui) pause(c *Command) int {
	sec := c.Seconds
	if sec < 0 {
		sec = 0
	}
	start := time.Now()
	timer := time.AfterFunc(time.Duration(sec)*time.Second, func() {
		_ = u.s.PostEvent(pauseDone{when: time.Now()})
	})
	defer timer.Stop()
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, 8)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		for i, l := range wrap(prepareText(c, c.Text), bw-4) {
			if by+1+i >= by+bh-2 {
				break
			}
			u.text(bx+2, by+1+i, l, tcell.StyleDefault)
		}
		remain := sec - int(time.Since(start).Seconds())
		if remain < 0 {
			remain = 0
		}
		fill := 0
		if sec > 0 && remain < sec {
			fill = (sec - remain) * pauseBarWidth / sec
		}
		u.text(bx+2, by+bh-3, "["+strings.Repeat("#", fill)+
			strings.Repeat("-", pauseBarWidth-fill)+"]", tcell.StyleDefault)
		u.hline(c, bx, by, bw, bh)
		u.s.Show()
		switch e := u.poll().(type) {
		case pauseDone:
			return 0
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

// EOF: "boxes.go"
