package emitter

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"

	genopts "github.com/malivvan/binco/emitter/config/gen"
	tpopts "github.com/malivvan/binco/emitter/config/type"
	"github.com/malivvan/binco/emitter/spec"
	cnvtr "github.com/malivvan/binco/emitter/spec/converter"
	"github.com/malivvan/binco/emitter/typename"
)

// SerializerFns answers the naming questions the templates ask: how a serializer, a typed serializer or a type identifier is named, and which codec a Go type maps to.
//
// Every method that can fail returns an error instead of panicking. The
// templates propagate it and Generate wraps it, so a bad name is reported with
// the type that caused it.
type SerializerFns struct {
	converter       cnvtr.TypeNameConverter
	builder         TypeBuilder
	foreignTypes    map[typename.FullName]struct{}
	registered      map[typename.FullName]struct{}
	serializerNames map[typename.FullName]string
	names           map[string]typename.FullName
	utilFns         TmplFns
	gopts           genopts.Options
}

func (f SerializerFns) lowerFirst(str string) string {
	if str == "" {
		return str
	}
	r := []rune(str)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

func (f SerializerFns) upperFirst(str string) string {
	if str == "" {
		return str
	}
	r := []rune(str)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// codecName returns the base name the generated code uses for a type, and
// records it so that two types that would produce the same name are rejected.
//
// Two types with the same name in different packages used to collapse into one
// serializer. The name is now checked: a collision names both types and asks for
// an explicit name through genopts.WithSerializer.
func (f SerializerFns) codecName(name typename.FullName) (string, error) {
	if serializerName, pst := f.serializerNames[name]; pst {
		return serializerName, nil
	}
	var (
		rname string
		err   error
	)
	if _, pst := f.foreignTypes[name]; pst {
		rname = string(typename.RelativeName(name.TypeName()).WithoutSquares())
	} else {
		var rel typename.RelativeName
		rel, err = f.converter.ConvertToRelativeName(name)
		if err != nil {
			return "", err
		}
		rname = rel.WithoutSquares()
	}
	if f.names != nil {
		if other, dup := f.names[rname]; dup && other != name {
			return "", fmt.Errorf("%w: %s and %s would both be generated as %q; give one of them a name with genopts.WithSerializer",
				ErrNameCollision, other, name, rname)
		}
		f.names[rname] = name
	}
	return rname, nil
}

// MapOpts renders the option list of a map serializer.
func (f SerializerFns) MapOpts(anonType spec.AnonType) (string, error) {
	var (
		b        = strings.Builder{}
		keyType  typename.RelativeName
		elemType typename.RelativeName
		err      error
	)
	if keyType, err = f.converter.ConvertToRelativeName(anonType.KeyType); err != nil {
		return "", err
	}
	if elemType, err = f.converter.ConvertToRelativeName(anonType.ElemType); err != nil {
		return "", err
	}
	if anonType.LenSerializer != "" && anonType.LenSerializer != "nil" {
		fmt.Fprintf(&b, "values.WithMapLenSerializer[%v, %v](%v)", keyType, elemType,
			anonType.LenSerializer)
	}
	if anonType.LenVl != "" && anonType.LenVl != "nil" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "values.WithMapLenValidator[%v, %v](%v)", keyType, elemType,
			anonType.LenVl)
	}
	if anonType.KeyVl != "" && anonType.KeyVl != "nil" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "values.WithMapKeyValidator[%v, %v](%v)", keyType, elemType,
			anonType.KeyVl)
	}
	if anonType.ElemVl != "" && anonType.ElemVl != "nil" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "values.WithMapValueValidator[%v, %v](%v)", keyType, elemType, anonType.ElemVl)
	}
	return b.String(), nil
}

// SliceOpts renders the option list of a slice serializer.
func (f SerializerFns) SliceOpts(anonType spec.AnonType) (string, error) {
	var (
		b        = strings.Builder{}
		elemType typename.RelativeName
		err      error
	)
	if elemType, err = f.converter.ConvertToRelativeName(anonType.ElemType); err != nil {
		return "", err
	}
	if anonType.LenSerializer != "" && anonType.LenSerializer != "nil" {
		fmt.Fprintf(&b, "values.WithSliceLenSerializer[%v](%v)", elemType, anonType.LenSerializer)
	}
	if anonType.LenVl != "" && anonType.LenVl != "nil" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "values.WithSliceLenValidator[%v](%v)", elemType, anonType.LenVl)
	}
	if anonType.ElemVl != "" && anonType.ElemVl != "nil" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "values.WithSliceElemValidator[%v](%v)", elemType, anonType.ElemVl)
	}
	return b.String(), nil
}

