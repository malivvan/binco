package main

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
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
	fmt.Fprintln(p.w, p.paint(ansiBold, fmt.Sprintf(format, args...)))
}

// section prints a cyan section heading.
func (p *pretty) section(format string, args ...any) {
	fmt.Fprintln(p.w)
	fmt.Fprintln(p.w, p.paint(ansiCyan+ansiBold, fmt.Sprintf(format, args...)))
}

// hint prints a dim explanatory line.
func (p *pretty) hint(format string, args ...any) {
	fmt.Fprintln(p.w, p.paint(ansiDim, fmt.Sprintf(format, args...)))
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

// table prints an aligned table with a bold header row.
func (p *pretty) table(header []string, rows [][]string) {
	tw := tabwriter.NewWriter(p.w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, strings.Join(header, "\t"))
	for _, row := range rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	_ = tw.Flush()
}

// blank prints an empty line.
func (p *pretty) blank() { fmt.Fprintln(p.w) }
