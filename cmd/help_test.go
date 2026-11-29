package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestHelpDocumentsCommentFormat guards the contract that --help is a complete
// reference for the directive language, not just a pointer to the README.
func TestHelpDocumentsCommentFormat(t *testing.T) {
	t.Parallel()
	cmd := newRootCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("help: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"BINary COdec",
		"COMMENT FORMAT",
		"semicolon-separated",
		"//binco:",
		"// binco:",
		"blank\nline in between detaches",
		"trailing comment on the field's own line",
		"SCOPES",
		"PACKAGE SCOPE",
		"TYPE SCOPE",
		"FIELD SCOPE",
		"VALUES",
		"TYPE REFERENCES",
		"EXAMPLES",
		"stream, unsafe, notunsafe",
		"path=<import path>",
		"anydefined=<ref,...>",
		"definedimpls=<ref,...>",
		"underlyingtime=<unit>",
		"versions=<ref[:migration],...>",
		"varintpositive",
		"secutc",
		"example.com/app/impl.Envelope",
		"example.com/app/pair.Pair[A,B]",
		"WithField is positional",
		"binco.ErrDuplicateDTM",
		"-verbose",
		"-dry-run",
		"-scan",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("help output does not contain %q", want)
		}
	}
}

// TestHelpMentionsModes ensures the three modes are discoverable in the help.
func TestHelpMentionsModes(t *testing.T) {
	t.Parallel()
	cmd := newRootCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"-h"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("help: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"--scan", "--dry-run", "--logfile", "--loglevel", "--debug", "--verbose"} {
		if !strings.Contains(out, want) {
			t.Errorf("help output does not document %s", want)
		}
	}
}
