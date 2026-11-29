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
	var buf bytes.Buffer
	printUsage(&buf)
	out := buf.String()
	for _, want := range []string{
		"Usage: binco [flags] [selector]",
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
		"stream, unsafe, hybrid",
		"-check",
		"path=<import path>",
		"anydefined=<ref,...>",
		"definedimpls=<ref,...>",
		"underlyingtime=<unit>",
		"versions=<ref[:migration],...>",
		"typehash=<bits>",
		"typeid=<hex>",
		"deterministic",
		"varintpositive",
		"secutc",
		"example.com/app/impl.Envelope",
		"example.com/app/pair.Pair[A,B]",
		"Fields is positional",
		"binco.ErrDuplicateType",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("help output does not contain %q", want)
		}
	}
}

// TestHelpListsFlags ensures every flag is discoverable in the help output.
func TestHelpListsFlags(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	printUsage(&buf)
	out := buf.String()
	for _, want := range []string{
		"-debug", "-dry-run", "-scan", "-verbose", "-version",
		"-o", "-output",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("help output does not document %s", want)
		}
	}
}