// ByteSliceOpts renders the option list of a byte slice serializer.
func (f SerializerFns) ByteSliceOpts(anonType spec.AnonType) (string, error) {
	b := strings.Builder{}
	if anonType.LenSerializer != "" && anonType.LenSerializer != "nil" {
		fmt.Fprintf(&b, "values.WithBytesLenSerializer(%v)", anonType.LenSerializer)
	}
	if anonType.LenVl != "" && anonType.LenVl != "nil" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "values.WithBytesLenValidator(%v)", anonType.LenVl)
	}
	return b.String(), nil
}

// ArrayOpts renders the option list of an array serializer.
func (f SerializerFns) ArrayOpts(anonType spec.AnonType) (string, error) {
	var (
		b        = strings.Builder{}
		elemType typename.RelativeName
		err      error
	)
	if elemType, err = f.converter.ConvertToRelativeName(anonType.ElemType); err != nil {
		return "", err
	}
	if anonType.LenSerializer != "" && anonType.LenSerializer != "nil" {
		fmt.Fprintf(&b, "values.WithArrayLenSerializer[%v](%v)", elemType, anonType.LenSerializer)
	}
	if anonType.ElemVl != "" && anonType.ElemVl != "nil" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "values.WithArrayElemValidator[%v](%v)", elemType, anonType.ElemVl)
	}
	return b.String(), nil
}

// StringOpts renders the option list of a string serializer.
func (f SerializerFns) StringOpts(anonData spec.AnonType) (string, error) {
	b := strings.Builder{}
	if anonData.LenSerializer != "" && anonData.LenSerializer != "nil" {
		fmt.Fprintf(&b, "values.WithStringLenSerializer(%v)", anonData.LenSerializer)
	}
	if anonData.LenVl != "" && anonData.LenVl != "nil" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "values.WithStringLenValidator(%v)", anonData.LenVl)
	}
	return b.String(), nil
}

// FieldTmplPipe builds the data one field template renders.
func (f SerializerFns) FieldTmplPipe(structType spec.StructType,
	fieldType spec.FieldType, index int, opts genopts.Options) FieldTmplPipe {
	pipe := FieldTmplPipe{
		Val:         f.Val(structType),
		FieldsCount: len(structType.SerializedFields()),
		Field:       fieldType,
		Index:       index,
		Gops:        opts,
	}
	// index is the position among serialized fields; the options are indexed by
	// the position in the struct, which fieldType.Index carries.
	if len(structType.Sops.Fields) > 0 && fieldType.Index < len(structType.Sops.Fields) {
		pipe.Tops = structType.Sops.Fields[fieldType.Index].Type
	}
	return pipe
}

// RelName returns the name the generated file uses for a type.
func (f SerializerFns) RelName(name typename.FullName) (string, error) {
	rname, err := f.converter.ConvertToRelativeName(name)
	if err != nil {
		return "", err
	}
	return string(rname), nil
}

// Elem returns the serializer expression for the element type of a container.
func (f SerializerFns) Elem(anonType spec.AnonType, opts genopts.Options) (string, error) {
	return f.Of(anonType.ElemType, tpopts.Options{}, opts)
}

// Key returns the serializer expression for the key type of a map.
func (f SerializerFns) Key(anonType spec.AnonType, opts genopts.Options) (string, error) {
	return f.Of(anonType.KeyType, tpopts.Options{}, opts)
}

