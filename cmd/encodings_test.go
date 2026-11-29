package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMatchEncoding(t *testing.T) {
	t.Parallel()
	tests := []struct {
		path   string
		format string
	}{
		{"encoding/json", "JSON"},
		{"encoding/json/v2", "JSON"},
		{"encoding/gob", "Gob"},
		{"gopkg.in/yaml.v3", "YAML"},
		{"github.com/vmihailenco/msgpack/v5", "MessagePack"},
		{"github.com/fxamacker/cbor/v2", "CBOR"},
		{"google.golang.org/protobuf/proto", "Protobuf"},
		{"github.com/malivvan/binco/pkg/varint", ""},
		{"fmt", ""},
	}
	for _, tt := range tests {
		pattern := matchEncoding(tt.path)
		got := ""
		if pattern != nil {
			got = pattern.Format
		}
		if got != tt.format {
			t.Errorf("matchEncoding(%q) = %q; want %q", tt.path, got, tt.format)
		}
	}
}

func TestScanPackageEncodings(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src := `package sample

import (
	"encoding/json"
	gob "encoding/gob"
	_ "gopkg.in/yaml.v3"

	"github.com/malivvan/binco/pkg/varint"
)

var _ = json.Marshal
var _ = json.Unmarshal
var _ = gob.NewEncoder
var _ = varint.Int
`
	if err := os.WriteFile(filepath.Join(dir, "types.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, files, usesBinco, err := scanPackageEncodings(pkgInfo{Dir: dir, ImportPath: "example.com/app/sample"})
	if err != nil {
		t.Fatalf("scanPackageEncodings: %v", err)
	}
	if files != 1 {
		t.Errorf("files = %d; want 1", files)
	}
	if !usesBinco {
		t.Error("usesBinco = false; want true")
	}
	if len(findings) != 3 {
		t.Fatalf("findings = %#v; want 3", findings)
	}
	byImport := make(map[string]encodingFinding, len(findings))
	for _, f := range findings {
		byImport[f.Import] = f
	}
	jsonFinding := byImport["encoding/json"]
	if jsonFinding.Uses != 2 || jsonFinding.Alias != "json" {
		t.Errorf("encoding/json finding = %#v", jsonFinding)
	}
	if jsonFinding.FirstUse == "" || !strings.HasSuffix(jsonFinding.FirstUse, ":11") {
		t.Errorf("encoding/json first use = %q; want the first Marshal line", jsonFinding.FirstUse)
	}
	gobFinding := byImport["encoding/gob"]
	if gobFinding.Alias != "gob" || gobFinding.Uses != 1 {
		t.Errorf("encoding/gob finding = %#v", gobFinding)
	}
	yamlFinding := byImport["gopkg.in/yaml.v3"]
	if yamlFinding.Alias != "_" || yamlFinding.Uses != 0 {
		t.Errorf("yaml finding = %#v", yamlFinding)
	}
}

func TestScanEncodingsSortsByFormat(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src := `package sample

import (
	"encoding/gob"
	"encoding/json"
)

var _ = gob.NewEncoder
var _ = json.Marshal
`
	if err := os.WriteFile(filepath.Join(dir, "types.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	scan, err := scanEncodings("./...", []pkgInfo{{Dir: dir, ImportPath: "example.com/app/sample"}})
	if err != nil {
		t.Fatalf("scanEncodings: %v", err)
	}
	if len(scan.Findings) != 2 {
		t.Fatalf("findings = %#v; want 2", scan.Findings)
	}
	if scan.Findings[0].Format != "Gob" || scan.Findings[1].Format != "JSON" {
		t.Errorf("findings are not sorted by format: %#v", scan.Findings)
	}
}

func TestReportEncodings(t *testing.T) {
	t.Parallel()
	scan := &encodingScan{
		Selector: "./...",
		Packages: 2,
		Files:    6,
		Binco:    1,
		Findings: []encodingFinding{
			{Package: "example.com/app/a", File: "a/client.go", Line: 7, Alias: "json",
				Import: "encoding/json", Format: "JSON", Uses: 4, FirstUse: "a/client.go:20",
				Advice: "keep JSON at external interfaces"},
			{Package: "example.com/app/b", File: "b/store.go", Line: 4, Alias: "gob",
				Import: "encoding/gob", Format: "Gob", Uses: 2, FirstUse: "b/store.go:11",
				Advice: "binco replaces gob"},
		},
	}
	var buf bytes.Buffer
	reportEncodings(&buf, scan)
	out := buf.String()
	for _, want := range []string{
		"encoding scan", "./...", "2 package(s)", "6 file(s)", "1 already import binco",
		"JSON - 1 import(s), 4 use(s)", "Gob - 1 import(s), 2 use(s)",
		"PACKAGE", "LOCATION", "ALIAS", "USES", "FIRST USE", "IMPORT",
		"example.com/app/a", "a/client.go:7", "a/client.go:20", "encoding/json",
		"Summary", "FORMAT", "IMPORTS", "2 import(s)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report does not contain %q:\n%s", want, out)
		}
	}
}

func TestReportEncodingsEmpty(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	reportEncodings(&buf, &encodingScan{Selector: ".", Packages: 1, Files: 1})
	if !strings.Contains(buf.String(), "no known non-binco encodings found") {
		t.Errorf("empty report = %q", buf.String())
	}
}

func TestRunScan(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"app": `package app

import "encoding/json"

var _ = json.Marshal
`,
	})
	t.Chdir(dir)
	before := snapshotDir(t, dir)
	if err := runScan(context.Background(), "./..."); err != nil {
		t.Fatalf("runScan: %v", err)
	}
	if after := snapshotDir(t, dir); !reflect.DeepEqual(before, after) {
		t.Fatalf("a scan changed the module:\nbefore: %v\nafter:  %v", before, after)
	}
}
