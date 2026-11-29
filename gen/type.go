package gen

import (
	"errors"
	"fmt"
	"github.com/malivvan/binco/internal"
	"go/token"
	"path"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// ErrTypeMismatch reports a type that is not a defined type where one is required.
var ErrTypeMismatch = errors.New("type mismatch")

// NewInvalidPkgPathError reports a string that is not a valid import path.
func NewInvalidPkgPathError(str string) error {
	return fmt.Errorf("invalid '%v' pkg path format", str)
}

// NewInvalidPackageError reports a string that is not a valid package name.
func NewInvalidPackageError(str string) error {
	return fmt.Errorf("invalid '%v' package format", str)
}

// NewMultiPointerError reports a type behind more than one pointer.
func NewMultiPointerError(t reflect.Type) error {
	return fmt.Errorf("do not support multi-pointer types, like %v", t)
}

// NewUnsupportedTypeNameError reports a type the generator cannot name.
func NewUnsupportedTypeNameError(t reflect.Type) error {
	return fmt.Errorf("can't get a name for the %v type", t)
}

// The names the generator works with.
//
// Three spellings of one type are in play at all times: the complete name that
// reflect reports, the full name that the templates parse, and the relative name
// that the generated file can use.

// CompleteName is a type name as reflect produces it: the package path, the package name and the type name.
type CompleteName string

// TypeCompleteName builds the complete name of t.
func TypeCompleteName(t reflect.Type) (name CompleteName, err error) {
	var stars string
	if strings.HasPrefix(t.String(), "*") {
		if stars, t, err = parsePtr(t); err != nil {
			return
		}
	}
	return typeCompleteName(stars, t)
}

// MustTypeCompleteName is TypeCompleteName, panicking on failure.
func MustTypeCompleteName(t reflect.Type) (name CompleteName) {
	name, err := TypeCompleteName(t)
	if err != nil {
		panic(err)
	}
	return
}

// BaseTypeCompleteName builds the complete name of the underlying type of a defined type.
func BaseTypeCompleteName(t reflect.Type) (name CompleteName, err error) {
	if !IsDefined(t) {
		err = ErrTypeMismatch
		return
	}
	switch {
	case IsPtr(t):
		var stars string
		if stars, t, err = parsePtr(t); err != nil {
			return
		}
		return typeCompleteName(stars, t)
	case IsPrimitive(t):
		return primitiveTypeCompleteName("", t)
	case IsArray(t):
		return arrayTypeCompleteName("", t)
	case IsSlice(t):
		return sliceTypeCompleteName("", t)
	case IsMap(t):
		return mapTypeCompleteName("", t)
	default:
		err = NewUnsupportedTypeNameError(t)
		return
	}
}

// ParsePtr strips the pointers from t and reports how many there were.
func ParsePtr(t reflect.Type) (stars string, at reflect.Type) {
	at = t
	for {
		if !IsPtr(at) {
			return
		}
		at = at.Elem()
		stars += "*"
		continue
	}
}

// parsePtr is ParsePtr but rejects more than one pointer.
func parsePtr(t reflect.Type) (stars string, at reflect.Type, err error) {
	stars, at = ParsePtr(t)
	if len(stars) > 1 {
		err = NewMultiPointerError(t)
	}
	return
}

// typeCompleteName builds a complete name for any supported type.
func typeCompleteName(stars string, t reflect.Type) (name CompleteName,
	err error) {
	switch {
	case IsDefined(t):
		return definedTypeCompleteName(stars, t)
	case IsPrimitive(t):
		return primitiveTypeCompleteName(stars, t)
	case IsArray(t):
		return arrayTypeCompleteName(stars, t)
	case IsSlice(t):
		return sliceTypeCompleteName(stars, t)
	case IsMap(t):
		return mapTypeCompleteName(stars, t)
	case IsAny(t):
		return CompleteName(stars + "any"), nil
	default:
		err = NewUnsupportedTypeNameError(t)
		return
	}
}

// definedTypeCompleteName builds a complete name for a defined type.
func definedTypeCompleteName(stars string, t reflect.Type) (name CompleteName,
	err error) {
	// path.Join, not filepath.Join: an import path is slash-separated on every
	// host, and filepath would produce backslashes on Windows, which the
	// scanner does not accept.
	name = CompleteName(stars + path.Join(t.PkgPath(), t.String()))
	return
}

// primitiveTypeCompleteName builds a complete name for a built-in type.
func primitiveTypeCompleteName(stars string, t reflect.Type) (
	name CompleteName, err error) {
	name = CompleteName(stars + t.Kind().String())
	return
}

// arrayTypeCompleteName builds a complete name for an array type.
func arrayTypeCompleteName(stars string, t reflect.Type) (name CompleteName,
	err error) {
	elemName, err := TypeCompleteName(t.Elem())
	if err != nil {
		return
	}
	name = CompleteName(stars + "[" + strconv.Itoa(t.Len()) + "]" +
		string(elemName))
	return
}

// sliceTypeCompleteName builds a complete name for a slice type.
func sliceTypeCompleteName(stars string, t reflect.Type) (name CompleteName,
	err error) {
	elemName, err := TypeCompleteName(t.Elem())
	if err != nil {
		return
	}
	name = CompleteName(stars + "[]" + string(elemName))
	return
}

// mapTypeCompleteName builds a complete name for a map type.
func mapTypeCompleteName(stars string, t reflect.Type) (name CompleteName,
	err error) {
	keyName, err := TypeCompleteName(t.Key())
	if err != nil {
		return
	}
	elemName, err := TypeCompleteName(t.Elem())
	if err != nil {
		return
	}
	name = CompleteName(stars + "map[" + string(keyName) + "]" +
		string(elemName))
	return
}

// FullName is "pkg.Type" as the generator templates write it.
type FullName string

// TypeName returns the type part of the name, without its package.
func (n FullName) TypeName() TypeName {
	match := pkgTypeNameRe.FindStringSubmatch(string(n))
	if len(match) != 3 {
		return TypeName(n)
	}
	return TypeName(match[2])
}

// Package returns the package part of the name, or an empty name.
func (n FullName) Package() Package {
	match := pkgTypeNameRe.FindStringSubmatch(string(n))
	if len(match) != 3 {
		return ""
	}
	return Package(match[1])
}

// MakeFullName joins a package and a type name.
func MakeFullName(pkg Package, name TypeName) FullName {
	if pkg == "" {
		return FullName(name)
	}
	return FullName(strings.Join([]string{string(pkg), string(name)}, "."))
}

// RelativeName is a full name that omits the package of the generated file.
type RelativeName FullName

// WithoutSquares drops the type parameters of a generic name.
func (n RelativeName) WithoutSquares() (str string) {
	str = string(n)
	before, _, ok := strings.Cut(str, "[")
	if !ok {
		return str
	}
	return before
}

// TypeName is a type name without a package.
type TypeName string

// pkgTypeNamePattern splits "pkg.Type" into its two parts.
const pkgTypeNamePattern = `^(\w+)\.(.+)$`

// pkgTypeNameRe implements pkgTypeNamePattern.
var pkgTypeNameRe = regexp.MustCompile(pkgTypeNamePattern)

// Package is a Go package name.
type Package string

// StrToPackage checks that str can be used as a package name.
func StrToPackage(str string) (pkg Package, err error) {
	if !token.IsIdentifier(str) {
		err = NewInvalidPackageError(str)
		return
	}
	pkg = Package(str)
	return
}

// PkgPath is a Go import path.
type PkgPath string

// Base returns the last element of the path, which is the default package name.
func (p PkgPath) Base() string {
	return path.Base(string(p))
}

// StrToPkgPath checks that str is a valid import path.
func StrToPkgPath(str string) (path PkgPath, err error) {
	if err = internal.CheckPath(str); err != nil {
		err = NewInvalidPkgPathError(str)
		return
	}
	path = PkgPath(str)
	return
}