// Of returns the expression that names the serializer of a type.
func (f SerializerFns) Of(fullName typename.FullName, tops tpopts.Options,
	opts genopts.Options,
) (string, error) {
	anonType, ok, err := f.builder.BuildAnonType(fullName, tops)
	if err != nil {
		return "", fmt.Errorf("cannot get a serializer for %v: %w", fullName, err)
	}
	if ok {
		return string(anonType.SerializerName), nil
	}
	var (
		serializerName string
		rules          map[string]codecRef
	)

	switch opts.Mode {
	case genopts.ModeSafe:
		rules = portableRules(tops)
	case genopts.ModeNotUnsafe:
		rules = hybridRules(tops, opts)
	case genopts.ModeUnsafe:
		rules = nativeRules(tops, opts)
	}
	ref, pst := rules[string(fullName)]
	if !pst {
		return f.Var(fullName)
	}
	switch fullName {
	case "int", "int64", "int32", "int16", "int8":
		serializerName = f.upperFirst(string(fullName))
		if tops.NumEncoding == tpopts.NumEncodingVarintPositive {
			serializerName = "Positive" + serializerName
		}
	case "uint", "uint64", "uint32", "uint16", "uint8", "float64", "float32", "complex64", "complex128", "byte":
		serializerName = f.upperFirst(string(fullName))
	case "bool", "string":
		serializerName = f.upperFirst(string(fullName))
	case "[]byte", "[]uint8":
		serializerName = "ByteSlice"
	case "time.Time":
		serializerName = rules[TimeSerializerRule].name
	default:
		return "", fmt.Errorf("internal bug: unpredicted case %v", fullName)
	}
	// The mode may pick a codec the Go type does not spell, such as the
	// zero-copy values.StringView.
	if ref.name != "" {
		serializerName = ref.name
	}
	return ref.pkg + "." + serializerName, nil
}

// Validate reports whether the generator can name a serializer for fullName.
//
// A defined type in the target package must have been added with one of the
// Add* methods (or named with genopts.WithSerializer); a foreign type keeps the
// <pkg>.<Type>Binco convention, except for standard-library types that cannot
// contain generated code.
func (f SerializerFns) Validate(fullName typename.FullName, tops tpopts.Options) error {
	anonType, ok, err := f.builder.BuildAnonType(fullName, tops)
	if err != nil {
		return fmt.Errorf("cannot get a serializer for %v: %w", fullName, err)
	}
	if ok {
		if anonType.KeyType != "" {
			if err = f.Validate(anonType.KeyType, tpopts.Options{}); err != nil {
				return err
			}
		}
		if anonType.ElemType != "" {
			if err = f.Validate(anonType.ElemType, tpopts.Options{}); err != nil {
				return err
			}
		}
		return nil
	}
	switch fullName {
	case "any":
		if _, ok := f.registered[fullName]; !ok {
			return fmt.Errorf("%w: call RegisterInterface(reflect.TypeFor[any](), ...) before adding a type that holds any", ErrNoAnySerializer)
		}
		return nil
	}
	if _, ok := portableRules(tops)[string(fullName)]; ok {
		return nil
	}
	if underlying, ok := stdlibDefinedTypes[string(fullName)]; ok {
		if underlying == string(fullName) {
			return fmt.Errorf("%w: %v maps to itself", ErrNoSerializer, fullName)
		}
		return f.Validate(typename.FullName(underlying), tops)
	}
	if _, ok := f.registered[fullName]; ok {
		return nil
	}
	if f.isTargetType(fullName) {
		return fmt.Errorf("%w: %v; add it with AddStruct/AddDefinedType, or name an existing codec with genopts.WithSerializer", ErrNoSerializer, fullName)
	}
	if isStdlibType(fullName) {
		return fmt.Errorf("%w: %v; standard-library types need a built-in mapping or an explicit AddDefinedType in the target package", ErrNoSerializer, fullName)
	}
	return nil
}

// isTargetType reports whether fullName belongs to the package being generated.
func (f SerializerFns) isTargetType(fullName typename.FullName) bool {
	prefix := string(f.gopts.Package) + "."
	return strings.HasPrefix(string(fullName), prefix)
}

// isStdlibType reports whether fullName names a type in a standard-library
// package that cannot contain generated code.
func isStdlibType(fullName typename.FullName) bool {
	name := string(fullName)
	dot := strings.IndexByte(name, '.')
	if dot <= 0 {
		return false
	}
	switch name[:dot] {
	case "time", "os", "net", "crypto", "sync", "reflect", "unsafe", "runtime",
		"encoding", "math", "io", "bytes", "strings", "sort", "errors", "flag",
		"context", "log", "regexp", "strconv", "unicode", "hash", "database":
		return true
	}
	return false
}

// Val is the name of the value parameter in generated methods.
func (f SerializerFns) Val(tp any) string {
	return "v"
}

