package main

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func writeDirectedPackage(t *testing.T, moduleDir, name, src string) string {
	t.Helper()
	pkgDir := filepath.Join(moduleDir, name)
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "types.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return pkgDir
}

func TestEndToEndTypeHash32(t *testing.T) {
	skipIfCrossCompiled(t)
	moduleDir := newTestModule(t)
	pkgDir := writeDirectedPackage(t, moduleDir, "people", `// Package people is a typehash fixture.
//
//binco:typehash=32
package people

//binco:typed
type Person struct{ Name string }
`)
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(moduleDir)
	if err := runGenerate(context.Background(), "./...", "binco.gen.go", generateConfig{}); err != nil {
		t.Fatalf("runGenerate: %v", err)
	}
	src, err := os.ReadFile(filepath.Join(pkgDir, "binco.gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	four := regexp.MustCompile(`PersonType\s*=\s*binco\.Type\{0x[0-9a-f]{2}(, 0x[0-9a-f]{2}){3}\}`)
	if !four.Match(src) {
		t.Fatalf("generated source lacks a 4-byte PersonType literal:\n%s", src)
	}
}

func TestEndToEndTypeCollision(t *testing.T) {
	skipIfCrossCompiled(t)
	moduleDir := newTestModule(t)
	pkgDir := writeDirectedPackage(t, moduleDir, "clash", `package clash

//binco:typeid=00112233;typed
type A struct{ V int }

//binco:typeid=00112233;typed
type B struct{ V int }
`)
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(moduleDir)
	err := runGenerate(context.Background(), "./...", "binco.gen.go", generateConfig{})
	if err == nil {
		t.Fatal("runGenerate accepted a type collision")
	}
	if !strings.Contains(err.Error(), "duplicate type") ||
		!strings.Contains(err.Error(), "A") || !strings.Contains(err.Error(), "B") {
		t.Fatalf("collision error = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(pkgDir, "binco.gen.go")); !os.IsNotExist(statErr) {
		t.Fatalf("a failed generation wrote binco.gen.go")
	}
}

func TestEndToEndReadOnlyMissingSum(t *testing.T) {
	skipIfCrossCompiled(t)
	moduleDir := t.TempDir()
	gomod := "module example.com/app\n\ngo 1.27.3\n\n" +
		"require github.com/malivvan/binco v1.0.0\n\n" +
		"replace github.com/malivvan/binco => " + repoRoot(t) + "\n"
	if err := os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	writeDirectedPackage(t, moduleDir, "people", `package people

//binco:typed
type Person struct{ Name string }
`)
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(moduleDir)
	err := runGenerate(context.Background(), "./...", "binco.gen.go", generateConfig{Check: true})
	if err == nil {
		t.Fatal("read-only generation without go.sum succeeded")
	}
	if !strings.Contains(err.Error(), "go mod tidy") {
		t.Fatalf("read-only error lacks the go mod tidy hint: %v", err)
	}
}
