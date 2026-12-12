package gen_test

import (
	"errors"
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/gen/testdata"
	"reflect"
	"strings"
	"testing"
	"time"
)

const pkgPath = "github.com/malivvan/binco/gen/testdata"

func typenameFullName(s string) gen.FullName { return gen.FullName(s) }

func newBuilder(t *testing.T) gen.Builder {
	t.Helper()
	cfg := gen.GeneratorConfig{PkgPath: pkgPath, Package: "testdata"}
	return gen.NewBuilder(gen.NewTypeNameConverter(&cfg), &cfg)
}

func TestBuildDefinedType(t *testing.T) {
	b := newBuilder(t)

	got, err := b.BuildDefinedType(reflect.TypeFor[testdata.Int](),
		gen.TypeConfig{NumEncoding: gen.NumEncodingFixed})
	if err != nil {
		t.Fatalf("BuildDefinedType: %v", err)
	}
	if got.FullName != "testdata.Int" {
		t.Fatalf("FullName = %q", got.FullName)
	}
	if got.UnderlyingTypeName != "int" {
		t.Fatalf("UnderlyingTypeName = %q", got.UnderlyingTypeName)
	}
	if got.Tops.NumEncoding != gen.NumEncodingFixed {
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
		got, err = b.BuildDefinedType(tc.typ, gen.TypeConfig{})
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
		gen.TypeConfig{}); err == nil {
		t.Fatal("a struct was accepted as a defined type")
	}
	if _, err := b.BuildDefinedType(reflect.TypeFor[int](),
		gen.TypeConfig{}); err == nil {
		t.Fatal("a primitive was accepted as a defined type")
	}
	if _, err := b.BuildDefinedType(reflect.TypeFor[interface{ M() }](),
		gen.TypeConfig{}); err == nil {
		t.Fatal("an interface was accepted as a defined type")
	}
}

func TestBuildStructType(t *testing.T) {
	b := newBuilder(t)
	got, err := b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{})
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

	sops := gen.StructConfig{Fields: []gen.FieldConfig{{}, {Ignore: true}}}
	if _, err = b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), sops); err != nil {
		t.Fatalf("BuildStructType with field options: %v", err)
	}

	if _, err = b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](),
		gen.StructConfig{Fields: []gen.FieldConfig{{}}}); err == nil {
		t.Fatal("a wrong field count was accepted")
	} else if !strings.Contains(err.Error(), "want 2") {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err = b.BuildStructType(reflect.TypeFor[testdata.Int](), gen.StructConfig{}); err == nil {
		t.Fatal("a defined int was accepted as a struct")
	}
}

func TestBuildTimeType(t *testing.T) {
	b := newBuilder(t)
	got, err := b.BuildTimeType(reflect.TypeFor[testdata.Time](),
		gen.StructConfig{
			Validator:      "ValidateInt",
			UnderlyingTime: &gen.UnderlyingTimeConfig{Unit: gen.TimeUnitMilli},
		})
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
		gen.StructConfig{}); err == nil {
		t.Fatal("a defined int was accepted as a time type")
	}
}

func TestBuildAnonType(t *testing.T) {
	b := newBuilder(t)

	got, ok, err := b.BuildAnonType("[]int", gen.TypeConfig{})
	if err != nil || !ok {
		t.Fatalf("BuildAnonType([]int) = (%v, %v)", ok, err)
	}
	if got.Kind != gen.AnonKindSlice || got.ElemType != "int" {
		t.Fatalf("unexpected anon type %+v", got)
	}

	got, ok, err = b.BuildAnonType("*int", gen.TypeConfig{})
	if err != nil || !ok || got.Kind != gen.AnonKindPtr {
		t.Fatalf("BuildAnonType(*int) = (%+v, %v, %v)", got, ok, err)
	}

	if _, ok, err = b.BuildAnonType("int", gen.TypeConfig{}); err != nil || ok {
		t.Fatalf("BuildAnonType(int) = (%v, %v)", ok, err)
	}

	if _, ok, err = b.BuildAnonType("string",
		gen.TypeConfig{LenValidator: "Validate"}); err != nil || !ok {
		t.Fatalf("BuildAnonType(string with validator) = (%v, %v)", ok, err)
	}

	if _, _, err = b.BuildAnonType("struct{}", gen.TypeConfig{}); err == nil {
		t.Fatal("an unsupported type was accepted")
	}
}

