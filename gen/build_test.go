package gen_test

import (
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/internal/test"
	"reflect"
	"strings"
	"testing"
)

const pkgPath = "github.com/malivvan/binco/internal/test"

func typenameFullName(s string) gen.FullName { return gen.FullName(s) }

func newBuilder(t *testing.T) gen.Builder {
	t.Helper()
	gops := gen.NewGeneratorOptions()
	if err := gen.ApplyGeneratorOptions([]gen.GeneratorOption{gen.WithPath(pkgPath), gen.WithPackage("testdata")}, &gops); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return gen.NewBuilder(gen.NewTypeNameConverter(gops), gops)
}

func TestBuildDefinedType(t *testing.T) {
	b := newBuilder(t)

	got, err := b.BuildDefinedType(reflect.TypeFor[testdata.Int](),
		gen.TypeOptions{NumEncoding: gen.NumEncodingRaw})
	if err != nil {
		t.Fatalf("BuildDefinedType: %v", err)
	}
	if got.FullName != "testdata.Int" {
		t.Fatalf("FullName = %q", got.FullName)
	}
	if got.UnderlyingTypeName != "int" {
		t.Fatalf("UnderlyingTypeName = %q", got.UnderlyingTypeName)
	}
	if got.Tops.NumEncoding != gen.NumEncodingRaw {
		t.Fatalf("Tops were not copied: %+v", got.Tops)
	}
	if got.Gops.PkgPath != pkgPath {
		t.Fatalf("Gops were not copied: %+v", got.Gops)
	}

	for _, tc := range []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[testdata.IntSlice](), "[]int"},
		{reflect.TypeFor[testdata.Str](), "string"},
	} {
		got, err = b.BuildDefinedType(tc.typ, gen.TypeOptions{})
		if err != nil {
			t.Fatalf("BuildDefinedType(%v): %v", tc.typ, err)
		}
		if string(got.UnderlyingTypeName) != tc.want {
			t.Fatalf("UnderlyingTypeName = %q, want %q", got.UnderlyingTypeName, tc.want)
		}
	}
}

func TestBuildDefinedTypeErrors(t *testing.T) {
	b := newBuilder(t)
	if _, err := b.BuildDefinedType(reflect.TypeFor[testdata.SimpleStruct](),
		gen.TypeOptions{}); err == nil {
		t.Fatal("a struct was accepted as a defined type")
	}
	if _, err := b.BuildDefinedType(reflect.TypeFor[int](),
		gen.TypeOptions{}); err == nil {
		t.Fatal("a primitive was accepted as a defined type")
	}
	if _, err := b.BuildDefinedType(reflect.TypeFor[testdata.Universal](),
		gen.TypeOptions{}); err == nil {
		t.Fatal("an interface was accepted as a defined type")
	}
}

func TestBuildStructType(t *testing.T) {
	b := newBuilder(t)
	got, err := b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), gen.StructOptions{})
	if err != nil {
		t.Fatalf("BuildStructType: %v", err)
	}
	if got.FullName != "testdata.SimpleStruct" {
		t.Fatalf("FullName = %q", got.FullName)
	}
	if len(got.Fields) != 2 {
		t.Fatalf("Fields = %d, want 2", len(got.Fields))
	}
	if got.Fields[0].FieldName != "Num" || got.Fields[0].FullName != "int" {
		t.Fatalf("unexpected first field %+v", got.Fields[0])
	}
	if got.Fields[1].FieldName != "Str" || got.Fields[1].FullName != "string" {
		t.Fatalf("unexpected second field %+v", got.Fields[1])
	}

	sops := gen.StructOptions{}
	gen.ApplyStructOptions([]gen.StructOption{
		gen.WithField(),
		gen.WithField(gen.WithFieldIgnore()),
	}, &sops)
	if _, err = b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), sops); err != nil {
		t.Fatalf("BuildStructType with field options: %v", err)
	}

	if _, err = b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](),
		gen.StructOptions{Fields: []gen.FieldOptions{{}}}); err == nil {
		t.Fatal("a wrong field count was accepted")
	} else if !strings.Contains(err.Error(), "want 2") {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err = b.BuildStructType(reflect.TypeFor[testdata.Int](), gen.StructOptions{}); err == nil {
		t.Fatal("a defined int was accepted as a struct")
	}
}

