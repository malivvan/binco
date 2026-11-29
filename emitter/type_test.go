package emitter_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/emitter"
	genopts "github.com/malivvan/binco/emitter/config/gen"
	intropts "github.com/malivvan/binco/emitter/config/interface"
	"github.com/malivvan/binco/internal/test"
)

// TestExplicitTypeIDs covers D2: pinned identifiers are emitted as literal
// values, so adding or removing a registration cannot renumber them.
func TestExplicitTypeIDs(t *testing.T) {
	g := newGenerator(t,
		genopts.WithType(reflect.TypeFor[testdata.StructImpl](), 42),
		genopts.WithType(reflect.TypeFor[testdata.DefinedImpl](), 7),
	)
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.StructImpl]()),
		intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.DefinedImpl]())); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	src := generate(t, g)
	mustContain(t, src,
		"StructImplType  binco.Type = 42",
		"DefinedImplType binco.Type = 7",
	)

	registry, err := g.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	if registry["testdata.StructImpl"] != 42 || registry["testdata.DefinedImpl"] != 7 {
		t.Fatalf("registry = %v", registry)
	}
}

// TestTypeRegistryIsOrderIndependent covers the stability half of D2: the same
// pinned identifiers produce the same registry whatever the registration order.
func TestTypeRegistryIsOrderIndependent(t *testing.T) {
	first := newGenerator(t,
		genopts.WithType(reflect.TypeFor[testdata.StructImpl](), 1),
		genopts.WithType(reflect.TypeFor[testdata.DefinedImpl](), 2),
	)
	if err := first.RegisterInterface(reflect.TypeFor[testdata.Universal](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.StructImpl]()),
		intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.DefinedImpl]())); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}

	second := newGenerator(t,
		genopts.WithType(reflect.TypeFor[testdata.StructImpl](), 1),
		genopts.WithType(reflect.TypeFor[testdata.DefinedImpl](), 2),
	)
	if err := second.RegisterInterface(reflect.TypeFor[testdata.Universal](),
		intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.DefinedImpl]()),
		intropts.WithStructImpl(reflect.TypeFor[testdata.StructImpl]())); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}

	a, err := first.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	b, err := second.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("registries differ:\n%v\n%v", a, b)
	}
}

// TestDuplicateTypeIDFails covers the collision half of D2.
func TestDuplicateTypeIDFails(t *testing.T) {
	g := newGenerator(t,
		genopts.WithType(reflect.TypeFor[testdata.StructImpl](), 5),
		genopts.WithType(reflect.TypeFor[testdata.DefinedImpl](), 5),
	)
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.StructImpl]()),
		intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.DefinedImpl]())); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	_, err := g.Generate()
	if !errors.Is(err, binco.ErrDuplicateType) {
		t.Fatalf("Generate returned %v, want ErrDuplicateType", err)
	}
	if !errors.Is(err, emitter.ErrCodeGenFailed) {
		t.Fatalf("Generate returned %v, want an error wrapping ErrCodeGenFailed", err)
	}
}

// TestMixedTypeIDModesFail covers the third D2 rule: a mix of pinned and
// automatic identifiers is rejected instead of silently depending on order.
func TestMixedTypeIDModesFail(t *testing.T) {
	g := newGenerator(t,
		genopts.WithType(reflect.TypeFor[testdata.StructImpl](), 5),
	)
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.StructImpl]()),
		intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.DefinedImpl]())); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	_, err := g.Generate()
	if !errors.Is(err, binco.ErrDuplicateType) {
		t.Fatalf("Generate returned %v, want ErrDuplicateType", err)
	}
	if !strings.Contains(err.Error(), "testdata.DefinedImpl") {
		t.Fatalf("error %q does not name the type without an identifier", err)
	}
}

// TestNegativeTypeIsRejected covers the last D2 note: a negative identifier used
// to be encoded as a huge unsigned values.
func TestNegativeTypeIsRejected(t *testing.T) {
	_, err := emitter.NewGenerator(
		genopts.WithPath("github.com/malivvan/binco/internal/test"),
		genopts.WithType(reflect.TypeFor[testdata.StructImpl](), 0),
	)
	if err == nil {
		t.Fatal("NewGenerator accepted a negative identifier")
	}
}

// TestAddTypedDeclaresType covers the identifier of a standalone typed
// serializer: AddTyped generates code that reads <Type>Type, so it must declare
// the constant itself.
func TestAddTypedDeclaresType(t *testing.T) {
	g := newGenerator(t)
	if err := g.AddStruct(reflect.TypeFor[testdata.SimpleStruct]()); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	if err := g.AddTyped(reflect.TypeFor[testdata.SimpleStruct]()); err != nil {
		t.Fatalf("AddTyped: %v", err)
	}
	src := generate(t, g)
	mustContain(t, src, "SimpleStructType binco.Type = 1", "SimpleStructTypedBinco")

	registry, err := g.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	if registry["testdata.SimpleStruct"] != 1 {
		t.Fatalf("registry = %v", registry)
	}
}

// TestAddTypedDoesNotDuplicateType covers the interface registration path:
// AddTyped already declared every implementation's identifier, so the
// registration must not emit a second constant with the same name.
func TestAddTypedDoesNotDuplicateType(t *testing.T) {
	g := newGenerator(t)
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.StructImpl]()),
		intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.DefinedImpl]())); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	src := generate(t, g)
	mustContain(t, src, "StructImplType  binco.Type = 1", "DefinedImplType binco.Type = 2")
	if got := strings.Count(src, "StructImplType  binco.Type = 1"); got != 1 {
		t.Fatalf("StructImplType declared %d times:\n%s", got, src)
	}
}
