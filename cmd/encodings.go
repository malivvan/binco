package main

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"
)

// bincoImportPrefix is the library the scan recommends.
const bincoImportPrefix = "github.com/malivvan/binco"

// encodingPattern is an import that implements a data encoding binco can often
// replace.
type encodingPattern struct {
	// Path is the import path, or its prefix when Prefix is set.
	Path   string
	Prefix bool
	// Name is the package name when the import has no alias.
	Name string
	// Format is the human-readable encoding name.
	Format string
	// Advice is the one-line recommendation shown for the format.
	Advice string
}

// knownEncodings lists the encodings the scan reports, most common first.
var knownEncodings = []encodingPattern{
	{Path: "encoding/json", Prefix: true, Name: "json", Format: "JSON",
		Advice: "keep JSON at external interfaces; use binco for internal payloads"},
	{Path: "encoding/gob", Name: "gob", Format: "Gob",
		Advice: "binco replaces gob for Go-only data with a pinned, schema-checked format"},
	{Path: "encoding/binary", Name: "binary", Format: "binary",
		Advice: "binco scalar and varnum codecs replace hand-written layouts"},
	{Path: "encoding/xml", Prefix: true, Name: "xml", Format: "XML",
		Advice: "keep XML for external interfaces"},
	{Path: "encoding/csv", Name: "csv", Format: "CSV",
		Advice: "keep CSV for interchange; binco encodes typed values"},
	{Path: "encoding/asn1", Name: "asn1", Format: "ASN.1",
		Advice: "keep ASN.1 where a protocol mandates it"},
	{Path: "encoding/base64", Name: "base64", Format: "base64",
		Advice: "base64 is a text wrapper; binco writes the raw bytes"},
	{Path: "encoding/hex", Name: "hex", Format: "hex",
		Advice: "hex is a text wrapper; binco writes the raw bytes"},
	{Path: "gopkg.in/yaml", Prefix: true, Name: "yaml", Format: "YAML",
		Advice: "keep YAML for configuration and external files"},
	{Path: "github.com/goccy/go-yaml", Name: "yaml", Format: "YAML",
		Advice: "keep YAML for configuration and external files"},
	{Path: "github.com/vmihailenco/msgpack", Prefix: true, Name: "msgpack", Format: "MessagePack",
		Advice: "binco is a schema-driven replacement for internal MessagePack payloads"},
	{Path: "github.com/tinylib/msgp", Name: "msgp", Format: "MessagePack",
		Advice: "binco is a schema-driven replacement for generated MessagePack codecs"},
	{Path: "github.com/fxamacker/cbor", Prefix: true, Name: "cbor", Format: "CBOR",
		Advice: "binco is a schema-driven replacement for internal CBOR payloads"},
	{Path: "github.com/ugorji/go/codec", Name: "codec", Format: "MessagePack/CBOR",
		Advice: "binco replaces the reflection codec for internal typed payloads"},
	{Path: "github.com/json-iterator/go", Name: "jsoniter", Format: "JSON",
		Advice: "keep JSON at external interfaces; use binco for internal payloads"},
	{Path: "github.com/segmentio/encoding/json", Name: "json", Format: "JSON",
		Advice: "keep JSON at external interfaces; use binco for internal payloads"},
	{Path: "github.com/valyala/fastjson", Name: "fastjson", Format: "JSON",
		Advice: "keep JSON at external interfaces; use binco for internal payloads"},
	{Path: "github.com/tidwall/gjson", Name: "gjson", Format: "JSON",
		Advice: "keep JSON at external interfaces; use binco for internal payloads"},
	{Path: "github.com/buger/jsonparser", Name: "jsonparser", Format: "JSON",
		Advice: "keep JSON at external interfaces; use binco for internal payloads"},
	{Path: "google.golang.org/protobuf/proto", Name: "proto", Format: "Protobuf",
		Advice: "keep protobuf where a cross-language schema exists; binco suits internal Go payloads"},
	{Path: "github.com/golang/protobuf/proto", Name: "proto", Format: "Protobuf",
		Advice: "keep protobuf where a cross-language schema exists; binco suits internal Go payloads"},
	{Path: "github.com/gogo/protobuf/proto", Name: "proto", Format: "Protobuf",
		Advice: "keep protobuf where a cross-language schema exists; binco suits internal Go payloads"},
	{Path: "github.com/apache/thrift/lib/go/thrift", Name: "thrift", Format: "Thrift",
		Advice: "keep Thrift where a cross-language schema exists"},
	{Path: "github.com/linkedin/goavro", Prefix: true, Name: "goavro", Format: "Avro",
		Advice: "keep Avro where a cross-language schema exists"},
	{Path: "go.mongodb.org/mongo-driver/bson", Name: "bson", Format: "BSON",
		Advice: "keep BSON for MongoDB; use binco for internal payloads"},
}

// encodingFinding is one import of a replaceable encoding.
type encodingFinding struct {
	Package  string
	File     string
	Line     int
	Alias    string
	Import   string
	Format   string
	Uses     int
	FirstUse string
	Advice   string
}

// encodingScan is the result of one -scan run.
type encodingScan struct {
	Selector string
	Packages int
	Files    int
	Binco    int
	Findings []encodingFinding
}

// runScan scans the selected packages for encodings binco could replace and
// prints a detailed report.
func runScan(ctx context.Context, selector string) error {
	pkgs, err := expandSelectorMod(ctx, selector, true)
	if err != nil {
		return err
	}
	scan, err := scanEncodings(selector, pkgs)
	if err != nil {
		return err
	}
	reportEncodings(os.Stdout, scan)
	log.Info().
		Int("packages", scan.Packages).
		Int("files", scan.Files).
		Int("findings", len(scan.Findings)).
		Msg("scan done")
	return nil
}

