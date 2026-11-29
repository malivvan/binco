package gen_test

import (
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/gen/test"
	"reflect"
	"testing"
)

// TestNilInterfaceIsRepresentable covers D5: a nil interface value used to panic
// in the generated Marshal and Size. It is now written as the reserved zero type
// identifier and decoded back to nil.
func TestNilInterfaceIsRepresentable(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{gen.StructImpl{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{gen.DefinedTypeImpl{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	mustContain(t, generate(t, g),
		"if v == nil {\n\t\treturn values.OptionalTypeID.Marshal(nil, bs)\n\t}",
		"typ, n, err := values.OptionalTypeID.Unmarshal(bs)",
		"case \"\":\n\t\t// The writer stored a nil interface value.\n\t\treturn nil, n, nil",
		"if v == nil {\n\t\treturn 1\n\t}",
		"case \"\":\n\t\treturn n, nil",
	)
}

// TestVersionedCountsFailedValueBytes covers the rest of D5: on an inner error
// the versioned serializer returned fewer bytes than the interface serializer
// for the same input.
func TestVersionedCountsFailedValueBytes(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.RegisterVersioned(reflect.TypeFor[testdata.VerFoo](), gen.VersionConfig{Versions: []gen.Version{gen.Version{Type: reflect.TypeFor[testdata.VerFooVer1](), Migration: "MigrateVerFooVer1"}, gen.Version{Type: reflect.TypeFor[testdata.VerFooVer2]()}}}); err != nil {
		t.Fatalf("RegisterVersioned: %v", err)
	}
	mustContain(t, generate(t, g), "n += n1\n\t\tif err != nil {")
}
