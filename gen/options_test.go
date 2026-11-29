package gen_test

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/gen"
	"log"
	"reflect"
	"strings"
	"testing"
)

func TestNewGeneratorOptions(t *testing.T) {
	o := gen.NewGeneratorOptions()
	if o.SerializerNames == nil || o.ImportAliases() == nil {
		t.Fatal("New did not initialize the internal maps")
	}
}

func TestGeneratorOptions(t *testing.T) {
	o := gen.NewGeneratorOptions()
	if err := gen.WithPath("github.com/user/project")(&o); err != nil {
		t.Fatalf("WithPath: %v", err)
	}
	if o.PkgPath != "github.com/user/project" || o.Package != "project" {
		t.Fatalf("unexpected options %+v", o)
	}
	if err := gen.WithPackage("custom")(&o); err != nil {
		t.Fatalf("WithPackage: %v", err)
	}
	if o.Package != "custom" {
		t.Fatalf("Package = %q", o.Package)
	}
	if err := gen.WithPath("not a path")(&o); err == nil {
		t.Fatal("WithPath accepted an invalid path")
	}
	if err := gen.WithPackage("not a package")(&o); err == nil {
		t.Fatal("WithPackage accepted an invalid name")
	}

	o = gen.NewGeneratorOptions()
	if err := gen.WithImport("fmt")(&o); err != nil {
		t.Fatalf("WithImport: %v", err)
	}
	if len(o.Imports) != 1 || o.Imports[0] != `"fmt"` {
		t.Fatalf("Imports = %v", o.Imports)
	}
	if err := gen.WithImport("a b")(&o); err == nil {
		t.Fatal("WithImport accepted an invalid path")
	}
	if err := gen.WithImportAlias("io", "i")(&o); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	if o.Imports[1] != `i "io"` {
		t.Fatalf("Imports = %v", o.Imports)
	}
	if got := o.ImportAliases()["io"]; got != "i" {
		t.Fatalf("ImportAliases[io] = %q", got)
	}
	if err := gen.WithImportAlias("io", "not an alias")(&o); err == nil {
		t.Fatal("WithImportAlias accepted an invalid alias")
	}

	intType := reflect.TypeFor[int]()
	if err := gen.WithSerializer(intType, "IntSerializer")(&o); err != nil {
		t.Fatalf("WithSerializer: %v", err)
	}
	if o.SerializerNames[intType] != "IntSerializer" {
		t.Fatalf("SerializerNames = %v", o.SerializerNames)
	}

	if err := gen.WithUnsafe()(&o); err != nil || o.Mode != gen.ModeUnsafe {
		t.Fatalf("WithUnsafe = (%v, %v)", o.Mode, err)
	}
	if err := gen.WithNotUnsafe()(&o); err != nil || o.Mode != gen.ModeNotUnsafe {
		t.Fatalf("WithNotUnsafe = (%v, %v)", o.Mode, err)
	}
	if err := gen.WithWire()(&o); err != nil || !o.Wire {
		t.Fatalf("WithWire = (%v, %v)", o.Wire, err)
	}
}

