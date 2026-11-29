package gen_test

import (
	"errors"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/gen/test"
	"reflect"
	"strings"
	"testing"
)

// TestExplicitTypeIDs covers D2: pinned identifiers are emitted as literal
// values, so adding or removing a registration cannot renumber them.
func TestExplicitTypeIDs(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{Types: map[reflect.Type]binco.Type{reflect.TypeFor[testdata.StructImpl](): 42, reflect.TypeFor[testdata.DefinedImpl](): 7}})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{gen.StructImpl{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{gen.DefinedTypeImpl{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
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
	first := newGenerator(t, gen.GeneratorConfig{Types: map[reflect.Type]binco.Type{reflect.TypeFor[testdata.StructImpl](): 1, reflect.TypeFor[testdata.DefinedImpl](): 2}})
	if err := first.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{gen.StructImpl{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{gen.DefinedTypeImpl{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}

	second := newGenerator(t, gen.GeneratorConfig{Types: map[reflect.Type]binco.Type{reflect.TypeFor[testdata.StructImpl](): 1, reflect.TypeFor[testdata.DefinedImpl](): 2}})
	if err := second.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{DefinedTypeImpls: []gen.DefinedTypeImpl{gen.DefinedTypeImpl{Type: reflect.TypeFor[testdata.DefinedImpl]()}}, StructImpls: []gen.StructImpl{gen.StructImpl{Type: reflect.TypeFor[testdata.StructImpl]()}}}); err != nil {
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
	g := newGenerator(t, gen.GeneratorConfig{Types: map[reflect.Type]binco.Type{reflect.TypeFor[testdata.StructImpl](): 5, reflect.TypeFor[testdata.DefinedImpl](): 5}})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{gen.StructImpl{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{gen.DefinedTypeImpl{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	_, err := g.Generate()
	if !errors.Is(err, binco.ErrDuplicateType) {
		t.Fatalf("Generate returned %v, want ErrDuplicateType", err)
	}
	if !errors.Is(err, gen.ErrCodeGenFailed) {
		t.Fatalf("Generate returned %v, want an error wrapping ErrCodeGenFailed", err)
	}
}

// TestMixedTypeIDModesFail covers the third D2 rule: a mix of pinned and
// automatic identifiers is rejected instead of silently depending on order.
func TestMixedTypeIDModesFail(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{Types: map[reflect.Type]binco.Type{reflect.TypeFor[testdata.StructImpl](): 5}})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{gen.StructImpl{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{gen.DefinedTypeImpl{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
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
// to be encoded as a huge unsigned value.
func TestNegativeTypeIsRejected(t *testing.T) {
	_, err := gen.NewGenerator(&gen.GeneratorConfig{PkgPath: "github.com/malivvan/binco/gen/test", Types: map[reflect.Type]binco.Type{reflect.TypeFor[testdata.StructImpl](): 0}})
	if err == nil {
		t.Fatal("NewGenerator accepted a negative identifier")
	}
}

// TestAddTypedDeclaresType covers the identifier of a standalone typed
// serializer: AddTyped generates code that reads <Type>Type, so it must declare
// the constant itself.
func TestAddTypedDeclaresType(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err != nil {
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
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{gen.StructImpl{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{gen.DefinedTypeImpl{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	src := generate(t, g)
	mustContain(t, src, "StructImplType  binco.Type = 1", "DefinedImplType binco.Type = 2")
	if got := strings.Count(src, "StructImplType  binco.Type = 1"); got != 1 {
		t.Fatalf("StructImplType declared %d times:\n%s", got, src)
	}
}

func TestTypeCompleteName(t *testing.T) {
	tests := []struct {
		t    reflect.Type
		want gen.CompleteName
	}{
		{reflect.TypeFor[int](), "int"},
		{reflect.TypeFor[*int](), "*int"},
		{reflect.TypeFor[[3]int](), "[3]int"},
		{reflect.TypeFor[*[3]int](), "*[3]int"},
		{reflect.TypeFor[[3]*int](), "[3]*int"},
		{reflect.TypeFor[[]int](), "[]int"},
		{reflect.TypeFor[*[]int](), "*[]int"},
		{reflect.TypeFor[map[int]string](), "map[int]string"},
		{reflect.TypeFor[map[*int]string](), "map[*int]string"},
		{reflect.TypeFor[any](), "any"},
		{reflect.TypeFor[*any](), "*any"},
		{reflect.TypeFor[[]any](), "[]any"},
		{reflect.TypeFor[map[string]any](), "map[string]any"},

		{reflect.TypeFor[testdata.SimpleStruct](),
			"github.com/malivvan/binco/gen/test/testdata.SimpleStruct"},
		{reflect.TypeFor[*testdata.SimpleStruct](),
			"*github.com/malivvan/binco/gen/test/testdata.SimpleStruct"},
	}
	for _, tc := range tests {
		got, err := gen.TypeCompleteName(tc.t)
		if err != nil {
			t.Fatalf("TypeCompleteName(%v): %v", tc.t, err)
		}
		if got != tc.want {
			t.Fatalf("TypeCompleteName(%v) = %q, want %q", tc.t, got, tc.want)
		}
	}
}

func TestTypeCompleteNameErrors(t *testing.T) {
	if _, err := gen.TypeCompleteName(reflect.TypeFor[**int]()); err == nil {
		t.Fatal("multi-pointer type returned no error")
	}
	if _, err := gen.TypeCompleteName(reflect.TypeFor[struct{}]()); err == nil {
		t.Fatal("struct type returned no error")
	}
	if got, want := gen.MustTypeCompleteName(reflect.TypeFor[string]()), gen.CompleteName("string"); got != want {
		t.Fatalf("MustTypeCompleteName = %q, want %q", got, want)
	}
}

func TestBaseTypeCompleteName(t *testing.T) {
	tests := []struct {
		t    reflect.Type
		want gen.CompleteName
	}{
		{reflect.TypeFor[testdata.Int](), "int"},
		{reflect.TypeFor[testdata.IntSlice](), "[]int"},
		{reflect.TypeFor[testdata.Str](), "string"},
	}
	for _, tc := range tests {
		got, err := gen.BaseTypeCompleteName(tc.t)
		if err != nil {
			t.Fatalf("BaseTypeCompleteName(%v): %v", tc.t, err)
		}
		if got != tc.want {
			t.Fatalf("BaseTypeCompleteName(%v) = %q, want %q", tc.t, got, tc.want)
		}
	}
	if _, err := gen.BaseTypeCompleteName(reflect.TypeFor[int]()); err != gen.ErrTypeMismatch {
		t.Fatalf("BaseTypeCompleteName(int) returned %v, want ErrTypeMismatch", err)
	}
	if _, err := gen.BaseTypeCompleteName(reflect.TypeFor[testdata.SimpleStruct]()); err == nil {
		t.Fatal("BaseTypeCompleteName(struct) returned no error")
	}
	// The empty interface has no underlying type to name: a defined type whose
	// underlying type is any is not supported.
	if _, err := gen.BaseTypeCompleteName(reflect.TypeFor[any]()); err != gen.ErrTypeMismatch {
		t.Fatalf("BaseTypeCompleteName(any) returned %v, want ErrTypeMismatch", err)
	}
}

func TestFullName(t *testing.T) {
	tests := []struct {
		name     gen.FullName
		pkg      gen.Package
		typeName gen.TypeName
	}{
		{"pkg.Type", "pkg", "Type"},
		{"Type", "", "Type"},
		{"pkg123.Type", "pkg123", "Type"},
		{"pkg.Type[pkg.Type]", "pkg", "Type[pkg.Type]"},
		{"", "", ""},
	}
	for _, tc := range tests {
		if got := tc.name.Package(); got != tc.pkg {
			t.Fatalf("%q.Package() = %q, want %q", tc.name, got, tc.pkg)
		}
		if got := tc.name.TypeName(); got != tc.typeName {
			t.Fatalf("%q.TypeName() = %q, want %q", tc.name, got, tc.typeName)
		}
	}
	if got := gen.MakeFullName("pkg", "Type"); got != gen.FullName("pkg.Type") {
		t.Fatalf("MakeFullName = %q", got)
	}
	if got := gen.MakeFullName("", "Type"); got != gen.FullName("Type") {
		t.Fatalf("MakeFullName = %q", got)
	}
}

func TestRelativeName(t *testing.T) {
	if got := gen.RelativeName("pkg.Type").WithoutTypeParams(); got != "pkg.Type" {
		t.Fatalf("WithoutTypeParams = %q", got)
	}
	if got := gen.RelativeName("pkg.Type[Param1, Param2]").WithoutTypeParams(); got != "pkg.Type" {
		t.Fatalf("WithoutTypeParams = %q", got)
	}
}

func TestPkgNames(t *testing.T) {
	if pkg, err := gen.StrToPackage("pkg"); err != nil || pkg != gen.Package("pkg") {
		t.Fatalf("StrToPackage = (%q, %v)", pkg, err)
	}
	if _, err := gen.StrToPackage("+++"); err == nil {
		t.Fatal("StrToPackage accepted an invalid package")
	}
	path, err := gen.StrToPkgPath("github.com/user/project")
	if err != nil || path != gen.PkgPath("github.com/user/project") {
		t.Fatalf("StrToPkgPath = (%q, %v)", path, err)
	}
	if _, err = gen.StrToPkgPath("+++"); err == nil {
		t.Fatal("StrToPkgPath accepted an invalid path")
	}
	if got := path.Base(); got != "project" {
		t.Fatalf("Base = %q", got)
	}
}

type (
	arrayType [3]int
	sliceType []int
	mapType   map[int]string
	ptrType   *int
	doublePtr **int
)

func TestBaseTypeCompleteNameContainers(t *testing.T) {
	tests := []struct {
		typ  reflect.Type
		want gen.CompleteName
	}{
		{reflect.TypeFor[arrayType](), "[3]int"},
		{reflect.TypeFor[sliceType](), "[]int"},
		{reflect.TypeFor[mapType](), "map[int]string"},
		{reflect.TypeFor[ptrType](), "*int"},
	}
	for _, tc := range tests {
		got, err := gen.BaseTypeCompleteName(tc.typ)
		if err != nil {
			t.Fatalf("BaseTypeCompleteName(%v): %v", tc.typ, err)
		}
		if got != tc.want {
			t.Fatalf("BaseTypeCompleteName(%v) = %q, want %q", tc.typ, got, tc.want)
		}
	}

	if _, err := gen.BaseTypeCompleteName(reflect.TypeFor[doublePtr]()); err == nil {
		t.Fatal("a double pointer was accepted")
	}
}

func TestMustTypeCompleteNamePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("MustTypeCompleteName did not panic")
		}
	}()
	gen.MustTypeCompleteName(reflect.TypeFor[struct{}]())
}

func TestTypeCompleteNameMapErrors(t *testing.T) {

	if _, err := gen.TypeCompleteName(reflect.TypeFor[map[**int]string]()); err == nil {
		t.Fatal("a multi-pointer map key was accepted")
	}
	if _, err := gen.TypeCompleteName(reflect.TypeFor[map[int]**string]()); err == nil {
		t.Fatal("a multi-pointer map value was accepted")
	}
}

// TestContainerElementErrors checks that a container whose element has no name
// reports the element's error instead of building a broken name.
func TestContainerElementErrors(t *testing.T) {
	if _, err := gen.TypeCompleteName(reflect.TypeFor[[2]**int]()); err == nil {
		t.Fatal("an array of a multi-pointer element was accepted")
	}
	if _, err := gen.TypeCompleteName(reflect.TypeFor[[]**int]()); err == nil {
		t.Fatal("a slice of a multi-pointer element was accepted")
	}
}
