package gen

import (
	"errors"
	"github.com/malivvan/binco/gen/testdata"
	other "github.com/malivvan/binco/gen/testdata/other"
	"reflect"
	"testing"
	"text/template"
)

const targetPkg = "example.com/target"

func newTestSerializerFns(t *testing.T, cfg GeneratorConfig) SerializerFns {
	t.Helper()
	if cfg.PkgPath == "" {
		cfg.PkgPath = targetPkg
	}
	cfg, err := cfg.normalize()
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	conv := NewTypeNameConverter(&cfg)
	fns, err := NewSerializerFns(conv, NewBuilder(conv, &cfg),
		map[FullName]struct{}{}, TemplateFns{}, &cfg)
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
	f := newTestSerializerFns(t, GeneratorConfig{})
	name := FullName("target.Foo")

	if got := must(f.SerializerVar(name, false)); got != "FooByteCodec" {
		t.Fatalf("Var = %q", got)
	}
	if got := must(f.SerializerType(name, false)); got != "fooByteCodec" {
		t.Fatalf("Type = %q", got)
	}
	if got := must(f.SchemaVar(name)); got != "FooHash" {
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
	f := newTestSerializerFns(t, GeneratorConfig{})
	name := FullName("target.statsRecord")

	if got := must(f.SerializerVar(name, false)); got != "statsRecordByteCodec" {
		t.Fatalf("Var = %q", got)
	}
	if got := must(f.SerializerType(name, false)); got != "statsRecordByteCodecImpl" {
		t.Fatalf("Type = %q, want the variable's name plus Impl", got)
	}
	if got := must(f.SchemaVar(name)); got != "statsRecordHash" {
		t.Fatalf("SchemaVar = %q", got)
	}
	// An exported type keeps the plain lower-cased name: there the variable and
	// the type differ already.
	if got := must(f.SerializerType(FullName("target.Record"), false)); got != "recordByteCodec" {
		t.Fatalf("Type(exported) = %q", got)
	}
}

func TestSerializerFnsOf(t *testing.T) {
	safe := newTestSerializerFns(t, GeneratorConfig{})
	tests := []struct {
		name string
		tops TypeConfig
		want string
	}{
		{"int", TypeConfig{}, "pkgbyte.Varint.Int"},
		{"int64", TypeConfig{}, "pkgbyte.Varint.Int64"},
		{"int32", TypeConfig{}, "pkgbyte.Varint.Int32"},
		{"int16", TypeConfig{}, "pkgbyte.Varint.Int16"},
		{"int", TypeConfig{NumEncoding: NumEncodingFixed}, "pkgbyte.Scalar.Int"},
		{"int", TypeConfig{NumEncoding: NumEncodingVarintPositive},
			"pkgbyte.Varint.PositiveInt"},
		{"int8", TypeConfig{}, "pkgbyte.Scalar.Int8"},
		{"uint8", TypeConfig{}, "pkgbyte.Scalar.Uint8"},
		{"uint", TypeConfig{}, "pkgbyte.Varint.Uint"},
		{"byte", TypeConfig{}, "pkgbyte.Scalar.Byte"},
		{"float64", TypeConfig{}, "pkgbyte.Scalar.Float64"},
		{"float32", TypeConfig{}, "pkgbyte.Scalar.Float32"},
		{"bool", TypeConfig{}, "pkgbyte.Values.Bool"},
		{"string", TypeConfig{}, "pkgbyte.Values.String"},
		{"[]byte", TypeConfig{}, "pkgbyte.Values.ByteSlice"},
		{"[]uint8", TypeConfig{}, "pkgbyte.Values.ByteSlice"},
		{"time.Time", TypeConfig{}, "pkgbyte.Scalar.TimeUnixUTC"},
		{"time.Time", TypeConfig{TimeUnit: TimeUnitNano}, "pkgbyte.Scalar.TimeUnixNano"},
		{"target.Foo", TypeConfig{}, "FooByteCodec"},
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

	unsafeFns := newTestSerializerFns(t, GeneratorConfig{Mode: ModeUnsafe})
	for _, tc := range []struct{ name, want string }{
		{"int", "pkgbyte.Scalar.Int"},
		{"int8", "pkgbyte.Scalar.Int8"},
		{"uint64", "pkgbyte.Scalar.Uint64"},
		{"float64", "pkgbyte.Scalar.Float64"},
		{"bool", "pkgbyte.Values.Bool"},
		{"string", "pkgbyte.Values.StringView"},
		{"[]byte", "pkgbyte.Values.ByteSliceView"},
		{"time.Time", "pkgbyte.Scalar.TimeUnixUTC"},
	} {
		value, err := unsafeFns.SerializerOf(FullName(tc.name), TypeConfig{}, unsafeFns.gopts)
		if err != nil {
			t.Fatalf("unsafe Of(%q): %v", tc.name, err)
		}
		if value != tc.want {
			t.Fatalf("unsafe Of(%q) = %q, want %q", tc.name, value, tc.want)
		}
	}

	notUnsafe := newTestSerializerFns(t, GeneratorConfig{Mode: ModeHybrid})
	if value, err := notUnsafe.SerializerOf("int", TypeConfig{}, notUnsafe.gopts); err != nil || value != "pkgbyte.Scalar.Int" {
		t.Fatalf("not-unsafe Of(int) = (%q, %v)", value, err)
	}
	if value, err := notUnsafe.SerializerOf("string", TypeConfig{}, notUnsafe.gopts); err != nil || value != "pkgbyte.Values.String" {
		t.Fatalf("not-unsafe Of(string) = (%q, %v)", value, err)
	}
	if value, err := notUnsafe.SerializerOf("[]byte", TypeConfig{}, notUnsafe.gopts); err != nil || value != "pkgbyte.Values.ByteSliceView" {
		t.Fatalf("not-unsafe Of([]byte) = (%q, %v)", value, err)
	}
}

func TestSerializerFnsOfReturnsError(t *testing.T) {
	f := newTestSerializerFns(t, GeneratorConfig{})
	if _, err := f.SerializerOf("struct{}", TypeConfig{}, f.gopts); err == nil {
		t.Fatal("Of of an unsupported type returned no error")
	}
}

func TestSerializerFnsKeyElem(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t, GeneratorConfig{})
	anon := AnonType{KeyType: "string", ElemType: "int"}
	if got := must(f.Key(anon, f.gopts)); got != "pkgbyte.Values.String" {
		t.Fatalf("Key = %q", got)
	}
	if got := must(f.Elem(anon, f.gopts)); got != "pkgbyte.Varint.Int" {
		t.Fatalf("Elem = %q", got)
	}
}

func TestSerializerFnsRelName(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t, GeneratorConfig{})
	if got := must(f.RelativeName("target.Foo")); got != "Foo" {
		t.Fatalf("RelName = %q", got)
	}
	if got := must(f.RelativeName("other.Foo")); got != "other.Foo" {
		t.Fatalf("RelName = %q", got)
	}
}

