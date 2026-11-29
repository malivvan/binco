package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestLoggerLevels(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	l := newLogger(&buf, false)
	l.Debug().Msg("hidden")
	l.Info().Str("package", "example.com/app").Int("n", 3).Msg("hello")
	l.Warn().Bool("dry", true).Msg("careful")
	l.Error().Err(errors.New("boom bad")).Msg("failed")

	out := buf.String()
	for _, want := range []string{
		" INF hello package=example.com/app n=3",
		" WRN careful dry=true",
		` ERR failed error="boom bad"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "hidden") {
		t.Errorf("output contains a debug event without -verbose:\n%s", out)
	}
}

func TestLoggerVerbose(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	l := newLogger(&buf, true)
	l.Debug().Str("key", "value").Msg("visible")
	if !strings.Contains(buf.String(), " DBG visible key=value") {
		t.Errorf("output = %q; want the debug event", buf.String())
	}
}

func TestLoggerStrs(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	l := newLogger(&buf, false)
	l.Info().Strs("argv", []string{"go", "run", "./..."}).Msg("running")
	l.Info().Strs("empty", nil).Msg("nothing")
	out := buf.String()
	if !strings.Contains(out, `argv="[go run ./...]"`) {
		t.Errorf("output = %q; want the list field", out)
	}
	if strings.Contains(out, "empty=") {
		t.Errorf("output = %q; an empty list should add no field", out)
	}
}

func TestQuoteLogValue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want string
	}{
		{"plain", "plain"},
		{"", `""`},
		{"two words", `"two words"`},
		{`a"b`, `"a\"b"`},
		{"a=b", `"a=b"`},
		{"line\nbreak", `"line\nbreak"`},
	}
	for _, tt := range tests {
		if got := quoteLogValue(tt.in); got != tt.want {
			t.Errorf("quoteLogValue(%q) = %q; want %q", tt.in, got, tt.want)
		}
	}
}