func TestBuildTyped(t *testing.T) {
	b := newBuilder(t)
	for _, typ := range []reflect.Type{
		reflect.TypeFor[testdata.Int](),
		reflect.TypeFor[testdata.IntSlice](),
		reflect.TypeFor[testdata.SimpleStruct](),
		reflect.TypeFor[testdata.Universal](),
	} {
		if _, err := b.BuildTyped(typ); err != nil {
			t.Fatalf("BuildTyped(%v): %v", typ, err)
		}
	}
	if _, err := b.BuildTyped(reflect.TypeFor[any]()); err == nil {
		t.Fatal("an empty interface was accepted as a typed type")
	}
}

func TestBuildInterfaceType(t *testing.T) {
	b := newBuilder(t)
	iops := gen.InterfaceOptions{}
	gen.ApplyInterfaceOptions(&iops,
		gen.WithInterfaceImpl(reflect.TypeFor[testdata.StructImpl]()),
		gen.WithInterfaceImpls(reflect.TypeFor[testdata.DefinedImpl]()),
	)
	got, err := b.BuildInterfaceType(reflect.TypeFor[testdata.Universal](), iops)
	if err != nil {
		t.Fatalf("BuildInterfaceType: %v", err)
	}
	if got.FullName != "testdata.Universal" {
		t.Fatalf("FullName = %q", got.FullName)
	}
	if len(got.Impls) != 2 || got.Impls[0] != "testdata.StructImpl" ||
		got.Impls[1] != "testdata.DefinedImpl" {
		t.Fatalf("Impls = %v", got.Impls)
	}
	if _, err = b.BuildInterfaceType(reflect.TypeFor[testdata.Int](), iops); err == nil {
		t.Fatal("a defined int was accepted as an interface")
	}
}

func TestBuildVersionedType(t *testing.T) {
	b := newBuilder(t)
	vops := gen.VersionOptions{}
	if err := gen.ApplyVersionOptions(&vops,
		gen.WithVersion(reflect.TypeFor[testdata.VerFooVer1](), "MigrateVerFooVer1"),
		gen.WithCurrentVersion(reflect.TypeFor[testdata.VerFooVer2]()),
	); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, err := b.BuildVersionedType(reflect.TypeFor[testdata.VerFoo](), vops)
	if err != nil {
		t.Fatalf("BuildVersionedType: %v", err)
	}
	if got.FullName != "testdata.VerFoo" {
		t.Fatalf("FullName = %q", got.FullName)
	}
	if len(got.Versions) != 2 || got.Versions[0] != "testdata.VerFooVer1" ||
		got.Versions[1] != "testdata.VerFooVer2" {
		t.Fatalf("Versions = %v", got.Versions)
	}
	if _, err = b.BuildVersionedType(reflect.TypeFor[int](), vops); err == nil {
		t.Fatal("a primitive was accepted as a versioned type")
	}
}

func TestBuildTimeType(t *testing.T) {
	b := newBuilder(t)
	got, err := b.BuildTimeType(reflect.TypeFor[testdata.Time](),
		gen.UnderlyingTimeOptions{TimeUnit: gen.TimeUnitMilli}, "ValidateInt")
	if err != nil {
		t.Fatalf("BuildTimeType: %v", err)
	}
	if got.UnderlyingTypeName != "time.Time" {
		t.Fatalf("UnderlyingTypeName = %q", got.UnderlyingTypeName)
	}
	if got.Tops.TimeUnit != gen.TimeUnitMilli || got.Tops.Validator != "ValidateInt" {
		t.Fatalf("unexpected tops %+v", got.Tops)
	}
	if _, err = b.BuildTimeType(reflect.TypeFor[testdata.Int](),
		gen.UnderlyingTimeOptions{}, ""); err == nil {
		t.Fatal("a defined int was accepted as a time type")
	}
}

func TestBuildAnonType(t *testing.T) {
	b := newBuilder(t)

	got, ok, err := b.BuildAnonType("[]int", gen.TypeOptions{})
	if err != nil || !ok {
		t.Fatalf("BuildAnonType([]int) = (%v, %v)", ok, err)
	}
	if got.Kind != gen.AnonKindSlice || got.ElemType != "int" {
		t.Fatalf("unexpected anon type %+v", got)
	}

	got, ok, err = b.BuildAnonType("*int", gen.TypeOptions{})
	if err != nil || !ok || got.Kind != gen.AnonKindPtr {
		t.Fatalf("BuildAnonType(*int) = (%+v, %v, %v)", got, ok, err)
	}

	if _, ok, err = b.BuildAnonType("int", gen.TypeOptions{}); err != nil || ok {
		t.Fatalf("BuildAnonType(int) = (%v, %v)", ok, err)
	}

	if _, ok, err = b.BuildAnonType("string",
		gen.TypeOptions{LenValidator: "Validate"}); err != nil || !ok {
		t.Fatalf("BuildAnonType(string with validator) = (%v, %v)", ok, err)
	}

	if _, _, err = b.BuildAnonType("struct{}", gen.TypeOptions{}); err == nil {
		t.Fatal("an unsupported type was accepted")
	}
}