func TestSerializerFnsOpts(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t, GeneratorConfig{})
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"string empty", must(f.StringOpts(AnonType{}, GeneratorConfig{})), "&pkgbyte.StringConfig{}"},
		{"string len serializer", must(f.StringOpts(AnonType{LenSerializer: "pkgbyte.Scalar.Int"}, GeneratorConfig{})),
			"&pkgbyte.StringConfig{LenSerializer: pkgbyte.Scalar.Int}"},
		{"string all", must(f.StringOpts(AnonType{LenSerializer: "pkgbyte.Scalar.Int", LenVl: "vl"}, GeneratorConfig{})),
			"&pkgbyte.StringConfig{LenSerializer: pkgbyte.Scalar.Int, LenValidator: vl}"},
		{"string nil", must(f.StringOpts(AnonType{LenSerializer: "nil", LenVl: "nil"}, GeneratorConfig{})), "&pkgbyte.StringConfig{}"},
		{"byte slice all", must(f.ByteSliceOpts(AnonType{LenSerializer: "pkgbyte.Scalar.Int", LenVl: "vl"}, GeneratorConfig{})),
			"&pkgbyte.BytesConfig{LenSerializer: pkgbyte.Scalar.Int, LenValidator: vl}"},
		{"array all",
			must(f.ArrayOpts(AnonType{ElemType: "int", LenSerializer: "pkgbyte.Scalar.Int", ElemVl: "ev"}, GeneratorConfig{})),
			"&pkgbyte.ArrayConfig[int]{LenSerializer: pkgbyte.Scalar.Int, ElemValidator: ev}"},
		{"slice all", must(f.SliceOpts(AnonType{ElemType: "int", LenSerializer: "pkgbyte.Scalar.Int",
			LenVl: "lv", ElemVl: "ev"}, GeneratorConfig{})),
			"&pkgbyte.SliceConfig[int]{LenSerializer: pkgbyte.Scalar.Int, LenValidator: lv, ElemValidator: ev}"},
		{"map all", must(f.MapOpts(AnonType{KeyType: "int", ElemType: "string",
			LenSerializer: "pkgbyte.Scalar.Int", LenVl: "lv", KeyVl: "kv", ElemVl: "ev"}, GeneratorConfig{})),
			"&pkgbyte.MapConfig[int, string]{LenSerializer: pkgbyte.Scalar.Int, LenValidator: lv, " +
				"KeyValidator: kv, ValueValidator: ev}"},
	}
	for _, tc := range tests {
		if tc.got != tc.want {
			t.Fatalf("%v: got %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestSerializerFnsFieldData(t *testing.T) {
	f := newTestSerializerFns(t, GeneratorConfig{})
	structType := StructType{
		FullName: "target.Foo",
		Fields: []FieldType{
			{FullName: "int", FieldName: "A", Index: 0, Gops: f.gopts},
			{FullName: "string", FieldName: "B", Index: 1, Gops: f.gopts},
		},
		Sops: StructConfig{Fields: []FieldConfig{
			{},
			{Validator: "ValidateB"},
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
	noOpts.Sops = StructConfig{}
	if got := f.FieldData(noOpts, noOpts.Fields[0], 0, f.gopts); got.Tops != (TypeConfig{}) {
		t.Fatalf("Tops = %+v, want zero", got.Tops)
	}
}

func TestSerializerFnsTypeName(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t, GeneratorConfig{})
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
	if got := must(f.SerializerVar("other.Bar", false)); got != "BarByteCodec" {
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
	f := newTestSerializerFns(t, GeneratorConfig{})
	f.foreignTypes[FullName("a.Foo")] = struct{}{}
	f.foreignTypes[FullName("b.Foo")] = struct{}{}
	if _, err := f.codecName("a.Foo"); err != nil {
		t.Fatalf("first codecName: %v", err)
	}
	if _, err := f.codecName("b.Foo"); err == nil {
		t.Fatal("a name collision was not reported")
	}
}

// TestSerializerFnsCustomNames checks that GeneratorConfig.SerializerNames
// overrides the generated serializer variable name.
func TestSerializerFnsCustomNames(t *testing.T) {
	must := mustName(t)
	f := newTestSerializerFns(t, GeneratorConfig{SerializerNames: map[reflect.Type]string{reflect.TypeFor[testdata.Int](): "CustomInt"}})
	if got := must(f.SerializerVar("testdata.Int", false)); got != "CustomIntByteCodec" {
		t.Fatalf("Var = %q", got)
	}
}

func TestTemplateFns(t *testing.T) {
	f := TemplateFns{}
	wire := GeneratorConfig{Wire: true}

	if !f.PtrType("*int") || f.PtrType("int") {
		t.Fatal("PtrType misclassified a name")
	}
	if !f.ArrayType("[3]int") || f.ArrayType("int") || f.ArrayType("int32") || f.ArrayType("Foo1Bar") {
		t.Fatal("ArrayType misclassified a name")
	}
	if f.Minus(5, 2) != 3 {
		t.Fatal("Minus is wrong")
	}
	if !f.ByteSliceWire("[]byte", wire) || !f.ByteSliceWire("[]uint8", wire) {
		t.Fatal("ByteSliceWire should be true for byte slices in wire mode")
	}
	if f.ByteSliceWire("[]int", wire) || f.ByteSliceWire("[]byte", GeneratorConfig{}) {
		t.Fatal("ByteSliceWire should be false otherwise")
	}
	if got := f.TimeSerializer(TypeConfig{TimeUnit: TimeUnitNano}); got != "TimeUnixNano" {
		t.Fatalf("TimeSerializer = %q", got)
	}
	if got := f.TimeSerializer(TypeConfig{}); got != "TimeUnixUTC" {
		t.Fatalf("TimeSerializer(undefined) = %q", got)
	}

	if got := f.MarshalSignatureLastParam(GeneratorConfig{}); got != "bs []byte" {
		t.Fatalf("MarshalSignatureLastParam = %q", got)
	}
	if got := f.MarshalSignatureLastParam(wire); got != "w wire.Writer" {
		t.Fatalf("MarshalSignatureLastParam = %q", got)
	}
	if got := f.UnmarshalSignatureLastParam(GeneratorConfig{}); got != "bs []byte" {
		t.Fatalf("UnmarshalSignatureLastParam = %q", got)
	}
	if got := f.UnmarshalSignatureLastParam(wire); got != "r wire.Reader" {
		t.Fatalf("UnmarshalSignatureLastParam = %q", got)
	}
	if got := f.SkipSignatureLastParam(wire); got != "r wire.Reader" {
		t.Fatalf("SkipSignatureLastParam = %q", got)
	}
	if got := f.MarshalLastParam(true, GeneratorConfig{}); got != "bs" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.MarshalLastParam(false, GeneratorConfig{}); got != "bs[n:]" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.MarshalLastParam(true, wire); got != "w" {
		t.Fatalf("MarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(true, GeneratorConfig{}); got != "bs" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(false, GeneratorConfig{}); got != "bs[n:]" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.UnmarshalLastParam(false, wire); got != "r" {
		t.Fatalf("UnmarshalLastParam = %q", got)
	}
	if got := f.SkipLastParam(GeneratorConfig{}); got != "bs[n:]" {
		t.Fatalf("SkipLastParam = %q", got)
	}
	if got := f.SkipLastParam(wire); got != "r" {
		t.Fatalf("SkipLastParam = %q", got)
	}
	if got := f.ModImportName(wire); got != "wire" {
		t.Fatalf("ModImportName = %q", got)
	}
	if got := f.ModImportName(GeneratorConfig{}); got != "binco" {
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
		g, err := NewGenerator(&GeneratorConfig{PkgPath: PkgPath(pkgPath)})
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

	same := newGen(t, "github.com/malivvan/binco/gen/testdata")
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
	f := newTestSerializerFns(t, GeneratorConfig{})
	calls := []struct {
		name string
		call func() (string, error)
	}{
		{"Var", func() (string, error) { return f.SerializerVar(badName, false) }},
		{"SchemaVar", func() (string, error) { return f.SchemaVar(badName) }},
		{"Type", func() (string, error) { return f.SerializerType(badName, false) }},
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

// TestConfigRenderersReportConversionErrors checks the option-list renderers.
func TestConfigRenderersReportConversionErrors(t *testing.T) {
	f := newTestSerializerFns(t, GeneratorConfig{})
	calls := []struct {
		name string
		call func() (string, error)
	}{
		{"MapOpts key", func() (string, error) {
			return f.MapOpts(AnonType{KeyType: badName}, GeneratorConfig{})
		}},
		{"MapOpts elem", func() (string, error) {
			return f.MapOpts(AnonType{KeyType: "int", ElemType: badName}, GeneratorConfig{})
		}},
		{"SliceOpts", func() (string, error) {
			return f.SliceOpts(AnonType{ElemType: badName}, GeneratorConfig{})
		}},
		{"ArrayOpts", func() (string, error) {
			return f.ArrayOpts(AnonType{ElemType: badName}, GeneratorConfig{})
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
	f := newTestSerializerFns(t, GeneratorConfig{})
	for _, tc := range []struct {
		name string
		tops TypeConfig
		want string
	}{
		{"int64", TypeConfig{}, "pkgbyte.Varint.Int64"},
		{"int64", TypeConfig{NumEncoding: NumEncodingVarintPositive}, "pkgbyte.Varint.PositiveInt64"},
		{"uint32", TypeConfig{}, "pkgbyte.Varint.Uint32"},
		{"string", TypeConfig{}, "pkgbyte.Values.String"},
		{"[]byte", TypeConfig{}, "pkgbyte.Values.ByteSlice"},
		{"time.Time", TypeConfig{}, "pkgbyte.Scalar.TimeUnixUTC"},
	} {
		got, err := f.SerializerOf(FullName(tc.name), tc.tops, GeneratorConfig{})
		if err != nil || got != tc.want {
			t.Fatalf("Of(%q) = (%q, %v), want %q", tc.name, got, err, tc.want)
		}
	}
}

// TestNewSerializerFnsErrors checks the two conversions that prepare the
// per-type serializer names.
func TestNewSerializerFnsErrors(t *testing.T) {
	// A type that has no name at all.
	def := NewGeneratorConfig()
	_, err := NewSerializerFns(NewTypeNameConverter(&def), nil, nil, TemplateFns{},
		&GeneratorConfig{SerializerNames: map[reflect.Type]string{
			reflect.TypeFor[struct{ X int }](): "X",
		}})
	if err == nil {
		t.Fatal("NewSerializerFns accepted an unnamed type")
	}

	// A conversion that fails: two packages mapped to one alias cannot both be
	// imported, so whichever is converted second is reported.
	opts := conflictingAliasConfig(t)
	opts.SerializerNames = map[reflect.Type]string{
		reflect.TypeFor[testdata.SameName](): "SameName",
		reflect.TypeFor[other.SameName]():    "SameName2",
	}
	_, err = NewSerializerFns(NewTypeNameConverter(&opts), nil, nil, TemplateFns{}, &opts)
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
		{"pkgbyte.Values.String", false},
	} {
		if got := isStdlibType(FullName(tc.name)); got != tc.want {
			t.Fatalf("isStdlibType(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestValidateBranches(t *testing.T) {
	f := newTestSerializerFns(t, GeneratorConfig{})
	cases := []struct {
		name string
		want error
	}{
		{"int", nil},
		{"time.Duration", nil},
		{"pkg.Foo", nil},
		{"target.Foo", ErrNoSerializer},
		{"time.Location", ErrNoSerializer},
		{"[]target.Foo", ErrNoSerializer},
		{"map[string]target.Foo", ErrNoSerializer},
	}
	for _, tc := range cases {
		err := f.Validate(FullName(tc.name), TypeConfig{})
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
	f := newTestSerializerFns(t, GeneratorConfig{})
	if _, err := f.SerializerOf("struct{}", TypeConfig{}, f.gopts); err == nil {
		t.Fatal("Of accepted an unsupported type")
	}
}
