package gen_test

import (
	"errors"
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/internal/test"
	"reflect"
	"strings"
	"testing"
	"time"
)

// errorConverter delegates to the real converter but fails for names that
// contain one of the configured markers.
type errorConverter struct {
	inner gen.NameConverter
	full  string
	rel   string
	err   error
}

func (c errorConverter) ConvertToFullName(name gen.CompleteName) (gen.FullName, error) {
	if c.full != "" && strings.Contains(string(name), c.full) {
		return "", c.err
	}
	return c.inner.ConvertToFullName(name)
}

func (c errorConverter) ConvertToRelativeName(name gen.FullName) (gen.RelativeName, error) {
	if c.rel != "" && strings.Contains(string(name), c.rel) {
		return "", c.err
	}
	return c.inner.ConvertToRelativeName(name)
}

// newErrorBuilder returns a builder whose conversions fail for the markers.
func newErrorBuilder(t *testing.T, full, rel string) gen.Builder {
	t.Helper()
	gops := gen.NewGeneratorOptions()
	if err := gen.ApplyGeneratorOptions([]gen.GeneratorOption{gen.WithPath(pkgPath)}, &gops); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	inner := gen.NewTypeNameConverter(gops)
	return gen.NewBuilder(errorConverter{
		inner: inner, full: full, rel: rel, err: errors.New("conversion failed"),
	}, gops)
}

// TestBuildDefinedTypeErrors covers the three early returns of BuildDefinedType
// that a valid type never reaches.
func TestBuildDefinedTypeConversionErrors(t *testing.T) {
	b := newBuilder(t)
	if _, err := b.BuildDefinedType(reflect.TypeFor[testdata.Int](),
		gen.TypeOptions{Validator: "not an expr"}); err == nil {
		t.Fatal("a validator that is not an expression was accepted")
	}
	if _, err := newErrorBuilder(t, "testdata.Int", "").
		BuildDefinedType(reflect.TypeFor[testdata.Int](), gen.TypeOptions{}); err == nil {
		t.Fatal("a failing name conversion was accepted")
	}
	if _, err := newErrorBuilder(t, "int", "").
		BuildDefinedType(reflect.TypeFor[testdata.Int](), gen.TypeOptions{}); err == nil {
		t.Fatal("a failing underlying-type conversion was accepted")
	}
}

// TestBuildStructTypeErrors covers the struct checks a valid type never reaches.
func TestBuildStructTypeErrors(t *testing.T) {
	b := newBuilder(t)

	// The field count has to match the struct, or the count check fires first.
	var sops gen.StructOptions
	gen.ApplyStructOptions([]gen.StructOption{
		gen.WithField(gen.WithFieldType(gen.WithTypeValidator("not an expr"))),
		gen.WithField(),
	}, &sops)
	if _, err := b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), sops); err == nil {
		t.Fatal("a field validator that is not an expression was accepted")
	}

	if _, err := b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](),
		gen.StructOptions{Validator: "not an expr"}); err == nil {
		t.Fatal("a struct validator that is not an expression was accepted")
	}

	// time.Time is a defined struct from another package with unexported fields.
	if _, err := b.BuildStructType(reflect.TypeFor[time.Time](), gen.StructOptions{}); err == nil {
		t.Fatal("a foreign struct with unexported fields was accepted")
	}

	if _, err := newErrorBuilder(t, "testdata.SimpleStruct", "").
		BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), gen.StructOptions{}); err == nil {
		t.Fatal("a failing struct-name conversion was accepted")
	}
	if _, err := newErrorBuilder(t, "int", "").
		BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), gen.StructOptions{}); err == nil {
		t.Fatal("a failing field-name conversion was accepted")
	}

	// A field whose type has no name (a channel) fails while the field names
	// are converted.
	if _, err := b.BuildStructType(reflect.TypeFor[testdata.UnsupportedFieldStruct](),
		gen.StructOptions{}); err == nil {
		t.Fatal("a struct with an unsupported field type was accepted")
	}
}

// TestBuildVersionedTypeErrors covers the version and migration checks.
func TestBuildVersionedTypeErrors(t *testing.T) {
	b := newBuilder(t)
	if _, err := newErrorBuilder(t, "testdata.VerFoo", "").
		BuildVersionedType(reflect.TypeFor[testdata.VerFoo](), gen.VersionOptions{}); err == nil {
		t.Fatal("a failing name conversion was accepted")
	}

	var vops gen.VersionOptions
	if err := gen.ApplyVersionOptions(&vops,
		gen.WithVersion(reflect.TypeFor[testdata.VerFooVer1](), "")); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if _, err := newErrorBuilder(t, "testdata.VerFooVer1", "").
		BuildVersionedType(reflect.TypeFor[testdata.VerFoo](), vops); err == nil {
		t.Fatal("a failing version conversion was accepted")
	}

	var badMigration gen.VersionOptions
	if err := gen.ApplyVersionOptions(&badMigration,
		gen.WithVersion(reflect.TypeFor[testdata.VerFooVer1](), "not an expr"),
		gen.WithCurrentVersion(reflect.TypeFor[testdata.VerFooVer2]())); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if _, err := b.BuildVersionedType(reflect.TypeFor[testdata.VerFoo](), badMigration); err == nil {
		t.Fatal("a migration that is not an expression was accepted")
	}
}

