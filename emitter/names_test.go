package emitter

import (
	"errors"
	"reflect"
	"testing"
	"text/template"

	fldopts "github.com/malivvan/binco/emitter/config/field"
	genopts "github.com/malivvan/binco/emitter/config/gen"
	stopts "github.com/malivvan/binco/emitter/config/struct"
	tpopts "github.com/malivvan/binco/emitter/config/type"
	"github.com/malivvan/binco/emitter/spec"
	bldr "github.com/malivvan/binco/emitter/spec/builder"
	cnvtr "github.com/malivvan/binco/emitter/spec/converter"
	"github.com/malivvan/binco/emitter/typename"
	"github.com/malivvan/binco/internal/test"
	other "github.com/malivvan/binco/internal/test/other"
)

const targetPkg = "example.com/target"

func newTestSerializerFns(t *testing.T, opts ...genopts.SetOption) SerializerFns {
	t.Helper()
	opts = append([]genopts.SetOption{genopts.WithPath(targetPkg)}, opts...)
	gops := genopts.New()
	if err := genopts.Apply(opts, &gops); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	conv := cnvtr.NewTypeNameConverter(gops)
	fns, err := NewSerializerFns(conv, bldr.NewTypeBuilder(conv, gops),
		map[typename.FullName]struct{}{}, TmplFns{}, gops)
	if err != nil {
		t.Fatalf("NewSerializerFns: %v", err)
	}
	return fns
}

// mustName returns a helper that fails the test when a naming helper returned
// an error. It takes the (value, error) pair as its only argument, which is the
// one place Go allows a multi-value call to be expanded.
func mustName(t *testing.T) func(string, error) string {
	return func(value string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return value
	}
}

func TestSerializerFnsNames(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t)
	name := typename.FullName("target.Foo")

	if got := must(f.Var(name)); got != "FooBinco" {
		t.Fatalf("Var = %q", got)
	}
	if got := must(f.TypedVar(name)); got != "FooTypedBinco" {
		t.Fatalf("TypedVar = %q", got)
	}
	if got := must(f.TypeVar(name)); got != "FooType" {
		t.Fatalf("TypeVar = %q", got)
	}
	if got := must(f.Type(name)); got != "fooBinco" {
		t.Fatalf("Type = %q", got)
	}
	if got := must(f.SchemaVar(name)); got != "FooSchemaFingerprint" {
		t.Fatalf("SchemaVar = %q", got)
	}
	if got := f.Val(struct{}{}); got != "v" {
		t.Fatalf("Val = %q", got)
	}
}

// TestUnexportedTypeKeepsItsOwnSerializerName covers the collision an
// unexported record type would otherwise hit: its serializer variable is
// already lower-case, so the lower-cased serializer type would declare the same
// identifier twice and the generated file would not compile.
func TestUnexportedTypeKeepsItsOwnSerializerName(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t)
	name := typename.FullName("target.statsRecord")

	if got := must(f.Var(name)); got != "statsRecordBinco" {
		t.Fatalf("Var = %q", got)
	}
	if got := must(f.Type(name)); got != "statsRecordBincoImpl" {
		t.Fatalf("Type = %q, want the variable's name plus Impl", got)
	}
	if got := must(f.SchemaVar(name)); got != "statsRecordSchemaFingerprint" {
		t.Fatalf("SchemaVar = %q", got)
	}
	// An exported type keeps the plain lower-cased name: there the variable and
	// the type differ already.
	if got := must(f.Type(typename.FullName("target.Record"))); got != "recordBinco" {
		t.Fatalf("Type(exported) = %q", got)
	}
}

