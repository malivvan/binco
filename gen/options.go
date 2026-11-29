package gen

import (
	"errors"
	"fmt"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal"
	"go/token"
	"io"
	"log"
	"reflect"
	"strconv"
)

// The option groups of a generator run. Each group has its own option type, so
// the compiler keeps a field option out of a struct call and a struct option out
// of a type call:
//
//	GeneratorOption  NewGenerator: WithPath, WithPackage, WithImport, WithWire, ...
//	TypeOption       AddDefinedType, AddTyped: WithNumEncoding, WithTimeUnit, ...
//	FieldOption      one entry of StructOptions.Fields: WithFieldIgnore, WithFieldType
//	StructOption     AddStruct: WithStructValidator, WithField, WithUnderlyingTime
//	InterfaceOption  AddInterface: WithInterfaceImpl, WithInterfaceImpls, WithMarshaller
//	VersionOption    AddVersioned: WithVersion, WithCurrentVersion
//
// Every option is a function on the group's options struct, and every group has
// an Apply function that runs its options in order.

// ImportPath is a Go import path.
type ImportPath string

// Alias is the identifier a generated file uses for an import path.
type Alias string

// GeneratorOptions holds the configuration of one generator run.
type GeneratorOptions struct {
	PkgPath PkgPath
	Package Package

	Imports         []string
	SerializerNames map[reflect.Type]string
	// Types pins the wire identifier of a type that is registered as a versioned
	// type or as an interface implementation. Without it the generator numbers
	// the types in registration order, so adding or removing one renumbers the
	// others and old payloads decode as the wrong type.
	Types map[reflect.Type]binco.Type

	Mode Mode
	Wire bool

	// Logger receives the warnings the generator produces, such as a type
	// parameter without an explicit import alias. Library code must not write to
	// the standard logger of the process.
	Logger *log.Logger

	importAliases map[ImportPath]Alias
}

// NewGeneratorOptions returns GeneratorOptions with their maps initialized.
func NewGeneratorOptions() GeneratorOptions {
	return GeneratorOptions{
		SerializerNames: make(map[reflect.Type]string),
		Types:           make(map[reflect.Type]binco.Type),
		Logger:          log.New(io.Discard, "", 0),
		importAliases:   make(map[ImportPath]Alias),
	}
}

// ImportAliases returns the alias of every configured import path.
func (o GeneratorOptions) ImportAliases() map[ImportPath]Alias {
	return o.importAliases
}

// GeneratorOption changes one field of GeneratorOptions and may fail validation.
type GeneratorOption func(o *GeneratorOptions) error

// WithPath sets the import path of the package the generated file belongs to, and derives its name.
func WithPath(str string) GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		o.PkgPath, err = StrToPkgPath(str)
		if err != nil {
			return
		}
		if o.Package == "" {
			o.Package, err = StrToPackage(o.PkgPath.Base())
		}
		return
	}
}

// WithPackage overrides the name of the generated package.
func WithPackage(str string) GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		o.Package, err = StrToPackage(str)
		return
	}
}

// WithImport adds an import path to the generated file.
func WithImport(importPath string) GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		if err = internal.CheckImportPath(importPath); err != nil {
			err = NewInvalidImportPathError(importPath)
			return
		}
		o.Imports = append(o.Imports, strconv.Quote(importPath))
		return
	}
}

// WithImportAlias adds an import path together with the alias used to refer to it.
func WithImportAlias(importPath, alias string) GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		if err = internal.CheckImportPath(importPath); err != nil {
			err = NewInvalidImportPathError(importPath)
			return
		}
		if !token.IsIdentifier(alias) {
			err = NewInvalidAliasError(alias)
			return
		}
		o.Imports = append(o.Imports, alias+" "+strconv.Quote(importPath))
		o.importAliases[ImportPath(importPath)] = Alias(alias)
		return
	}
}

// WithSerializer overrides the name of the serializer generated for a type.
func WithSerializer(t reflect.Type, serializerName string) GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		o.SerializerNames[t] = serializerName
		return
	}
}

// WithLogger sets the destination of the generator's warnings. The default
// discards them.
func WithLogger(logger *log.Logger) GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		if logger == nil {
			logger = log.New(io.Discard, "", 0)
		}
		o.Logger = logger
		return
	}
}