func TestCollectAnonTypes(t *testing.T) {
	b := newBuilder(t)
	m := map[gen.AnonSerializerName]gen.AnonType{}
	if err := b.CollectAnonTypes("map[string][]int", m, gen.TypeOptions{}); err != nil {
		t.Fatalf("CollectAnonTypes: %v", err)
	}
	if len(m) != 2 {
		t.Fatalf("collected %d anonymous types, want 2 (map and slice): %v", len(m), m)
	}
	kinds := map[gen.AnonKind]bool{}
	for _, anonType := range m {
		kinds[anonType.Kind] = true
	}
	if !kinds[gen.AnonKindMap] || !kinds[gen.AnonKindSlice] {
		t.Fatalf("unexpected kinds %v", kinds)
	}

	if err := b.CollectAnonTypes("chan int", map[gen.AnonSerializerName]gen.AnonType{},
		gen.TypeOptions{}); err == nil {
		t.Fatal("an unsupported type was accepted")
	}
}

func TestBase64KeywordEncoding(t *testing.T) {

	got := gen.Base64KeywordEncoding.EncodeToString([]byte{0xFB, 0xFF})
	if strings.ContainsAny(got, "+/=") {
		t.Fatalf("encoded %q still contains a base64 keyword", got)
	}
	if got != "ΣΔ8Ξ" {
		t.Fatalf("encoded = %q, want ΣΔ8Ξ", got)
	}
}

func TestCollectContainerAnonTypes(t *testing.T) {
	b := newBuilder(t)
	tests := []struct {
		name  string
		scan  string
		tops  gen.TypeOptions
		kinds []gen.AnonKind
	}{
		{"array", "[3]int", gen.TypeOptions{}, []gen.AnonKind{gen.AnonKindArray}},
		{"array with options", "[3]int", gen.TypeOptions{
			LenEnc: gen.NumEncodingRaw, ElemValidator: "ValidateElem",
		}, []gen.AnonKind{gen.AnonKindArray}},
		{"byte slice with validator", "[]byte", gen.TypeOptions{
			LenValidator: "ValidateLength",
		}, []gen.AnonKind{gen.AnonKindByteSlice}},
		{"byte slice without options", "[]byte", gen.TypeOptions{}, nil},
		{"string with length encoding", "string", gen.TypeOptions{
			LenEnc: gen.NumEncodingRaw,
		}, []gen.AnonKind{gen.AnonKindString}},
		{"string with validator", "string", gen.TypeOptions{
			LenValidator: "ValidateLength",
		}, []gen.AnonKind{gen.AnonKindString}},
		{"string without options", "string", gen.TypeOptions{}, nil},
		{"slice with all options", "[]int", gen.TypeOptions{
			LenEnc:        gen.NumEncodingRaw,
			LenValidator:  "ValidateLength",
			ElemValidator: "ValidateElem",
		}, []gen.AnonKind{gen.AnonKindSlice}},
		{"map with all options", "map[string]int", gen.TypeOptions{
			LenEnc:        gen.NumEncodingRaw,
			LenValidator:  "ValidateLength",
			KeyValidator:  "ValidateKey",
			ElemValidator: "ValidateElem",
		}, []gen.AnonKind{gen.AnonKindMap}},
		{"generic type", "pkg.Type[pkg.A, pkg.B]", gen.TypeOptions{}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := map[gen.AnonSerializerName]gen.AnonType{}
			if err := b.CollectAnonTypes(typenameFullName(tc.scan), m, tc.tops); err != nil {
				t.Fatalf("CollectAnonTypes: %v", err)
			}
			got := map[gen.AnonKind]bool{}
			for _, anonType := range m {
				got[anonType.Kind] = true
			}
			if len(got) != len(tc.kinds) {
				t.Fatalf("collected %d kinds, want %d: %v", len(got), len(tc.kinds), got)
			}
			for _, kind := range tc.kinds {
				if !got[kind] {
					t.Fatalf("kind %v was not collected: %v", kind, got)
				}
			}
		})
	}
}

