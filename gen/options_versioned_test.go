package gen_test

import (
	"github.com/malivvan/binco/gen"
	"reflect"
	"testing"
)

func TestVersionOptions(t *testing.T) {
	v1 := reflect.TypeFor[int]()
	v2 := reflect.TypeFor[string]()
	o := gen.VersionOptions{}
	if err := gen.ApplyVersionOptions(&o,
		gen.WithVersion(v1, "Migrate"),
		gen.WithCurrentVersion(v2),
		nil,
	); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(o.Versions) != 2 {
		t.Fatalf("Versions = %v", o.Versions)
	}
	if o.Versions[0].Type != v1 || o.Versions[0].Migration != "Migrate" {
		t.Fatalf("unexpected version %+v", o.Versions[0])
	}
	if o.Versions[1].Type != v2 || o.Versions[1].Migration != "" {
		t.Fatalf("unexpected version %+v", o.Versions[1])
	}
}

func TestApplyVersionOptions(t *testing.T) {
	o := gen.VersionOptions{}
	if err := gen.ApplyVersionOptions(&o,
		gen.WithCurrentVersion(reflect.TypeFor[int]()),
		gen.WithCurrentVersion(reflect.TypeFor[string]()),
	); err == nil {
		t.Fatal("Apply accepted two current versions")
	}

	o = gen.VersionOptions{}
	if err := gen.ApplyVersionOptions(&o,
		gen.WithVersion(reflect.TypeFor[int](), "Migrate"),
		gen.WithCurrentVersion(reflect.TypeFor[string]()),
	); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	// A versioned type without a current version cannot be generated: the
	// writer needs one version to write.
	if err := gen.ApplyVersionOptions(&gen.VersionOptions{}); err == nil {
		t.Fatal("Apply accepted no versions")
	}
	if err := gen.ApplyVersionOptions(&gen.VersionOptions{},
		gen.WithVersion(reflect.TypeFor[int](), "Migrate")); err == nil {
		t.Fatal("Apply accepted only older versions")
	}
}
