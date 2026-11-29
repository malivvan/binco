package gen

import (
	"errors"
	"github.com/malivvan/binco/gen/test"
	other "github.com/malivvan/binco/gen/test/other"
	"reflect"
	"testing"
	"text/template"
)

const targetPkg = "example.com/target"

func newTestSerializerFns(t *testing.T, opts ...GeneratorOption) SerializerFns {
	t.Helper()
	opts = append([]GeneratorOption{WithPath(targetPkg)}, opts...)
	gopts := NewGeneratorOptions()
	if err := ApplyGeneratorOptions(opts, &gopts); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	conv := NewTypeNameConverter(gopts)
	fns, err := NewSerializerFns(conv, NewBuilder(conv, gopts),
		map[FullName]struct{}{}, TemplateFns{}, gopts)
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
	name := FullName("target.Foo")

	if got := must(f.SerializerVar(name)); got != "FooBinco" {
		t.Fatalf("Var = %q", got)
	}
	if got := must(f.TypedSerializerVar(name)); got != "FooTypedBinco" {
		t.Fatalf("TypedVar = %q", got)
	}
	if got := must(f.TypeIDVar(name)); got != "FooType" {
		t.Fatalf("TypeVar = %q", got)
	}
	if got := must(f.SerializerType(name)); got != "fooBinco" {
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
	name := FullName("target.statsRecord")

	if got := must(f.SerializerVar(name)); got != "statsRecordBinco" {
		t.Fatalf("Var = %q", got)
	}
	if got := must(f.SerializerType(name)); got != "statsRecordBincoImpl" {
		t.Fatalf("Type = %q, want the variable's name plus Impl", got)
	}
	if got := must(f.SchemaVar(name)); got != "statsRecordSchemaFingerprint" {
		t.Fatalf("SchemaVar = %q", got)
	}
	// An exported type keeps the plain lower-cased name: there the variable and
	// the type differ already.
	if got := must(f.SerializerType(FullName("target.Record"))); got != "recordBinco" {
		t.Fatalf("Type(exported) = %q", got)
	}
}

func TestSerializerFnsOf(t *testing.T) {
	safe := newTestSerializerFns(t)
	tests := []struct {
		name string
		tops TypeOptions
		want string
	}{
		{"int", TypeOptions{}, "varint.Int"},
		{"int64", TypeOptions{}, "varint.Int64"},
		{"int32", TypeOptions{}, "varint.Int32"},
		{"int16", TypeOptions{}, "varint.Int16"},
		{"int", TypeOptions{NumEncoding: NumEncodingFixed}, "scalar.Int"},
		{"int", TypeOptions{NumEncoding: NumEncodingVarintPositive},
			"varint.PositiveInt"},
		{"int8", TypeOptions{}, "scalar.Int8"},
		{"uint8", TypeOptions{}, "scalar.Uint8"},
		{"uint", TypeOptions{}, "varint.Uint"},
		{"byte", TypeOptions{}, "scalar.Byte"},
		{"float64", TypeOptions{}, "scalar.Float64"},
		{"float32", TypeOptions{}, "scalar.Float32"},
		{"bool", TypeOptions{}, "values.Bool"},
		{"string", TypeOptions{}, "values.String"},
		{"[]byte", TypeOptions{}, "values.ByteSlice"},
		{"[]uint8", TypeOptions{}, "values.ByteSlice"},
		{"time.Time", TypeOptions{}, "scalar.TimeUnixUTC"},
		{"time.Time", TypeOptions{TimeUnit: TimeUnitNano}, "scalar.TimeUnixNano"},
		{"target.Foo", TypeOptions{}, "FooBinco"},
	}
	for _, tc := range tests {
		value, err := safe.SerializerOf(FullName(tc.name), tc.tops, safe.gopts)
		if err != nil {
			t.Fatalf("Of(%q, %+v): %v", tc.name, tc.tops, err)
		}
		if value != tc.want {
			t.Fatalf("Of(%q, %+v) = %q, want %q", tc.name, tc.tops, value, tc.want)
		}
	}

	unsafeFns := newTestSerializerFns(t, WithUnsafe())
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
		value, err := unsafeFns.SerializerOf(FullName(tc.name), TypeOptions{}, unsafeFns.gopts)
		if err != nil {
			t.Fatalf("unsafe Of(%q): %v", tc.name, err)
		}
		if value != tc.want {
			t.Fatalf("unsafe Of(%q) = %q, want %q", tc.name, value, tc.want)
		}
	}

	notUnsafe := newTestSerializerFns(t, WithHybrid())
	if value, err := notUnsafe.SerializerOf("int", TypeOptions{}, notUnsafe.gopts); err != nil || value != "scalar.Int" {
		t.Fatalf("not-unsafe Of(int) = (%q, %v)", value, err)
	}
	if value, err := notUnsafe.SerializerOf("string", TypeOptions{}, notUnsafe.gopts); err != nil || value != "values.String" {
		t.Fatalf("not-unsafe Of(string) = (%q, %v)", value, err)
	}
	if value, err := notUnsafe.SerializerOf("[]byte", TypeOptions{}, notUnsafe.gopts); err != nil || value != "values.ByteSliceView" {
		t.Fatalf("not-unsafe Of([]byte) = (%q, %v)", value, err)
	}
}