func TestBuildStructTypeForInterface(t *testing.T) {
	b := newBuilder(t)
	if _, err := b.BuildStructType(reflect.TypeFor[testdata.Universal](),
		gen.StructOptions{}); err == nil {
		t.Fatal("an interface was accepted as a struct")
	}

	if _, err := b.BuildStructType(reflect.TypeFor[chan int](),
		gen.StructOptions{}); err == nil {
		t.Fatal("a channel was accepted as a struct")
	}
}

func TestBuildInterfaceTypeForStruct(t *testing.T) {
	b := newBuilder(t)
	if _, err := b.BuildInterfaceType(reflect.TypeFor[testdata.SimpleStruct](),
		gen.InterfaceOptions{}); err == nil {
		t.Fatal("a struct was accepted as an interface")
	}
	if _, err := b.BuildInterfaceType(reflect.TypeFor[chan int](),
		gen.InterfaceOptions{}); err == nil {
		t.Fatal("a channel was accepted as an interface")
	}
}

// TestBuildInterfaceTypeForAny checks that the predeclared empty interface is
// accepted with its implementations.
func TestBuildInterfaceTypeForAny(t *testing.T) {
	b := newBuilder(t)
	iops := gen.InterfaceOptions{}
	gen.ApplyInterfaceOptions(&iops,
		gen.WithInterfaceImpl(reflect.TypeFor[testdata.AnyRecord]()),
		gen.WithInterfaceImpls(reflect.TypeFor[testdata.AnyNumber]()),
	)
	got, err := b.BuildInterfaceType(reflect.TypeFor[any](), iops)
	if err != nil {
		t.Fatalf("BuildInterfaceType(any): %v", err)
	}
	if got.FullName != "any" {
		t.Fatalf("FullName = %q, want any", got.FullName)
	}
	if len(got.Impls) != 2 || got.Impls[0] != "testdata.AnyRecord" ||
		got.Impls[1] != "testdata.AnyNumber" {
		t.Fatalf("Impls = %v", got.Impls)
	}
}

// TestBuildInterfaceTypeAnyNeedsImpls checks that a union with no
// implementations is refused: it could only encode nil.
func TestBuildInterfaceTypeAnyNeedsImpls(t *testing.T) {
	b := newBuilder(t)
	_, err := b.BuildInterfaceType(reflect.TypeFor[any](), gen.InterfaceOptions{})
	if err == nil {
		t.Fatal("BuildInterfaceType(any) accepted an empty implementation list")
	}
	if !strings.Contains(err.Error(), "WithStructImpl") {
		t.Fatalf("error %q does not name the option that fixes it", err)
	}
}

// TestBuildStructTypeWithAnyFields checks the names of the fields that hold the
// empty interface.
func TestBuildStructTypeWithAnyFields(t *testing.T) {
	b := newBuilder(t)
	got, err := b.BuildStructType(reflect.TypeFor[testdata.AnyEvent](), gen.StructOptions{})
	if err != nil {
		t.Fatalf("BuildStructType: %v", err)
	}
	want := []gen.FullName{"string", "any", "map[string]any", "[]any"}
	if len(got.Fields) != len(want) {
		t.Fatalf("fields = %v", got.Fields)
	}
	for i, name := range want {
		if got.Fields[i].FullName != name {
			t.Fatalf("field %d = %q, want %q", i, got.Fields[i].FullName, name)
		}
	}
}

// TestUsesAny checks the probe the generator uses to require the union before a
// type that holds it.
func TestUsesAny(t *testing.T) {
	b := newBuilder(t)
	for _, name := range []gen.FullName{
		"any", "*any", "[]any", "map[string]any", "pkg.Pair[any, int]",
	} {
		if !b.UsesAny(name) {
			t.Fatalf("UsesAny(%q) = false", name)
		}
	}
	for _, name := range []gen.FullName{
		"int", "[]string", "pkg.Type", "chan int",
	} {
		if b.UsesAny(name) {
			t.Fatalf("UsesAny(%q) = true", name)
		}
	}
}

