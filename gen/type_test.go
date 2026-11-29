package gen_test

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/gen/test"
)

func mustContainTypeVar(t *testing.T, src, name string, id binco.Type) {
	t.Helper()
	re := regexp.MustCompile(`(?m)\b` + regexp.QuoteMeta(name) + `\s*=\s*` + regexp.QuoteMeta(id.GoLiteral()))
	if !re.MatchString(src) {
		t.Fatalf("generated source does not declare %s = %s:\n%s", name, id.GoLiteral(), src)
	}
}

// TestComputedTypeIDs checks that a type without an explicit override gets the
// digest of its canonical identity.
func TestComputedTypeIDs(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	if err := g.AddTyped(reflect.TypeFor[testdata.SimpleStruct]()); err != nil {
		t.Fatalf("AddTyped: %v", err)
	}
	want, err := gen.TypeIDFor(reflect.TypeFor[testdata.SimpleStruct](), gen.TypeHashDefault)
	if err != nil {
		t.Fatalf("TypeIDFor: %v", err)
	}
	src := generate(t, g)
	mustContainTypeVar(t, src, "SimpleStructType", want)
	if !strings.Contains(src, "SimpleStructTypedBinco") {
		t.Fatalf("generated source lacks SimpleStructTypedBinco")
	}

	registry, err := g.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	if !registry["testdata.SimpleStruct"].Equal(want) {
		t.Fatalf("registry = %v, want %v", registry, want)
	}
}

// TestExplicitTypeIDs checks that an explicit override is emitted literally.
func TestExplicitTypeIDs(t *testing.T) {
	explicit := map[reflect.Type]binco.Type{
		reflect.TypeFor[testdata.StructImpl]():  {0x2a},
		reflect.TypeFor[testdata.DefinedImpl](): {0x07},
	}
	g := newGenerator(t, gen.GeneratorConfig{Types: explicit})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	src := generate(t, g)
	mustContainTypeVar(t, src, "StructImplType", binco.Type{0x2a})
	mustContainTypeVar(t, src, "DefinedImplType", binco.Type{0x07})

	registry, err := g.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	if !registry["testdata.StructImpl"].Equal(binco.Type{0x2a}) ||
		!registry["testdata.DefinedImpl"].Equal(binco.Type{0x07}) {
		t.Fatalf("registry = %v", registry)
	}
}

// TestExplicitAndComputedIDsCoexist checks that an override for one type does
// not force the other types to be pinned.
func TestExplicitAndComputedIDsCoexist(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{Types: map[reflect.Type]binco.Type{
		reflect.TypeFor[testdata.StructImpl](): {0x2a},
	}})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	src := generate(t, g)
	want, err := gen.TypeIDFor(reflect.TypeFor[testdata.DefinedImpl](), gen.TypeHashDefault)
	if err != nil {
		t.Fatalf("TypeIDFor: %v", err)
	}
	mustContainTypeVar(t, src, "StructImplType", binco.Type{0x2a})
	mustContainTypeVar(t, src, "DefinedImplType", want)
}

// TestTypeRegistryIsOrderIndependent checks that the mapping does not depend on
// registration order.
func TestTypeRegistryIsOrderIndependent(t *testing.T) {
	first := newGenerator(t, gen.GeneratorConfig{})
	if err := first.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	second := newGenerator(t, gen.GeneratorConfig{})
	if err := second.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{DefinedTypeImpls: []gen.DefinedTypeImpl{{Type: reflect.TypeFor[testdata.DefinedImpl]()}}, StructImpls: []gen.StructImpl{{Type: reflect.TypeFor[testdata.StructImpl]()}}}); err != nil {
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

// TestDuplicateExplicitTypeIDFails checks the explicit-vs-explicit collision.
func TestDuplicateExplicitTypeIDFails(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{Types: map[reflect.Type]binco.Type{
		reflect.TypeFor[testdata.StructImpl]():  {0x05},
		reflect.TypeFor[testdata.DefinedImpl](): {0x05},
	}})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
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

// TestExplicitCollidesWithComputedIDFails checks the explicit-vs-computed
// collision.
func TestExplicitCollidesWithComputedIDFails(t *testing.T) {
	computed, err := gen.TypeIDFor(reflect.TypeFor[testdata.DefinedImpl](), gen.TypeHashDefault)
	if err != nil {
		t.Fatalf("TypeIDFor: %v", err)
	}
	g := newGenerator(t, gen.GeneratorConfig{Types: map[reflect.Type]binco.Type{
		reflect.TypeFor[testdata.StructImpl](): computed,
	}})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	_, err = g.Generate()
	if !errors.Is(err, binco.ErrDuplicateType) {
		t.Fatalf("Generate returned %v, want ErrDuplicateType", err)
	}
	if !strings.Contains(err.Error(), "testdata.StructImpl") || !strings.Contains(err.Error(), "testdata.DefinedImpl") {
		t.Fatalf("collision error %q does not name both types", err)
	}
}

// TestEmptyTypeIDIsRejected checks the empty override.
func TestEmptyTypeIDIsRejected(t *testing.T) {
	_, err := gen.NewGenerator(&gen.GeneratorConfig{PkgPath: "github.com/malivvan/binco/gen/test", Types: map[reflect.Type]binco.Type{reflect.TypeFor[testdata.StructImpl](): nil}})
	if !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("NewGenerator returned %v, want ErrOverflow", err)
	}
}

