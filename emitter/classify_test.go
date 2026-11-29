package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"github.com/malivvan/binco/internal/test"
	"reflect"
	"testing"
)

func TestDefined(t *testing.T) {
	tests := []struct {
		name string
		typ  reflect.Type

		defined       bool
		basic         bool
		structType    bool
		iface         bool
		nonEmptyIface bool
	}{
		{"defined int", reflect.TypeFor[testdata.Int](), true, true, false, false, false},
		{"defined slice", reflect.TypeFor[testdata.IntSlice](), true, true, false, false, false},
		{"defined string", reflect.TypeFor[testdata.Str](), true, true, false, false, false},
		{"defined struct", reflect.TypeFor[testdata.SimpleStruct](), true, false, true, false, false},
		{"defined interface", reflect.TypeFor[testdata.Universal](), true, false, false, true, true},

		{"builtin int", reflect.TypeFor[int](), false, false, false, false, false},
		{"builtin slice", reflect.TypeFor[[]int](), false, false, false, false, false},
		{"builtin map", reflect.TypeFor[map[string]int](), false, false, false, false, false},
		{"builtin pointer", reflect.TypeFor[*int](), false, false, false, false, false},
		{"anonymous struct", reflect.TypeFor[struct{ A int }](), false, false, false, false, false},
		{"anonymous interface", reflect.TypeFor[any](), false, false, false, false, false},
		{"channel", reflect.TypeFor[chan int](), false, false, false, false, false},
		{"func", reflect.TypeFor[func()](), false, false, false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := emitter.IsDefined(tc.typ); got != tc.defined {
				t.Fatalf("IsDefined = %v, want %v", got, tc.defined)
			}
			if got := emitter.IsDefinedBasic(tc.typ); got != tc.basic {
				t.Fatalf("IsDefinedBasic = %v, want %v", got, tc.basic)
			}
			if got := emitter.IsDefinedStruct(tc.typ); got != tc.structType {
				t.Fatalf("IsDefinedStruct = %v, want %v", got, tc.structType)
			}
			if got := emitter.IsDefinedInterface(tc.typ); got != tc.iface {
				t.Fatalf("IsDefinedInterface = %v, want %v", got, tc.iface)
			}
			if got := emitter.IsDefinedNonEmptyInterface(tc.typ); got != tc.nonEmptyIface {
				t.Fatalf("IsDefinedNonEmptyInterface = %v, want %v", got, tc.nonEmptyIface)
			}
		})
	}
}

func TestKinds(t *testing.T) {
	tests := []struct {
		name      string
		typ       reflect.Type
		primitive bool
		array     bool
		slice     bool
		mapType   bool
		container bool
		pointer   bool
		iface     bool
		basic     bool
	}{
		{"bool", reflect.TypeFor[bool](), true, false, false, false, false, false, false, true},
		{"int8", reflect.TypeFor[int8](), true, false, false, false, false, false, false, true},
		{"uint64", reflect.TypeFor[uint64](), true, false, false, false, false, false, false, true},
		{"float32", reflect.TypeFor[float32](), true, false, false, false, false, false, false, true},
		{"string", reflect.TypeFor[string](), true, false, false, false, false, false, false, true},
		{"uintptr", reflect.TypeFor[uintptr](), false, false, false, false, false, false, false, false},
		{"complex64", reflect.TypeFor[complex64](), true, false, false, false, false, false, false, true},
		{"complex128", reflect.TypeFor[complex128](), true, false, false, false, false, false, false, true},
		{"array", reflect.TypeFor[[3]int](), false, true, false, false, true, false, false, true},
		{"slice", reflect.TypeFor[[]int](), false, false, true, false, true, false, false, true},
		{"map", reflect.TypeFor[map[int]string](), false, false, false, true, true, false, false, true},
		{"pointer", reflect.TypeFor[*int](), false, false, false, false, false, true, false, true},
		{"interface", reflect.TypeFor[any](), false, false, false, false, false, false, true, false},
		{"struct", reflect.TypeFor[struct{}](), false, false, false, false, false, false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := emitter.IsPrimitive(tc.typ); got != tc.primitive {
				t.Fatalf("IsPrimitive = %v, want %v", got, tc.primitive)
			}
			if got := emitter.IsArray(tc.typ); got != tc.array {
				t.Fatalf("IsArray = %v, want %v", got, tc.array)
			}
			if got := emitter.IsSlice(tc.typ); got != tc.slice {
				t.Fatalf("IsSlice = %v, want %v", got, tc.slice)
			}
			if got := emitter.IsMap(tc.typ); got != tc.mapType {
				t.Fatalf("IsMap = %v, want %v", got, tc.mapType)
			}
			if got := emitter.IsContainer(tc.typ); got != tc.container {
				t.Fatalf("IsContainer = %v, want %v", got, tc.container)
			}
			if got := emitter.IsPtr(tc.typ); got != tc.pointer {
				t.Fatalf("IsPtr = %v, want %v", got, tc.pointer)
			}
			if got := emitter.IsInterface(tc.typ); got != tc.iface {
				t.Fatalf("IsInterface = %v, want %v", got, tc.iface)
			}
			if got := emitter.IsBasic(tc.typ); got != tc.basic {
				t.Fatalf("IsBasic = %v, want %v", got, tc.basic)
			}
		})
	}
}

type definedEmpty interface{}

func TestAnyType(t *testing.T) {
	if !emitter.IsAny(reflect.TypeFor[any]()) {
		t.Fatal("IsAny(any) = false")
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[int](),
		reflect.TypeFor[testdata.Universal](),
		reflect.TypeFor[*any](),
		reflect.TypeFor[definedEmpty](),
	} {
		if emitter.IsAny(typ) {
			t.Fatalf("IsAny(%v) = true", typ)
		}
	}
}
