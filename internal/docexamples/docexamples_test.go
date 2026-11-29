package docexamples_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/malivvan/binco/internal/doccheck"
	"github.com/malivvan/binco/internal/docexamples"
)

// notStandalone lists full-looking blocks that are not self-contained.
// Every entry must have a reason; the test fails if an entry stops matching a
// block, so the allowlist cannot silently rot.
var notStandalone = map[string]string{
	"6.3 Structs by hand#2":                  "uses Foo/FooSerializer defined in preceding snippets",
	"6.5 Collections#0":                      "the block is an expression fragment wrapped in main by the README",
	"6.5 Collections#2":                      "the block is an expression fragment wrapped in main by the README",
	"6.5 Collections#4":                      "the block is an expression fragment wrapped in main by the README",
	"6.7 Shared pointers and identity#3":     "uses the Person type defined in a preceding snippet",
	"6.8 Cycles linked lists trees graphs#3": "uses LinkedList defined in a preceding snippet",
	"6.8 Cycles linked lists trees graphs#9": "uses NewGraph defined in a preceding snippet",
	"6.9 Polymorphism with interfaces#3":     "uses Foo/Bar defined in preceding snippets",
	"6.9 Polymorphism with interfaces#7":     "uses the interface dispatcher generated in a preceding snippet",
	"6.10 Versioning and migration#4":        "uses versioned type declarations defined in preceding snippets",
	"6.11 Streaming protocols#1":             "uses the message types defined in preceding snippets",
	"6.14 Zero-copy hot paths#0":             "uses a preceding defined-type snippet",
	"6.15 Custom codecs#7":                   "uses FooTypedSerializer defined in a preceding snippet",
	"7.1 Getting started#2":                  "one file of a multi-file example",
	"7.1 Getting started#4":                  "one file of a multi-file example",
	"7.5 Serialization options#3":            "one file of a multi-file example",
	"7.5 Serialization options#5":            "one file of a multi-file example",
}

func TestReadmeExamples(t *testing.T) {
	if testing.Short() {
		t.Skip("README examples run the go tool")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("the go tool is not available")
	}
	root, err := doccheck.FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	blocks := docexamples.Parse(readme)
	seen := map[string]bool{}
	for _, b := range blocks {
		if !b.FullProgram() {
			continue
		}
		if reason, ok := notStandalone[b.Key]; ok {
			seen[b.Key] = true
			if reason == "" {
				t.Fatalf("%s: allowlist reason is empty", b.Key)
			}
			continue
		}
		t.Run(b.Key, func(t *testing.T) {
			t.Parallel()
			out := runProgram(t, root, b)
			if b.Output != "" {
				if got, want := docexamples.NormalizeOutput(out), docexamples.NormalizeOutput(b.Output); got != want {
					t.Fatalf("output mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
				}
			}
		})
	}
	for key := range notStandalone {
		if !seen[key] {
			t.Errorf("allowlist entry %q does not match a full program block", key)
		}
	}
}

func runProgram(t *testing.T, root string, b docexamples.Block) string {
	t.Helper()
	dir := t.TempDir()
	gomod := "module example.com/readme\n\ngo 1.27.3\n\n" +
		"require github.com/malivvan/binco v0.0.0\n\n" +
		"replace github.com/malivvan/binco => " + root + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(b.Code+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s did not run: %v\n%s", b.Key, err, stderr.String())
	}
	return stdout.String()
}

var _ = fmt.Sprintf
