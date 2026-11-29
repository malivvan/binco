package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"reflect"
	"testing"
)

// TestErrorConstructors pins the messages the generator shows a caller. They are
// the main diagnostic when a type is registered through the wrong method.
func TestErrorConstructors(t *testing.T) {
	intType := reflect.TypeFor[int]()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{"unexpected defined type", emitter.NewUnexpectedDefinedTypeError(intType),
			"use the Generator.AddDefinedType method for the int type"},
		{"unexpected struct type", emitter.NewUnexpectedStructTypeError(intType),
			"use the Generator.AddStruct method for the int type"},
		{"unexpected interface type", emitter.NewUnexpectedInterfaceTypeError(intType),
			"use the Generator.AddInterface method for the int type"},
		{"unsupported type", emitter.NewUnsupportedTypeError(intType),
			"unsupported int type"},
		{"not struct", emitter.NewNotStructError(intType),
			"requires a defined struct, but int is not"},
		{"two paths same alias",
			emitter.NewTwoPathsSameAliasError(
				emitter.PkgPath("example.com/a"), emitter.PkgPath("example.com/b"),
				emitter.Package("pkg")),
			"two pkgPath 'example.com/a' and 'example.com/b' have the same alias 'pkg'"},
		{"wrong fields count", emitter.NewWrongFieldsCountError(3),
			"not enough emitter.WithField() calls, want 3"},
		{"any without implementations", emitter.NewAnyWithoutImplsError(),
			"an interface{} serializer needs at least one implementation; add one with emitter.WithStructImpl or emitter.WithDefinedTypeImpl"},
		{"any map key", emitter.NewAnyMapKeyError(),
			"an interface{} cannot be a map key; a decoded key may hold a dynamic type that is not comparable, so use a concrete key type"},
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