func TestSerializerFnsOf(t *testing.T) {
	safe := newTestSerializerFns(t)
	tests := []struct {
		name string
		tops tpopts.Options
		want string
	}{
		{"int", tpopts.Options{}, "varint.Int"},
		{"int64", tpopts.Options{}, "varint.Int64"},
		{"int32", tpopts.Options{}, "varint.Int32"},
		{"int16", tpopts.Options{}, "varint.Int16"},
		{"int", tpopts.Options{NumEncoding: tpopts.NumEncodingRaw}, "scalar.Int"},
		{"int", tpopts.Options{NumEncoding: tpopts.NumEncodingVarintPositive},
			"varint.PositiveInt"},
		{"int8", tpopts.Options{}, "scalar.Int8"},
		{"uint8", tpopts.Options{}, "scalar.Uint8"},
		{"uint", tpopts.Options{}, "varint.Uint"},
		{"byte", tpopts.Options{}, "scalar.Byte"},
		{"float64", tpopts.Options{}, "scalar.Float64"},
		{"float32", tpopts.Options{}, "scalar.Float32"},
		{"bool", tpopts.Options{}, "values.Bool"},
		{"string", tpopts.Options{}, "values.String"},
		{"[]byte", tpopts.Options{}, "values.ByteSlice"},
		{"[]uint8", tpopts.Options{}, "values.ByteSlice"},
		{"time.Time", tpopts.Options{}, "scalar.TimeUnixUTC"},
		{"time.Time", tpopts.Options{TimeUnit: tpopts.TimeUnitNano}, "scalar.TimeUnixNano"},
		{"target.Foo", tpopts.Options{}, "FooBinco"},
	}
	for _, tc := range tests {
		value, err := safe.Of(typename.FullName(tc.name), tc.tops, safe.gopts)
		if err != nil {
			t.Fatalf("Of(%q, %+v): %v", tc.name, tc.tops, err)
		}
		if value != tc.want {
			t.Fatalf("Of(%q, %+v) = %q, want %q", tc.name, tc.tops, value, tc.want)
		}
	}

	unsafeFns := newTestSerializerFns(t, genopts.WithUnsafe())
	for _, tc := range []struct{ name, want string }{
		{"int", "scalar.Int"},
		{"int8", "scalar.Int8"},
		{"uint64", "scalar.Uint64"},
		{"float64", "scalar.Float64"},
		{"bool", "values.Bool"},
		{"string", "values.StringView"},
		{"[]byte", "values.ByteSliceView"},
		{"time.Time", "scalar.TimeUnixUTC"},
	} {
		value, err := unsafeFns.Of(typename.FullName(tc.name), tpopts.Options{}, unsafeFns.gopts)
		if err != nil {
			t.Fatalf("unsafe Of(%q): %v", tc.name, err)
		}
		if value != tc.want {
			t.Fatalf("unsafe Of(%q) = %q, want %q", tc.name, value, tc.want)
		}
	}

	notUnsafe := newTestSerializerFns(t, genopts.WithNotUnsafe())
	if value, err := notUnsafe.Of("int", tpopts.Options{}, notUnsafe.gopts); err != nil || value != "scalar.Int" {
		t.Fatalf("not-unsafe Of(int) = (%q, %v)", value, err)
	}
	if value, err := notUnsafe.Of("string", tpopts.Options{}, notUnsafe.gopts); err != nil || value != "values.String" {
		t.Fatalf("not-unsafe Of(string) = (%q, %v)", value, err)
	}
	if value, err := notUnsafe.Of("[]byte", tpopts.Options{}, notUnsafe.gopts); err != nil || value != "values.ByteSliceView" {
		t.Fatalf("not-unsafe Of([]byte) = (%q, %v)", value, err)
	}
}

func TestSerializerFnsOfReturnsError(t *testing.T) {
	f := newTestSerializerFns(t)
	if _, err := f.Of("struct{}", tpopts.Options{}, f.gopts); err == nil {
		t.Fatal("Of of an unsupported type returned no error")
	}
}

func TestSerializerFnsKeyElem(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t)
	anon := spec.AnonType{KeyType: "string", ElemType: "int"}
	if got := must(f.Key(anon, f.gopts)); got != "values.String" {
		t.Fatalf("Key = %q", got)
	}
	if got := must(f.Elem(anon, f.gopts)); got != "varint.Int" {
		t.Fatalf("Elem = %q", got)
	}
}

func TestSerializerFnsRelName(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t)
	if got := must(f.RelName("target.Foo")); got != "Foo" {
		t.Fatalf("RelName = %q", got)
	}
	if got := must(f.RelName("other.Foo")); got != "other.Foo" {
		t.Fatalf("RelName = %q", got)
	}
}

