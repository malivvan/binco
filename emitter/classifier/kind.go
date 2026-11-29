// Package classifier answers what a reflect type is.
//
// The generator asks these questions before it accepts a type: a defined type
// must not be a struct, a struct must not be an interface, a typed serializer
// needs a defined basic type, a struct or a non-empty interface, and so on.

package classifier

import (
	"reflect"
)

// DefinedType reports whether t was declared with a name in a package.
func DefinedType(t reflect.Type) (ok bool) {
	return t.PkgPath() != ""
}

// DefinedBasicType reports whether t is a defined type with a number, string, container or pointer underlying type.
func DefinedBasicType(t reflect.Type) (ok bool) {
	return DefinedType(t) && BasicType(t)
}

// AnyType reports whether t is the predeclared empty interface, spelled any or
// interface{}.
//
// A defined empty interface, such as type Empty interface{}, is not AnyType: it
// has its own package and name, so it takes the ordinary interface path.
func AnyType(t reflect.Type) (ok bool) {
	return t == reflect.TypeFor[any]()
}

// DefinedStruct reports whether t is a defined struct.
func DefinedStruct(t reflect.Type) (ok bool) {
	return DefinedType(t) && t.Kind() == reflect.Struct
}

// DefinedInterface reports whether t is a defined interface.
func DefinedInterface(t reflect.Type) (ok bool) {
	return DefinedType(t) && InterfaceType(t)
}

// DefinedNonEmptyInterface reports whether t is a defined interface with at least one method.
func DefinedNonEmptyInterface(t reflect.Type) (ok bool) {
	return DefinedType(t) && InterfaceType(t) && t.NumMethod() > 0
}

// BasicType reports whether t is a primitive, container or pointer type.
func BasicType(t reflect.Type) (ok bool) {
	return PrimitiveType(t) || ContainerType(t) || PtrType(t)
}

// PrimitiveType reports whether t is a built-in scalar type.
func PrimitiveType(t reflect.Type) (ok bool) {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32,
		reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32,
		reflect.Uint64, reflect.Float32, reflect.Float64, reflect.Complex64,
		reflect.Complex128, reflect.String:
		return true
	default:
		return
	}
}

// InterfaceType reports whether t is an interface.
func InterfaceType(t reflect.Type) (ok bool) {
	return t.Kind() == reflect.Interface
}

// PtrType reports whether t is a pointer.
func PtrType(t reflect.Type) bool {
	return t.Kind() == reflect.Pointer
}

// ContainerType reports whether t is an array, a slice or a map.
func ContainerType(t reflect.Type) (ok bool) {
	return ArrayType(t) || SliceType(t) || MapType(t)
}

// ArrayType reports whether t is an array.
func ArrayType(t reflect.Type) (ok bool) {
	return t.Kind() == reflect.Array
}

// SliceType reports whether t is a slice.
func SliceType(t reflect.Type) (ok bool) {
	return t.Kind() == reflect.Slice
}

// MapType reports whether t is a map.
func MapType(t reflect.Type) (ok bool) {
	return t.Kind() == reflect.Map
}
