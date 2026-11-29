package gen_test

import (
	"github.com/malivvan/binco/gen"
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
		{"unexpected defined type", gen.NewUnexpectedDefinedTypeError(intType),
			"use the Generator.AddDefinedType method for the int type"},
		{"unexpected struct type", gen.NewUnexpectedStructTypeError(intType),
			"use the Generator.AddStruct method for the int type"},
		{"unexpected interface type", gen.NewUnexpectedInterfaceTypeError(intType),
			"use the Generator.AddInterface method for the int type"},
		{"unsupported type", gen.NewUnsupportedTypeError(intType),
			"unsupported int type"},
		{"not struct", gen.NewNotStructError(intType),
			"requires a defined struct, but int is not"},
		{"two paths same alias",
			gen.NewTwoPathsSameAliasError(
				gen.PkgPath("example.com/a"), gen.PkgPath("example.com/b"),
				gen.Package("pkg")),
			"two pkgPath 'example.com/a' and 'example.com/b' have the same alias 'pkg'"},
		{"wrong fields count", gen.NewWrongFieldsCountError(3),
			"not enough gen.WithField() calls, want 3"},
		{"any without implementations", gen.NewAnyWithoutImplsError(),
			"an interface{} serializer needs at least one implementation; add one with gen.WithStructImpl or gen.WithDefinedTypeImpl"},
		{"any map key", gen.NewAnyMapKeyError(),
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