// TestCollectAnyAnonTypes checks that any adds no serializer of its own but that
// the containers around it still get one.
func TestCollectAnyAnonTypes(t *testing.T) {
	b := newBuilder(t)
	tests := []struct {
		name  gen.FullName
		count int
		kind  gen.AnonKind
		elem  gen.FullName
	}{
		{"any", 0, gen.AnonKindUndefined, ""},
		{"[]any", 1, gen.AnonKindSlice, "any"},
		{"map[string]any", 1, gen.AnonKindMap, "any"},
		{"*any", 1, gen.AnonKindPtr, "any"},
	}
	for _, tc := range tests {
		t.Run(string(tc.name), func(t *testing.T) {
			m := map[gen.AnonSerializerName]gen.AnonType{}
			if err := b.CollectAnonTypes(tc.name, m, gen.TypeOptions{}); err != nil {
				t.Fatalf("CollectAnonTypes: %v", err)
			}
			if len(m) != tc.count {
				t.Fatalf("collected %d anonymous types, want %d: %v", len(m), tc.count, m)
			}
			for _, anonType := range m {
				if anonType.Kind != tc.kind || anonType.ElemType != tc.elem {
					t.Fatalf("unexpected anonymous type %+v", anonType)
				}
			}
		})
	}
}

// TestAnyMapKeyIsRejected checks the map-key rule, including a key that nests
// the empty interface in an array.
func TestAnyMapKeyIsRejected(t *testing.T) {
	b := newBuilder(t)
	for _, name := range []gen.FullName{"map[any]int", "map[[2]any]int"} {
		if _, _, err := b.BuildAnonType(name, gen.TypeOptions{}); err == nil {
			t.Fatalf("BuildAnonType(%q) accepted an interface key", name)
		}
		if err := b.CollectAnonTypes(name,
			map[gen.AnonSerializerName]gen.AnonType{}, gen.TypeOptions{}); err == nil {
			t.Fatalf("CollectAnonTypes(%q) accepted an interface key", name)
		}
	}
}

// TestAnonNamesDependOnEveryDimension checks that two anonymous serializers that
// differ in something the generated code reads get different names.
//
// The name used to include the package of the length codec rather than the codec
// itself, and an array's length was missing entirely. [3]int and [4]int then
// shared one serializer (the generated code did not compile), and a slice with
// the default length shared one with a slice whose length is written by
// varint.Int (silently changing the bytes).
func TestAnonNamesDependOnEveryDimension(t *testing.T) {
	b := newBuilder(t)
	collect := func(name gen.FullName, opts gen.TypeOptions) map[gen.AnonSerializerName]gen.AnonType {
		t.Helper()
		m := map[gen.AnonSerializerName]gen.AnonType{}
		if err := b.CollectAnonTypes(name, m, opts); err != nil {
			t.Fatalf("CollectAnonTypes(%q): %v", name, err)
		}
		return m
	}
	onlyName := func(m map[gen.AnonSerializerName]gen.AnonType) gen.AnonSerializerName {
		t.Helper()
		if len(m) != 1 {
			t.Fatalf("collected %d anonymous types, want 1: %v", len(m), m)
		}
		for name := range m {
			return name
		}
		return ""
	}

	positive := gen.TypeOptions{LenEnc: gen.NumEncodingVarintPositive}
	signed := gen.TypeOptions{LenEnc: gen.NumEncodingVarint}
	for _, tc := range []struct {
		left, right gen.FullName
		leftOpts    gen.TypeOptions
		rightOpts   gen.TypeOptions
	}{
		// Different array lengths.
		{"[3]int", "[4]int", gen.TypeOptions{}, gen.TypeOptions{}},
		// The same container with two length codecs that live in one package:
		// varint.PositiveInt and varint.Int.
		{"[]int", "[]int", positive, signed},
		{"[]byte", "[]byte", positive, signed},
		{"map[string]int", "map[string]int", positive, signed},
		// A different validator.
		{"[]int", "[]int", gen.TypeOptions{},
			gen.TypeOptions{ElemValidator: "ValidateElem"}},
	} {
		left := onlyName(collect(tc.left, tc.leftOpts))
		right := onlyName(collect(tc.right, tc.rightOpts))
		if left == right {
			t.Fatalf("%q with %+v and %q with %+v share the name %q",
				tc.left, tc.leftOpts, tc.right, tc.rightOpts, left)
		}
	}
}

func TestNewNotTimeUnderlyingError(t *testing.T) {
	err := gen.NewNotTimeUnderlyingError(reflect.TypeFor[struct{}]())
	if !strings.Contains(err.Error(), "time.Time") {
		t.Fatalf("error = %v", err)
	}
}

func TestCollectAnonOpNoopMethods(t *testing.T) {
	op := &gen.CollectAnonOp{}
	op.ProcessLeftSquare()
	op.ProcessComma()
	op.ProcessRightSquare()
}
