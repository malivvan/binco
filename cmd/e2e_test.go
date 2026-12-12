package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// repoRoot walks up from the test file to the library module, skipping the
// nested cmd module that declares its own go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	dir := filepath.Dir(file)
	for {
		if data, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil &&
			modulePath(string(data)) == "github.com/malivvan/binco" {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("cannot find the library module")
		}
		dir = parent
	}
}

// modulePath returns the module path declared by a go.mod file.
func modulePath(gomod string) string {
	for _, line := range strings.Split(gomod, "\n") {
		line = strings.TrimSpace(line)
		if path, ok := strings.CutPrefix(line, "module "); ok {
			return strings.TrimSpace(path)
		}
	}
	return ""
}

// newTestModule writes a throwaway module that requires the library through a
// replace directive and returns its root.
func newTestModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gomod := "module example.com/app\n\ngo 1.27.3\n\n" +
		"require github.com/malivvan/binco v1.0.0\n\n" +
		"replace github.com/malivvan/binco => " + repoRoot(t) + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// writeTestPackage writes the people package the end-to-end test generates for.
func writeTestPackage(t *testing.T, moduleDir string) string {
	t.Helper()
	pkgDir := filepath.Join(moduleDir, "people")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `// Package people is the end-to-end fixture.
//
//binco:byte;wire;hash;string
package people

import "time"

//binco:validator=validatePerson
type Person struct {
	internalID uint64    //binco:ignore
	Born       time.Time //binco:time=secutc
	Name       string
}

func validatePerson(p Person) error { return nil }

//binco:num=fixed
type Count int
`
	if err := os.WriteFile(filepath.Join(pkgDir, "types.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	testSrc := `package people

import "testing"

func TestGeneratedString(t *testing.T) {
	if got, want := (Person{Name: "Ada"}).String(), ` + "`" + `Person{internalID: 0, Born: 0001-01-01 00:00:00 +0000 UTC, Name: "Ada"}` + "`" + `; got != want {
		t.Fatalf("Person.String() = %q, want %q", got, want)
	}
	if got, want := Count(5).String(), "Count(5)"; got != want {
		t.Fatalf("Count.String() = %q, want %q", got, want)
	}
}
`
	if err := os.WriteFile(filepath.Join(pkgDir, "types_test.go"), []byte(testSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	return pkgDir
}

// snapshotDir records the relative path and content of every file under dir.
func snapshotDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		snapshot[rel] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot %s: %v", dir, err)
	}
	return snapshot
}

// hostArch returns the architecture the go tool itself runs on.
func hostArch(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOHOSTARCH").Output()
	if err != nil {
		t.Fatalf("go env GOHOSTARCH: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// skipIfCrossCompiled skips the test when the test binary was built for another
// architecture: it could compile the generated program, but not execute it.
func skipIfCrossCompiled(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("end-to-end generation runs the go tool")
	}
	if host := hostArch(t); runtime.GOARCH != host {
		t.Skipf("test binary for %s cannot run a generated program on %s", runtime.GOARCH, host)
	}
}

func TestEndToEnd(t *testing.T) {
	skipIfCrossCompiled(t)
	moduleDir := newTestModule(t)
	pkgDir := writeTestPackage(t, moduleDir)

	// Keep the scratch directory of the generator inside the test's tree so the
	// cleanup assertions are independent of the host's /tmp.
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(moduleDir)

	ctx := context.Background()
	if err := runGenerate(ctx, "./...", "binco.gen.go", generateConfig{}); err != nil {
		t.Fatalf("runGenerate: %v", err)
	}
	out := filepath.Join(pkgDir, "binco.gen.go")
	src, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("generated file: %v", err)
	}
	for _, want := range []string{
		"PersonByteCodec",
		"PersonWireCodec",
		"PersonHash",
		"func (v Person) String() string",
		"func (v Count) String() string",
		"CountByteCodec",
		"CountWireCodec",
		"wire", // wire mode
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("generated source does not contain %q", want)
		}
	}

	build := exec.Command("go", "build", "./...")
	build.Dir = moduleDir
	if combined, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build after generation: %v\n%s", err, combined)
	}

	stringTest := exec.Command("go", "test", "./people")
	stringTest.Dir = moduleDir
	if combined, err := stringTest.CombinedOutput(); err != nil {
		t.Fatalf("the generated String methods do not produce the expected text: %v\n%s", err, combined)
	}

	kept, err := filepath.Glob(filepath.Join(os.Getenv("TMPDIR"), "binco-gen-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 {
		t.Fatalf("the generator directory was kept without --debug: %v", kept)
	}

	// A dry run reports the work but leaves the filesystem alone, and even
	// --debug does not keep the temporary generator in that mode.
	if err = os.Remove(out); err != nil {
		t.Fatal(err)
	}
	before := snapshotDir(t, pkgDir)
	if err = runGenerate(ctx, "./...", "binco.gen.go", generateConfig{Dry: true, Debug: true}); err != nil {
		t.Fatalf("runGenerate --dry-run: %v", err)
	}
	if after := snapshotDir(t, pkgDir); !reflect.DeepEqual(before, after) {
		t.Fatalf("a dry run changed the package directory: before %v, after %v", before, after)
	}
	if _, err = os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("a dry run wrote %s", out)
	}
	if _, err = os.Stat(filepath.Join(pkgDir, "binco.failed.gen.go")); !os.IsNotExist(err) {
		t.Fatalf("a dry run wrote binco.failed.gen.go: %v", err)
	}
	kept, err = filepath.Glob(filepath.Join(os.Getenv("TMPDIR"), "binco-gen-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 {
		t.Fatalf("a dry run kept the generator even with --debug: %v", kept)
	}

	// A second run with --debug keeps the generator source on disk.
	if err := runGenerate(ctx, "./people", "binco.gen.go", generateConfig{Debug: true}); err != nil {
		t.Fatalf("runGenerate --debug: %v", err)
	}
	kept, err = filepath.Glob(filepath.Join(os.Getenv("TMPDIR"), "binco-gen-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 {
		t.Fatalf("--debug kept %d generator directories; want 1", len(kept))
	}
	if _, err = os.Stat(filepath.Join(kept[0], "main.go")); err != nil {
		t.Fatalf("the kept generator has no main.go: %v", err)
	}
}

func TestEndToEndEmptyPackage(t *testing.T) {
	skipIfCrossCompiled(t)
	moduleDir := newTestModule(t)
	pkgDir := filepath.Join(moduleDir, "empty")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "types.go"),
		[]byte("package empty\n\ntype Undirected struct{ A int }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(moduleDir)
	if err := runGenerate(context.Background(), "./...", "binco.gen.go", generateConfig{}); err != nil {
		t.Fatalf("runGenerate: %v", err)
	}
	if _, err := os.Stat(filepath.Join(pkgDir, "binco.gen.go")); !os.IsNotExist(err) {
		t.Fatalf("a package without directives produced a file: %v", err)
	}
}

// TestCheckMode covers the read-only -check workflow: missing, up to date, and
// stale files.
func TestCheckMode(t *testing.T) {
	skipIfCrossCompiled(t)
	moduleDir := newTestModule(t)
	pkgDir := writeTestPackage(t, moduleDir)
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(moduleDir)

	ctx := context.Background()
	gen := filepath.Join(pkgDir, "binco.gen.go")

	if err := runGenerate(ctx, "./...", "binco.gen.go", generateConfig{Check: true}); err == nil {
		t.Fatal("check reported a missing generated file as up to date")
	}
	if _, err := os.Stat(gen); !os.IsNotExist(err) {
		t.Fatalf("check wrote %s", gen)
	}

	if err := runGenerate(ctx, "./...", "binco.gen.go", generateConfig{}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	before, err := os.ReadFile(gen)
	if err != nil {
		t.Fatal(err)
	}
	if err := runGenerate(ctx, "./...", "binco.gen.go", generateConfig{Check: true}); err != nil {
		t.Fatalf("check on an up-to-date file: %v", err)
	}
	after, err := os.ReadFile(gen)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("check changed the generated file")
	}

	typesPath := filepath.Join(pkgDir, "types.go")
	typesSrc, err := os.ReadFile(typesPath)
	if err != nil {
		t.Fatal(err)
	}
	typesSrc = append(typesSrc, []byte("\n//binco:typed\ntype Extra struct{ N int }\n")...)
	if err = os.WriteFile(typesPath, typesSrc, 0o644); err != nil {
		t.Fatal(err)
	}
	if err = runGenerate(ctx, "./...", "binco.gen.go", generateConfig{Check: true}); err == nil {
		t.Fatal("check reported a stale generated file as up to date")
	}
	afterStale, err := os.ReadFile(gen)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, afterStale) {
		t.Fatal("check wrote a stale generated file")
	}
}