func TestCollectAnonTypes(t *testing.T) {
	b := newBuilder(t)
	m := map[gen.AnonSerializerName]gen.AnonType{}
	if err := b.CollectAnonTypes("map[string][]int", m, gen.TypeConfig{}); err != nil {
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
		gen.TypeConfig{}); err == nil {
		t.Fatal("an unsupported type was accepted")
	}
}

func TestBase64KeywordEncoding(t *testing.T) {

	got := gen.IdentifierEncoding.EncodeToString([]byte{0xFB, 0xFF})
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
		tops  gen.TypeConfig
		kinds []gen.AnonKind
	}{
		{"array", "[3]int", gen.TypeConfig{}, []gen.AnonKind{gen.AnonKindArray}},
		{"array with options", "[3]int", gen.TypeConfig{
			LenEncoding: gen.NumEncodingFixed, ElemValidator: "ValidateElem",
		}, []gen.AnonKind{gen.AnonKindArray}},
		{"byte slice with validator", "[]byte", gen.TypeConfig{
			LenValidator: "ValidateLength",
		}, []gen.AnonKind{gen.AnonKindByteSlice}},
		{"byte slice without options", "[]byte", gen.TypeConfig{}, nil},
		{"string with length encoding", "string", gen.TypeConfig{
			LenEncoding: gen.NumEncodingFixed,
		}, []gen.AnonKind{gen.AnonKindString}},
		{"string with validator", "string", gen.TypeConfig{
			LenValidator: "ValidateLength",
		}, []gen.AnonKind{gen.AnonKindString}},
		{"string without options", "string", gen.TypeConfig{}, nil},
		{"slice with all options", "[]int", gen.TypeConfig{
			LenEncoding:   gen.NumEncodingFixed,
			LenValidator:  "ValidateLength",
			ElemValidator: "ValidateElem",
		}, []gen.AnonKind{gen.AnonKindSlice}},
		{"map with all options", "map[string]int", gen.TypeConfig{
			LenEncoding:   gen.NumEncodingFixed,
			LenValidator:  "ValidateLength",
			KeyValidator:  "ValidateKey",
			ElemValidator: "ValidateElem",
		}, []gen.AnonKind{gen.AnonKindMap}},
		{"generic type", "pkg.Type[pkg.A, pkg.B]", gen.TypeConfig{}, nil},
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
	if _, err := b.BuildStructType(reflect.TypeFor[interface{ M() }](),
		gen.StructConfig{}); err == nil {
		t.Fatal("an interface was accepted as a struct")
	}

	if _, err := b.BuildStructType(reflect.TypeFor[chan int](),
		gen.StructConfig{}); err == nil {
		t.Fatal("a channel was accepted as a struct")
	}
}