func TestGeneratorOptionsValidate(t *testing.T) {
	o := gen.NewGeneratorOptions()
	if err := o.Validate(); err != gen.ErrEmptyPkgPath {
		t.Fatalf("Validate = %v, want ErrEmptyPkgPath", err)
	}
	o.PkgPath = "path"
	if err := o.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestApplyGeneratorOptions(t *testing.T) {
	o := gen.NewGeneratorOptions()
	ops := []gen.GeneratorOption{
		gen.WithPath("github.com/user/project"),
		gen.WithWire(),
		nil,
	}
	if err := gen.ApplyGeneratorOptions(ops, &o); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if o.PkgPath != "github.com/user/project" || !o.Wire {
		t.Fatalf("unexpected options %+v", o)
	}

	if got := o.ImportAliases()[gen.ImportPath(o.PkgPath)]; got != gen.Alias(o.Package) {
		t.Fatalf("alias = %q", got)
	}

	o = gen.NewGeneratorOptions()
	ops = []gen.GeneratorOption{
		gen.WithPath("github.com/user/project"),
		gen.WithImportAlias("fmt", "project"),
	}
	if err := gen.ApplyGeneratorOptions(ops, &o); err == nil {
		t.Fatal("Apply accepted a duplicate alias")
	}

	o = gen.NewGeneratorOptions()
	if err := gen.ApplyGeneratorOptions([]gen.GeneratorOption{
		gen.WithPath("github.com/user/project"),
		gen.WithImport("a b"),
	}, &o); err == nil {
		t.Fatal("Apply ignored an invalid import path")
	}
}

func TestErrors(t *testing.T) {
	if got, want := gen.NewInvalidImportPathError("x").Error(),
		"invalid 'x' import path"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := gen.NewInvalidAliasError("x").Error(),
		"invalid 'x' package alias"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := gen.NewDuplicateImportAlias("x").Error(),
		"duplicate 'x' package alias in the generator options"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if got, want := gen.NewDuplicateImportPath("x").Error(),
		"duplicate 'x' import path in the generator options"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}

// TestWithTypeRejectsAny checks that the empty interface cannot be pinned: the
// union has no identifier of its own, only its implementations do.
func TestWithTypeRejectsAny(t *testing.T) {
	o := gen.NewGeneratorOptions()
	err := gen.WithType(reflect.TypeFor[any](), 1)(&o)
	if err == nil {
		t.Fatal("WithType accepted the empty interface")
	}
	if !strings.Contains(err.Error(), "implementations") {
		t.Fatalf("error %q does not name the fix", err)
	}
}

// TestWithImportAliasErrors checks the two ways an alias can be rejected.
func TestWithImportAliasErrors(t *testing.T) {
	o := gen.NewGeneratorOptions()
	if err := gen.WithImportAlias("not a path", "x")(&o); err == nil {
		t.Fatal("WithImportAlias accepted an invalid import path")
	}
	if err := gen.WithImportAlias("fmt", "not an alias")(&o); err == nil {
		t.Fatal("WithImportAlias accepted an invalid alias")
	}
}

// TestWithImportAlias checks that a valid path and alias are recorded in both
// the import block and the alias map.
func TestWithImportAlias(t *testing.T) {
	o := gen.NewGeneratorOptions()
	if err := gen.WithImportAlias("example.com/other", "oth")(&o); err != nil {
		t.Fatalf("WithImportAlias: %v", err)
	}
	if len(o.Imports) != 1 || o.Imports[0] != `oth "example.com/other"` {
		t.Fatalf("Imports = %v", o.Imports)
	}
	if got := o.ImportAliases()["example.com/other"]; got != "oth" {
		t.Fatalf("ImportAliases = %q, want %q", got, "oth")
	}
}

// TestWithLogger checks the default logger and an explicit one.
func TestWithLogger(t *testing.T) {
	o := gen.NewGeneratorOptions()
	o.Logger = nil
	if err := gen.WithLogger(nil)(&o); err != nil {
		t.Fatalf("WithLogger(nil): %v", err)
	}
	if o.Logger == nil {
		t.Fatal("WithLogger(nil) left no logger")
	}

	var buf bytes.Buffer
	logger := log.New(&buf, "prefix: ", 0)
	if err := gen.WithLogger(logger)(&o); err != nil {
		t.Fatalf("WithLogger: %v", err)
	}
	if o.Logger != logger {
		t.Fatal("WithLogger did not store the logger")
	}
}

// TestWithType checks the positive-identifier rule and the stored value.
func TestWithType(t *testing.T) {
	tp := reflect.TypeFor[int]()
	o := gen.NewGeneratorOptions()
	if err := gen.WithType(tp, 0)(&o); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("WithType(0) = %v, want ErrOverflow", err)
	}
	if err := gen.WithType(tp, 0)(&o); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("WithType(0) = %v, want ErrOverflow", err)
	}
	if err := gen.WithType(tp, 7)(&o); err != nil {
		t.Fatalf("WithType(7): %v", err)
	}
	if got := o.Types[tp]; got != 7 {
		t.Fatalf("Types[int] = %d, want 7", got)
	}
}

// TestApplyInitializesDefaults checks that Apply fills in the maps and the
// logger, and that a failing option stops the run.
func TestApplyInitializesDefaults(t *testing.T) {
	o := gen.NewGeneratorOptions()
	o.Types = nil
	o.Logger = nil
	if err := gen.WithPath("example.com/x")(&o); err != nil {
		t.Fatalf("WithPath: %v", err)
	}
	if err := gen.ApplyGeneratorOptions(nil, &o); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if o.Types == nil || o.Logger == nil {
		t.Fatalf("Apply left the defaults nil: %+v", o)
	}

	o = gen.NewGeneratorOptions()
	if err := gen.ApplyGeneratorOptions([]gen.GeneratorOption{gen.WithType(reflect.TypeFor[int](), 0)}, &o); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Apply with a failing option = %v, want ErrOverflow", err)
	}
}

// TestApplyRejectsDuplicateAliases checks the validation step.
func TestApplyRejectsDuplicateAliases(t *testing.T) {
	o := gen.NewGeneratorOptions()
	err := gen.ApplyGeneratorOptions([]gen.GeneratorOption{
		gen.WithPath("example.com/x"),
		gen.WithImportAlias("fmt", "a"),
		gen.WithImportAlias("io", "a"),
	}, &o)
	if err == nil {
		t.Fatal("Apply accepted two paths with the same alias")
	}
}

