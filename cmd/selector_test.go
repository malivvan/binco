package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// writeModule creates a temporary module with the given package directories and
// returns its root.
func writeModule(t *testing.T, packages map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for pkg, src := range packages {
		pkgDir := filepath.Join(dir, filepath.FromSlash(pkg))
		if err := os.MkdirAll(pkgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkgDir, "types.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestExpandSelector(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"people": `package people

type Person struct{ Name string }
`,
		"animals": `package animals

type Cat struct{ Name string }
`,
	})
	t.Chdir(dir)
	ctx := context.Background()

	// "." selects the current directory only, but the module root has no Go
	// files, so use a package directory cwd for that case.
	t.Run("dot", func(t *testing.T) {
		t.Chdir(filepath.Join(dir, "people"))
		pkgs, err := expandSelector(ctx, ".")
		if err != nil {
			t.Fatalf("expandSelector(.): %v", err)
		}
		if len(pkgs) != 1 || pkgs[0].ImportPath != "example.com/app/people" || pkgs[0].Name != "people" {
			t.Fatalf("packages = %#v", pkgs)
		}
		if pkgs[0].Dir != filepath.Join(dir, "people") {
			t.Errorf("Dir = %q", pkgs[0].Dir)
		}
		if pkgs[0].ModuleDir != dir {
			t.Errorf("ModuleDir = %q; want %q", pkgs[0].ModuleDir, dir)
		}
	})

	t.Run("recursive", func(t *testing.T) {
		t.Chdir(dir)
		pkgs, err := expandSelector(ctx, "./...")
		if err != nil {
			t.Fatalf("expandSelector(./...): %v", err)
		}
		if len(pkgs) != 2 {
			t.Fatalf("packages = %#v; want 2", pkgs)
		}
	})

	t.Run("import path", func(t *testing.T) {
		t.Chdir(dir)
		pkgs, err := expandSelector(ctx, "example.com/app/animals")
		if err != nil {
			t.Fatalf("expandSelector(import path): %v", err)
		}
		if len(pkgs) != 1 || pkgs[0].Name != "animals" {
			t.Fatalf("packages = %#v", pkgs)
		}
	})
}

func TestExpandSelectorEmpty(t *testing.T) {
	dir := writeModule(t, nil)
	t.Chdir(dir)
	pkgs, err := expandSelector(context.Background(), "./...")
	if err != nil {
		t.Fatalf("expandSelector(./...): %v", err)
	}
	if len(pkgs) != 0 {
		t.Fatalf("packages = %#v; want none", pkgs)
	}
}

func TestExpandSelectorError(t *testing.T) {
	dir := writeModule(t, nil)
	t.Chdir(dir)
	if _, err := expandSelector(context.Background(), "./does-not-exist"); err == nil {
		t.Fatal("expandSelector(./does-not-exist) = nil error")
	}
}