func TestAnonNamesDependOnEveryDimension(t *testing.T) {
	b := newBuilder(t)
	collect := func(name gen.FullName, opts gen.TypeConfig) map[gen.AnonSerializerName]gen.AnonType {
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

	positive := gen.TypeConfig{LenEncoding: gen.NumEncodingVarintPositive}
	signed := gen.TypeConfig{LenEncoding: gen.NumEncodingVarint}
	for _, tc := range []struct {
		left, right gen.FullName
		leftOpts    gen.TypeConfig
		rightOpts   gen.TypeConfig
	}{
		// Different array lengths.
		{"[3]int", "[4]int", gen.TypeConfig{}, gen.TypeConfig{}},
		// The same container with two length codecs that live in one package:
		// bvarint.PositiveInt and bvarint.Int.
		{"[]int", "[]int", positive, signed},
		{"[]byte", "[]byte", positive, signed},
		{"map[string]int", "map[string]int", positive, signed},
		// A different validator.
		{"[]int", "[]int", gen.TypeConfig{},
			gen.TypeConfig{ElemValidator: "ValidateElem"}},
	} {
		left := onlyName(collect(tc.left, tc.leftOpts))
		right := onlyName(collect(tc.right, tc.rightOpts))
		if left == right {
			t.Fatalf("%q with %+v and %q with %+v share the name %q",
				tc.left, tc.leftOpts, tc.right, tc.rightOpts, left)
		}
	}
}

func TestNewUnderlyingTimeError(t *testing.T) {
	err := gen.NewUnderlyingTimeError(reflect.TypeFor[struct{}]())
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
	cfg := gen.GeneratorConfig{PkgPath: pkgPath, Package: "testdata"}
	inner := gen.NewTypeNameConverter(&cfg)
	return gen.NewBuilder(errorConverter{
		inner: inner, full: full, rel: rel, err: errors.New("conversion failed"),
	}, &cfg)
}

// TestBuildDefinedTypeConversionErrors covers the three early returns of
// BuildDefinedType that a valid type never reaches.
func TestBuildDefinedTypeConversionErrors(t *testing.T) {
	b := newBuilder(t)
	if _, err := b.BuildDefinedType(reflect.TypeFor[testdata.Int](),
		gen.TypeConfig{Validator: "not an expr"}); err == nil {
		t.Fatal("a validator that is not an expression was accepted")
	}
	if _, err := newErrorBuilder(t, "testdata.Int", "").
		BuildDefinedType(reflect.TypeFor[testdata.Int](), gen.TypeConfig{}); err == nil {
		t.Fatal("a failing name conversion was accepted")
	}
	if _, err := newErrorBuilder(t, "int", "").
		BuildDefinedType(reflect.TypeFor[testdata.Int](), gen.TypeConfig{}); err == nil {
		t.Fatal("a failing underlying-type conversion was accepted")
	}
}

// TestBuildStructTypeErrors covers the struct checks a valid type never reaches.
func TestBuildStructTypeErrors(t *testing.T) {
	b := newBuilder(t)

	// The field count has to match the struct, or the count check fires first.
	sops := gen.StructConfig{Fields: []gen.FieldConfig{
		{Validator: "not an expr"},
		{},
	}}
	if _, err := b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), sops); err == nil {
		t.Fatal("a field validator that is not an expression was accepted")
	}

	if _, err := b.BuildStructType(reflect.TypeFor[testdata.SimpleStruct](),
		gen.StructConfig{Validator: "not an expr"}); err == nil {
		t.Fatal("a struct validator that is not an expression was accepted")
	}

	// time.Time is a defined struct from another package with unexported fields.
	if _, err := b.BuildStructType(reflect.TypeFor[time.Time](), gen.StructConfig{}); err == nil {
		t.Fatal("a foreign struct with unexported fields was accepted")
	}

	if _, err := newErrorBuilder(t, "testdata.SimpleStruct", "").
		BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err == nil {
		t.Fatal("a failing struct-name conversion was accepted")
	}
	if _, err := newErrorBuilder(t, "int", "").
		BuildStructType(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err == nil {
		t.Fatal("a failing field-name conversion was accepted")
	}

	// A field whose type has no name (a channel) fails while the field names
	// are converted.
	if _, err := b.BuildStructType(reflect.TypeFor[testdata.UnsupportedFieldStruct](),
		gen.StructConfig{}); err == nil {
		t.Fatal("a struct with an unsupported field type was accepted")
	}
}

