// File: "boxes.go"
// --textbox/--tailbox/--tailboxbg/--pause.

package cdialog

import (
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

// textbox показывает файл с прокруткой; Enter/Esc завершают.
func (u *ui) textbox(c *Command) int {
	lines, err := readLines(c.File)
	if err != nil {
		return 255
	}
	top := 0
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
			}
		}
	}
}

type tailTick struct{ when time.Time }

func (e tailTick) When() time.Time { return e.when }

// tailbox - показ файла с периодическим перечитыванием (follow).
func (u *ui) tailbox(c *Command) int {
	top := 0
	timer := time.NewTicker(500 * time.Millisecond)
	defer timer.Stop()
	go func() {
		for range timer.C {
			_ = u.s.PostEvent(tailTick{when: time.Now()})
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
			u.text(bx+1, by+1+i, truncate(lines[top+i], bw-2), tcell.StyleDefault)
		}
		u.s.Show()
		switch e := u.s.PollEvent().(type) {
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
			}
		}
	}
}

// pause показывает текст и завершается через Seconds (Enter/Esc - раньше).
func (u *ui) pause(c *Command) int {
	sec := c.Seconds
	if sec < 0 {
		sec = 0
	}
	timer := time.AfterFunc(time.Duration(sec)*time.Second, func() {
		_ = u.s.PostEvent(pauseDone{when: time.Now()})
	})
	defer timer.Stop()
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, 8)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		for i, l := range wrap(c.Text, bw-4) {
			if by+1+i >= by+bh-1 {
				break
			}
			u.text(bx+2, by+1+i, l, tcell.StyleDefault)
		}
		u.s.Show()
		switch e := u.s.PollEvent().(type) {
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
