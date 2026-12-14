// File: "extra.go"
// fselect/dselect, editbox, inputmenu, buildlist, treeview.

package cdialog

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// --- fselect / dselect ----------------------------------------------------

type fsEntry struct {
	name  string
	isDir bool
}

// fileSelect - выбор файла/каталога с двумя окнами и строкой ввода.
func (u *ui) fileSelect(c *Command) (string, int) {
	dir, entry := splitPath(c.File)
	focus := 2 // 0 каталоги, 1 файлы, 2 строка ввода
	selDir, selFile := 0, 0
	topDir, topFile := 0, 0
	for {
		dirs, files, err := readDir(dir)
		if err != nil {
			return "", 255
		}
		if selDir >= len(dirs) {
			selDir = len(dirs) - 1
		}
		if selFile >= len(files) {
			selFile = len(files) - 1
		}
		if selDir < 0 {
			selDir = 0
		}
		if selFile < 0 {
			selFile = 0
		}
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 60, 16)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		half := (bw - 3) / 2
		u.text(bx+1, by+1, "Directories", tcell.StyleDefault.Bold(true))
		u.text(bx+2+half, by+1, "Files", tcell.StyleDefault.Bold(true))
		u.text(bx+1, by+2, strings.Repeat("-", half-1), tcell.StyleDefault.Dim(true))
		u.text(bx+2+half, by+2, strings.Repeat("-", half-1), tcell.StyleDefault.Dim(true))
		listH := bh - 6
		if listH < 1 {
			listH = 1
		}
		topDir = scrollTop(selDir, topDir, listH)
		topFile = scrollTop(selFile, topFile, listH)
		drawList(u, bx+1, by+3, half-1, listH, dirs, selDir, topDir, focus == 0)
		drawList(u, bx+2+half, by+3, half-1, listH, files, selFile, topFile, focus == 1)
		line := "[" + entry + "]"
		st := tcell.StyleDefault
		if focus == 2 {
			st = st.Reverse(true)
		}
		u.text(bx+1, by+bh-3, truncate(line, bw-2), st)
		bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
		u.buttons(bs.labels, -1, bx, by+bh-2, bw, tcell.StyleDefault)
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
			case tcell.KeyTab, tcell.KeyBacktab, tcell.KeyLeft, tcell.KeyRight:
				if e.Key() == tcell.KeyLeft || e.Key() == tcell.KeyBacktab {
					focus = (focus + 2) % 3
				} else {
					focus = (focus + 1) % 3
				}
			case tcell.KeyUp:
				switch focus {
				case 0:
					if selDir > 0 {
						selDir--
					}
				case 1:
					if selFile > 0 {
						selFile--
					}
				}
			case tcell.KeyDown:
				switch focus {
				case 0:
					if selDir+1 < len(dirs) {
						selDir++
					}
				case 1:
					if selFile+1 < len(files) {
						selFile++
					}
				}
			case tcell.KeyEnter:
				if focus == 0 && len(dirs) > 0 {
					dir = filepath.Join(dir, dirs[selDir])
					entry, selDir, selFile = "", 0, 0
					continue
				}
				if focus == 1 && len(files) > 0 {
					entry = files[selFile]
				}
				return u.fsResult(c, dir, entry), 0
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if focus == 2 {
					r := []rune(entry)
					if len(r) > 0 {
						entry = string(r[:len(r)-1])
					}
				}
			case tcell.KeyRune:
				if e.Rune() == ' ' && focus != 2 {
					if focus == 0 && selDir < len(dirs) {
						entry = dirs[selDir]
					} else if focus == 1 && selFile < len(files) {
						entry = files[selFile]
					}
					continue
				}
				if focus != 2 {
					focus = 2
				}
				if len([]rune(entry)) < c.MaxInput {
					entry += string(e.Rune())
				}
				// Ближайшее совпадение в текущих списках.
				if selDir < len(dirs) {
					if i := matchEntry(dirs, entry); i >= 0 {
						selDir = i
					}
				}
				if selFile < len(files) {
					if i := matchEntry(files, entry); i >= 0 {
						selFile = i
					}
				}
			}
		}
	}
}

