package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"reflect"
	"testing"
)

func TestVersionOptions(t *testing.T) {
	v1 := reflect.TypeFor[int]()
	v2 := reflect.TypeFor[string]()
	o := emitter.VersionOptions{}
	if err := emitter.ApplyVersionOptions(&o,
		emitter.WithVersion(v1, "Migrate"),
		emitter.WithCurrentVersion(v2),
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
	o := emitter.VersionOptions{}
	if err := emitter.ApplyVersionOptions(&o,
		emitter.WithCurrentVersion(reflect.TypeFor[int]()),
		emitter.WithCurrentVersion(reflect.TypeFor[string]()),
	); err == nil {
		t.Fatal("Apply accepted two current versions")
	}

	o = emitter.VersionOptions{}
	if err := emitter.ApplyVersionOptions(&o,
		emitter.WithVersion(reflect.TypeFor[int](), "Migrate"),
		emitter.WithCurrentVersion(reflect.TypeFor[string]()),
	); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	// A versioned type without a current version cannot be generated: the
	// writer needs one version to write.
	if err := emitter.ApplyVersionOptions(&emitter.VersionOptions{}); err == nil {
		t.Fatal("Apply accepted no versions")
	}
	if err := emitter.ApplyVersionOptions(&emitter.VersionOptions{},
		emitter.WithVersion(reflect.TypeFor[int](), "Migrate")); err == nil {
		t.Fatal("Apply accepted only older versions")
	}
}
