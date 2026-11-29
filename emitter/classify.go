package emitter

import (
	"reflect"
)

// The type predicates the generator asks before it accepts a type: a defined
// type must not be a struct, a struct must not be an interface, a typed
// serializer needs a defined basic type, a struct or a non-empty interface, and
// so on.

// IsDefined reports whether t was declared with a name in a package.
func IsDefined(t reflect.Type) (ok bool) {
	return t.PkgPath() != ""
}

// IsDefinedBasic reports whether t is a defined type with a number, string, container or pointer underlying type.
func IsDefinedBasic(t reflect.Type) (ok bool) {
	return IsDefined(t) && IsBasic(t)
}

// IsAny reports whether t is the predeclared empty interface, spelled any or
// interface{}.
//
// A defined empty interface, such as type Empty interface{}, is not IsAny: it
// has its own package and name, so it takes the ordinary interface path.
func IsAny(t reflect.Type) (ok bool) {
	return t == reflect.TypeFor[any]()
}

// IsDefinedStruct reports whether t is a defined struct.
func IsDefinedStruct(t reflect.Type) (ok bool) {
	return IsDefined(t) && t.Kind() == reflect.Struct
}

// IsDefinedInterface reports whether t is a defined interface.
func IsDefinedInterface(t reflect.Type) (ok bool) {
	return IsDefined(t) && IsInterface(t)
}

// IsDefinedNonEmptyInterface reports whether t is a defined interface with at least one method.
func IsDefinedNonEmptyInterface(t reflect.Type) (ok bool) {
	return IsDefined(t) && IsInterface(t) && t.NumMethod() > 0
}

// IsBasic reports whether t is a primitive, container or pointer type.
func IsBasic(t reflect.Type) (ok bool) {
	return IsPrimitive(t) || IsContainer(t) || IsPtr(t)
}

// IsPrimitive reports whether t is a built-in scalar type.
func IsPrimitive(t reflect.Type) (ok bool) {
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

// IsInterface reports whether t is an interface.
func IsInterface(t reflect.Type) (ok bool) {
	return t.Kind() == reflect.Interface
}

// IsPtr reports whether t is a pointer.
func IsPtr(t reflect.Type) bool {
	return t.Kind() == reflect.Pointer
}

// IsContainer reports whether t is an array, a slice or a map.
func IsContainer(t reflect.Type) (ok bool) {
	return IsArray(t) || IsSlice(t) || IsMap(t)
}

// IsArray reports whether t is an array.
func IsArray(t reflect.Type) (ok bool) {
	return t.Kind() == reflect.Array
}

// IsSlice reports whether t is a slice.
func IsSlice(t reflect.Type) (ok bool) {
	return t.Kind() == reflect.Slice
}

// IsMap reports whether t is a map.
func IsMap(t reflect.Type) (ok bool) {
	return t.Kind() == reflect.Map
}