func (u *ui) fsResult(c *Command, dir, entry string) string {
	if entry == "" {
		return filepath.Clean(dir)
	}
	if filepath.IsAbs(entry) {
		return filepath.Clean(entry)
	}
	p := filepath.Join(dir, entry)
	if c.Kind == KindDSelect {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return filepath.Clean(dir)
		}
	}
	return filepath.Clean(p)
}

func splitPath(p string) (dir, entry string) {
	if p == "" {
		return ".", ""
	}
	if fi, err := os.Stat(p); err == nil && fi.IsDir() {
		return filepath.Clean(p), ""
	}
	return filepath.Dir(p), filepath.Base(p)
}

func readDir(dir string) (dirs, files []string, err error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	dirs = append(dirs, "..")
	for _, it := range items {
		if it.IsDir() {
			dirs = append(dirs, it.Name())
		} else {
			files = append(files, it.Name())
		}
	}
	sort.Strings(dirs[1:])
	sort.Strings(files)
	return dirs, files, nil
}

func matchEntry(list []string, prefix string) int {
	for i, s := range list {
		if strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix)) {
			return i
		}
	}
	return -1
}

func scrollTop(sel, top, h int) int {
	if sel < top {
		top = sel
	}
	if sel >= top+h {
		top = sel - h + 1
	}
	if top < 0 {
		top = 0
	}
	return top
}

func drawList(u *ui, x, y, w, h int, list []string, sel, top int, active bool) {
	if w < 1 || h < 1 {
		return
	}
	for i := 0; i < h && top+i < len(list); i++ {
		st := tcell.StyleDefault
		if active && top+i == sel {
			st = st.Reverse(true)
		}
		u.text(x, y+i, truncate(list[top+i], w), st)
	}
}

// --- editbox --------------------------------------------------------------

func (u *ui) editBox(c *Command) (string, int) {
	data, err := os.ReadFile(c.File)
	if err != nil {
		return "", 255
	}
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	lines := strings.Split(s, "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}
	textLines := make([][]rune, len(lines))
	for i, l := range lines {
		textLines[i] = []rune(expandTabs(c, l))
	}
	row, col := 0, 0
	scroll := 0
	focus := -1
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 60, 16)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		h := bh - 3
		if h < 1 {
			h = 1
		}
		if row < scroll {
			scroll = row
		}
		if row >= scroll+h {
			scroll = row - h + 1
		}
		for i := 0; i < h && scroll+i < len(textLines); i++ {
			line := textLines[scroll+i]
			st := tcell.StyleDefault
			u.text(bx+1, by+1+i, truncate(string(line), bw-2), st)
		}
		if focus < 0 {
			cx := bx + 1 + dispWidth(string(textLines[row][:col]))
			cy := by + 1 + row - scroll
			if cx < bx+bw-1 && cy >= by+1 && cy < by+1+h {
				u.set(cx, cy, '_', tcell.StyleDefault.Reverse(true))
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
			case tcell.KeyTab:
				focus = moveButtons(focus, len(bs.labels), false)
			case tcell.KeyBacktab:
				focus = moveButtons(focus, len(bs.labels), true)
			case tcell.KeyEnter:
				if focus >= 0 {
					code := bs.codes[focus]
					if code == 0 {
						return editResult(c, textLines), 0
					}
					return "", code
				}
				line := textLines[row]
				left := string(line[:col])
				right := string(line[col:])
				textLines[row] = []rune(left)
				textLines = append(textLines[:row+1],
					append([][]rune{[]rune(right)}, textLines[row+1:]...)...)
				row++
				col = 0
			case tcell.KeyUp:
				if row > 0 {
					row--
					col = min(col, len(textLines[row]))
				}
			case tcell.KeyDown:
				if row+1 < len(textLines) {
					row++
					col = min(col, len(textLines[row]))
				}
			case tcell.KeyLeft:
				if col > 0 {
					col--
				} else if row > 0 {
					row--
					col = len(textLines[row])
				}
			case tcell.KeyRight:
				if col < len(textLines[row]) {
					col++
				} else if row+1 < len(textLines) {
					row++
					col = 0
				}
			case tcell.KeyHome:
				col = 0
			case tcell.KeyEnd:
				col = len(textLines[row])
			case tcell.KeyPgUp:
				row -= h
				if row < 0 {
					row = 0
				}
				col = min(col, len(textLines[row]))
			case tcell.KeyPgDn:
				row += h
				if row >= len(textLines) {
					row = len(textLines) - 1
				}
				col = min(col, len(textLines[row]))
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if col > 0 {
					line := textLines[row]
					textLines[row] = append(line[:col-1], line[col:]...)
					col--
				} else if row > 0 {
					prev := textLines[row-1]
					col = len(prev)
					textLines[row-1] = append(prev, textLines[row]...)
					textLines = append(textLines[:row], textLines[row+1:]...)
					row--
				}
			case tcell.KeyDelete:
				line := textLines[row]
				if col < len(line) {
					textLines[row] = append(line[:col], line[col+1:]...)
				} else if row+1 < len(textLines) {
					textLines[row] = append(line, textLines[row+1]...)
					textLines = append(textLines[:row+1], textLines[row+2:]...)
				}
			case tcell.KeyRune:
				if focus < 0 {
					line := textLines[row]
					textLines[row] = append(line[:col],
						append([]rune{e.Rune()}, line[col:]...)...)
					col++
				}
			}
		}
	}
}

