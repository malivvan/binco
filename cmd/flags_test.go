package main

import (
	"errors"
	"flag"
	"testing"
)

func TestParseOptionsDefaults(t *testing.T) {
	t.Parallel()
	got, err := parseOptions(nil)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	want := cliOptions{logLevel: "info", outName: "binco.gen.go", selector: "."}
	if *got != want {
		t.Fatalf("options = %+v; want %+v", *got, want)
	}
}

func TestParseOptions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want cliOptions
	}{
		{
			name: "single dash long flags",
			args: []string{
				"-debug", "-dry-run", "-scan", "-verbose",
				"-logfile=x.log", "-loglevel=warn", "-o=out.go", "./...",
			},
			want: cliOptions{
				debug: true, dryRun: true, scan: true, verbose: true,
				logFile: "x.log", logLevel: "warn", outName: "out.go",
				selector: "./...", levelExplicit: true,
			},
		},
		{
			name: "double dash flags",
			args: []string{
				"--debug", "--dry-run", "--scan", "--verbose",
				"--logfile", "x.log", "--loglevel", "warn",
				"--output", "out.go", ".",
			},
			want: cliOptions{
				debug: true, dryRun: true, scan: true, verbose: true,
				logFile: "x.log", logLevel: "warn", outName: "out.go",
				selector: ".", levelExplicit: true,
			},
		},
		{
			name: "output long name",
			args: []string{"-output=generated.go"},
			want: cliOptions{logLevel: "info", outName: "generated.go", selector: "."},
		},
		{
			name: "version",
			args: []string{"-version"},
			want: cliOptions{logLevel: "info", outName: "binco.gen.go", selector: ".", version: true},
		},
		{
			name: "double dash terminator",
			args: []string{"--", "./..."},
			want: cliOptions{logLevel: "info", outName: "binco.gen.go", selector: "./..."},
		},
		{
			name: "explicit log level",
			args: []string{"-loglevel=debug"},
			want: cliOptions{logLevel: "debug", outName: "binco.gen.go", selector: ".", levelExplicit: true},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseOptions(tt.args)
			if err != nil {
				t.Fatalf("parseOptions(%v): %v", tt.args, err)
			}
			if *got != tt.want {
				t.Errorf("parseOptions(%v) = %+v; want %+v", tt.args, *got, tt.want)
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
		if _, err := parseOptions(args); err == nil {
			t.Errorf("parseOptions(%v) = nil error", args)
		}
	}
}

func TestParseOptionsHelp(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"-h", "-help", "--help"} {
		if _, err := parseOptions([]string{arg}); !errors.Is(err, flag.ErrHelp) {
			t.Errorf("parseOptions(%q) = %v; want flag.ErrHelp", arg, err)
		}
	}
}
