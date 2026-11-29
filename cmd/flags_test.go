package main

import (
	"testing"
)

func TestNormalizeFlagSpelling(t *testing.T) {
	t.Parallel()
	cmd := newRootCmd()
	tests := []struct {
		in   []string
		want []string
	}{
		{[]string{}, nil},
		{[]string{"./..."}, []string{"./..."}},
		{[]string{"-debug"}, []string{"--debug"}},
		{[]string{"-dry-run"}, []string{"--dry-run"}},
		{[]string{"-verbose"}, []string{"--verbose"}},
		{[]string{"-scan"}, []string{"--scan"}},
		{[]string{"-logfile", "x.log"}, []string{"--logfile", "x.log"}},
		{[]string{"-loglevel=warn"}, []string{"--loglevel=warn"}},
		{[]string{"-output", "out.go"}, []string{"--output", "out.go"}},
		{[]string{"-o", "out.go"}, []string{"-o", "out.go"}},
		{[]string{"-o=out.go"}, []string{"-o=out.go"}},
		{[]string{"--debug"}, []string{"--debug"}},
		{[]string{"-unknown"}, []string{"-unknown"}},
		{[]string{"-"}, []string{"-"}},
	}
	for _, tt := range tests {
		got := normalizeFlagSpelling(tt.in, cmd)
		if len(got) != len(tt.want) {
			t.Errorf("normalizeFlagSpelling(%v) = %v; want %v", tt.in, got, tt.want)
			continue
		}
		for i := range tt.want {
			if got[i] != tt.want[i] {
				t.Errorf("normalizeFlagSpelling(%v)[%d] = %q; want %q", tt.in, i, got[i], tt.want[i])
			}
		}
	}
}

func TestRootCommandFlags(t *testing.T) {
	t.Parallel()
	cmd := newRootCmd()
	flags := []string{"debug", "verbose", "logfile", "loglevel"}
	for _, name := range flags {
		if cmd.PersistentFlags().Lookup(name) == nil {
			t.Errorf("persistent flag %q is not registered", name)
		}
	}
	if cmd.Flags().Lookup("output") == nil {
		t.Error("flag \"output\" is not registered")
	}
	if cmd.Flags().ShorthandLookup("o") == nil {
		t.Error("shorthand -o is not registered")
	}
}
