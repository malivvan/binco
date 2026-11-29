package gen

import (
	"errors"
	"fmt"
	"go/token"
	"io"
	"log"
	"reflect"

	"github.com/malivvan/binco"
)

// The configuration of a generator run and of the declarations added to it.
// Every field is set directly; there are no option functions:
//
//	GeneratorConfig  NewGenerator
//	TypeConfig       AddDefinedType
//	StructConfig     AddStruct
//	InterfaceConfig  AddInterface
//	InterfaceRegisterConfig  RegisterInterface
//	VersionConfig    AddVersioned, RegisterVersioned
//
// A zero config keeps every default, so a call that needs no options passes an
// empty struct of its kind.

// ImportPath is a Go import path.
type ImportPath string

// Alias is the identifier a generated file uses for an import path.
type Alias string

// GeneratorConfig holds the configuration of one generator run.
type GeneratorConfig struct {
	// PkgPath is the import path of the package the generated file belongs to.
	// NewGenerator requires it.
	PkgPath PkgPath
	// Package names the generated package. NewGenerator derives it from the
	// last element of PkgPath when it is empty.
	Package Package
	// Imports lists extra packages the generated file imports for validator and
	// migration expressions. A type the generator resolves adds its own import.
	Imports []Import
	// SerializerNames overrides the serializer name generated for a type.
	SerializerNames map[reflect.Type]string
	// Types overrides the identifier of a type that is registered as a versioned
	// type or as an interface implementation. An entry is optional: every type
	// without one gets the digest of its canonical identity. Values must be 1 to
	// binco.MaxTypeIDSize bytes and are not required to match TypeHash.Size.
	Types map[reflect.Type]binco.Type
	// TypeHash selects the digest of the generated type identifiers. The zero
	// value selects the 64-bit XXH3 digest. Changing it changes every generated
	// identifier.
	TypeHash TypeHash
	// Mode selects the codec family the generated codecs use.
	Mode Mode
	// Stream generates codecs for readers and writers instead of byte slices.
	Stream bool
	// Logger receives the warnings the generator produces, such as a type
	// parameter without an explicit import alias. A nil logger discards them.
	Logger *log.Logger

	importAliases map[ImportPath]Alias
}

// configOf returns the config a constructor applies; a nil pointer selects the
// zero config, which is every default.
func configOf[C any](conf *C) C {
	if conf == nil {
		var zero C
		return zero
	}
	return *conf
}

// NewGeneratorConfig returns a GeneratorConfig with its maps initialized and its
// logger discarding output.
func NewGeneratorConfig() GeneratorConfig {
	return GeneratorConfig{
		SerializerNames: make(map[reflect.Type]string),
		Types:           make(map[reflect.Type]binco.Type),
		Logger:          log.New(io.Discard, "", 0),
		importAliases:   make(map[ImportPath]Alias),
	}
}

// ImportAliases returns the alias of every configured import path.
func (o GeneratorConfig) ImportAliases() map[ImportPath]Alias {
	return o.importAliases
}

// Validate reports a GeneratorConfig that cannot produce a working generator.
func (o GeneratorConfig) Validate() error {
	_, err := o.normalize()
	return err
}

// Normalized returns the config with the derived fields filled in: the package
// name, the logger and the import aliases. It reports the same errors as
// Validate.
func (o GeneratorConfig) Normalized() (GeneratorConfig, error) {
	return o.normalize()
}

// normalize fills the derived fields and validates the configuration.
func (o GeneratorConfig) normalize() (GeneratorConfig, error) {
	if o.PkgPath == "" {
		return o, ErrEmptyPkgPath
	}
	if err := checkModulePath(string(o.PkgPath)); err != nil {
		return o, NewInvalidPkgPathError(string(o.PkgPath))
	}
	if o.Package == "" {
		pkg, err := StrToPackage(o.PkgPath.Base())
		if err != nil {
			return o, err
		}
		o.Package = pkg
	} else if _, err := StrToPackage(string(o.Package)); err != nil {
		return o, err
	}
	if o.Logger == nil {
		o.Logger = log.New(io.Discard, "", 0)
	}
	aliases := map[ImportPath]Alias{ImportPath(o.PkgPath): Alias(o.Package)}
	for _, imp := range o.Imports {
		if err := checkImportPath(string(imp.Path)); err != nil {
			return o, NewInvalidImportPathError(string(imp.Path))
		}
		if imp.Alias == "" {
			continue
		}
		if !token.IsIdentifier(string(imp.Alias)) {
			return o, NewInvalidAliasError(string(imp.Alias))
		}
		for path, alias := range aliases {
			if alias == Alias(imp.Alias) && path != ImportPath(imp.Path) {
				return o, NewDuplicateImportAlias(Alias(imp.Alias))
			}
		}
		aliases[ImportPath(imp.Path)] = Alias(imp.Alias)
	}
	if !o.TypeHash.Valid() {
		return o, NewInvalidTypeHashError(o.TypeHash)
	}
	for t, id := range o.Types {
		if IsAny(t) {
			return o, NewUnsupportedTypeTypeError(t)
		}
		if len(id) == 0 {
			return o, binco.ErrOverflow
		}
		if len(id) > binco.MaxTypeIDSize {
			return o, fmt.Errorf("%w: identifier of %v is %d bytes, maximum is %d",
				binco.ErrTooLargeLength, t, len(id), binco.MaxTypeIDSize)
		}
	}
	o.importAliases = aliases
	return o, nil
}

