// File: "text.go"
// Текст: пробелы, табы, цвета \Z, strftime, кавычки.

package cdialog

import (
	"fmt"
	"strings"
	"time"
)

// prepareText применяет whitespace-опции dialog к тексту.
func prepareText(c *Command, s string) string {
	if c == nil {
		return s
	}
	// Подстроки "\n" разворачиваются, если не задан --no-nl-expand.
	if !c.NoNlExpand {
		s = strings.ReplaceAll(s, `\n`, "\n")
	}
	if c.Trim {
		lines := strings.Split(s, "\n")
		for i := range lines {
			lines[i] = strings.Join(strings.Fields(lines[i]), " ")
		}
		if c.CrWrap {
			return strings.Join(lines, "\n")
		}
		return strings.Join(lines, " ")
	}
	if c.CrWrap {
		if !c.NoCollapse {
			return collapseSpaces(s)
		}
		return s
	}
	if !c.NoCollapse {
		s = collapseSpaces(s)
	}
	return strings.ReplaceAll(s, "\n", " ")
}

// collapseSpaces заменяет табы и серии пробелов одним пробелом, сохраняя
// переводы строк.
func collapseSpaces(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if r == '\n' {
			b.WriteRune(r)
			space = false
			continue
		}
		if r == ' ' || r == '\t' || r == '\r' {
			if !space {
				b.WriteByte(' ')
				space = true
			}
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}

// expandTabs раскрывает табы в тексте (--tab-correct).
func expandTabs(c *Command, s string) string {
	if c == nil || !c.TabCorrect {
		return s
	}
	n := c.TabLen
	if n <= 0 {
		n = 8
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteRune(r)
			col = 0
		case '\t':
			k := n - col%n
			b.WriteString(strings.Repeat(" ", k))
			col += k
		default:
			b.WriteRune(r)
			col += runeWidth(r)
		}
	}
	return b.String()
}

// strftime конвертирует основные спецификаторы strftime в формат Go.
// Полная поддержка не нужна: покрыты спецификаторы, используемые в
// документации dialog и типовых скриптах.
func strftime(format string, t time.Time) string {
	if format == "" {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' || i+1 >= len(format) {
			b.WriteByte(format[i])
			continue
		}
		i++
		switch format[i] {
		case '%':
			b.WriteByte('%')
		case 'Y':
			b.WriteString(t.Format("2006"))
		case 'y':
			b.WriteString(t.Format("06"))
		case 'm':
			b.WriteString(t.Format("01"))
		case 'd':
			b.WriteString(t.Format("02"))
		case 'e':
			b.WriteString(fmt.Sprintf("%2d", t.Day()))
		case 'H':
			b.WriteString(t.Format("15"))
		case 'I':
			b.WriteString(t.Format("03"))
		case 'M':
			b.WriteString(t.Format("04"))
		case 'S':
			b.WriteString(t.Format("05"))
		case 'p':
			b.WriteString(t.Format("PM"))
		case 'a':
			b.WriteString(t.Format("Mon"))
		case 'A':
			b.WriteString(t.Format("Monday"))
		case 'b', 'h':
			b.WriteString(t.Format("Jan"))
		case 'B':
			b.WriteString(t.Format("January"))
		case 'j':
			b.WriteString(fmt.Sprintf("%03d", t.YearDay()))
		case 'w':
			b.WriteString(fmt.Sprintf("%d", int(t.Weekday())))
		case 'u':
			d := int(t.Weekday())
			if d == 0 {
				d = 7
			}
			b.WriteString(fmt.Sprintf("%d", d))
		case 'U':
			b.WriteString(fmt.Sprintf("%02d", (t.YearDay()+6-int(t.Weekday()))/7))
		case 'W':
			wd := (int(t.Weekday()) + 6) % 7
			b.WriteString(fmt.Sprintf("%02d", (t.YearDay()+6-wd)/7))
		case 'V':
			_, wk := t.ISOWeek()
			b.WriteString(fmt.Sprintf("%02d", wk))
		case 'F':
			b.WriteString(t.Format("2006-01-02"))
		case 'T':
			b.WriteString(t.Format("15:04:05"))
		case 'R':
			b.WriteString(t.Format("15:04"))
		case 'D':
			b.WriteString(t.Format("01/02/06"))
		case 'c':
			b.WriteString(t.Format("Mon Jan _2 15:04:05 2006"))
		case 'x':
			b.WriteString(t.Format("01/02/06"))
		case 'X':
			b.WriteString(t.Format("15:04:05"))
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		default:
			b.WriteByte('%')
			b.WriteByte(format[i])
		}
	}
	return b.String()
}

// quoteItem возвращает строку результата в кавычках по правилам dialog.
func quoteItem(c *Command, s string) string {
	if c == nil || s == "" {
		return s
	}
	if !c.Quoted && !c.SingleQuoted {
		return s
	}
	need := strings.ContainsAny(s, " \t\n\"'\\")
	if !need {
		return s
	}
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

// EOF: "text.go"
