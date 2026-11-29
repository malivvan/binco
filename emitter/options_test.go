package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"reflect"
	"strings"
	"testing"
)

func TestNewGeneratorOptions(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	if o.SerializerNames == nil || o.ImportAliases() == nil {
		t.Fatal("New did not initialize the internal maps")
	}
}

func TestGeneratorOptions(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	if err := emitter.WithPath("github.com/user/project")(&o); err != nil {
		t.Fatalf("WithPath: %v", err)
	}
	if o.PkgPath != "github.com/user/project" || o.Package != "project" {
		t.Fatalf("unexpected options %+v", o)
	}
	if err := emitter.WithPackage("custom")(&o); err != nil {
		t.Fatalf("WithPackage: %v", err)
	}
	if o.Package != "custom" {
		t.Fatalf("Package = %q", o.Package)
	}
	if err := emitter.WithPath("not a path")(&o); err == nil {
		t.Fatal("WithPath accepted an invalid path")
	}
	if err := emitter.WithPackage("not a package")(&o); err == nil {
		t.Fatal("WithPackage accepted an invalid name")
	}

	o = emitter.NewGeneratorOptions()
	if err := emitter.WithImport("fmt")(&o); err != nil {
		t.Fatalf("WithImport: %v", err)
	}
	if len(o.Imports) != 1 || o.Imports[0] != `"fmt"` {
		t.Fatalf("Imports = %v", o.Imports)
	}
	if err := emitter.WithImport("a b")(&o); err == nil {
		t.Fatal("WithImport accepted an invalid path")
	}
	if err := emitter.WithImportAlias("io", "i")(&o); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	if o.Imports[1] != `i "io"` {
		t.Fatalf("Imports = %v", o.Imports)
	}
	if got := o.ImportAliases()["io"]; got != "i" {
		t.Fatalf("ImportAliases[io] = %q", got)
	}
	if err := emitter.WithImportAlias("io", "not an alias")(&o); err == nil {
		t.Fatal("WithImportAlias accepted an invalid alias")
	}

	intType := reflect.TypeFor[int]()
	if err := emitter.WithSerializer(intType, "IntSerializer")(&o); err != nil {
		t.Fatalf("WithSerializer: %v", err)
	}
	if o.SerializerNames[intType] != "IntSerializer" {
		t.Fatalf("SerializerNames = %v", o.SerializerNames)
	}

	if err := emitter.WithUnsafe()(&o); err != nil || o.Mode != emitter.ModeUnsafe {
		t.Fatalf("WithUnsafe = (%v, %v)", o.Mode, err)
	}
	if err := emitter.WithNotUnsafe()(&o); err != nil || o.Mode != emitter.ModeNotUnsafe {
		t.Fatalf("WithNotUnsafe = (%v, %v)", o.Mode, err)
	}
	if err := emitter.WithWire()(&o); err != nil || !o.Wire {
		t.Fatalf("WithWire = (%v, %v)", o.Wire, err)
	}
}

func TestGeneratorOptionsValidate(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	if err := o.Validate(); err != emitter.ErrEmptyPkgPath {
		t.Fatalf("Validate = %v, want ErrEmptyPkgPath", err)
	}
	o.PkgPath = "path"
	if err := o.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestApplyGeneratorOptions(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	ops := []emitter.GeneratorOption{
		emitter.WithPath("github.com/user/project"),
		emitter.WithWire(),
		nil,
	}
	if err := emitter.ApplyGeneratorOptions(ops, &o); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if o.PkgPath != "github.com/user/project" || !o.Wire {
		t.Fatalf("unexpected options %+v", o)
	}

	if got := o.ImportAliases()[emitter.ImportPath(o.PkgPath)]; got != emitter.Alias(o.Package) {
		t.Fatalf("alias = %q", got)
	}

	o = emitter.NewGeneratorOptions()
	ops = []emitter.GeneratorOption{
		emitter.WithPath("github.com/user/project"),
		emitter.WithImportAlias("fmt", "project"),
	}
	if err := emitter.ApplyGeneratorOptions(ops, &o); err == nil {
		t.Fatal("Apply accepted a duplicate alias")
	}

	o = emitter.NewGeneratorOptions()
	if err := emitter.ApplyGeneratorOptions([]emitter.GeneratorOption{
		emitter.WithPath("github.com/user/project"),
		emitter.WithImport("a b"),
	}, &o); err == nil {
		t.Fatal("Apply ignored an invalid import path")
	}
}

func TestErrors(t *testing.T) {
	if got, want := emitter.NewInvalidImportPathError("x").Error(),
		"invalid 'x' import path"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := emitter.NewInvalidAliasError("x").Error(),
		"invalid 'x' package alias"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := emitter.NewDuplicateImportAlias("x").Error(),
		"duplicate 'x' package alias in the generator options"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := emitter.NewDuplicateImportPath("x").Error(),
		"duplicate 'x' import path in the generator options"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}

// TestWithTypeRejectsAny checks that the empty interface cannot be pinned: the
// union has no identifier of its own, only its implementations do.
func TestWithTypeRejectsAny(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	err := emitter.WithType(reflect.TypeFor[any](), 1)(&o)
	if err == nil {
		t.Fatal("WithType accepted the empty interface")
	}
	if !strings.Contains(err.Error(), "implementations") {
		t.Fatalf("error %q does not name the fix", err)
	}
}