// TestBuildTimeTypeErrors covers the validator and conversion errors of
// BuildTimeType.
func TestBuildTimeTypeErrors(t *testing.T) {
	b := newBuilder(t)
	if _, err := b.BuildTimeType(reflect.TypeFor[testdata.Time](),
		gen.StructConfig{Validator: "not an expr"}); err == nil {
		t.Fatal("a validator that is not an expression was accepted")
	}
	if _, err := newErrorBuilder(t, "testdata.Time", "").
		BuildTimeType(reflect.TypeFor[testdata.Time](), gen.StructConfig{}); err == nil {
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
		if err := b.CollectAnonTypes(name, m, gen.TypeConfig{}); err != nil {
			t.Fatalf("CollectAnonTypes(%q): %v", name, err)
		}
	}
	if err := b.CollectAnonTypes("[]byte", m,
		gen.TypeConfig{LenEncoding: gen.NumEncodingFixed}); err != nil {
		t.Fatalf("CollectAnonTypes with a length encoding: %v", err)
	}
	if len(m) == 0 {
		t.Fatal("no anonymous serializer was recorded")
	}

	// A validator that is not an expression is rejected before the scan.
	if err := b.CollectAnonTypes("[]int", m,
		gen.TypeConfig{Validator: "not an expr"}); err == nil {
		t.Fatal("CollectAnonTypes accepted an invalid validator")
	}
	if _, _, err := b.BuildAnonType("[]int",
		gen.TypeConfig{Validator: "not an expr"}); err == nil {
		t.Fatal("BuildAnonType accepted an invalid validator")
	}
}

// TestAnonTypeValidatorErrors checks that a validator whose type cannot be
// converted is reported for every container shape.
func TestAnonTypeValidatorErrors(t *testing.T) {
	cases := []struct {
		name string
		rel  string
		tops gen.TypeConfig
	}{
		{"map[string]int", "int", gen.TypeConfig{LenValidator: "Validate"}},
		{"map[string]int", "string", gen.TypeConfig{KeyValidator: "Validate"}},
		{"map[string]int", "int", gen.TypeConfig{ElemValidator: "Validate"}},
		{"[]int", "int", gen.TypeConfig{LenValidator: "Validate"}},
		{"[]int", "int", gen.TypeConfig{ElemValidator: "Validate"}},
		{"[]byte", "int", gen.TypeConfig{LenValidator: "Validate"}},
		{"[2]int", "int", gen.TypeConfig{ElemValidator: "Validate"}},
		{"string", "int", gen.TypeConfig{LenValidator: "Validate"}},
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
		gen.TypeConfig{LenValidator: "Validate"}); err == nil {
		t.Fatal("BuildAnonType accepted an unconvertible validator type")
	}
}