func editResult(c *Command, lines [][]rune) string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = string(l)
	}
	if c.OutputSeparatorSet {
		return strings.Join(out, c.OutputSeparator) + c.OutputSeparator
	}
	return strings.Join(out, "\n")
}

// --- inputmenu ------------------------------------------------------------

func (u *ui) inputMenu(c *Command) (string, int) {
	if len(c.Items) == 0 {
		return "", 1
	}
	sel := 0
	if c.DefaultItem != "" {
		for i, it := range c.Items {
			if it.Tag == c.DefaultItem {
				sel = i
			}
		}
	}
	renaming := false
	edit := []rune{}
	eCol := 0
	focus := -1
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	// inputmenu всегда показывает кнопку Rename (Extra с кодом 3).
	if !c.ExtraButton {
		labels := make([]string, 0, len(bs.labels)+1)
		codes := make([]int, 0, len(bs.codes)+1)
		for i, l := range bs.labels {
			labels = append(labels, l)
			codes = append(codes, bs.codes[i])
			if bs.codes[i] == 0 {
				label := c.ExtraLabel
				if label == "" || label == "Extra" {
					label = "Rename"
				}
				labels = append(labels, label)
				codes = append(codes, 3)
			}
		}
		bs.labels, bs.codes = labels, codes
	}
	focus = defaultFocus(c, bs)
	startRename := func() {
		renaming = true
		edit = []rune(c.Items[sel].Desc)
		eCol = 0
	}
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, len(c.Items)+7)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		for i, l := range wrap(prepareText(c, c.Text), bw-4) {
			if by+1+i >= by+bh-4 {
				break
			}
			u.text(bx+2, by+1+i, l, tcell.StyleDefault)
		}
		listY := by + 2 + len(wrap(prepareText(c, c.Text), bw-4))
		listH := by + bh - 2 - listY
		if listH < 1 {
			listH = 1
		}
		top := scrollTop(sel, 0, listH)
		for i := 0; i < listH && top+i < len(c.Items); i++ {
			idx := top + i
			st := tcell.StyleDefault
			if idx == sel && focus < 0 {
				st = st.Reverse(true)
			}
			u.text(bx+2, listY+i, truncate(menuLabel(c.Items[idx].Desc, c.Items[idx].Tag), bw-4), st)
		}
		if renaming {
			u.text(bx+2, by+bh-3, "Rename: "+string(edit), tcell.StyleDefault.Reverse(true))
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
				if renaming {
					renaming = false
					continue
				}
				return "", 255
			case tcell.KeyF2:
				if !renaming {
					startRename()
				}
			case tcell.KeyTab:
				focus = moveButtons(focus, len(bs.labels), false)
			case tcell.KeyBacktab:
				focus = moveButtons(focus, len(bs.labels), true)
			case tcell.KeyUp:
				if !renaming && sel > 0 {
					sel--
				}
			case tcell.KeyDown:
				if !renaming && sel+1 < len(c.Items) {
					sel++
				}
			case tcell.KeyEnter:
				if renaming {
					c.Items[sel].Desc = string(edit)
					return "RENAMED " + c.Items[sel].Tag + " " + c.Items[sel].Desc, 3
				}
				if focus >= 0 {
					code := bs.codes[focus]
					if code == 3 {
						startRename()
						continue
					}
					if code == 0 {
						return c.Items[sel].Tag, 0
					}
					return "", code
				}
				return c.Items[sel].Tag, 0
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if renaming && eCol > 0 {
					edit = append(edit[:eCol-1], edit[eCol:]...)
					eCol--
				}
			case tcell.KeyDelete:
				if renaming && eCol < len(edit) {
					edit = append(edit[:eCol], edit[eCol+1:]...)
				}
			case tcell.KeyLeft:
				if renaming && eCol > 0 {
					eCol--
				}
			case tcell.KeyRight:
				if renaming && eCol < len(edit) {
					eCol++
				}
			case tcell.KeyHome:
				if renaming {
					eCol = 0
				}
			case tcell.KeyEnd:
				if renaming {
					eCol = len(edit)
				}
			case tcell.KeyRune:
				if renaming {
					if len(edit) < c.MaxInput {
						edit = append(edit[:eCol],
							append([]rune{e.Rune()}, edit[eCol:]...)...)
						eCol++
					}
				}
			}
		}
	}
}

