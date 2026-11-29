package rpc

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestSetOutputAndTimeFormat(t *testing.T) {
	oldLogger := currentLogger()
	SetLogger(&logger{level: LevelAll})
	defer SetLogger(oldLogger)

	var buf bytes.Buffer
	oldOut := setOutput(&buf)
	defer setOutput(oldOut)
	SetOutput(&buf)

	oldFormat := TimeFormat
	SetTimeFormat("2006")
	defer SetTimeFormat(oldFormat)

	Info("hello")
	out := buf.String()
	if !strings.HasPrefix(out, time.Now().Format("2006")+" ") {
		t.Fatalf("log line = %q, want the configured timestamp", out)
	}
	if !strings.Contains(out, "[INF] hello") {
		t.Fatalf("log line = %q", out)
	}
}
