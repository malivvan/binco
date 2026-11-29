package main

import (
	"fmt"
	"io"
	"regexp"
	"strings"
)

// ANSI escapes used by pretty. They are only emitted when the destination is a
// terminal, so redirected output stays clean.
const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiDim    = "\x1b[2m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiCyan   = "\x1b[36m"
)

// pretty prints human-facing reports: colored titles, sections and aligned
// tables. Reports go to stdout; log lines stay on stderr.
type pretty struct {
	w     io.Writer
	color bool
}

// newPretty returns a reporter for w.
func newPretty(w io.Writer) *pretty {
	return &pretty{w: w, color: isTerminal(w)}
}

// paint wraps s in an ANSI escape when colors are enabled.
func (p *pretty) paint(code, s string) string {
	if !p.color {
		return s
	}
	return code + s + ansiReset
}

// title prints a bold report title.
func (p *pretty) title(format string, args ...any) {
	_, _ = fmt.Fprintln(p.w, p.paint(ansiBold, fmt.Sprintf(format, args...)))
}

// section prints a cyan section heading.
func (p *pretty) section(format string, args ...any) {
	_, _ = fmt.Fprintln(p.w)
	_, _ = fmt.Fprintln(p.w, p.paint(ansiCyan+ansiBold, fmt.Sprintf(format, args...)))
}

// hint prints a dim explanatory line.
func (p *pretty) hint(format string, args ...any) {
	_, _ = fmt.Fprintln(p.w, p.paint(ansiDim, fmt.Sprintf(format, args...)))
}

// status paints a status word: ok is green, warn yellow, bad red.
func (p *pretty) status(kind, s string) string {
	switch kind {
	case "ok":
		return p.paint(ansiGreen, s)
	case "warn":
		return p.paint(ansiYellow, s)
	case "bad":
		return p.paint(ansiRed, s)
	default:
		return s
	}
}

// ansiRE matches the escape sequences paint emits, so padding can ignore them.
var ansiRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

// visibleWidth is the number of runes a cell occupies on screen.
func visibleWidth(s string) int {
	return len([]rune(ansiRE.ReplaceAllString(s, "")))
}

// padRight pads s to width visible runes.
func padRight(s string, width int) string {
	if n := visibleWidth(s); n < width {
		return s + strings.Repeat(" ", width-n)
	}
	return s
}

// table prints an aligned table. Cells may carry ANSI colors; padding uses the
// visible width, so the columns stay aligned.
func (p *pretty) table(header []string, rows [][]string) {
	widths := make([]int, len(header))
	for i, cell := range header {
		widths[i] = visibleWidth(cell)
	}
	for _, row := range rows {
		for i, cell := range row {
			if w := visibleWidth(cell); i < len(widths) && w > widths[i] {
				widths[i] = w
			}
		}
	}
	head := make([]string, len(header))
	for i, cell := range header {
		if i < len(widths)-1 {
			cell = padRight(cell, widths[i])
		}
		head[i] = p.paint(ansiBold, cell)
	}
	_, _ = fmt.Fprintln(p.w, strings.Join(head, "  "))
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			if i < len(widths)-1 {
				cell = padRight(cell, widths[i])
			}
			cells[i] = cell
		}
		_, _ = fmt.Fprintln(p.w, strings.Join(cells, "  "))
	}
}

// blank prints an empty line.
func (p *pretty) blank() { _, _ = fmt.Fprintln(p.w) }