// --- buildlist ------------------------------------------------------------

func (u *ui) buildList(c *Command) (string, int) {
	if len(c.Items) == 0 {
		return "", 1
	}
	left := []Item{}
	right := []Item{}
	for _, it := range c.Items {
		if it.On {
			right = append(right, it)
		} else {
			left = append(left, it)
		}
	}
	side := 0 // 0 left, 1 right
	selL, selR := 0, 0
	topL, topR := 0, 0
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	focus := defaultFocus(c, bs)
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 64, 16)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		for i, l := range wrap(prepareText(c, c.Text), bw-4) {
			if by+1+i >= by+bh-4 {
				break
			}
			u.text(bx+2, by+1+i, l, tcell.StyleDefault)
		}
		listY := by + 2 + len(wrap(prepareText(c, c.Text), bw-4))
		listH := by + bh - 2 - listY
		if listH < 1 {
			listH = 1
		}
		half := (bw - 3) / 2
		topL = scrollTop(selL, topL, listH)
		topR = scrollTop(selR, topR, listH)
		drawItems(u, bx+1, listY, half-1, listH, left, selL, topL,
			focus < 0 && side == 0)
		drawItems(u, bx+2+half, listY, half-1, listH, right, selR, topR,
			focus < 0 && side == 1)
		u.text(bx+1, by+bh-3, "^", tcell.StyleDefault.Dim(true))
		u.text(bx+bw-2, by+bh-3, "$", tcell.StyleDefault.Dim(true))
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
			case tcell.KeyTab, tcell.KeyRight:
				if c.VisitItems {
					focus = moveFocus(focus, len(bs.labels), false)
				} else {
					focus = moveButtons(focus, len(bs.labels), false)
				}
			case tcell.KeyBacktab, tcell.KeyLeft:
				if c.VisitItems {
					focus = moveFocus(focus, len(bs.labels), true)
				} else {
					focus = moveButtons(focus, len(bs.labels), true)
				}
			case tcell.KeyUp:
				if side == 0 && selL > 0 {
					selL--
				} else if side == 1 && selR > 0 {
					selR--
				}
			case tcell.KeyDown:
				if side == 0 && selL+1 < len(left) {
					selL++
				} else if side == 1 && selR+1 < len(right) {
					selR++
				}
			case tcell.KeyEnter:
				if focus >= 0 {
					code := bs.codes[focus]
					switch code {
					case 0:
						return buildResult(c, right), 0
					case 2:
						return "HELP " + itemHelpText(c, selL), 2
					default:
						return "", code
					}
				}
				return buildResult(c, right), 0
			case tcell.KeyRune:
				switch e.Rune() {
				case '^':
					side = 0
				case '$':
					side = 1
				case ' ':
					if true {
						if side == 0 && selL < len(left) {
							right = append(right, left[selL])
							left = append(left[:selL], left[selL+1:]...)
							if selL >= len(left) && selL > 0 {
								selL--
							}
						} else if side == 1 && selR < len(right) {
							left = append(left, right[selR])
							right = append(right[:selR], right[selR+1:]...)
							if selR >= len(right) && selR > 0 {
								selR--
							}
						}
					}
				}
			}
		}
	}
}