func TestSerializerFnsOpts(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t)
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"string empty", must(f.StringOpts(spec.AnonType{})), ""},
		{"string len serializer", must(f.StringOpts(spec.AnonType{LenSerializer: "scalar.Int"})),
			"values.WithStringLenSerializer(scalar.Int)"},
		{"string all", must(f.StringOpts(spec.AnonType{LenSerializer: "scalar.Int", LenVl: "vl"})),
			"values.WithStringLenSerializer(scalar.Int), values.WithStringLenValidator(vl)"},
		{"string nil", must(f.StringOpts(spec.AnonType{LenSerializer: "nil", LenVl: "nil"})), ""},
		{"byte slice all", must(f.ByteSliceOpts(spec.AnonType{LenSerializer: "scalar.Int", LenVl: "vl"})),
			"values.WithBytesLenSerializer(scalar.Int), values.WithBytesLenValidator(vl)"},
		{"array all",
			must(f.ArrayOpts(spec.AnonType{ElemType: "int", LenSerializer: "scalar.Int", ElemVl: "ev"})),
			"values.WithArrayLenSerializer[int](scalar.Int), values.WithArrayElemValidator[int](ev)"},
		{"slice all", must(f.SliceOpts(spec.AnonType{ElemType: "int", LenSerializer: "scalar.Int",
			LenVl: "lv", ElemVl: "ev"})),
			"values.WithSliceLenSerializer[int](scalar.Int), values.WithSliceLenValidator[int](lv), " +
				"values.WithSliceElemValidator[int](ev)"},
		{"map all", must(f.MapOpts(spec.AnonType{KeyType: "int", ElemType: "string",
			LenSerializer: "scalar.Int", LenVl: "lv", KeyVl: "kv", ElemVl: "ev"})),
			"values.WithMapLenSerializer[int, string](scalar.Int), " +
				"values.WithMapLenValidator[int, string](lv), " +
				"values.WithMapKeyValidator[int, string](kv), " +
				"values.WithMapValueValidator[int, string](ev)"},
	}
	for _, tc := range tests {
		if tc.got != tc.want {
			t.Fatalf("%v: got %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestSerializerFnsFieldTmplPipe(t *testing.T) {
	f := newTestSerializerFns(t)
	structType := spec.StructType{
		FullName: "target.Foo",
		Fields: []spec.FieldType{
			{FullName: "int", FieldName: "A", Index: 0, Gops: f.gopts},
			{FullName: "string", FieldName: "B", Index: 1, Gops: f.gopts},
		},
		Sops: stopts.Options{Fields: []fldopts.Options{
			{},
			{Type: tpopts.Options{Validator: "ValidateB"}},
		}},
		Gops: f.gopts,
	}

	pipe := f.FieldTmplPipe(structType, structType.Fields[1], 1, f.gopts)
	if pipe.Val != "v" || pipe.FieldsCount != 2 || pipe.Index != 1 {
		t.Fatalf("unexpected pipe %+v", pipe)
	}
	if pipe.Field.FieldName != "B" {
		t.Fatalf("Field = %+v", pipe.Field)
	}
	if pipe.Tops.Validator != "ValidateB" {
		t.Fatalf("Tops were not copied from the field options: %+v", pipe.Tops)
	}

	noOpts := structType
	noOpts.Sops = stopts.Options{}
	if got := f.FieldTmplPipe(noOpts, noOpts.Fields[0], 0, f.gopts); got.Tops != (tpopts.Options{}) {
		t.Fatalf("Tops = %+v, want zero", got.Tops)
	}
}

func TestSerializerFnsTypeName(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t)
	if got := must(f.codecName("target.Foo")); got != "Foo" {
		t.Fatalf("codecName = %q", got)
	}
	if got := must(f.codecName("other.Bar")); got != "other.Bar" {
		t.Fatalf("codecName = %q", got)
	}

	f.foreignTypes[typename.FullName("other.Bar")] = struct{}{}
	if got := must(f.codecName("other.Bar")); got != "Bar" {
		t.Fatalf("codecName = %q", got)
	}
	if got := must(f.Var("other.Bar")); got != "BarBinco" {
		t.Fatalf("Var = %q", got)
	}
	if got := f.upperFirst("foo"); got != "Foo" {
		t.Fatalf("upperFirst = %q", got)
	}
	if got := f.lowerFirst("Foo"); got != "foo" {
		t.Fatalf("lowerFirst = %q", got)
	}
	if got := f.lowerFirst(""); got != "" {
		t.Fatalf("lowerFirst of an empty name = %q", got)
	}
}

// TestSerializerFnsNameCollision covers D7: two types with the same bare name
// used to collapse into one generated serializer.
func TestSerializerFnsNameCollision(t *testing.T) {
	f := newTestSerializerFns(t)
	f.foreignTypes[typename.FullName("a.Foo")] = struct{}{}
	f.foreignTypes[typename.FullName("b.Foo")] = struct{}{}
	if _, err := f.codecName("a.Foo"); err != nil {
		t.Fatalf("first codecName: %v", err)
	}
	if _, err := f.codecName("b.Foo"); err == nil {
		t.Fatal("a name collision was not reported")
	}
}

// TestSerializerFnsAny checks the names the empty interface is generated under:
// an unexported serializer variable, so no user type can collide with it, and a
// custom name through WithSerializer.
func TestSerializerFnsAny(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t)
	if got := must(f.Of("any", tpopts.Options{}, f.gopts)); got != "anyBinco" {
		t.Fatalf("Of(any) = %q", got)
	}
	if got := must(f.Var("any")); got != "anyBinco" {
		t.Fatalf("Var(any) = %q", got)
	}
	if got := must(f.Type("any")); got != "anyBincoImpl" {
		t.Fatalf("Type(any) = %q", got)
	}

	custom := newTestSerializerFns(t,
		genopts.WithSerializer(reflect.TypeFor[any](), "Any"))
	if got := must(custom.Var("any")); got != "AnyBinco" {
		t.Fatalf("Var(any) with WithSerializer = %q", got)
	}
	if got := must(custom.Type("any")); got != "anyBinco" {
		t.Fatalf("Type(any) with WithSerializer = %q", got)
	}
}