func TestFieldOptionsIgnore(t *testing.T) {
	o := gen.FieldOptions{}
	gen.ApplyFieldOptions(&o, gen.WithFieldIgnore(), nil)
	if !o.Ignore {
		t.Fatal("WithIgnore was not applied")
	}
	if o.Type != (gen.TypeOptions{}) {
		t.Fatalf("WithIgnore changed the type options: %+v", o.Type)
	}
}

func TestWithFieldType(t *testing.T) {
	o := gen.FieldOptions{}
	gen.ApplyFieldOptions(&o,
		gen.WithFieldType(
			gen.WithNumEncoding(gen.NumEncodingRaw),
			gen.WithLenValidator("ValidateLength"),
			gen.WithElemValidator("ValidateElem"),
		),
		nil,
	)
	if o.Type.NumEncoding != gen.NumEncodingRaw {
		t.Fatalf("NumEncoding = %v", o.Type.NumEncoding)
	}
	if o.Type.LenValidator != "ValidateLength" || o.Type.ElemValidator != "ValidateElem" {
		t.Fatalf("unexpected type options %+v", o.Type)
	}

	if o.Ignore {
		t.Fatal("WithType set Ignore")
	}
}

func TestApplyFieldOptionsEmpty(t *testing.T) {
	o := gen.FieldOptions{}
	gen.ApplyFieldOptions(&o)
	if o.Ignore || o.Type != (gen.TypeOptions{}) {
		t.Fatalf("empty Apply changed the options: %+v", o)
	}
}

func TestInterfaceOptions(t *testing.T) {
	a, b := reflect.TypeFor[int](), reflect.TypeFor[string]()
	o := gen.InterfaceOptions{}
	gen.ApplyInterfaceOptions(&o,
		gen.WithInterfaceImpl(a),
		gen.WithInterfaceImpls(b),
		gen.WithMarshaller(),
		nil,
	)
	if len(o.Impls) != 2 || o.Impls[0] != a || o.Impls[1] != b {
		t.Fatalf("Impls = %v", o.Impls)
	}
	if !o.Marshaller {
		t.Fatal("WithMarshaller was not applied")
	}
}

func TestRegisterOptions(t *testing.T) {
	structImpl := reflect.TypeFor[struct{ A int }]()
	definedImpl := reflect.TypeFor[int]()
	o := gen.NewInterfaceRegisterOptions()
	gen.ApplyInterfaceRegisterOptions(&o,
		gen.WithStructImpl(structImpl, gen.WithStructValidator("Validate")),
		gen.WithDefinedTypeImpl(definedImpl, gen.WithNumEncoding(gen.NumEncodingRaw)),
		gen.WithRegisterMarshaller(),
		nil,
	)
	if len(o.StructImpls) != 1 || o.StructImpls[0].Type != structImpl {
		t.Fatalf("StructImpls = %v", o.StructImpls)
	}
	if len(o.StructImpls[0].Opts) != 1 {
		t.Fatalf("struct impl options = %v", o.StructImpls[0].Opts)
	}
	if len(o.DefinedTypeImpls) != 1 || o.DefinedTypeImpls[0].Type != definedImpl {
		t.Fatalf("DefinedTypeImpls = %v", o.DefinedTypeImpls)
	}
	if len(o.DefinedTypeImpls[0].Opts) != 1 {
		t.Fatalf("defined type impl options = %v", o.DefinedTypeImpls[0].Opts)
	}
	if !o.Marshaller {
		t.Fatal("WithRegisterMarshaller was not applied")
	}
}

func TestStructOptions(t *testing.T) {
	o := gen.StructOptions{}
	gen.ApplyStructOptions([]gen.StructOption{
		gen.WithStructValidator("Validate"),
		gen.WithField(),
		gen.WithField(gen.WithFieldIgnore()),
		gen.WithUnderlyingTime(
			gen.WithUnderlyingTimeUnit(gen.TimeUnitMilli)),
		nil,
	}, &o)
	if o.Validator != "Validate" {
		t.Fatalf("Validator = %q", o.Validator)
	}
	if len(o.Fields) != 2 {
		t.Fatalf("Fields = %d, want 2", len(o.Fields))
	}
	if o.Fields[0].Ignore || !o.Fields[1].Ignore {
		t.Fatalf("unexpected fields %+v", o.Fields)
	}
	if len(o.UnderlyingTime) != 1 {
		t.Fatalf("UnderlyingTime = %d", len(o.UnderlyingTime))
	}
	uops := gen.UnderlyingTimeOptions{}
	gen.ApplyUnderlyingTimeOptions(o.UnderlyingTime, &uops)
	if uops.TimeUnit != gen.TimeUnitMilli {
		t.Fatalf("TimeUnit = %v", uops.TimeUnit)
	}

	timeOnly := gen.StructOptions{}
	gen.ApplyStructOptions([]gen.StructOption{gen.WithUnderlyingTime()}, &timeOnly)
	if timeOnly.UnderlyingTime == nil {
		t.Fatal("WithUnderlyingTime() did not enable the underlying time mode")
	}
	if len(timeOnly.UnderlyingTime) != 0 {
		t.Fatalf("UnderlyingTime = %d, want 0", len(timeOnly.UnderlyingTime))
	}
}