// WithType pins the wire identifier of a type that is registered as a versioned
// type or as an interface implementation.
//
// Identifiers are written to the payload and cannot change without breaking
// stored data, so pin them instead of relying on registration order. If any
// type is pinned, every type that receives an identifier must be pinned.
func WithType(t reflect.Type, typ binco.Type) GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		if IsAny(t) {
			return NewUnsupportedTypeTypeError(t)
		}
		if typ == 0 {
			return binco.ErrOverflow
		}
		o.Types[t] = typ
		return
	}
}

// WithUnsafe switches generation to the zero-copy codecs.
func WithUnsafe() GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		o.Mode = ModeUnsafe
		return
	}
}

// WithNotUnsafe switches to the zero-copy codecs but keeps the copying string codec.
func WithNotUnsafe() GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		o.Mode = ModeNotUnsafe
		return
	}
}

// WithWire generates codecs for readers and writers instead of byte slices.
func WithWire() GeneratorOption {
	return func(o *GeneratorOptions) (err error) {
		o.Wire = true
		return
	}
}

// Validate reports options that cannot produce a working generator.
func (o GeneratorOptions) Validate() (err error) {
	if o.PkgPath == "" {
		return ErrEmptyPkgPath
	}
	var aliases = make(map[Alias]struct{})
	for _, alias := range o.importAliases {
		if _, ok := aliases[alias]; ok {
			return NewDuplicateImportAlias(alias)
		}
		aliases[alias] = struct{}{}
	}
	return
}

// ApplyGeneratorOptions runs opts in order and validates the result.
func ApplyGeneratorOptions(ops []GeneratorOption, o *GeneratorOptions) (err error) {
	for i := range ops {
		if ops[i] != nil {
			err = ops[i](o)
			if err != nil {
				return
			}
		}
	}
	if o.Types == nil {
		o.Types = make(map[reflect.Type]binco.Type)
	}
	if o.Logger == nil {
		o.Logger = log.New(io.Discard, "", 0)
	}
	addImportAlias(o)
	return o.Validate()
}

func addImportAlias(o *GeneratorOptions) {
	o.importAliases[ImportPath(o.PkgPath)] = Alias(o.Package)
}

// Mode selects the codec family the generator emits.
type Mode int

const (
	// ModeSafe selects the copying codecs (the generator default).
	ModeSafe Mode = iota
	// ModeUnsafe selects the zero-copy codecs.
	ModeUnsafe
	// ModeNotUnsafe selects the zero-copy codecs with the copying string codec.
	ModeNotUnsafe
)

// The numeric encodings a type can use.
const (
	NumEncodingUndefined NumEncoding = iota

	NumEncodingVarint

	NumEncodingVarintPositive

	NumEncodingRaw
)

// NumEncoding selects how a number is written.
type NumEncoding int

// Package names the codec package a number encoding lives in.
func (e NumEncoding) Package() (pkg string) {
	switch e {
	case NumEncodingUndefined, NumEncodingVarint, NumEncodingVarintPositive:
		return "varint"
	case NumEncodingRaw:
		return "fixed"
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
	case NumEncodingRaw:
		return "fixed.Int"
	default:
		panic(fmt.Errorf("undefined %d NumEncoding", e))
	}
}

// ErrEmptyPkgPath reports a generator run without WithPath.
var ErrEmptyPkgPath = errors.New("option WithPath is not set")

// NewInvalidImportPathError reports a path WithImport cannot use.
func NewInvalidImportPathError(val string) error {
	return fmt.Errorf("invalid '%v' import path", val)
}

// NewInvalidAliasError reports an import alias that is not an identifier.
func NewInvalidAliasError(val string) error {
	return fmt.Errorf("invalid '%v' package alias", val)
}

// NewDuplicateImportPath reports the same path added twice.
func NewDuplicateImportPath(path ImportPath) error {
	return fmt.Errorf("duplicate '%v' import path in the generator options", path)
}

// NewDuplicateImportAlias reports two paths that share one alias.
func NewDuplicateImportAlias(alias Alias) error {
	return fmt.Errorf("duplicate '%v' package alias in the generator options",
		alias)
}

// NewUnsupportedTypeTypeError reports a type that cannot carry a type identifier.
func NewUnsupportedTypeTypeError(t reflect.Type) error {
	return fmt.Errorf("cannot pin a type identifier for %v: pin the identifiers of its implementations instead", t)
}

// FieldOptions holds the codec options and the ignore flag of a field.
type FieldOptions struct {
	Type   TypeOptions
	Ignore bool
}

// FieldOption changes one field of FieldOptions.
type FieldOption func(o *FieldOptions)

// WithFieldIgnore keeps the field out of the payload.
func WithFieldIgnore() FieldOption {
	return func(o *FieldOptions) {
		o.Ignore = true
	}
}