// TypeConfig holds the codec choices of one type.
type TypeConfig struct {
	// TimeUnit chooses the unit a time.Time is stored in.
	TimeUnit TimeUnit
	// NumEncoding chooses the encoding of a number.
	NumEncoding NumEncoding
	// Validator names the function called with the decoded value.
	Validator string
	// LenEncoding chooses the encoding of a length.
	LenEncoding NumEncoding
	// LenValidator names the function called with the decoded length.
	LenValidator string
	// ElemValidator names the function called with every decoded element.
	ElemValidator string
	// KeyValidator names the function called with every decoded key.
	KeyValidator string
}

// FieldConfig holds the codec choices and the ignore flag of one struct field.
//
// A zero FieldConfig contributes nothing but still occupies its position, which
// is what keeps the options aligned with the fields of the struct.
type FieldConfig struct {
	// Ignore keeps the field out of the payload.
	Ignore bool

	TimeUnit      TimeUnit
	NumEncoding   NumEncoding
	Validator     string
	LenEncoding   NumEncoding
	LenValidator  string
	ElemValidator string
	KeyValidator  string
}

// typeConfig returns the codec choices of f without the ignore flag.
func (f FieldConfig) typeConfig() TypeConfig {
	return TypeConfig{
		TimeUnit:      f.TimeUnit,
		NumEncoding:   f.NumEncoding,
		Validator:     f.Validator,
		LenEncoding:   f.LenEncoding,
		LenValidator:  f.LenValidator,
		ElemValidator: f.ElemValidator,
		KeyValidator:  f.KeyValidator,
	}
}

// StructConfig configures a struct serializer.
type StructConfig struct {
	// Validator names the function called with the decoded struct.
	Validator string
	// Fields holds the config of every field in declaration order, including
	// the ignored ones.
	Fields []FieldConfig
	// UnderlyingTime makes the struct a wrapper around time.Time; a nil value
	// encodes the struct field by field.
	UnderlyingTime *UnderlyingTimeConfig
}

// UnderlyingTimeConfig configures a time.Time wrapper.
type UnderlyingTimeConfig struct {
	// Unit selects the codec; the zero unit uses the default (seconds, UTC).
	Unit TimeUnit
}

// InterfaceConfig lists the implementations of an interface.
type InterfaceConfig struct {
	// Impls lists the implementation types AddInterface dispatches to.
	Impls []reflect.Type
	// Marshaller delegates marshalling to the value instead of switching over
	// the implementations.
	Marshaller bool
}

// StructImpl is one struct implementation registered with RegisterInterface:
// the type and the config of the serializer generated for it.
type StructImpl struct {
	Type   reflect.Type
	Config StructConfig
}

// DefinedTypeImpl is one defined-type implementation registered with
// RegisterInterface: the type and the config of the serializer generated for it.
type DefinedTypeImpl struct {
	Type   reflect.Type
	Config TypeConfig
}

// InterfaceRegisterConfig collects the implementations RegisterInterface
// registers.
type InterfaceRegisterConfig struct {
	// StructImpls lists the struct implementations.
	StructImpls []StructImpl
	// DefinedTypeImpls lists the defined-type implementations.
	DefinedTypeImpls []DefinedTypeImpl
	// Marshaller delegates marshalling to the value instead of switching over
	// the implementations.
	Marshaller bool
}

// NewInterfaceRegisterConfig returns an empty InterfaceRegisterConfig.
func NewInterfaceRegisterConfig() InterfaceRegisterConfig {
	return InterfaceRegisterConfig{}
}