func drawItems(u *ui, x, y, w, h int, items []Item, sel, top int, active bool) {
	for i := 0; i < h && top+i < len(items); i++ {
		st := tcell.StyleDefault
		if active && top+i == sel {
			st = st.Reverse(true)
		}
		u.text(x, y+i, truncate(items[top+i].Desc, w), st)
	}
}

func buildResult(c *Command, items []Item) string {
	if !c.Reorder {
		items = append([]Item(nil), items...)
		sort.SliceStable(items, func(i, j int) bool {
			return items[i].Ord < items[j].Ord
		})
	}
	tags := make([]string, len(items))
	for i, it := range items {
		tags[i] = it.Tag
	}
	return formatTags(c, tags, false)
}

// --- treeview -------------------------------------------------------------

func (u *ui) treeView(c *Command) (string, int) {
	if len(c.Items) == 0 {
		return "", 1
	}
	visible := make([]int, 0, len(c.Items))
	collapsed := make([]bool, len(c.Items))
	rebuild := func() {
		visible = visible[:0]
		hideDepth := -1
		for i, it := range c.Items {
			if hideDepth >= 0 && it.Depth > hideDepth {
				continue
			}
			hideDepth = -1
			visible = append(visible, i)
			if collapsed[i] {
				hideDepth = it.Depth
			}
		}
	}
	rebuild()
	on := make([]bool, len(c.Items))
	for i, it := range c.Items {
		on[i] = it.On
	}
	sel := 0
	for i, vi := range visible {
		if on[vi] {
			sel = i
			break
		}
	}
	bs := buttonsFor(c, c.OKLabel, c.CancelLabel)
	focus := defaultFocus(c, bs)
	for {
		u.s.Clear()
		u.backtitle(c)
		bx, by, bw, bh := u.geom(c, 50, len(c.Items)+7)
		u.frame(bx, by, bw, bh, c.Title, tcell.StyleDefault)
		for i, l := range wrap(prepareText(c, c.Text), bw-4) {
			if by+1+i >= by+bh-4 {
				break
			}
			u.text(bx+2, by+1+i, l, tcell.StyleDefault)
		}
		listY := by + 2 + len(wrap(prepareText(c, c.Text), bw-4))
		listH := by + bh - 2 - listY
		if listH < 1 {
			listH = 1
		}
		top := scrollTop(sel, 0, listH)
		for i := 0; i < listH && top+i < len(visible); i++ {
			idx := top + i
			it := c.Items[visible[idx]]
			st := tcell.StyleDefault
			if on[visible[idx]] {
				st = st.Bold(true)
			}
			if idx == sel && focus < 0 {
				st = st.Reverse(true)
			}
			mark := "  "
			if idx+1 < len(visible) && c.Items[visible[idx+1]].Depth > it.Depth {
				if collapsed[visible[idx]] {
					mark = "+ "
				} else {
					mark = "- "
				}
			}
			line := strings.Repeat("  ", it.Depth) + mark + it.Desc
			u.text(bx+2, listY+i, truncate(line, bw-4), st)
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
			case tcell.KeyTab:
				focus = moveButtons(focus, len(bs.labels), false)
			case tcell.KeyBacktab:
				focus = moveButtons(focus, len(bs.labels), true)
			case tcell.KeyUp:
				if sel > 0 {
					sel--
				}
			case tcell.KeyDown:
				if sel+1 < len(visible) {
					sel++
				}
			case tcell.KeyLeft:
				if true {
					node := visible[sel]
					hasChild := sel+1 < len(visible) && c.Items[visible[sel+1]].Depth > c.Items[node].Depth
					if hasChild && !collapsed[node] {
						collapsed[node] = true
					} else {
						// Перейти к родителю.
						for i := sel - 1; i >= 0; i-- {
							if c.Items[visible[i]].Depth < c.Items[node].Depth {
								sel = i
								break
							}
						}
					}
					rebuild()
					if sel >= len(visible) {
						sel = len(visible) - 1
					}
				}
			case tcell.KeyRight:
				if true {
					node := visible[sel]
					if collapsed[node] {
						collapsed[node] = false
					} else if sel+1 < len(visible) && c.Items[visible[sel+1]].Depth > c.Items[node].Depth {
						sel++
					}
					rebuild()
				}
			case tcell.KeyEnter:
				if focus >= 0 {
					code := bs.codes[focus]
					if code == 0 {
						return treeResult(c, c.Items, on), 0
					}
					return "", code
				}
				return treeResult(c, c.Items, on), 0
			case tcell.KeyRune:
				if e.Rune() == ' ' {
					idx := visible[sel]
					for i := range on {
						on[i] = i == idx
					}
				}
			}
		}
	}
}