// Type returns the name of the generated serializer type.
//
// It is the serializer variable's name with a lower-case first letter, so the
// variable and the type it holds read as one thing: Foo's serializer is the
// variable FooBinco of type fooBinco.
//
// An unexported type breaks that rule, because its variable is already
// lower-case: statsRecord's serializer variable is statsRecordBinco, and the
// lower-cased type name would be statsRecordBinco again - two declarations of
// one identifier, which does not compile. The type takes SuffixImpl in that
// case, so a package can generate serializers for its own unexported records
// without renaming them or supplying a name for each one.
func (f SerializerFns) Type(fullName typename.FullName) (string, error) {
	v, err := f.Var(fullName)
	if err != nil {
		return "", err
	}
	name := f.lowerFirst(v)
	if name == v {
		name += SuffixImpl
	}
	return name, nil
}

// SchemaVar is the name of the generated constant that identifies the wire
// layout of a struct. It is built from the codec name rather than from the
// relative type name, because a relative name of a foreign type contains a
// package qualifier ("pkg.Foo") and is not a valid identifier.
func (f SerializerFns) SchemaVar(fullName typename.FullName) (string, error) {
	name, err := f.codecName(fullName)
	if err != nil {
		return "", err
	}
	return name + "SchemaFingerprint", nil
}

// TypeVar returns the name of the generated identifier constant.
func (f SerializerFns) TypeVar(fullName typename.FullName) (string, error) {
	name, err := f.codecName(fullName)
	if err != nil {
		return "", err
	}
	return name + SuffixType, nil
}

// TypedVar returns the name of the generated typed serializer.
func (f SerializerFns) TypedVar(fullName typename.FullName) (string, error) {
	name, err := f.codecName(fullName)
	if err != nil {
		return "", err
	}
	return name + SuffixTypedBinco, nil
}

// Var returns the name of the generated serializer variable.
func (f SerializerFns) Var(name typename.FullName) (string, error) {
	codec, err := f.codecName(name)
	if err != nil {
		return "", err
	}
	return codec + SuffixBinco, nil
}

// NewSerializerFns prepares the naming helpers for one generator run.
func NewSerializerFns(converter cnvtr.TypeNameConverter,
	builder TypeBuilder,
	foreignTypes map[typename.FullName]struct{},
	utilFns TmplFns,
	gopts genopts.Options,
) (SerializerFns, error) {
	return newSerializerFns(converter, builder, foreignTypes, nil, utilFns, gopts)
}

// newSerializerFns is NewSerializerFns with the registry the generator shares
// with its Add* methods.
func newSerializerFns(converter cnvtr.TypeNameConverter,
	builder TypeBuilder,
	foreignTypes map[typename.FullName]struct{},
	registered map[typename.FullName]struct{},
	utilFns TmplFns,
	gopts genopts.Options,
) (SerializerFns, error) {
	if registered == nil {
		registered = map[typename.FullName]struct{}{}
	}
	serializerNames := map[typename.FullName]string{}
	for t, serializerName := range gopts.SerializerNames {
		cname, err := typename.TypeCompleteName(t)
		if err != nil {
			return SerializerFns{}, err
		}
		fullName, err := converter.ConvertToFullName(cname)
		if err != nil {
			return SerializerFns{}, err
		}
		serializerNames[fullName] = serializerName
		registered[fullName] = struct{}{}
	}

	return SerializerFns{
		converter:       converter,
		builder:         builder,
		foreignTypes:    foreignTypes,
		registered:      registered,
		serializerNames: serializerNames,
		names:           map[string]typename.FullName{},
		utilFns:         utilFns,
		gopts:           gopts,
	}, nil
}

// TypeBuilder turns reflect types into the specifications the templates consume.
type TypeBuilder interface {
	BuildDefinedType(t reflect.Type, tops tpopts.Options) (spec.DefinedType, error)
	BuildAnonType(name typename.FullName, topts tpopts.Options) (
		spec.AnonType, bool, error)
}

// The suffixes appended to a type name: SuffixBinco for a serializer, SuffixTypedBinco for a typed serializer, SuffixType for a type identifier and SuffixImpl for the unexported serializer type of a type whose own name is already unexported.
const (
	SuffixBinco      = "Binco"
	SuffixTypedBinco = "TypedBinco"
	SuffixType       = "Type"
	SuffixImpl       = "Impl"
)
