package emitter

import (
	"go/token"
	"io"
	"log"
	"reflect"
	"strconv"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal"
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