// treeResult возвращает тег отмеченного (On) пункта.
func treeResult(c *Command, items []Item, on []bool) string {
	for i, it := range items {
		if on[i] {
			return quoteOne(c, it.Tag)
		}
	}
	return ""
}

// formatTags форматирует результат списка по правилам dialog.
func formatTags(c *Command, tags []string, trailing bool) string {
	if len(tags) == 0 {
		return ""
	}
	if c.Separate {
		sep := "\n"
		if c.OutputSeparatorSet {
			sep = c.OutputSeparator
		}
		out := strings.Join(tags, sep)
		if trailing {
			out += sep
		}
		return out
	}
	if c.OutputSeparatorSet {
		return c.OutputSeparator + strings.Join(tags, c.OutputSeparator)
	}
	q := make([]string, len(tags))
	for i, t := range tags {
		q[i] = quoteList(c, t)
	}
	return strings.Join(q, " ")
}

// quoteList всегда квотирует элементы списка по необходимости.
func quoteList(c *Command, s string) string {
	if strings.ContainsAny(s, " \t\n\"'\\") {
		if c.SingleQuoted {
			return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
		}
		var b strings.Builder
		b.WriteByte('"')
		for _, r := range s {
			if r == '"' || r == '\\' {
				b.WriteByte('\\')
			}
			b.WriteRune(r)
		}
		b.WriteByte('"')
		return b.String()
	}
	return s
}

// quoteOne квотирует одиночный результат при --quoted/--single-quoted.
func quoteOne(c *Command, s string) string {
	if c.Quoted || c.SingleQuoted {
		return quoteList(c, s)
	}
	return s
}

// EOF: "extra.go"