func TestSerializerFnsCustomNames(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t,
		genopts.WithSerializer(reflect.TypeFor[testdata.Int](), "CustomInt"))
	if got := must(f.Var("testdata.Int")); got != "CustomIntBinco" {
		t.Fatalf("Var = %q", got)
	}
}

func TestTmplFns(t *testing.T) {
	f := TmplFns{}
	wire := genopts.Options{Wire: true}

	if !f.PtrType("*int") || f.PtrType("int") {
		t.Fatal("PtrType misclassified a name")
	}
	if !f.ArrayType("[3]int") || f.ArrayType("int") || f.ArrayType("int32") || f.ArrayType("Foo1Bar") {
		t.Fatal("ArrayType misclassified a name")
	}
	if f.WithComma("") != "" || f.WithComma("x") != ", x" {
		t.Fatal("WithComma is wrong")
	}
	if f.Minus(5, 2) != 3 {
		t.Fatal("Minus is wrong")
	}
	if !f.ByteSliceWire("[]byte", wire) || !f.ByteSliceWire("[]uint8", wire) {
		t.Fatal("ByteSliceWire should be true for byte slices in wire mode")
	}
	if f.ByteSliceWire("[]int", wire) || f.ByteSliceWire("[]byte", genopts.Options{}) {
		t.Fatal("ByteSliceWire should be false otherwise")
	}
	if got := f.TimeSerializer(tpopts.Options{TimeUnit: tpopts.TimeUnitNano}); got != "TimeUnixNano" {
		t.Fatalf("TimeSerializer = %q", got)
	}
	if got := f.TimeSerializer(tpopts.Options{}); got != "TimeUnixUTC" {
		t.Fatalf("TimeSerializer(undefined) = %q", got)
	}

	if got := f.MarshalSignatureLastParam(genopts.Options{}); got != "bs []byte" {
		t.Fatalf("MarshalSignatureLastParam = %q", got)
	}
	if got := f.MarshalSignatureLastParam(wire); got != "w wire.Writer" {
		t.Fatalf("MarshalSignatureLastParam = %q", got)
	}
	if got := f.UnmarshalSignatureLastParam(genopts.Options{}); got != "bs []byte" {
		t.Fatalf("UnmarshalSignatureLastParam = %q", got)
	}
	if got := f.UnmarshalSignatureLastParam(wire); got != "r wire.Reader" {
		t.Fatalf("UnmarshalSignatureLastParam = %q", got)
	}
	if got := f.SkipSignatureLastParam(wire); got != "r wire.Reader" {
		t.Fatalf("SkipSignatureLastParam = %q", got)
	}
	if got := f.MarshalLastParam(true, genopts.Options{}); got != "bs" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.MarshalLastParam(false, genopts.Options{}); got != "bs[n:]" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.MarshalLastParam(true, wire); got != "w" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(true, genopts.Options{}); got != "bs" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(false, genopts.Options{}); got != "bs[n:]" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(false, wire); got != "r" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.SkipLastParam(genopts.Options{}); got != "bs[n:]" {
		t.Fatalf("SkipLastParam = %q", got)
	}
	if got := f.SkipLastParam(wire); got != "r" {
		t.Fatalf("SkipLastParam = %q", got)
	}
	if got := f.ModImportName(wire); got != "wire" {
		t.Fatalf("ModImportName = %q", got)
	}
	if got := f.ModImportName(genopts.Options{}); got != "binco" {
		t.Fatalf("ModImportName = %q", got)
	}
}

