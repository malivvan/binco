package emitter_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/emitter"
	fldopts "github.com/malivvan/binco/emitter/config/field"
	genopts "github.com/malivvan/binco/emitter/config/gen"
	intropts "github.com/malivvan/binco/emitter/config/interface"
	stopts "github.com/malivvan/binco/emitter/config/struct"
	"github.com/malivvan/binco/internal/test"
)

// registerAny declares the union the empty interface dispatches over.
func registerAny(t *testing.T, g *emitter.Generator) {
	t.Helper()
	if err := g.RegisterInterface(reflect.TypeFor[any](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.AnyRecord]()),
		intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.AnyNumber]()),
	); err != nil {
		t.Fatalf("RegisterInterface(any): %v", err)
	}
}

func TestGenerateAnyInterface(t *testing.T) {
	g := newGenerator(t)
	registerAny(t, g)
	if err := g.AddStruct(reflect.TypeFor[testdata.AnyEvent]()); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)

	mustContain(t, src,
		"var anyBinco = anyBincoImpl{depth: new(binco.DepthCounter)}",
		"func (s anyBincoImpl) Marshal(v any, bs []byte) (n int)",
		"func (s anyBincoImpl) Unmarshal(bs []byte) (v any, n int, err error)",
		"return typeid.OptionalTypeSerializer.Marshal(0, bs)",
		"typ, n, err := typeid.OptionalTypeSerializer.Unmarshal(bs)",
		"case 0:\n\t\t// The writer stored a nil interface values.\n\t\treturn nil, n, nil",
		"case AnyRecordType:",
		"case AnyNumberType:",
		"var AnyRecordTypedBinco = typeid.NewSerializer(AnyRecordType, AnyRecordBinco)",
		"anyBinco.Marshal(v.Payload, bs[n:])",
		"values.NewMapSerializer[string, any](values.String, anyBinco",
		"values.NewSliceSerializer[any](anyBinco)",
	)
}

// TestGenerateAnyStructFieldOrder checks that the generated struct codec walks
// the fields in declaration order.
func TestGenerateAnyStructFieldOrder(t *testing.T) {
	g := newGenerator(t)
	registerAny(t, g)
	if err := g.AddStruct(reflect.TypeFor[testdata.AnyEvent]()); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	want := []string{
		"v.Kind",
		"anyBinco.Marshal(v.Payload",
		"v.Meta",
		"v.Items",
	}
	last := -1
	for _, fragment := range want {
		i := strings.Index(src, fragment)
		if i < 0 {
			t.Fatalf("generated code does not contain %q", fragment)
		}
		if i <= last {
			t.Fatalf("%q is out of field order", fragment)
		}
		last = i
	}
}

// TestAddStructAnyNeedsRegistration checks that a type holding any cannot be
// added before the union exists.
func TestAddStructAnyNeedsRegistration(t *testing.T) {
	g := newGenerator(t)
	err := g.AddStruct(reflect.TypeFor[testdata.AnyEvent]())
	if !errors.Is(err, emitter.ErrNoAnySerializer) {
		t.Fatalf("AddStruct = %v, want ErrNoAnySerializer", err)
	}
	if !strings.Contains(err.Error(), "Payload") {
		t.Fatalf("error %q does not name the field", err)
	}
}

// TestAddDefinedTypeAnyNeedsRegistration checks the same rule for a defined type
// whose underlying type is a container of any.
func TestAddDefinedTypeAnyNeedsRegistration(t *testing.T) {
	g := newGenerator(t)
	if err := g.AddDefinedType(reflect.TypeFor[testdata.AnyList]()); !errors.Is(err, emitter.ErrNoAnySerializer) {
		t.Fatalf("AddDefinedType without the union = %v, want ErrNoAnySerializer", err)
	}

	g = newGenerator(t)
	registerAny(t, g)
	if err := g.AddDefinedType(reflect.TypeFor[testdata.AnyList]()); err != nil {
		t.Fatalf("AddDefinedType: %v", err)
	}
	mustContain(t, generate(t, g),
		"values.NewSliceSerializer[any](anyBinco)",
		"[]any(v)",
	)
}

// TestRegisterAnyBeforeItsImpls checks the order rule inside RegisterInterface:
// an implementation may itself hold the empty interface.
func TestRegisterAnyBeforeItsImpls(t *testing.T) {
	g := newGenerator(t)
	if err := g.RegisterInterface(reflect.TypeFor[any](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.AnyNode]()),
	); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	mustContain(t, generate(t, g), "AnyNodeBinco", "anyBinco")
}