func TestSerializerFnsOfReturnsError(t *testing.T) {
	f := newTestSerializerFns(t)
	if _, err := f.SerializerOf("struct{}", TypeOptions{}, f.gopts); err == nil {
		t.Fatal("Of of an unsupported type returned no error")
	}
}

func TestSerializerFnsKeyElem(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t)
	anon := AnonType{KeyType: "string", ElemType: "int"}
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
	if got := must(f.RelativeName("target.Foo")); got != "Foo" {
		t.Fatalf("RelName = %q", got)
	}
	if got := must(f.RelativeName("other.Foo")); got != "other.Foo" {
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
		{"string empty", must(f.StringOpts(AnonType{})), ""},
		{"string len serializer", must(f.StringOpts(AnonType{LenSerializer: "scalar.Int"})),
			"values.WithStringLenSerializer(scalar.Int)"},
		{"string all", must(f.StringOpts(AnonType{LenSerializer: "scalar.Int", LenVl: "vl"})),
			"values.WithStringLenSerializer(scalar.Int), values.WithStringLenValidator(vl)"},
		{"string nil", must(f.StringOpts(AnonType{LenSerializer: "nil", LenVl: "nil"})), ""},
		{"byte slice all", must(f.ByteSliceOpts(AnonType{LenSerializer: "scalar.Int", LenVl: "vl"})),
			"values.WithBytesLenSerializer(scalar.Int), values.WithBytesLenValidator(vl)"},
		{"array all",
			must(f.ArrayOpts(AnonType{ElemType: "int", LenSerializer: "scalar.Int", ElemVl: "ev"})),
			"values.WithArrayLenSerializer[int](scalar.Int), values.WithArrayElemValidator[int](ev)"},
		{"slice all", must(f.SliceOpts(AnonType{ElemType: "int", LenSerializer: "scalar.Int",
			LenVl: "lv", ElemVl: "ev"})),
			"values.WithSliceLenSerializer[int](scalar.Int), values.WithSliceLenValidator[int](lv), " +
				"values.WithSliceElemValidator[int](ev)"},
		{"map all", must(f.MapOpts(AnonType{KeyType: "int", ElemType: "string",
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

func TestSerializerFnsFieldData(t *testing.T) {
	f := newTestSerializerFns(t)
	structType := StructType{
		FullName: "target.Foo",
		Fields: []FieldType{
			{FullName: "int", FieldName: "A", Index: 0, Gops: f.gopts},
			{FullName: "string", FieldName: "B", Index: 1, Gops: f.gopts},
		},
		Sops: StructOptions{Fields: []FieldOptions{
			{},
			{Type: TypeOptions{Validator: "ValidateB"}},
		}},
		Gops: f.gopts,
	}

	pipe := f.FieldData(structType, structType.Fields[1], 1, f.gopts)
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
	noOpts.Sops = StructOptions{}
	if got := f.FieldData(noOpts, noOpts.Fields[0], 0, f.gopts); got.Tops != (TypeOptions{}) {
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

	f.foreignTypes[FullName("other.Bar")] = struct{}{}
	if got := must(f.codecName("other.Bar")); got != "Bar" {
		t.Fatalf("codecName = %q", got)
	}
	if got := must(f.SerializerVar("other.Bar")); got != "BarBinco" {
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
	f.foreignTypes[FullName("a.Foo")] = struct{}{}
	f.foreignTypes[FullName("b.Foo")] = struct{}{}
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
	if got := must(f.SerializerOf("any", TypeOptions{}, f.gopts)); got != "anyBinco" {
		t.Fatalf("Of(any) = %q", got)
	}
	if got := must(f.SerializerVar("any")); got != "anyBinco" {
		t.Fatalf("Var(any) = %q", got)
	}
	if got := must(f.SerializerType("any")); got != "anyBincoImpl" {
		t.Fatalf("Type(any) = %q", got)
	}

	custom := newTestSerializerFns(t,
		WithSerializer(reflect.TypeFor[any](), "Any"))
	if got := must(custom.SerializerVar("any")); got != "AnyBinco" {
		t.Fatalf("Var(any) with WithSerializer = %q", got)
	}
	if got := must(custom.SerializerType("any")); got != "anyBinco" {
		t.Fatalf("Type(any) with WithSerializer = %q", got)
	}
}

func TestSerializerFnsCustomNames(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t,
		WithSerializer(reflect.TypeFor[testdata.Int](), "CustomInt"))
	if got := must(f.SerializerVar("testdata.Int")); got != "CustomIntBinco" {
		t.Fatalf("Var = %q", got)
	}
}

func TestTemplateFns(t *testing.T) {
	f := TemplateFns{}
	stream := GeneratorOptions{Stream: true}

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
	if !f.ByteSliceStream("[]byte", stream) || !f.ByteSliceStream("[]uint8", stream) {
		t.Fatal("ByteSliceStream should be true for byte slices in stream mode")
	}
	if f.ByteSliceStream("[]int", stream) || f.ByteSliceStream("[]byte", GeneratorOptions{}) {
		t.Fatal("ByteSliceStream should be false otherwise")
	}
	if got := f.TimeSerializer(TypeOptions{TimeUnit: TimeUnitNano}); got != "TimeUnixNano" {
		t.Fatalf("TimeSerializer = %q", got)
	}
	if got := f.TimeSerializer(TypeOptions{}); got != "TimeUnixUTC" {
		t.Fatalf("TimeSerializer(undefined) = %q", got)
	}

	if got := f.MarshalSignatureLastParam(GeneratorOptions{}); got != "bs []byte" {
		t.Fatalf("MarshalSignatureLastParam = %q", got)
	}
	if got := f.MarshalSignatureLastParam(stream); got != "w stream.Writer" {
		t.Fatalf("MarshalSignatureLastParam = %q", got)
	}
	if got := f.UnmarshalSignatureLastParam(GeneratorOptions{}); got != "bs []byte" {
		t.Fatalf("UnmarshalSignatureLastParam = %q", got)
	}
	if got := f.UnmarshalSignatureLastParam(stream); got != "r stream.Reader" {
		t.Fatalf("UnmarshalSignatureLastParam = %q", got)
	}
	if got := f.SkipSignatureLastParam(stream); got != "r stream.Reader" {
		t.Fatalf("SkipSignatureLastParam = %q", got)
	}
	if got := f.MarshalLastParam(true, GeneratorOptions{}); got != "bs" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.MarshalLastParam(false, GeneratorOptions{}); got != "bs[n:]" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.MarshalLastParam(true, stream); got != "w" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(true, GeneratorOptions{}); got != "bs" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(false, GeneratorOptions{}); got != "bs[n:]" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(false, stream); got != "r" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.SkipLastParam(GeneratorOptions{}); got != "bs[n:]" {
		t.Fatalf("SkipLastParam = %q", got)
	}
	if got := f.SkipLastParam(stream); got != "r" {
		t.Fatalf("SkipLastParam = %q", got)
	}
	if got := f.ModImportName(stream); got != "stream" {
		t.Fatalf("ModImportName = %q", got)
	}
	if got := f.ModImportName(GeneratorOptions{}); got != "binco" {
		t.Fatalf("ModImportName = %q", got)
	}
}

func TestTemplateFnsInclude(t *testing.T) {
	tmpl := template.Must(template.New("base").New("greet").Parse("hello {{.}}"))
	f := TemplateFns{tmpl: tmpl}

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
		g, err := NewGenerator(WithPath(pkgPath))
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

	same := newGen(t, "github.com/malivvan/binco/gen/test")
	same.markForeign(reflect.TypeFor[testdata.SimpleStruct](), "testdata.SimpleStruct")
	if len(same.foreignTypes) != 0 {
		t.Fatalf("a local type was marked as cross-generated: %v", same.foreignTypes)
	}
}

// badName is a name the scanner cannot parse, which is what a conversion error
// looks like from the naming helpers.
const badName = FullName("not a name")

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
		{"Var", func() (string, error) { return f.SerializerVar(badName) }},
		{"TypedVar", func() (string, error) { return f.TypedSerializerVar(badName) }},
		{"TypeVar", func() (string, error) { return f.TypeIDVar(badName) }},
		{"SchemaVar", func() (string, error) { return f.SchemaVar(badName) }},
		{"Type", func() (string, error) { return f.SerializerType(badName) }},
		{"RelName", func() (string, error) { return f.RelativeName(badName) }},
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
			return f.MapOpts(AnonType{KeyType: badName})
		}},
		{"MapOpts elem", func() (string, error) {
			return f.MapOpts(AnonType{KeyType: "int", ElemType: badName})
		}},
		{"SliceOpts", func() (string, error) {
			return f.SliceOpts(AnonType{ElemType: badName})
		}},
		{"ArrayOpts", func() (string, error) {
			return f.ArrayOpts(AnonType{ElemType: badName})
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
		tops TypeOptions
		want string
	}{
		{"int64", TypeOptions{}, "varint.Int64"},
		{"int64", TypeOptions{NumEncoding: NumEncodingVarintPositive}, "varint.PositiveInt64"},
		{"uint32", TypeOptions{}, "varint.Uint32"},
		{"string", TypeOptions{}, "values.String"},
		{"[]byte", TypeOptions{}, "values.ByteSlice"},
		{"time.Time", TypeOptions{}, "scalar.TimeUnixUTC"},
	} {
		got, err := f.SerializerOf(FullName(tc.name), tc.tops, GeneratorOptions{})
		if err != nil || got != tc.want {
			t.Fatalf("Of(%q) = (%q, %v), want %q", tc.name, got, err, tc.want)
		}
	}
}

// TestNewSerializerFnsErrors checks the two conversions that prepare the
// per-type serializer names.
func TestNewSerializerFnsErrors(t *testing.T) {
	// A type that has no name at all.
	_, err := NewSerializerFns(NewTypeNameConverter(NewGeneratorOptions()), nil, nil, TemplateFns{},
		GeneratorOptions{SerializerNames: map[reflect.Type]string{
			reflect.TypeFor[struct{ X int }](): "X",
		}})
	if err == nil {
		t.Fatal("NewSerializerFns accepted an unnamed type")
	}

	// A conversion that fails: two packages mapped to one alias cannot both be
	// imported, so whichever is converted second is reported.
	opts := NewGeneratorOptions()
	if err = WithImportAlias("github.com/malivvan/binco/gen/test", "dup")(&opts); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	if err = WithImportAlias("github.com/malivvan/binco/gen/test/other", "dup")(&opts); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	opts.SerializerNames = map[reflect.Type]string{
		reflect.TypeFor[testdata.SameName](): "SameName",
		reflect.TypeFor[other.SameName]():    "SameName2",
	}
	_, err = NewSerializerFns(NewTypeNameConverter(opts), nil, nil, TemplateFns{}, opts)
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
		if got := isStdlibType(FullName(tc.name)); got != tc.want {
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
		err := f.Validate(FullName(tc.name), TypeOptions{})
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
	if _, err := f.SerializerOf("struct{}", TypeOptions{}, f.gopts); err == nil {
		t.Fatal("Of accepted an unsupported type")
	}
	f.registered["any"] = struct{}{}
	if err := f.Validate("any", TypeOptions{}); err != nil {
		t.Fatalf("Validate(any) = %v", err)
	}
}