// WithFieldType applies type options to the field.
func WithFieldType(opts ...TypeOption) FieldOption {
	return func(o *FieldOptions) {
		ApplyTypeOptions(&o.Type, opts...)
	}
}

// ApplyFieldOptions runs opts in order, skipping nil entries.
func ApplyFieldOptions(o *FieldOptions, opts ...FieldOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}

// InterfaceOptions lists the implementations of an interface.
type InterfaceOptions struct {
	Impls      []reflect.Type
	Marshaller bool
}

// InterfaceOption changes one field of InterfaceOptions.
type InterfaceOption func(o *InterfaceOptions)

// WithInterfaceImpl registers one implementation type.
func WithInterfaceImpl(impl reflect.Type) InterfaceOption {
	return WithInterfaceImpls(impl)
}

// WithMarshaller delegates marshalling to the value instead of switching over the implementations.
func WithMarshaller() InterfaceOption {
	return func(o *InterfaceOptions) {
		o.Marshaller = true
	}
}

// WithInterfaceImpls registers several implementation types.
func WithInterfaceImpls(impls ...reflect.Type) InterfaceOption {
	return func(o *InterfaceOptions) {
		o.Impls = append(o.Impls, impls...)
	}
}

// ApplyInterfaceOptions runs opts in order, skipping nil entries.
func ApplyInterfaceOptions(o *InterfaceOptions, opts ...InterfaceOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}

// InterfaceRegisterOptions collects the implementations passed to RegisterInterface.
type InterfaceRegisterOptions struct {
	StructImpls      []StructImpl
	DefinedTypeImpls []DefinedTypeImpl
	Marshaller       bool
}

// NewInterfaceRegisterOptions returns empty InterfaceRegisterOptions.
func NewInterfaceRegisterOptions() InterfaceRegisterOptions {
	return InterfaceRegisterOptions{
		StructImpls:      []StructImpl{},
		DefinedTypeImpls: []DefinedTypeImpl{},
	}
}

// StructImpl is a struct implementation together with its options.
type StructImpl struct {
	Type reflect.Type
	Opts []StructOption
}

// DefinedTypeImpl is a defined-type implementation together with its options.
type DefinedTypeImpl struct {
	Type reflect.Type
	Opts []TypeOption
}

// InterfaceRegisterOption changes one field of InterfaceRegisterOptions.
type InterfaceRegisterOption func(o *InterfaceRegisterOptions)

// WithStructImpl registers a struct implementation.
func WithStructImpl(t reflect.Type, opts ...StructOption) InterfaceRegisterOption {
	impl := StructImpl{Type: t, Opts: opts}
	return func(o *InterfaceRegisterOptions) {
		o.StructImpls = append(o.StructImpls, impl)
	}
}

// WithDefinedTypeImpl registers a defined-type implementation.
func WithDefinedTypeImpl(t reflect.Type, opts ...TypeOption) InterfaceRegisterOption {
	impl := DefinedTypeImpl{Type: t, Opts: opts}
	return func(o *InterfaceRegisterOptions) {
		o.DefinedTypeImpls = append(o.DefinedTypeImpls, impl)
	}
}

// WithRegisterMarshaller delegates marshalling to the value instead of switching over the implementations.
func WithRegisterMarshaller() InterfaceRegisterOption {
	return func(o *InterfaceRegisterOptions) {
		o.Marshaller = true
	}
}

// ApplyInterfaceRegisterOptions runs opts in order, skipping nil entries.
func ApplyInterfaceRegisterOptions(o *InterfaceRegisterOptions, opts ...InterfaceRegisterOption) {
	for i := range opts {
		if opts[i] != nil {
			opts[i](o)
		}
	}
}

// StructOptions holds the validator, the per-field options and the underlying
// time options of a struct.
type StructOptions struct {
	Validator      string
	Fields         []FieldOptions
	UnderlyingTime []UnderlyingTimeOption
}

// StructOption changes one field of StructOptions.
type StructOption func(o *StructOptions)

// WithStructValidator names a function called with the decoded struct.
func WithStructValidator(validator string) StructOption {
	return func(o *StructOptions) {
		o.Validator = validator
	}
}

// WithField appends the options of the next field; pass one call per field.
func WithField(opts ...FieldOption) StructOption {
	return func(o *StructOptions) {
		fopts := FieldOptions{}
		ApplyFieldOptions(&fopts, opts...)
		o.Fields = append(o.Fields, fopts)
	}
}