func TestTmplFnsInclude(t *testing.T) {
	tmpl := template.Must(template.New("base").New("greet").Parse("hello {{.}}"))
	f := TmplFns{tmpl: tmpl}

	got, err := f.Include("greet", "world")
	if err != nil || got != "hello world" {
		t.Fatalf("Include = (%q, %v)", got, err)
	}
	if _, err = f.Include("missing", nil); err == nil {
		t.Fatal("Include of a missing template returned no error")
	}
}

func TestFillCrossgen(t *testing.T) {
	newGen := func(t *testing.T, pkgPath string) *Generator {
		t.Helper()
		g, err := NewGenerator(genopts.WithPath(pkgPath))
		if err != nil {
			t.Fatalf("NewGenerator: %v", err)
		}
		return g
	}

	other := newGen(t, targetPkg)
	other.markForeign(reflect.TypeFor[testdata.SimpleStruct](), "testdata.SimpleStruct")
	if _, ok := other.foreignTypes["testdata.SimpleStruct"]; !ok {
		t.Fatal("the external type was not marked as cross-generated")
	}

	same := newGen(t, "github.com/malivvan/binco/internal/test")
	same.markForeign(reflect.TypeFor[testdata.SimpleStruct](), "testdata.SimpleStruct")
	if len(same.foreignTypes) != 0 {
		t.Fatalf("a local type was marked as cross-generated: %v", same.foreignTypes)
	}
}

// badName is a name the scanner cannot parse, which is what a conversion error
// looks like from the naming helpers.
const badName = typename.FullName("not a name")

// TestUpperFirstEmpty checks the empty case of the capitalization helper.
func TestUpperFirstEmpty(t *testing.T) {
	f := SerializerFns{}
	if got := f.upperFirst(""); got != "" {
		t.Fatalf("upperFirst(%q) = %q, want %q", "", got, "")
	}
}

// TestNamingHelpersReportConversionErrors checks that every name helper returns
// the conversion error instead of a half-built name.
func TestNamingHelpersReportConversionErrors(t *testing.T) {
	f := newTestSerializerFns(t)
	calls := []struct {
		name string
		call func() (string, error)
	}{
		{"Var", func() (string, error) { return f.Var(badName) }},
		{"TypedVar", func() (string, error) { return f.TypedVar(badName) }},
		{"TypeVar", func() (string, error) { return f.TypeVar(badName) }},
		{"SchemaVar", func() (string, error) { return f.SchemaVar(badName) }},
		{"Type", func() (string, error) { return f.Type(badName) }},
		{"RelName", func() (string, error) { return f.RelName(badName) }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.call(); err == nil {
				t.Fatalf("%s of an unparseable name returned nil", tc.name)
			}
		})
	}
}

// TestOptionRenderersReportConversionErrors checks the option-list renderers.
func TestOptionRenderersReportConversionErrors(t *testing.T) {
	f := newTestSerializerFns(t)
	calls := []struct {
		name string
		call func() (string, error)
	}{
		{"MapOpts key", func() (string, error) {
			return f.MapOpts(spec.AnonType{KeyType: badName})
		}},
		{"MapOpts elem", func() (string, error) {
			return f.MapOpts(spec.AnonType{KeyType: "int", ElemType: badName})
		}},
		{"SliceOpts", func() (string, error) {
			return f.SliceOpts(spec.AnonType{ElemType: badName})
		}},
		{"ArrayOpts", func() (string, error) {
			return f.ArrayOpts(spec.AnonType{ElemType: badName})
		}},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.call(); err == nil {
				t.Fatalf("%s of an unparseable name returned nil", tc.name)
			}
		})
	}
}

