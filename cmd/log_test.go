package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func TestParseLogLevel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in      string
		want    zerolog.Level
		wantErr bool
	}{
		{"", zerolog.InfoLevel, false},
		{"trace", zerolog.TraceLevel, false},
		{"DEBUG", zerolog.DebugLevel, false},
		{"info", zerolog.InfoLevel, false},
		{"warn", zerolog.WarnLevel, false},
		{"warning", zerolog.WarnLevel, false},
		{"error", zerolog.ErrorLevel, false},
		{"fatal", zerolog.FatalLevel, false},
		{"panic", zerolog.PanicLevel, false},
		{"disabled", zerolog.Disabled, false},
		{"off", zerolog.Disabled, false},
		{"loud", zerolog.NoLevel, true},
	}
	for _, tt := range tests {
		got, err := parseLogLevel(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("parseLogLevel(%q) = %v; want an error", tt.in, got)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("parseLogLevel(%q) = %v, %v; want %v", tt.in, got, err, tt.want)
		}
	}
}

func TestSetupLoggingConsoleAndFile(t *testing.T) {
	resetLogger(t)
	var console bytes.Buffer
	file := filepath.Join(t.TempDir(), "binco.log")
	closeFile, err := setupLogging(logOptions{
		Level:         "info",
		LevelExplicit: true,
		File:          file,
		Out:           &console,
	})
	if err != nil {
		t.Fatalf("setupLogging: %v", err)
	}
	defer closeFile()

	log.Info().Str("package", "example.com/app").Msg("hello console")
	log.Debug().Msg("hidden at info")

	if !strings.Contains(console.String(), "hello console") {
		t.Errorf("console output = %q; want the info event", console.String())
	}
	if strings.Contains(console.String(), "hidden at info") {
		t.Errorf("console output contains a debug event at info level: %q", console.String())
	}

	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("log file: %v", err)
	}
	if !json.Valid(bytes.TrimSpace(data)) {
		t.Fatalf("log file is not JSON: %q", data)
	}
	var event map[string]any
	if err = json.Unmarshal(bytes.TrimSpace(data), &event); err != nil {
		t.Fatalf("log file: %v", err)
	}
	if event["message"] != "hello console" || event["package"] != "example.com/app" {
		t.Errorf("log file event = %v", event)
	}
}

func TestSetupLoggingVerboseLevel(t *testing.T) {
	resetLogger(t)
	var console bytes.Buffer
	closeFile, err := setupLogging(logOptions{Verbose: true, Out: &console})
	if err != nil {
		t.Fatalf("setupLogging: %v", err)
	}
	defer closeFile()
	log.Debug().Msg("visible in debug mode")
	if !strings.Contains(console.String(), "visible in debug mode") {
		t.Errorf("console output = %q; want the debug event", console.String())
	}
}

func TestSetupLoggingExplicitLevelWinsOverVerbose(t *testing.T) {
	resetLogger(t)
	var console bytes.Buffer
	closeFile, err := setupLogging(logOptions{
		Verbose:       true,
		Level:         "error",
		LevelExplicit: true,
		Out:           &console,
	})
	if err != nil {
		t.Fatalf("setupLogging: %v", err)
	}
	defer closeFile()
	log.Info().Msg("hidden by the explicit level")
	if strings.Contains(console.String(), "hidden by the explicit level") {
		t.Errorf("console output = %q; want no info event", console.String())
	}
}

func TestSetupLoggingInvalidLevel(t *testing.T) {
	resetLogger(t)
	if _, err := setupLogging(logOptions{Level: "loud", LevelExplicit: true}); err == nil {
		t.Fatal("setupLogging with an invalid level = nil error")
	}
}

// resetLogger restores the global logger after a test that reconfigures it.
func resetLogger(t *testing.T) {
	t.Helper()
	previous := log.Logger
	t.Cleanup(func() {
		log.Logger = previous
		zerolog.SetGlobalLevel(zerolog.TraceLevel)
	})
}
