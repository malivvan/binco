package emitter_test

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco/emitter"
	"log"
	"reflect"
	"testing"

	"github.com/malivvan/binco"
)

// TestWithImportAliasErrors checks the two ways an alias can be rejected.
func TestWithImportAliasErrors(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	if err := emitter.WithImportAlias("not a path", "x")(&o); err == nil {
		t.Fatal("WithImportAlias accepted an invalid import path")
	}
	if err := emitter.WithImportAlias("fmt", "not an alias")(&o); err == nil {
		t.Fatal("WithImportAlias accepted an invalid alias")
	}
}

// TestWithImportAlias checks that a valid path and alias are recorded in both
// the import block and the alias map.
func TestWithImportAlias(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	if err := emitter.WithImportAlias("example.com/other", "oth")(&o); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	if len(o.Imports) != 1 || o.Imports[0] != `oth "example.com/other"` {
		t.Fatalf("Imports = %v", o.Imports)
	}
	if got := o.ImportAliases()["example.com/other"]; got != "oth" {
		t.Fatalf("ImportAliases = %q, want %q", got, "oth")
	}
}

// TestWithLogger checks the default logger and an explicit one.
func TestWithLogger(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	o.Logger = nil
	if err := emitter.WithLogger(nil)(&o); err != nil {
		t.Fatalf("WithLogger(nil): %v", err)
	}
	if o.Logger == nil {
		t.Fatal("WithLogger(nil) left no logger")
	}

	var buf bytes.Buffer
	logger := log.New(&buf, "prefix: ", 0)
	if err := emitter.WithLogger(logger)(&o); err != nil {
		t.Fatalf("WithLogger: %v", err)
	}
	if o.Logger != logger {
		t.Fatal("WithLogger did not store the logger")
	}
}

// TestWithType checks the positive-identifier rule and the stored values.
func TestWithType(t *testing.T) {
	tp := reflect.TypeFor[int]()
	o := emitter.NewGeneratorOptions()
	if err := emitter.WithType(tp, 0)(&o); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("WithType(0) = %v, want ErrOverflow", err)
	}
	if err := emitter.WithType(tp, 0)(&o); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("WithType(0) = %v, want ErrOverflow", err)
	}
	if err := emitter.WithType(tp, 7)(&o); err != nil {
		t.Fatalf("WithType(7): %v", err)
	}
	if got := o.Types[tp]; got != 7 {
		t.Fatalf("Types[int] = %d, want 7", got)
	}
}

// TestApplyInitializesDefaults checks that Apply fills in the maps and the
// logger, and that a failing option stops the run.
func TestApplyInitializesDefaults(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	o.Types = nil
	o.Logger = nil
	if err := emitter.WithPath("example.com/x")(&o); err != nil {
		t.Fatalf("WithPath: %v", err)
	}
	if err := emitter.ApplyGeneratorOptions(nil, &o); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if o.Types == nil || o.Logger == nil {
		t.Fatalf("Apply left the defaults nil: %+v", o)
	}

	o = emitter.NewGeneratorOptions()
	if err := emitter.ApplyGeneratorOptions([]emitter.GeneratorOption{emitter.WithType(reflect.TypeFor[int](), 0)}, &o); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Apply with a failing option = %v, want ErrOverflow", err)
	}
}

// TestApplyRejectsDuplicateAliases checks the validation step.
func TestApplyRejectsDuplicateAliases(t *testing.T) {
	o := emitter.NewGeneratorOptions()
	err := emitter.ApplyGeneratorOptions([]emitter.GeneratorOption{
		emitter.WithPath("example.com/x"),
		emitter.WithImportAlias("fmt", "a"),
		emitter.WithImportAlias("io", "a"),
	}, &o)
	if err == nil {
		t.Fatal("Apply accepted two paths with the same alias")
	}
}
