package main

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// pretty prints the run and scan reports: plain headings and aligned tables.
type pretty struct {
	w io.Writer
}

// newPretty returns a reporter for w.
func newPretty(w io.Writer) *pretty {
	return &pretty{w: w}
}

// title prints the report title.
func (p *pretty) title(format string, args ...any) {
	_, _ = fmt.Fprintf(p.w, format+"\n", args...)
}

// section prints a section heading after a blank line.
func (p *pretty) section(format string, args ...any) {
	_, _ = fmt.Fprintf(p.w, "\n"+format+"\n", args...)
}

// hint prints one explanatory line.
func (p *pretty) hint(format string, args ...any) {
	_, _ = fmt.Fprintf(p.w, format+"\n", args...)
}

// table prints an aligned table with a header row.
func (p *pretty) table(header []string, rows [][]string) {
	tw := tabwriter.NewWriter(p.w, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, strings.Join(header, "\t"))
	for _, row := range rows {
		_, _ = fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	_ = tw.Flush()
}

// blank prints an empty line.
func (p *pretty) blank() {
	_, _ = fmt.Fprintln(p.w)
}