func TestNumEncoding(t *testing.T) {
	tests := []struct {
		enc  gen.NumEncoding
		pkg  string
		lenS string
	}{
		{gen.NumEncodingUndefined, "varint", "varint.PositiveInt"},
		{gen.NumEncodingVarint, "varint", "varint.Int"},
		{gen.NumEncodingVarintPositive, "varint", "varint.PositiveInt"},
		{gen.NumEncodingRaw, "scalar", "scalar.Int"},
	}
	for _, tc := range tests {
		if got := tc.enc.Package(); got != tc.pkg {
			t.Fatalf("%v.Package() = %q, want %q", tc.enc, got, tc.pkg)
		}
		if got := tc.enc.LenSerializer(); got != tc.lenS {
			t.Fatalf("%v.LenSerializer() = %q, want %q", tc.enc, got, tc.lenS)
		}
	}
	checkPanics(t, func() { gen.NumEncoding(99).Package() })
	checkPanics(t, func() { gen.NumEncoding(99).LenSerializer() })
}

func TestTimeUnit(t *testing.T) {
	tests := []struct {
		unit       gen.TimeUnit
		serializer string
	}{
		{gen.TimeUnitSec, "TimeUnix"},
		{gen.TimeUnitMilli, "TimeUnixMilli"},
		{gen.TimeUnitMicro, "TimeUnixMicro"},
		{gen.TimeUnitNano, "TimeUnixNano"},
		{gen.TimeUnitSecUTC, "TimeUnixUTC"},
		{gen.TimeUnitMilliUTC, "TimeUnixMilliUTC"},
		{gen.TimeUnitMicroUTC, "TimeUnixMicroUTC"},
		{gen.TimeUnitNanoUTC, "TimeUnixNanoUTC"},
	}
	for _, tc := range tests {
		if got := tc.unit.Serializer(); got != tc.serializer {
			t.Fatalf("%v.Serializer() = %q, want %q", tc.unit, got, tc.serializer)
		}
	}
	checkPanics(t, func() { gen.TimeUnit(99).Serializer() })
}

func TestTypeOptions(t *testing.T) {
	o := gen.TypeOptions{}
	gen.ApplyTypeOptions(&o,
		gen.WithNumEncoding(gen.NumEncodingRaw),
		gen.WithTimeUnit(gen.TimeUnitNano),
		gen.WithTypeValidator("Validate"),
		gen.WithLenEncoding(gen.NumEncodingVarint),
		gen.WithLenValidator("ValidateLen"),
		gen.WithElemValidator("ValidateElem"),
		gen.WithKeyValidator("ValidateKey"),
		nil,
	)
	if o.NumEncoding != gen.NumEncodingRaw || o.TimeUnit != gen.TimeUnitNano ||
		o.Validator != "Validate" || o.LenEnc != gen.NumEncodingVarint ||
		o.LenValidator != "ValidateLen" || o.ElemValidator != "ValidateElem" ||
		o.KeyValidator != "ValidateKey" {
		t.Fatalf("unexpected options %+v", o)
	}
}

func checkPanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("no panic")
		}
	}()
	fn()
}

func TestVersionOptions(t *testing.T) {
	v1 := reflect.TypeFor[int]()
	v2 := reflect.TypeFor[string]()
	o := gen.VersionOptions{}
	if err := gen.ApplyVersionOptions(&o,
		gen.WithVersion(v1, "Migrate"),
		gen.WithCurrentVersion(v2),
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
	o := gen.VersionOptions{}
	if err := gen.ApplyVersionOptions(&o,
		gen.WithCurrentVersion(reflect.TypeFor[int]()),
		gen.WithCurrentVersion(reflect.TypeFor[string]()),
	); err == nil {
		t.Fatal("Apply accepted two current versions")
	}

	o = gen.VersionOptions{}
	if err := gen.ApplyVersionOptions(&o,
		gen.WithVersion(reflect.TypeFor[int](), "Migrate"),
		gen.WithCurrentVersion(reflect.TypeFor[string]()),
	); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	// A versioned type without a current version cannot be generated: the
	// writer needs one version to write.
	if err := gen.ApplyVersionOptions(&gen.VersionOptions{}); err == nil {
		t.Fatal("Apply accepted no versions")
	}
	if err := gen.ApplyVersionOptions(&gen.VersionOptions{},
		gen.WithVersion(reflect.TypeFor[int](), "Migrate")); err == nil {
		t.Fatal("Apply accepted only older versions")
	}
}