// scanEncodings parses every Go file of every package and records the imports
// that match knownEncodings together with how often they are used.
func scanEncodings(selector string, pkgs []pkgInfo) (*encodingScan, error) {
	scan := &encodingScan{Selector: selector}
	for _, info := range pkgs {
		findings, files, usesBinco, err := scanPackageEncodings(info)
		if err != nil {
			return nil, err
		}
		scan.Packages++
		scan.Files += files
		if usesBinco {
			scan.Binco++
		}
		scan.Findings = append(scan.Findings, findings...)
	}
	sort.SliceStable(scan.Findings, func(i, j int) bool {
		a, b := scan.Findings[i], scan.Findings[j]
		if a.Format != b.Format {
			return a.Format < b.Format
		}
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	return scan, nil
}

// scanPackageEncodings scans one package directory.
func scanPackageEncodings(info pkgInfo) (findings []encodingFinding, files int, usesBinco bool, err error) {
	entries, err := os.ReadDir(info.Dir)
	if err != nil {
		return nil, 0, false, err
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		filename := filepath.Join(info.Dir, entry.Name())
		src, err := os.ReadFile(filename)
		if err != nil {
			return nil, files, usesBinco, err
		}
		file, err := parser.ParseFile(fset, filename, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, files, usesBinco, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		files++
		if importsBinco(file) {
			usesBinco = true
		}
		findings = append(findings, fileFindings(info, fset, file)...)
	}
	return findings, files, usesBinco, nil
}

// fileFindings records the known encodings a file imports and counts their
// selector uses.
func fileFindings(info pkgInfo, fset *token.FileSet, file *ast.File) []encodingFinding {
	var (
		byAlias = make(map[string]*encodingFinding)
		order   []*encodingFinding
	)
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		pattern := matchEncoding(path)
		if pattern == nil {
			continue
		}
		alias := pattern.Name
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		pos := fset.Position(spec.Pos())
		finding := &encodingFinding{
			Package: info.ImportPath,
			File:    pos.Filename,
			Line:    pos.Line,
			Alias:   alias,
			Import:  path,
			Format:  pattern.Format,
			Advice:  pattern.Advice,
		}
		order = append(order, finding)
		byAlias[alias] = finding
	}
	if len(order) == 0 {
		return nil
	}
	if len(byAlias) > 0 {
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			finding, ok := byAlias[ident.Name]
			if !ok {
				return true
			}
			finding.Uses++
			if finding.FirstUse == "" {
				pos := fset.Position(sel.Pos())
				finding.FirstUse = fmt.Sprintf("%s:%d", displayPath(pos.Filename), pos.Line)
			}
			return true
		})
	}
	out := make([]encodingFinding, 0, len(order))
	for _, finding := range order {
		out = append(out, *finding)
	}
	return out
}

// matchEncoding returns the pattern for an import path, or nil.
func matchEncoding(path string) *encodingPattern {
	for i := range knownEncodings {
		pattern := &knownEncodings[i]
		if pattern.Prefix {
			if strings.HasPrefix(path, pattern.Path) {
				return pattern
			}
			continue
		}
		if path == pattern.Path {
			return pattern
		}
	}
	return nil
}

// importsBinco reports whether a file imports the library.
func importsBinco(file *ast.File) bool {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err == nil && strings.HasPrefix(path, bincoImportPrefix) {
			return true
		}
	}
	return false
}

// reportEncodings pretty-prints a scan.
func reportEncodings(w io.Writer, scan *encodingScan) {
	p := newPretty(w)
	p.title("binco %s · encoding scan", version)
	p.hint("selector %s · %d package(s), %d file(s), %d already import binco",
		scan.Selector, scan.Packages, scan.Files, scan.Binco)

	if len(scan.Findings) == 0 {
		p.blank()
		p.hint("no known non-binco encodings found")
		return
	}

	byFormat := groupByFormat(scan.Findings)
	formats := make([]string, 0, len(byFormat))
	for format := range byFormat {
		formats = append(formats, format)
	}
	sort.Strings(formats)
	for _, format := range formats {
		findings := byFormat[format]
		uses := 0
		rows := make([][]string, 0, len(findings))
		for _, f := range findings {
			uses += f.Uses
			rows = append(rows, []string{
				f.Package,
				fmt.Sprintf("%s:%d", displayPath(f.File), f.Line),
				f.Alias,
				strconv.Itoa(f.Uses),
				f.FirstUse,
				f.Import,
			})
		}
		p.section("%s — %d import(s), %d use(s)", format, len(findings), uses)
		p.table([]string{"PACKAGE", "LOCATION", "ALIAS", "USES", "FIRST USE", "IMPORT"}, rows)
		p.hint("%s", findings[0].Advice)
	}

	p.section("Summary")
	rows := make([][]string, 0, len(formats))
	totalUses := 0
	for _, format := range formats {
		findings := byFormat[format]
		uses := 0
		for _, f := range findings {
			uses += f.Uses
		}
		totalUses += uses
		rows = append(rows, []string{format, strconv.Itoa(len(findings)), strconv.Itoa(uses)})
	}
	p.table([]string{"FORMAT", "IMPORTS", "USES"}, rows)
	p.blank()
	p.hint("%d import(s) of known non-binco encodings, %d selector use(s)", len(scan.Findings), totalUses)
	p.hint("binco is a schema-driven binary format for typed values: a good fit for internal")
	p.hint("wire formats and storage; JSON, YAML, XML and CSV usually stay at external boundaries.")
}

// groupByFormat indexes findings by format name.
func groupByFormat(findings []encodingFinding) map[string][]encodingFinding {
	out := make(map[string][]encodingFinding, len(findings))
	for _, f := range findings {
		out[f.Format] = append(out[f.Format], f)
	}
	return out
}
