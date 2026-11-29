package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// level is a console log severity.
type level int

const (
	levelDebug level = iota
	levelInfo
	levelWarn
	levelError
)

// String returns the three-letter label used in log lines.
func (l level) String() string {
	switch l {
	case levelDebug:
		return "DBG"
	case levelInfo:
		return "INF"
	case levelWarn:
		return "WRN"
	case levelError:
		return "ERR"
	default:
		return "???"
	}
}

// logger writes console-formatted log lines: timestamp, level, message and
// key=value fields, one line per event.
type logger struct {
	mu      sync.Mutex
	w       io.Writer
	verbose bool
}

// newLogger returns a logger writing to w.
func newLogger(w io.Writer, verbose bool) *logger {
	return &logger{w: w, verbose: verbose}
}

// log is the process logger. setupLogger configures it from -verbose.
var log = newLogger(os.Stderr, false)

// setupLogger enables or disables debug events.
func setupLogger(verbose bool) {
	log.mu.Lock()
	log.verbose = verbose
	log.mu.Unlock()
}

// Debug starts a debug event.
func (l *logger) Debug() *event { return &event{l: l, level: levelDebug} }

// Info starts an info event.
func (l *logger) Info() *event { return &event{l: l, level: levelInfo} }

// Warn starts a warning event.
func (l *logger) Warn() *event { return &event{l: l, level: levelWarn} }

// Error starts an error event.
func (l *logger) Error() *event { return &event{l: l, level: levelError} }

// event accumulates the fields of one log line.
type event struct {
	l      *logger
	level  level
	fields strings.Builder
}

// Str adds a string field.
func (e *event) Str(key, value string) *event { return e.field(key, value) }

// Int adds an integer field.
func (e *event) Int(key string, value int) *event {
	return e.field(key, strconv.Itoa(value))
}

// Bool adds a boolean field.
func (e *event) Bool(key string, value bool) *event {
	return e.field(key, strconv.FormatBool(value))
}

// Strs adds a list field.
func (e *event) Strs(key string, values []string) *event {
	if len(values) == 0 {
		return e
	}
	return e.field(key, "["+strings.Join(values, " ")+"]")
}

// Err adds an error field. A nil error adds nothing.
func (e *event) Err(err error) *event {
	if err == nil {
		return e
	}
	return e.field("error", err.Error())
}

// Msg writes the event with the given message.
func (e *event) Msg(msg string) {
	e.l.write(e.level, msg, e.fields.String())
}

// field appends one key=value pair.
func (e *event) field(key, value string) *event {
	e.fields.WriteByte(' ')
	e.fields.WriteString(key)
	e.fields.WriteByte('=')
	e.fields.WriteString(quoteLogValue(value))
	return e
}

// write formats and writes one line. Debug events are dropped unless the
// logger is verbose.
func (l *logger) write(sev level, msg, fields string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if sev == levelDebug && !l.verbose {
		return
	}
	_, _ = fmt.Fprintf(l.w, "%s %s %s%s\n",
		time.Now().Format(time.RFC3339), sev.String(), msg, fields)
}

// quoteLogValue quotes a value that would otherwise break the key=value form.
func quoteLogValue(s string) string {
	if s == "" || strings.ContainsAny(s, " \t\n\"=") {
		return strconv.Quote(s)
	}
	return s
}
