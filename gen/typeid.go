package gen

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/malivvan/binco"
	"github.com/malivvan/xxhash"
)

// TypeHash selects the digest used to derive a type identifier.
//
// The zero value is TypeHashDefault, which is the 64-bit XXH3 digest. The
// width is a generator-wide setting; changing it changes every generated
// identifier and is a stream-format change.
type TypeHash int

const (
	// TypeHashDefault selects the 64-bit digest (same as TypeHash64).
	TypeHashDefault TypeHash = iota
	// TypeHash32 selects the 32-bit XXH32 digest.
	TypeHash32
	// TypeHash64 selects the 64-bit XXH3 digest.
	TypeHash64
	// TypeHash128 selects the 128-bit XXH3 digest.
	TypeHash128
	// TypeHash256 selects the 256-bit HighwayHash digest.
	TypeHash256
)

// Bits returns 32, 64, 128 or 256. It returns 0 for an undefined value.
func (h TypeHash) Bits() int {
	switch h {
	case TypeHashDefault, TypeHash64:
		return 64
	case TypeHash32:
		return 32
	case TypeHash128:
		return 128
	case TypeHash256:
		return 256
	default:
		return 0
	}
}

// Size returns the digest size in bytes, or 0 for an undefined value.
func (h TypeHash) Size() int {
	if bits := h.Bits(); bits > 0 {
		return bits / 8
	}
	return 0
}

// Valid reports whether h is a defined width.
func (h TypeHash) Valid() bool { return h.Bits() != 0 }

// String returns the width in bits ("32", "64", "128", "256"), or "0" for an
// undefined value.
func (h TypeHash) String() string { return strconv.Itoa(h.Bits()) }

// Sum returns the digest of identity as a type identifier.
//
// identity is the canonical string from TypeIdentity. Sum panics with
// ErrInvalidTypeHash when h is not a defined width; GeneratorConfig.Validate
// rejects that case before generation.
func (h TypeHash) Sum(identity string) binco.Type {
	switch h {
	case TypeHashDefault, TypeHash64:
		return binco.Type(xxhash.Sum64(identity))
	case TypeHash32:
		return binco.Type(xxhash.Sum32(identity))
	case TypeHash128:
		return binco.Type(xxhash.Sum128(identity))
	case TypeHash256:
		return binco.Type(xxhash.Sum256(identity))
	default:
		panic(NewInvalidTypeHashError(h))
	}
}

// ParseTypeHash parses a CLI/directive spelling: "32", "64", "128" or "256".
func ParseTypeHash(s string) (TypeHash, error) {
	switch s {
	case "32":
		return TypeHash32, nil
	case "64":
		return TypeHash64, nil
	case "128":
		return TypeHash128, nil
	case "256":
		return TypeHash256, nil
	default:
		return TypeHashDefault, fmt.Errorf("%w: %q; use 32, 64, 128 or 256", ErrInvalidTypeHash, s)
	}
}

// TypeIdentity returns the canonical string hashed into a type identifier:
// package import path, a dot, and the type name.
//
// For a type in package github.com/malivvan/binco named Type the result is
// "github.com/malivvan/binco.Type". Type arguments are included in Name by
// reflect, so a generic instance becomes "example.com/app.Pair[int,string]".
// A named generic argument carries a qualifier: a foreign argument uses its
// full import path, a same-package argument uses the package name. That
// rendering is part of the identity; renaming the package changes the id.
//
// TypeIdentity is deliberately different from TypeCompleteName:
// TypeCompleteName includes the package name a second time and is used for
// generated template names.
func TypeIdentity(t reflect.Type) (string, error) {
	if t == nil {
		return "", fmt.Errorf("gen: nil type has no identity")
	}
	name := t.Name()
	if name == "" {
		return "", fmt.Errorf("gen: type %v has no name", t)
	}
	if pkg := t.PkgPath(); pkg != "" {
		return pkg + "." + name, nil
	}
	return name, nil
}

// TypeIDFor returns the identifier of t under h.
func TypeIDFor(t reflect.Type, h TypeHash) (binco.Type, error) {
	if !h.Valid() {
		return nil, NewInvalidTypeHashError(h)
	}
	identity, err := TypeIdentity(t)
	if err != nil {
		return nil, err
	}
	return h.Sum(identity), nil
}