// TestBuildInterfaceTypeErrors covers the interface and implementation checks.
func TestBuildInterfaceTypeErrors(t *testing.T) {
	if _, err := newErrorBuilder(t, "testdata.Universal", "").
		BuildInterfaceType(reflect.TypeFor[testdata.Universal](), gen.InterfaceOptions{}); err == nil {
		t.Fatal("a failing interface-name conversion was accepted")
	}

	var iops gen.InterfaceOptions
	gen.ApplyInterfaceOptions(&iops, gen.WithInterfaceImpl(reflect.TypeFor[testdata.StructImpl]()))
	if _, err := newErrorBuilder(t, "testdata.StructImpl", "").
		BuildInterfaceType(reflect.TypeFor[testdata.Universal](), iops); err == nil {
		t.Fatal("a failing implementation conversion was accepted")
	}
}

// TestBuildTimeTypeErrors covers the time-wrapper checks.
func TestBuildTimeTypeErrors(t *testing.T) {
	b := newBuilder(t)
	if _, err := b.BuildTimeType(reflect.TypeFor[testdata.Time](),
		gen.UnderlyingTimeOptions{}, "not an expr"); err == nil {
		t.Fatal("a validator that is not an expression was accepted")
	}
	if _, err := newErrorBuilder(t, "testdata.Time", "").
		BuildTimeType(reflect.TypeFor[testdata.Time](), gen.UnderlyingTimeOptions{}, ""); err == nil {
		t.Fatal("a failing name conversion was accepted")
	}
}

// TestCollectAnonTypesDrivesTheScanner checks the container callbacks: every
// shape records its anonymous serializer.
func TestCollectAnonTypesDrivesTheScanner(t *testing.T) {
	b := newBuilder(t)
	m := map[gen.AnonSerializerName]gen.AnonType{}
	names := []gen.FullName{
		"[]int", "map[string]int", "[2]int", "[]byte", "string", "int",
	}
	for _, name := range names {
		if err := b.CollectAnonTypes(name, m, gen.TypeOptions{}); err != nil {
			t.Fatalf("CollectAnonTypes(%q): %v", name, err)
		}
	}
	if err := b.CollectAnonTypes("[]byte", m,
		gen.TypeOptions{LenEnc: gen.NumEncodingRaw}); err != nil {
		t.Fatalf("CollectAnonTypes with a length encoding: %v", err)
	}
	if len(m) == 0 {
		t.Fatal("no anonymous serializer was recorded")
	}

	// A validator that is not an expression is rejected before the scan.
	if err := b.CollectAnonTypes("[]int", m,
		gen.TypeOptions{Validator: "not an expr"}); err == nil {
		t.Fatal("CollectAnonTypes accepted an invalid validator")
	}
	if _, _, err := b.BuildAnonType("[]int",
		gen.TypeOptions{Validator: "not an expr"}); err == nil {
		t.Fatal("BuildAnonType accepted an invalid validator")
	}
}

// TestAnonTypeValidatorErrors checks that a validator whose type cannot be
// converted is reported for every container shape.
func TestAnonTypeValidatorErrors(t *testing.T) {
	cases := []struct {
		name string
		rel  string
		tops gen.TypeOptions
	}{
		{"map[string]int", "int", gen.TypeOptions{LenValidator: "Validate"}},
		{"map[string]int", "string", gen.TypeOptions{KeyValidator: "Validate"}},
		{"map[string]int", "int", gen.TypeOptions{ElemValidator: "Validate"}},
		{"[]int", "int", gen.TypeOptions{LenValidator: "Validate"}},
		{"[]int", "int", gen.TypeOptions{ElemValidator: "Validate"}},
		{"[]byte", "int", gen.TypeOptions{LenValidator: "Validate"}},
		{"[2]int", "int", gen.TypeOptions{ElemValidator: "Validate"}},
		{"string", "int", gen.TypeOptions{LenValidator: "Validate"}},
	}
	for _, tc := range cases {
		b := newErrorBuilder(t, "", tc.rel)
		if err := b.CollectAnonTypes(gen.FullName(tc.name), map[gen.AnonSerializerName]gen.AnonType{}, tc.tops); err == nil {
			t.Fatalf("CollectAnonTypes(%q, %+v) returned nil", tc.name, tc.tops)
		}
	}

	// The probe used for a single field reports the same error.
	b := newErrorBuilder(t, "", "int")
	if _, _, err := b.BuildAnonType("[]int",
		gen.TypeOptions{LenValidator: "Validate"}); err == nil {
		t.Fatal("BuildAnonType accepted an unconvertible validator type")
	}
}