// TestOfNamesTheDocumentedTypes checks the codec names the templates rely on.
func TestOfNamesTheDocumentedTypes(t *testing.T) {
	f := newTestSerializerFns(t)
	for _, tc := range []struct {
		name string
		tops tpopts.Options
		want string
	}{
		{"int64", tpopts.Options{}, "varint.Int64"},
		{"int64", tpopts.Options{NumEncoding: tpopts.NumEncodingVarintPositive}, "varint.PositiveInt64"},
		{"uint32", tpopts.Options{}, "varint.Uint32"},
		{"string", tpopts.Options{}, "values.String"},
		{"[]byte", tpopts.Options{}, "values.ByteSlice"},
		{"time.Time", tpopts.Options{}, "scalar.TimeUnixUTC"},
	} {
		got, err := f.Of(typename.FullName(tc.name), tc.tops, genopts.Options{})
		if err != nil || got != tc.want {
			t.Fatalf("Of(%q) = (%q, %v), want %q", tc.name, got, err, tc.want)
		}
	}
}

// TestNewSerializerFnsErrors checks the two conversions that prepare the
// per-type serializer names.
func TestNewSerializerFnsErrors(t *testing.T) {
	// A type that has no name at all.
	_, err := NewSerializerFns(cnvtr.NewTypeNameConverter(genopts.New()), nil, nil, TmplFns{},
		genopts.Options{SerializerNames: map[reflect.Type]string{
			reflect.TypeFor[struct{ X int }](): "X",
		}})
	if err == nil {
		t.Fatal("NewSerializerFns accepted an unnamed type")
	}

	// A conversion that fails: two packages mapped to one alias cannot both be
	// imported, so whichever is converted second is reported.
	opts := genopts.New()
	if err = genopts.WithImportAlias("github.com/malivvan/binco/internal/test", "dup")(&opts); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	if err = genopts.WithImportAlias("github.com/malivvan/binco/internal/test/other", "dup")(&opts); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	opts.SerializerNames = map[reflect.Type]string{
		reflect.TypeFor[testdata.SameName](): "SameName",
		reflect.TypeFor[other.SameName]():    "SameName2",
	}
	_, err = NewSerializerFns(cnvtr.NewTypeNameConverter(opts), nil, nil, TmplFns{}, opts)
	if err == nil {
		t.Fatal("NewSerializerFns ignored a failing conversion")
	}
}

func TestIsStdlibType(t *testing.T) {
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"time.Time", true},
		{"time.Duration", true},
		{"os.FileMode", true},
		{"example.com/x.Type", false},
		{"int", false},
		{"values.String", false},
	} {
		if got := isStdlibType(typename.FullName(tc.name)); got != tc.want {
			t.Fatalf("isStdlibType(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestValidateBranches(t *testing.T) {
	f := newTestSerializerFns(t)
	cases := []struct {
		name string
		want error
	}{
		{"int", nil},
		{"time.Duration", nil},
		{"pkg.Foo", nil},
		{"target.Foo", ErrNoSerializer},
		{"time.Location", ErrNoSerializer},
		{"any", ErrNoAnySerializer},
		{"[]target.Foo", ErrNoSerializer},
		{"map[string]target.Foo", ErrNoSerializer},
	}
	for _, tc := range cases {
		err := f.Validate(typename.FullName(tc.name), tpopts.Options{})
		if tc.want == nil {
			if err != nil {
				t.Fatalf("Validate(%q) = %v", tc.name, err)
			}
			continue
		}
		if !errors.Is(err, tc.want) {
			t.Fatalf("Validate(%q) = %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestOfUnsupportedAndRegisteredAny(t *testing.T) {
	f := newTestSerializerFns(t)
	if _, err := f.Of("struct{}", tpopts.Options{}, f.gopts); err == nil {
		t.Fatal("Of accepted an unsupported type")
	}
	f.registered["any"] = struct{}{}
	if err := f.Validate("any", tpopts.Options{}); err != nil {
		t.Fatalf("Validate(any) = %v", err)
	}
}
