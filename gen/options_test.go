package gen_test

import (
	"github.com/malivvan/binco/gen"
	"reflect"
	"strings"
	"testing"
)

func TestNewGeneratorOptions(t *testing.T) {
	o := gen.NewGeneratorOptions()
	if o.SerializerNames == nil || o.ImportAliases() == nil {
		t.Fatal("New did not initialize the internal maps")
	}
}

func TestGeneratorOptions(t *testing.T) {
	o := gen.NewGeneratorOptions()
	if err := gen.WithPath("github.com/user/project")(&o); err != nil {
		t.Fatalf("WithPath: %v", err)
	}
	if o.PkgPath != "github.com/user/project" || o.Package != "project" {
		t.Fatalf("unexpected options %+v", o)
	}
	if err := gen.WithPackage("custom")(&o); err != nil {
		t.Fatalf("WithPackage: %v", err)
	}
	if o.Package != "custom" {
		t.Fatalf("Package = %q", o.Package)
	}
	if err := gen.WithPath("not a path")(&o); err == nil {
		t.Fatal("WithPath accepted an invalid path")
	}
	if err := gen.WithPackage("not a package")(&o); err == nil {
		t.Fatal("WithPackage accepted an invalid name")
	}

	o = gen.NewGeneratorOptions()
	if err := gen.WithImport("fmt")(&o); err != nil {
		t.Fatalf("WithImport: %v", err)
	}
	if len(o.Imports) != 1 || o.Imports[0] != `"fmt"` {
		t.Fatalf("Imports = %v", o.Imports)
	}
	if err := gen.WithImport("a b")(&o); err == nil {
		t.Fatal("WithImport accepted an invalid path")
	}
	if err := gen.WithImportAlias("io", "i")(&o); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	if o.Imports[1] != `i "io"` {
		t.Fatalf("Imports = %v", o.Imports)
	}
	if got := o.ImportAliases()["io"]; got != "i" {
		t.Fatalf("ImportAliases[io] = %q", got)
	}
	if err := gen.WithImportAlias("io", "not an alias")(&o); err == nil {
		t.Fatal("WithImportAlias accepted an invalid alias")
	}

	intType := reflect.TypeFor[int]()
	if err := gen.WithSerializer(intType, "IntSerializer")(&o); err != nil {
		t.Fatalf("WithSerializer: %v", err)
	}
	if o.SerializerNames[intType] != "IntSerializer" {
		t.Fatalf("SerializerNames = %v", o.SerializerNames)
	}

	if err := gen.WithUnsafe()(&o); err != nil || o.Mode != gen.ModeUnsafe {
		t.Fatalf("WithUnsafe = (%v, %v)", o.Mode, err)
	}
	if err := gen.WithNotUnsafe()(&o); err != nil || o.Mode != gen.ModeNotUnsafe {
		t.Fatalf("WithNotUnsafe = (%v, %v)", o.Mode, err)
	}
	if err := gen.WithWire()(&o); err != nil || !o.Wire {
		t.Fatalf("WithWire = (%v, %v)", o.Wire, err)
	}
}

func TestGeneratorOptionsValidate(t *testing.T) {
	o := gen.NewGeneratorOptions()
	if err := o.Validate(); err != gen.ErrEmptyPkgPath {
		t.Fatalf("Validate = %v, want ErrEmptyPkgPath", err)
	}
	o.PkgPath = "path"
	if err := o.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestApplyGeneratorOptions(t *testing.T) {
	o := gen.NewGeneratorOptions()
	ops := []gen.GeneratorOption{
		gen.WithPath("github.com/user/project"),
		gen.WithWire(),
		nil,
	}
	if err := gen.ApplyGeneratorOptions(ops, &o); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if o.PkgPath != "github.com/user/project" || !o.Wire {
		t.Fatalf("unexpected options %+v", o)
	}

	if got := o.ImportAliases()[gen.ImportPath(o.PkgPath)]; got != gen.Alias(o.Package) {
		t.Fatalf("alias = %q", got)
	}

	o = gen.NewGeneratorOptions()
	ops = []gen.GeneratorOption{
		gen.WithPath("github.com/user/project"),
		gen.WithImportAlias("fmt", "project"),
	}
	if err := gen.ApplyGeneratorOptions(ops, &o); err == nil {
		t.Fatal("Apply accepted a duplicate alias")
	}

	o = gen.NewGeneratorOptions()
	if err := gen.ApplyGeneratorOptions([]gen.GeneratorOption{
		gen.WithPath("github.com/user/project"),
		gen.WithImport("a b"),
	}, &o); err == nil {
		t.Fatal("Apply ignored an invalid import path")
	}
}

func TestErrors(t *testing.T) {
	if got, want := gen.NewInvalidImportPathError("x").Error(),
		"invalid 'x' import path"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := gen.NewInvalidAliasError("x").Error(),
		"invalid 'x' package alias"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := gen.NewDuplicateImportAlias("x").Error(),
		"duplicate 'x' package alias in the generator options"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := gen.NewDuplicateImportPath("x").Error(),
		"duplicate 'x' import path in the generator options"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}

// TestWithTypeRejectsAny checks that the empty interface cannot be pinned: the
// union has no identifier of its own, only its implementations do.
func TestWithTypeRejectsAny(t *testing.T) {
	o := gen.NewGeneratorOptions()
	err := gen.WithType(reflect.TypeFor[any](), 1)(&o)
	if err == nil {
		t.Fatal("WithType accepted the empty interface")
	}
	if !strings.Contains(err.Error(), "implementations") {
		t.Fatalf("error %q does not name the fix", err)
	}
}
