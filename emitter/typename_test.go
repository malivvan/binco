package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"github.com/malivvan/binco/internal/test"
	"reflect"
	"testing"
)

func TestTypeCompleteName(t *testing.T) {
	tests := []struct {
		t    reflect.Type
		want emitter.CompleteName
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
		got, err := emitter.TypeCompleteName(tc.t)
		if err != nil {
			t.Fatalf("TypeCompleteName(%v): %v", tc.t, err)
		}
		if got != tc.want {
			t.Fatalf("TypeCompleteName(%v) = %q, want %q", tc.t, got, tc.want)
		}
	}
}

func TestTypeCompleteNameErrors(t *testing.T) {
	if _, err := emitter.TypeCompleteName(reflect.TypeFor[**int]()); err == nil {
		t.Fatal("multi-pointer type returned no error")
	}
	if _, err := emitter.TypeCompleteName(reflect.TypeFor[struct{}]()); err == nil {
		t.Fatal("struct type returned no error")
	}
	if got, want := emitter.MustTypeCompleteName(reflect.TypeFor[string]()), emitter.CompleteName("string"); got != want {
		t.Fatalf("MustTypeCompleteName = %q, want %q", got, want)
	}
}

func TestBaseTypeCompleteName(t *testing.T) {
	tests := []struct {
		t    reflect.Type
		want emitter.CompleteName
	}{
		{reflect.TypeFor[testdata.Int](), "int"},
		{reflect.TypeFor[testdata.IntSlice](), "[]int"},
		{reflect.TypeFor[testdata.Str](), "string"},
	}
	for _, tc := range tests {
		got, err := emitter.BaseTypeCompleteName(tc.t)
		if err != nil {
			t.Fatalf("BaseTypeCompleteName(%v): %v", tc.t, err)
		}
		if got != tc.want {
			t.Fatalf("BaseTypeCompleteName(%v) = %q, want %q", tc.t, got, tc.want)
		}
	}
	if _, err := emitter.BaseTypeCompleteName(reflect.TypeFor[int]()); err != emitter.ErrTypeMismatch {
		t.Fatalf("BaseTypeCompleteName(int) returned %v, want ErrTypeMismatch", err)
	}
	if _, err := emitter.BaseTypeCompleteName(reflect.TypeFor[testdata.SimpleStruct]()); err == nil {
		t.Fatal("BaseTypeCompleteName(struct) returned no error")
	}
	// The empty interface has no underlying type to name: a defined type whose
	// underlying type is any is not supported.
	if _, err := emitter.BaseTypeCompleteName(reflect.TypeFor[any]()); err != emitter.ErrTypeMismatch {
		t.Fatalf("BaseTypeCompleteName(any) returned %v, want ErrTypeMismatch", err)
	}
}

func TestFullName(t *testing.T) {
	tests := []struct {
		name     emitter.FullName
		pkg      emitter.Package
		typeName emitter.TypeName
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
	if got := emitter.MakeFullName("pkg", "Type"); got != emitter.FullName("pkg.Type") {
		t.Fatalf("MakeFullName = %q", got)
	}
	if got := emitter.MakeFullName("", "Type"); got != emitter.FullName("Type") {
		t.Fatalf("MakeFullName = %q", got)
	}
}

func TestRelativeName(t *testing.T) {
	if got := emitter.RelativeName("pkg.Type").WithoutSquares(); got != "pkg.Type" {
		t.Fatalf("WithoutSquares = %q", got)
	}
	if got := emitter.RelativeName("pkg.Type[Param1, Param2]").WithoutSquares(); got != "pkg.Type" {
		t.Fatalf("WithoutSquares = %q", got)
	}
}

func TestPkgNames(t *testing.T) {
	if pkg, err := emitter.StrToPackage("pkg"); err != nil || pkg != emitter.Package("pkg") {
		t.Fatalf("StrToPackage = (%q, %v)", pkg, err)
	}
	if _, err := emitter.StrToPackage("+++"); err == nil {
		t.Fatal("StrToPackage accepted an invalid package")
	}
	path, err := emitter.StrToPkgPath("github.com/user/project")
	if err != nil || path != emitter.PkgPath("github.com/user/project") {
		t.Fatalf("StrToPkgPath = (%q, %v)", path, err)
	}
	if _, err = emitter.StrToPkgPath("+++"); err == nil {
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
		want emitter.CompleteName
	}{
		{reflect.TypeFor[arrayType](), "[3]int"},
		{reflect.TypeFor[sliceType](), "[]int"},
		{reflect.TypeFor[mapType](), "map[int]string"},
		{reflect.TypeFor[ptrType](), "*int"},
	}
	for _, tc := range tests {
		got, err := emitter.BaseTypeCompleteName(tc.typ)
		if err != nil {
			t.Fatalf("BaseTypeCompleteName(%v): %v", tc.typ, err)
		}
		if got != tc.want {
			t.Fatalf("BaseTypeCompleteName(%v) = %q, want %q", tc.typ, got, tc.want)
		}
	}

	if _, err := emitter.BaseTypeCompleteName(reflect.TypeFor[doublePtr]()); err == nil {
		t.Fatal("a double pointer was accepted")
	}
}

func TestMustTypeCompleteNamePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("MustTypeCompleteName did not panic")
		}
	}()
	emitter.MustTypeCompleteName(reflect.TypeFor[struct{}]())
}

func TestTypeCompleteNameMapErrors(t *testing.T) {

	if _, err := emitter.TypeCompleteName(reflect.TypeFor[map[**int]string]()); err == nil {
		t.Fatal("a multi-pointer map key was accepted")
	}
	if _, err := emitter.TypeCompleteName(reflect.TypeFor[map[int]**string]()); err == nil {
		t.Fatal("a multi-pointer map value was accepted")
	}
}

// TestContainerElementErrors checks that a container whose element has no name
// reports the element's error instead of building a broken name.
func TestContainerElementErrors(t *testing.T) {
	if _, err := emitter.TypeCompleteName(reflect.TypeFor[[2]**int]()); err == nil {
		t.Fatal("an array of a multi-pointer element was accepted")
	}
	if _, err := emitter.TypeCompleteName(reflect.TypeFor[[]**int]()); err == nil {
		t.Fatal("a slice of a multi-pointer element was accepted")
	}
}
