package gen_test

import (
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/internal/test"
	"reflect"
	"testing"
)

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
			"github.com/malivvan/binco/internal/test/testdata.SimpleStruct"},
		{reflect.TypeFor[*testdata.SimpleStruct](),
			"*github.com/malivvan/binco/internal/test/testdata.SimpleStruct"},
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
	if got := gen.RelativeName("pkg.Type").WithoutSquares(); got != "pkg.Type" {
		t.Fatalf("WithoutSquares = %q", got)
	}
	if got := gen.RelativeName("pkg.Type[Param1, Param2]").WithoutSquares(); got != "pkg.Type" {
		t.Fatalf("WithoutSquares = %q", got)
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
