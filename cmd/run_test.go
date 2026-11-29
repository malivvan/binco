package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportGenerate(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	reportGenerate(&buf, "./...", []packageResult{
		{Package: "example.com/app/a", Status: "written", Bytes: 1234, Output: "a/binco.gen.go"},
		{Package: "example.com/app/b", Status: "skipped"},
		{Package: "example.com/app/c", Status: "failed"},
	}, generateOptions{})
	out := buf.String()
	for _, want := range []string{
		"binco " + version,
		"selector ./...",
		"PACKAGE", "STATUS", "SIZE", "OUTPUT",
		"example.com/app/a", "written", "1234 B", "a/binco.gen.go",
		"example.com/app/b", "skipped",
		"example.com/app/c", "failed",
		"1 written", "1 skipped", "1 failed",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report does not contain %q:\n%s", want, out)
		}
	}
}

func TestReportGenerateDry(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	reportGenerate(&buf, ".", []packageResult{
		{Package: "example.com/app/a", Status: "would write", Bytes: 10, Output: "a/binco.gen.go"},
	}, generateOptions{Dry: true})
	out := buf.String()
	for _, want := range []string{"would write", "would be written", "dry run: no files were changed"} {
		if !strings.Contains(out, want) {
			t.Errorf("dry report does not contain %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "1 written") {
		t.Errorf("dry report claims files were written:\n%s", out)
	}
}

func TestReportGenerateEmpty(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	reportGenerate(&buf, "./nothing", nil, generateOptions{})
	if !strings.Contains(buf.String(), "no packages matched the selector") {
		t.Errorf("empty report = %q", buf.String())
	}
}

func TestNormalizeDisplayPath(t *testing.T) {
	t.Parallel()
	cwd, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(cwd, "pkg", "binco.gen.go")
	if got, want := displayPath(inside), filepath.Join("pkg", "binco.gen.go"); got != want {
		t.Errorf("displayPath(%q) = %q; want %q", inside, got, want)
	}
	outside := filepath.Join(string(filepath.Separator), "elsewhere", "binco.gen.go")
	if got := displayPath(outside); got != outside {
		t.Errorf("displayPath(%q) = %q; want it unchanged", outside, got)
	}
}
