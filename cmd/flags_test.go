package main

import (
	"errors"
	"flag"
	"testing"
)

func TestParseOptionsDefaults(t *testing.T) {
	t.Parallel()
	got, err := parseFlags(nil)
	if err != nil {
		t.Fatalf("parseFlags: %v", err)
	}
	want := cliConfig{outName: "binco.gen.go", selector: "."}
	if *got != want {
		t.Fatalf("options = %+v; want %+v", *got, want)
	}
}

func TestParseFlags(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want cliConfig
	}{
		{
			name: "single dash long flags",
			args: []string{
				"-debug", "-dry-run", "-check", "-scan", "-verbose", "-o=out.go", "./...",
			},
			want: cliConfig{
				debug: true, dryRun: true, check: true, scan: true, verbose: true,
				outName: "out.go", selector: "./...",
			},
		},
		{
			name: "double dash flags",
			args: []string{
				"--debug", "--dry-run", "--check", "--scan", "--verbose",
				"--output", "out.go", ".",
			},
			want: cliConfig{
				debug: true, dryRun: true, check: true, scan: true, verbose: true,
				outName: "out.go", selector: ".",
			},
		},
		{
			name: "output long name",
			args: []string{"-output=generated.go"},
			want: cliConfig{outName: "generated.go", selector: "."},
		},
		{
			name: "version",
			args: []string{"-version"},
			want: cliConfig{outName: "binco.gen.go", selector: ".", version: true},
		},
		{
			name: "double dash terminator",
			args: []string{"--", "./..."},
			want: cliConfig{outName: "binco.gen.go", selector: "./..."},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseFlags(tt.args)
			if err != nil {
				t.Fatalf("parseFlags(%v): %v", tt.args, err)
			}
			if *got != tt.want {
				t.Errorf("parseFlags(%v) = %+v; want %+v", tt.args, *got, tt.want)
			}
		})
	}
}

func TestParseOptionsErrors(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"-unknown"},
		{"a", "b"},
		{"-o"},
	} {
		if _, err := parseFlags(args); err == nil {
			t.Errorf("parseFlags(%v) = nil error", args)
		}
	}
}

func TestParseOptionsHelp(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"-h", "-help", "--help"} {
		if _, err := parseFlags([]string{arg}); !errors.Is(err, flag.ErrHelp) {
			t.Errorf("parseFlags(%q) = %v; want flag.ErrHelp", arg, err)
		}
	}
}