// VersionConfig lists the versions of a type.
//
// Exactly one version must be the current one; every other version needs a
// migration function with the same name.
type VersionConfig struct {
	// Versions lists the representations of the type.
	Versions []Version
}

// ValidateVersionConfig reports a missing or duplicated current version.
func ValidateVersionConfig(o *VersionConfig) error {
	current := 0
	for _, v := range o.Versions {
		if v.Migration == "" {
			current++
		}
	}
	switch {
	case current == 0:
		return errors.New("no current version found")
	case current > 1:
		return errors.New("multiple current versions found")
	}
	return nil
}

// Mode selects the codec family the generator emits.
type Mode int

const (
	// ModeSafe selects the copying codecs (the generator default).
	ModeSafe Mode = iota
	// ModeUnsafe selects the zero-copy codecs.
	ModeUnsafe
	// ModeHybrid selects the zero-copy codecs with the copying string codec.
	ModeHybrid
)

// The numeric encodings a type can use.
const (
	NumEncodingUndefined NumEncoding = iota

	NumEncodingVarint

	NumEncodingVarintPositive

	NumEncodingFixed
)

// NumEncoding selects how a number is written.
type NumEncoding int

// Package names the codec package a number encoding lives in.
func (e NumEncoding) Package() (pkg string) {
	switch e {
	case NumEncodingUndefined, NumEncodingVarint, NumEncodingVarintPositive:
		return "varint"
	case NumEncodingFixed:
		return "scalar"
	default:
		panic(fmt.Errorf("undefined %d NumEncoding", e))
	}
}

// LenSerializer names the codec a length of this encoding uses.
func (e NumEncoding) LenSerializer() string {
	switch e {
	case NumEncodingUndefined, NumEncodingVarintPositive:
		return "varint.PositiveInt"
	case NumEncodingVarint:
		return "varint.Int"
	case NumEncodingFixed:
		return "scalar.Int"
	default:
		panic(fmt.Errorf("undefined %d NumEncoding", e))
	}
}

// ErrEmptyPkgPath reports a GeneratorConfig without a package path.
var ErrEmptyPkgPath = errors.New("gen: GeneratorConfig.PkgPath is empty")

// NewInvalidImportPathError reports a path GeneratorConfig.Imports cannot use.
func NewInvalidImportPathError(val string) error {
	return fmt.Errorf("invalid '%v' import path", val)
}

// NewInvalidAliasError reports an import alias that is not an identifier.
func NewInvalidAliasError(val string) error {
	return fmt.Errorf("invalid '%v' package alias", val)
}

// NewDuplicateImportAlias reports two paths that share one alias.
func NewDuplicateImportAlias(alias Alias) error {
	return fmt.Errorf("duplicate '%v' package alias in the generator options",
		alias)
}

// NewUnsupportedTypeTypeError reports a type that cannot carry a stream identifier.
func NewUnsupportedTypeTypeError(t reflect.Type) error {
	return fmt.Errorf("cannot pin a type identifier for %v: pin the identifiers of its implementations instead", t)
}

// The units a timestamp can be stored in.
const (
	TimeUnitUndefined TimeUnit = iota

	TimeUnitSec

	TimeUnitMilli

	TimeUnitMicro

	TimeUnitNano

	TimeUnitSecUTC

	TimeUnitMilliUTC

	TimeUnitMicroUTC

	TimeUnitNanoUTC
)

// TimeUnit selects the unit and the UTC handling of a timestamp.
type TimeUnit int

// Serializer names the time codec of the unit.
func (u TimeUnit) Serializer() string {
	switch u {
	case TimeUnitSec:
		return "TimeUnix"
	case TimeUnitMilli:
		return "TimeUnixMilli"
	case TimeUnitMicro:
		return "TimeUnixMicro"
	case TimeUnitNano:
		return "TimeUnixNano"
	case TimeUnitSecUTC:
		return "TimeUnixUTC"
	case TimeUnitMilliUTC:
		return "TimeUnixMilliUTC"
	case TimeUnitMicroUTC:
		return "TimeUnixMicroUTC"
	case TimeUnitNanoUTC:
		return "TimeUnixNanoUTC"
	default:
		panic(fmt.Sprintf("unexpected TimeUnit %v", u))
	}
}

// Version is one representation of a type together with the function that
// converts it to the current one.
type Version struct {
	Type      reflect.Type
	Migration string
}