// WithUnderlyingTime treats the struct as a wrapper around time.Time.
func WithUnderlyingTime(opts ...UnderlyingTimeOption) StructOption {
	return func(o *StructOptions) {
		if o.UnderlyingTime == nil {
			o.UnderlyingTime = make([]UnderlyingTimeOption, 0)
		}
		o.UnderlyingTime = append(o.UnderlyingTime, opts...)
	}
}

// ApplyStructOptions runs opts in order, skipping nil entries.
func ApplyStructOptions(opts []StructOption, o *StructOptions) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}

// UnderlyingTimeOptions holds the unit used by a time.Time wrapper.
type UnderlyingTimeOptions struct {
	TimeUnit TimeUnit
}

// UnderlyingTimeOption changes one field of UnderlyingTimeOptions.
type UnderlyingTimeOption func(o *UnderlyingTimeOptions)

// WithUnderlyingTimeUnit chooses the unit of a time.Time wrapper.
func WithUnderlyingTimeUnit(timeUnit TimeUnit) UnderlyingTimeOption {
	return func(o *UnderlyingTimeOptions) {
		o.TimeUnit = timeUnit
	}
}

// ApplyUnderlyingTimeOptions runs opts in order, skipping nil entries.
func ApplyUnderlyingTimeOptions(opts []UnderlyingTimeOption, o *UnderlyingTimeOptions) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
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

// TypeOptions holds the codec choices of one type.
//
// Every option is ignored by the types it does not apply to, so a value can be
// passed to any Add* method.
type TypeOptions struct {
	TimeUnit TimeUnit

	NumEncoding   NumEncoding
	Validator     string
	LenEnc        NumEncoding
	LenValidator  string
	ElemValidator string
	KeyValidator  string
}

// TypeOption changes one field of TypeOptions.
type TypeOption func(o *TypeOptions)

// WithNumEncoding chooses the encoding of a number.
func WithNumEncoding(numEnc NumEncoding) TypeOption {
	return func(o *TypeOptions) {
		o.NumEncoding = numEnc
	}
}

// WithTimeUnit chooses the unit a time.Time is stored in.
func WithTimeUnit(timeUnit TimeUnit) TypeOption {
	return func(o *TypeOptions) {
		o.TimeUnit = timeUnit
	}
}

// WithTypeValidator names a function called with the decoded value.
func WithTypeValidator(vl string) TypeOption {
	return func(o *TypeOptions) {
		o.Validator = vl
	}
}

// WithLenEncoding chooses the encoding of a length.
func WithLenEncoding(lenEnc NumEncoding) TypeOption {
	return func(o *TypeOptions) {
		o.LenEnc = lenEnc
	}
}

// WithLenValidator names a function called with the decoded length.
func WithLenValidator(vl string) TypeOption {
	return func(o *TypeOptions) {
		o.LenValidator = vl
	}
}

// WithElemValidator names a function called with every decoded element.
func WithElemValidator(vl string) TypeOption {
	return func(o *TypeOptions) {
		o.ElemValidator = vl
	}
}

// WithKeyValidator names a function called with every decoded key.
func WithKeyValidator(v string) TypeOption {
	return func(o *TypeOptions) {
		o.KeyValidator = v
	}
}

// ApplyTypeOptions runs opts in order, skipping nil entries.
func ApplyTypeOptions(o *TypeOptions, opts ...TypeOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}

// VersionOptions lists the versions of a type.
//
// Exactly one version must be the current one; every other version needs a
// migration function with the same name.
type VersionOptions struct {
	Versions []Version
}

// ValidateVersionOptions reports a missing or duplicated current version.
func ValidateVersionOptions(o *VersionOptions) error {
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

// Version is one representation of a type together with the function that converts it to the current one.
type Version struct {
	Type      reflect.Type
	Migration string
}

// VersionOption changes one field of VersionOptions.
type VersionOption func(o *VersionOptions)

// WithVersion adds an older version and the name of its migration function.
func WithVersion(t reflect.Type, migration string) VersionOption {
	return func(o *VersionOptions) {
		o.Versions = append(o.Versions, Version{
			Type:      t,
			Migration: migration,
		})
	}
}

// WithCurrentVersion adds the version the serializer writes.
func WithCurrentVersion(t reflect.Type) VersionOption {
	return func(o *VersionOptions) {
		o.Versions = append(o.Versions, Version{
			Type:      t,
			Migration: "",
		})
	}
}

// ApplyVersionOptions runs opts in order and validates the result.
func ApplyVersionOptions(o *VersionOptions, opts ...VersionOption) error {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
	return ValidateVersionOptions(o)
}