// TestRegisterAnyWithoutImpls checks that a failing registration does not make a
// later AddStruct succeed.
func TestRegisterAnyWithoutImpls(t *testing.T) {
	g := newGenerator(t)
	if err := g.RegisterInterface(reflect.TypeFor[any]()); err == nil {
		t.Fatal("RegisterInterface(any) accepted an empty implementation list")
	}
	if err := g.AddStruct(reflect.TypeFor[testdata.AnyEvent]()); !errors.Is(err, emitter.ErrNoAnySerializer) {
		t.Fatalf("AddStruct = %v, want ErrNoAnySerializer", err)
	}
}

// TestGenerateAnyIgnoredField checks that an ignored any field needs no union.
func TestGenerateAnyIgnoredField(t *testing.T) {
	g := newGenerator(t)
	if err := g.AddStruct(reflect.TypeFor[testdata.AnyEvent](),
		stopts.WithField(fldopts.WithIgnore()),
		stopts.WithField(fldopts.WithIgnore()),
		stopts.WithField(fldopts.WithIgnore()),
		stopts.WithField(fldopts.WithIgnore()),
	); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	mustContain(t, generate(t, g), "func (s anyEventBinco) Marshal(v AnyEvent, bs []byte) (n int) {\n\treturn\n}")
}

// TestGenerateStreamAny checks the streaming shape of the dispatcher.
func TestGenerateStreamAny(t *testing.T) {
	g := newGenerator(t, genopts.WithStream())
	registerAny(t, g)
	if err := g.AddStruct(reflect.TypeFor[testdata.AnyEvent]()); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	mustContain(t, src,
		"func (s anyBincoImpl) Marshal(v any, w stream.Writer) (n int, err error)",
		"func (s anyBincoImpl) Unmarshal(r stream.Reader) (v any, n int, err error)",
		"return typeid.OptionalTypeSerializer.Marshal(0, w)",
		"anyBinco.Marshal(v.Payload, w)",
		"\"github.com/malivvan/binco/stream/typeid\"",
	)
}

// TestAnyMapKeyIsRejectedByAddStruct checks the map-key rule where a caller
// meets it: while the struct is added.
func TestAnyMapKeyIsRejectedByAddStruct(t *testing.T) {
	g := newGenerator(t)
	registerAny(t, g)
	err := g.AddStruct(reflect.TypeFor[testdata.AnyKeyedMap]())
	if err == nil {
		t.Fatal("AddStruct accepted a map with an interface key")
	}
	if !strings.Contains(err.Error(), "map key") {
		t.Fatalf("error %q does not explain the map-key rule", err)
	}
}

// TestAnyTypeNumberingAndRegistry checks the identifiers of the implementations.
func TestAnyTypeNumberingAndRegistry(t *testing.T) {
	g := newGenerator(t)
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.StructImpl]()),
		intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.DefinedImpl]())); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	registerAny(t, g)
	mustContain(t, generate(t, g),
		"StructImplType  binco.Type = 1",
		"DefinedImplType binco.Type = 2",
		"AnyRecordType binco.Type = 3",
		"AnyNumberType binco.Type = 4",
	)
	registry, err := g.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	if _, ok := registry["any"]; ok {
		t.Fatal("the empty interface has an identifier of its own")
	}
	for _, name := range []string{
		"testdata.StructImpl", "testdata.DefinedImpl",
		"testdata.AnyRecord", "testdata.AnyNumber",
	} {
		if _, ok := registry[name]; !ok {
			t.Fatalf("registry has no identifier for %s: %v", name, registry)
		}
	}
}

// TestAnySharesAnImplementationIsRejected documents the existing rule: an
// implementation belongs to one union because its identifier constant is named
// after the type.
func TestAnySharesAnImplementationIsRejected(t *testing.T) {
	g := newGenerator(t)
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](),
		intropts.WithStructImpl(reflect.TypeFor[testdata.AnyRecord]())); err != nil {
		t.Fatalf("RegisterInterface(Universal): %v", err)
	}
	registerAny(t, g)
	if _, err := g.Generate(); !errors.Is(err, binco.ErrDuplicateType) {
		t.Fatalf("Generate = %v, want ErrDuplicateType", err)
	}
}

// TestGenerateAnyPointerField checks the last container shape: a pointer whose
// element is the empty interface.
func TestGenerateAnyPointerField(t *testing.T) {
	g := newGenerator(t)
	registerAny(t, g)
	if err := g.AddStruct(reflect.TypeFor[testdata.AnyPointer]()); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	mustContain(t, generate(t, g), "values.NewPtrSerializer[any](anyBinco)")
}