// TestErrorConstructors pins the messages the generator shows a caller. They are
// the main diagnostic when a type is registered through the wrong method.
func TestErrorConstructors(t *testing.T) {
	intType := reflect.TypeFor[int]()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{"unexpected defined type", gen.NewUnexpectedDefinedError(intType),
			"use the Generator.AddDefinedType method for the int type"},
		{"unexpected struct type", gen.NewUnexpectedStructError(intType),
			"use the Generator.AddStruct method for the int type"},
		{"unsupported type", gen.NewUnsupportedTypeError(intType),
			"unsupported int type"},
		{"not struct", gen.NewNotStructError(intType),
			"requires a defined struct, but int is not"},
		{"two paths same alias",
			gen.NewAliasConflictError(
				gen.PkgPath("example.com/a"), gen.PkgPath("example.com/b"),
				gen.Package("pkg")),
			"two pkgPath 'example.com/a' and 'example.com/b' have the same alias 'pkg'"},
		{"wrong fields count", gen.NewWrongFieldsCountError(3),
			"not enough field configs, want 3"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err == nil {
				t.Fatal("constructor returned nil")
			}
			if got := tc.err.Error(); got != tc.want {
				t.Fatalf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

type field struct{ A, B int }

// TestValidateExpr covers S11: validator expressions are copied
// into generated source, so a malformed one must be rejected where it was
// supplied instead of surfacing as a generic code-generation failure.
func TestValidateExpr(t *testing.T) {
	valid := []string{"", "ValidateFoo", "pkg.Validate", "func(v Foo) error { return nil }"}
	for _, expr := range valid {
		if err := gen.ValidateExpr("validator", expr); err != nil {
			t.Fatalf("ValidateExpr(%q) = %v, want nil", expr, err)
		}
	}
	invalid := []string{"Validate(", "Validate Foo", "func(", ")"}
	for _, expr := range invalid {
		if err := gen.ValidateExpr("validator", expr); err == nil {
			t.Fatalf("ValidateExpr(%q) returned nil, want an error", expr)
		}
	}
}

func TestValidateIdent(t *testing.T) {
	if err := gen.ValidateIdent("alias", "varint"); err != nil {
		t.Fatalf("ValidateIdent returned %v", err)
	}
	if err := gen.ValidateIdent("alias", "1abc"); err == nil {
		t.Fatal("ValidateIdent accepted a non-identifier")
	}
}

// TestInvalidValidatorIsRejectedByTheBuilder checks that the check runs for the
// options a caller actually passes to the generator.
func TestInvalidValidatorIsRejectedByTheBuilder(t *testing.T) {
	gopts := gen.NewGeneratorConfig()
	gopts.PkgPath = gen.PkgPath("example.com/p")
	gopts.Package = gen.Package("p")
	b := gen.NewBuilder(gen.NewTypeNameConverter(&gopts), &gopts)

	_, err := b.BuildStructType(reflect.TypeFor[field](), gen.StructConfig{
		Validator: "NotAValidator(",
	})
	if err == nil {
		t.Fatal("BuildStructType accepted a malformed struct validator")
	}

	_, err = b.BuildStructType(reflect.TypeFor[field](), gen.StructConfig{})
	if err != nil {
		t.Fatalf("BuildStructType with no field options returned %v", err)
	}

	_, err = b.BuildStructType(reflect.TypeFor[field](), gen.StructConfig{
		Validator: "func(",
	})
	if err == nil {
		t.Fatal("BuildStructType accepted a malformed validator")
	}
}

// TestValidateIdentAllowsEmpty checks that an unset option is not an error.
func TestValidateIdentAllowsEmpty(t *testing.T) {
	if err := gen.ValidateIdent("validator", ""); err != nil {
		t.Fatalf("ValidateIdent(%q) = %v, want nil", "", err)
	}
}

// TestStringVerbs covers the fmt verbs the generated String method uses: a
// built-in string is quoted, a number is decimal, and a defined type is %v so
// that its own String method is honoured.
func TestStringVerbs(t *testing.T) {
	b := newBuilder(t)
	structType, err := b.BuildStructType(reflect.TypeFor[testdata.FullStruct](), gen.StructConfig{})
	if err != nil {
		t.Fatalf("BuildStructType: %v", err)
	}
	want := map[string]string{
		"B":   "%t",
		"By":  "%d",
		"I":   "%d",
		"I8":  "%d",
		"I16": "%d",
		"I32": "%d",
		"I64": "%d",
		"U":   "%d",
		"U8":  "%d",
		"U16": "%d",
		"U32": "%d",
		"U64": "%d",
		"F32": "%v",
		"F64": "%v",
		"S":   "%q",
		"Bs":  "%q",
		"Sl":  "%v",
		"M":   "%v",
		"A":   "%v",
		"P":   "%v",
		"T":   "%v",
	}
	for _, f := range structType.Fields {
		if f.StringVerb != want[f.FieldName] {
			t.Errorf("%s.StringVerb = %q, want %q", f.FieldName, f.StringVerb, want[f.FieldName])
		}
	}

	for _, tc := range []struct {
		typ  reflect.Type
		verb string
	}{
		{reflect.TypeFor[testdata.Int](), "%d"},
		{reflect.TypeFor[testdata.Str](), "%q"},
		{reflect.TypeFor[testdata.IntSlice](), "%v"},
	} {
		defined, err := b.BuildDefinedType(tc.typ, gen.TypeConfig{})
		if err != nil {
			t.Fatalf("BuildDefinedType(%v): %v", tc.typ, err)
		}
		if defined.StringVerb != tc.verb {
			t.Errorf("%v.StringVerb = %q, want %q", tc.typ, defined.StringVerb, tc.verb)
		}
	}
}
