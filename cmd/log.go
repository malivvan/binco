package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// logOptions configures the process logger.
type logOptions struct {
	// Level is the minimum level to log. An empty string means info.
	Level string
	// LevelExplicit reports whether Level came from the command line, so
	// -verbose does not override it.
	LevelExplicit bool
	// File is the path of a JSON log file; empty disables it.
	File string
	// Verbose lowers the level to debug when Level is not explicit.
	Verbose bool
	// Out is the console destination; nil means os.Stderr.
	Out io.Writer
}

// setupLogging configures the process logger and returns the function that
// closes the log file, if any.
//
// The console writer is always used for stdout/stderr, whether or not the
// stream is a terminal; only the colors are dropped when it is not. When a log
// file is configured, it receives the raw JSON events while the console keeps
// the human-readable format.
func setupLogging(opts logOptions) (closeFile func(), err error) {
	level, err := parseLogLevel(opts.Level)
	if err == nil && opts.Level == "" {
		level = zerolog.InfoLevel
	}
	if err != nil {
		return nil, err
	}
	if opts.Verbose && !opts.LevelExplicit {
		level = zerolog.DebugLevel
	}

	out := opts.Out
	if out == nil {
		out = os.Stderr
	}
	zerolog.TimeFieldFormat = time.RFC3339
	console := zerolog.ConsoleWriter{
		Out:        out,
		TimeFormat: time.RFC3339,
		NoColor:    !isTerminal(out),
	}

	writers := []io.Writer{console}
	closeFile = func() {}
	if opts.File != "" {
		f, openErr := os.OpenFile(opts.File, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if openErr != nil {
			return nil, fmt.Errorf("opening the log file: %w", openErr)
		}
		writers = append(writers, f)
		closeFile = func() { _ = f.Close() }
	}

	zerolog.SetGlobalLevel(level)
	log.Logger = zerolog.New(zerolog.MultiLevelWriter(writers...)).With().Timestamp().Logger()
	return closeFile, nil
}

// parseLogLevel accepts the zerolog level names plus a few common spellings.
// The empty string is not an error here; the caller decides its default.
func parseLogLevel(s string) (zerolog.Level, error) {
	name := strings.ToLower(strings.TrimSpace(s))
	switch name {
	case "":
		return zerolog.InfoLevel, nil
	case "warning":
		name = "warn"
	case "none", "off":
		name = "disabled"
	}
	level, err := zerolog.ParseLevel(name)
	if err != nil {
		return zerolog.NoLevel, fmt.Errorf("invalid log level %q (want trace, debug, info, warn, error, fatal, panic or disabled)", s)
	}
	return level, nil
}

// isTerminal reports whether w is a character device, using only the standard
// library.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