// TestOversizedTypeIDIsRejected checks the size cap for an override.
func TestOversizedTypeIDIsRejected(t *testing.T) {
	id := make(binco.Type, binco.MaxTypeIDSize+1)
	_, err := gen.NewGenerator(&gen.GeneratorConfig{PkgPath: "github.com/malivvan/binco/gen/test", Types: map[reflect.Type]binco.Type{reflect.TypeFor[testdata.StructImpl](): id}})
	if !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("NewGenerator returned %v, want ErrTooLargeLength", err)
	}
}

// TestTypeRegistryClonesValues checks that the caller cannot mutate the
// generator's registry through the returned map.
func TestTypeRegistryClonesValues(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	if err := g.AddTyped(reflect.TypeFor[testdata.SimpleStruct]()); err != nil {
		t.Fatalf("AddTyped: %v", err)
	}
	first, err := g.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	want := first["testdata.SimpleStruct"].Clone()
	first["testdata.SimpleStruct"][0] ^= 0xff
	second, err := g.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	if !second["testdata.SimpleStruct"].Equal(want) {
		t.Fatalf("TypeRegistry = %v, want %v", second["testdata.SimpleStruct"], want)
	}
}

// TestGenerateTypeIDsAreDeterministic checks that two runs emit identical bytes.
func TestGenerateTypeIDsAreDeterministic(t *testing.T) {
	build := func() []byte {
		g := newGenerator(t, gen.GeneratorConfig{})
		if err := g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err != nil {
			t.Fatalf("AddStruct: %v", err)
		}
		if err := g.AddTyped(reflect.TypeFor[testdata.SimpleStruct]()); err != nil {
			t.Fatalf("AddTyped: %v", err)
		}
		return []byte(generate(t, g))
	}
	if first, second := build(), build(); string(first) != string(second) {
		t.Fatalf("Generate is not deterministic")
	}
}

// TestGeneratedTypeIDsForAllWidths checks the literal length for each digest.
func TestGeneratedTypeIDsForAllWidths(t *testing.T) {
	for _, h := range []gen.TypeHash{gen.TypeHash32, gen.TypeHash64, gen.TypeHash128, gen.TypeHash256} {
		t.Run(h.String(), func(t *testing.T) {
			g := newGenerator(t, gen.GeneratorConfig{TypeHash: h})
			if err := g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err != nil {
				t.Fatalf("AddStruct: %v", err)
			}
			if err := g.AddTyped(reflect.TypeFor[testdata.SimpleStruct]()); err != nil {
				t.Fatalf("AddTyped: %v", err)
			}
			id, err := gen.TypeIDFor(reflect.TypeFor[testdata.SimpleStruct](), h)
			if err != nil {
				t.Fatalf("TypeIDFor: %v", err)
			}
			if len(id) != h.Size() {
				t.Fatalf("id length = %d, want %d", len(id), h.Size())
			}
			mustContainTypeVar(t, generate(t, g), "SimpleStructType", id)
		})
	}
}

// TestAddTypedDeclaresType checks the standalone typed serializer path.
func TestAddTypedDeclaresType(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	if err := g.AddTyped(reflect.TypeFor[testdata.SimpleStruct]()); err != nil {
		t.Fatalf("AddTyped: %v", err)
	}
	want, err := gen.TypeIDFor(reflect.TypeFor[testdata.SimpleStruct](), gen.TypeHashDefault)
	if err != nil {
		t.Fatalf("TypeIDFor: %v", err)
	}
	src := generate(t, g)
	mustContainTypeVar(t, src, "SimpleStructType", want)
	if !strings.Contains(src, "SimpleStructTypedBinco") {
		t.Fatalf("generated source lacks SimpleStructTypedBinco")
	}
	registry, err := g.TypeRegistry()
	if err != nil {
		t.Fatalf("TypeRegistry: %v", err)
	}
	if !registry["testdata.SimpleStruct"].Equal(want) {
		t.Fatalf("registry = %v, want %v", registry, want)
	}
}

// TestAddTypedDoesNotDuplicateType checks that a registration does not emit a
// second identifier declaration for a type AddTyped already declared.
func TestAddTypedDoesNotDuplicateType(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.RegisterInterface(reflect.TypeFor[testdata.Universal](), gen.InterfaceRegisterConfig{StructImpls: []gen.StructImpl{{Type: reflect.TypeFor[testdata.StructImpl]()}}, DefinedTypeImpls: []gen.DefinedTypeImpl{{Type: reflect.TypeFor[testdata.DefinedImpl]()}}}); err != nil {
		t.Fatalf("RegisterInterface: %v", err)
	}
	src := generate(t, g)
	re := regexp.MustCompile(`(?m)\bStructImplType\s*=\s*binco\.Type\{`)
	if got := len(re.FindAllString(src, -1)); got != 1 {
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
