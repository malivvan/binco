package gen

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"
)

// SerializerFns answers the naming questions the templates ask: how a serializer, a typed serializer or a type identifier is named, and which codec a Go type maps to.
//
// Every method that can fail returns an error instead of panicking. The
// templates propagate it and Generate wraps it, so a bad name is reported with
// the type that caused it.
type SerializerFns struct {
	converter       TypeNameConverter
	builder         TypeBuilder
	foreignTypes    map[FullName]struct{}
	registered      map[FullName]struct{}
	serializerNames map[FullName]string
	usedNames       map[string]FullName
	utilFns         TemplateFns
	gopts           GeneratorConfig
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
// Two types with the same name in different packages would otherwise collapse
// into one serializer. The name is checked instead: a collision names both types
// and asks for an explicit name through WithSerializer.
func (f SerializerFns) codecName(name FullName) (string, error) {
	if serializerName, pst := f.serializerNames[name]; pst {
		return serializerName, nil
	}
	var (
		rname string
		err   error
	)
	if _, pst := f.foreignTypes[name]; pst {
		rname = string(RelativeName(name.TypeName()).WithoutTypeParams())
	} else {
		var rel RelativeName
		rel, err = f.converter.ConvertToRelativeName(name)
		if err != nil {
			return "", err
		}
		rname = rel.WithoutTypeParams()
	}
	if f.usedNames != nil {
		if other, dup := f.usedNames[rname]; dup && other != name {
			return "", fmt.Errorf("%w: %s and %s would both be generated as %q; give one of them a name with WithSerializer",
				ErrNameCollision, other, name, rname)
		}
		f.usedNames[rname] = name
	}
	return rname, nil
}

// MapOpts renders the config of a map serializer.
func (f SerializerFns) MapOpts(anonType AnonType, opts GeneratorConfig) (string, error) {
	var (
		fields   []string
		keyType  RelativeName
		elemType RelativeName
		err      error
	)
	if keyType, err = f.converter.ConvertToRelativeName(anonType.KeyType); err != nil {
		return "", err
	}
	if elemType, err = f.converter.ConvertToRelativeName(anonType.ElemType); err != nil {
		return "", err
	}
	if anonType.LenSerializer != "" && anonType.LenSerializer != "nil" {
		fields = append(fields, "LenSerializer: "+f.codecExpr(anonType.LenSerializer, opts))
	}
	if anonType.LenVl != "" && anonType.LenVl != "nil" {
		fields = append(fields, "LenValidator: "+anonType.LenVl)
	}
	if anonType.KeyVl != "" && anonType.KeyVl != "nil" {
		fields = append(fields, "KeyValidator: "+anonType.KeyVl)
	}
	if anonType.ElemVl != "" && anonType.ElemVl != "nil" {
		fields = append(fields, "ValueValidator: "+anonType.ElemVl)
	}
	return fmt.Sprintf("&%s.MapConfig[%v, %v]{%s}", f.codecPkg(opts), keyType, elemType,
		strings.Join(fields, ", ")), nil
}

// SliceOpts renders the config of a slice serializer.
func (f SerializerFns) SliceOpts(anonType AnonType, opts GeneratorConfig) (string, error) {
	var (
		fields   []string
		elemType RelativeName
		err      error
	)
	if elemType, err = f.converter.ConvertToRelativeName(anonType.ElemType); err != nil {
		return "", err
	}
	if anonType.LenSerializer != "" && anonType.LenSerializer != "nil" {
		fields = append(fields, "LenSerializer: "+f.codecExpr(anonType.LenSerializer, opts))
	}
	if anonType.LenVl != "" && anonType.LenVl != "nil" {
		fields = append(fields, "LenValidator: "+anonType.LenVl)
	}
	if anonType.ElemVl != "" && anonType.ElemVl != "nil" {
		fields = append(fields, "ElemValidator: "+anonType.ElemVl)
	}
	return fmt.Sprintf("&%s.SliceConfig[%v]{%s}", f.codecPkg(opts), elemType, strings.Join(fields, ", ")), nil
}

// ByteSliceOpts renders the config of a byte slice serializer.
func (f SerializerFns) ByteSliceOpts(anonType AnonType, opts GeneratorConfig) (string, error) {
	var fields []string
	if anonType.LenSerializer != "" && anonType.LenSerializer != "nil" {
		fields = append(fields, "LenSerializer: "+f.codecExpr(anonType.LenSerializer, opts))
	}
	if anonType.LenVl != "" && anonType.LenVl != "nil" {
		fields = append(fields, "LenValidator: "+anonType.LenVl)
	}
	return fmt.Sprintf("&%s.BytesConfig{%s}", f.codecPkg(opts), strings.Join(fields, ", ")), nil
}

// ArrayOpts renders the config of an array serializer.
func (f SerializerFns) ArrayOpts(anonType AnonType, opts GeneratorConfig) (string, error) {
	var (
		fields   []string
		elemType RelativeName
		err      error
	)
	if elemType, err = f.converter.ConvertToRelativeName(anonType.ElemType); err != nil {
		return "", err
	}
	if anonType.LenSerializer != "" && anonType.LenSerializer != "nil" {
		fields = append(fields, "LenSerializer: "+f.codecExpr(anonType.LenSerializer, opts))
	}
	if anonType.ElemVl != "" && anonType.ElemVl != "nil" {
		fields = append(fields, "ElemValidator: "+anonType.ElemVl)
	}
	return fmt.Sprintf("&%s.ArrayConfig[%v]{%s}", f.codecPkg(opts), elemType, strings.Join(fields, ", ")), nil
}

// StringOpts renders the config of a string serializer.
func (f SerializerFns) StringOpts(anonData AnonType, opts GeneratorConfig) (string, error) {
	var fields []string
	if anonData.LenSerializer != "" && anonData.LenSerializer != "nil" {
		fields = append(fields, "LenSerializer: "+f.codecExpr(anonData.LenSerializer, opts))
	}
	if anonData.LenVl != "" && anonData.LenVl != "nil" {
		fields = append(fields, "LenValidator: "+anonData.LenVl)
	}
	return fmt.Sprintf("&%s.StringConfig{%s}", f.codecPkg(opts), strings.Join(fields, ", ")), nil
}

// FieldData builds the data one field template renders.
func (f SerializerFns) FieldData(structType StructType,
	fieldType FieldType, index int, opts GeneratorConfig) FieldTemplateData {
	pipe := FieldTemplateData{
		Val:         f.Val(structType),
		FieldsCount: len(structType.SerializedFields()),
		Field:       fieldType,
		Index:       index,
		Gops:        opts,
	}
	// index is the position among serialized fields; the options are indexed by
	// the position in the struct, which fieldType.Index carries.
	if len(structType.Sops.Fields) > 0 && fieldType.Index < len(structType.Sops.Fields) {
		pipe.Tops = structType.Sops.Fields[fieldType.Index].typeConfig()
	}
	return pipe
}

// RelName returns the name the generated file uses for a type.
func (f SerializerFns) RelativeName(name FullName) (string, error) {
	rname, err := f.converter.ConvertToRelativeName(name)
	if err != nil {
		return "", err
	}
	return string(rname), nil
}

// Elem returns the serializer expression for the element type of a container.
func (f SerializerFns) Elem(anonType AnonType, opts GeneratorConfig) (string, error) {
	return f.SerializerOf(anonType.ElemType, TypeConfig{}, opts)
}

// Key returns the serializer expression for the key type of a map.
func (f SerializerFns) Key(anonType AnonType, opts GeneratorConfig) (string, error) {
	return f.SerializerOf(anonType.KeyType, TypeConfig{}, opts)
}

// Of returns the expression that usedNames the serializer of a type.
func (f SerializerFns) SerializerOf(fullName FullName, tops TypeConfig,
	opts GeneratorConfig,
) (string, error) {
	anonType, ok, err := f.builder.BuildAnonType(fullName, tops)
	if err != nil {
		return "", fmt.Errorf("cannot get a serializer for %v: %w", fullName, err)
	}
	if ok {
		return string(anonType.SerializerName) + formatSuffix(opts.Wire), nil
	}
	var (
		serializerName string
		rules          map[string]codecRef
	)

	switch {
	case opts.Wire:
		rules = crossRules(tops, true)
	case opts.Mode == ModeHybrid:
		rules = hybridRules(tops, opts)
	case opts.Mode == ModeUnsafe:
		rules = nativeRules(tops, opts)
	default:
		rules = crossRules(tops, false)
	}
	ref, pst := rules[string(fullName)]
	if !pst {
		return f.SerializerVar(fullName, opts.Wire)
	}
	switch fullName {
	case "int", "int64", "int32", "int16", "int8":
		serializerName = f.upperFirst(string(fullName))
		if tops.NumEncoding == NumEncodingVarintPositive {
			serializerName = "Positive" + serializerName
		}
	case "uint", "uint64", "uint32", "uint16", "uint8", "float64", "float32", "complex64", "complex128", "byte":
		serializerName = f.upperFirst(string(fullName))
	case "bool", "string":
		serializerName = f.upperFirst(string(fullName))
	case "[]byte", "[]uint8":
		serializerName = "ByteSlice"
	case "time.Time":
		serializerName = rules[timeSerializerRule].name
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
// Add* methods (or named with WithSerializer); a foreign type keeps the
// <pkg>.<Type>Codec convention, except for standard-library types that cannot
// contain generated code.
func (f SerializerFns) Validate(fullName FullName, tops TypeConfig) error {
	anonType, ok, err := f.builder.BuildAnonType(fullName, tops)
	if err != nil {
		return fmt.Errorf("cannot get a serializer for %v: %w", fullName, err)
	}
	if ok {
		if anonType.KeyType != "" {
			if err = f.Validate(anonType.KeyType, TypeConfig{}); err != nil {
				return err
			}
		}
		if anonType.ElemType != "" {
			if err = f.Validate(anonType.ElemType, TypeConfig{}); err != nil {
				return err
			}
		}
		return nil
	}
	if _, ok := crossRules(tops, false)[string(fullName)]; ok {
		return nil
	}
	if underlying, ok := stdlibDefinedTypes[string(fullName)]; ok {
		if underlying == string(fullName) {
			return fmt.Errorf("%w: %v maps to itself", ErrNoSerializer, fullName)
		}
		return f.Validate(FullName(underlying), tops)
	}
	if _, ok := f.registered[fullName]; ok {
		return nil
	}
	if f.isTargetType(fullName) {
		return fmt.Errorf("%w: %v; add it with AddStruct/AddDefinedType, or name an existing codec with WithSerializer", ErrNoSerializer, fullName)
	}
	if isStdlibType(fullName) {
		return fmt.Errorf("%w: %v; standard-library types need a built-in mapping or an explicit AddDefinedType in the target package", ErrNoSerializer, fullName)
	}
	return nil
}

// isTargetType reports whether fullName belongs to the package being generated.
func (f SerializerFns) isTargetType(fullName FullName) bool {
	prefix := string(f.gopts.Package) + "."
	return strings.HasPrefix(string(fullName), prefix)
}

// isStdlibType reports whether fullName usedNames a type in a standard-library
// package that cannot contain generated code.
func isStdlibType(fullName FullName) bool {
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
// variable FooCodec of type fooCodec.
//
// An unexported type breaks that rule, because its variable is already
// lower-case: statsRecord's serializer variable is statsRecordCodec, and the
// lower-cased type name would be statsRecordCodec again - two declarations of
// one identifier, which does not compile. The type takes SuffixImpl in that
// case, so a package can generate serializers for its own unexported records
// without renaming them or supplying a name for each one.
func (f SerializerFns) SerializerType(fullName FullName, wire bool) (string, error) {
	v, err := f.SerializerVar(fullName, wire)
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
func (f SerializerFns) SchemaVar(fullName FullName) (string, error) {
	name, err := f.codecName(fullName)
	if err != nil {
		return "", err
	}
	return name + "Hash", nil
}

// Var returns the name of the generated serializer variable.
func (f SerializerFns) SerializerVar(name FullName, wire bool) (string, error) {
	codec, err := f.codecName(name)
	if err != nil {
		return "", err
	}
	return codec + formatSuffix(wire) + SuffixCodec, nil
}

// NewSerializerFns prepares the naming helpers for one generator run.
func NewSerializerFns(converter TypeNameConverter,
	builder TypeBuilder,
	foreignTypes map[FullName]struct{},
	utilFns TemplateFns,
	conf *GeneratorConfig,
) (SerializerFns, error) {
	return newSerializerFns(converter, builder, foreignTypes, nil, utilFns, configOf(conf))
}

// newSerializerFns is NewSerializerFns with the registry the generator shares
// with its Add* methods.
func newSerializerFns(converter TypeNameConverter,
	builder TypeBuilder,
	foreignTypes map[FullName]struct{},
	registered map[FullName]struct{},
	utilFns TemplateFns,
	gopts GeneratorConfig,
) (SerializerFns, error) {
	if registered == nil {
		registered = map[FullName]struct{}{}
	}
	serializerNames := map[FullName]string{}
	for t, serializerName := range gopts.SerializerNames {
		cname, err := TypeCompleteName(t)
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
		usedNames:       map[string]FullName{},
		utilFns:         utilFns,
		gopts:           gopts,
	}, nil
}

// TypeBuilder turns reflect types into the specifications the templates consume.
type TypeBuilder interface {
	BuildDefinedType(t reflect.Type, tops TypeConfig) (DefinedType, error)
	BuildAnonType(name FullName, topts TypeConfig) (
		AnonType, bool, error)
}

// The suffixes appended to a type name: SuffixCodec for a serializer and SuffixImpl for the unexported serializer type of a type whose own name is already unexported.
const (
	SuffixCodec = "Codec"
	SuffixImpl  = "Impl"
)

// codecPkg is the import qualifier of the codec packages for one format.
func (f SerializerFns) codecPkg(opts GeneratorConfig) string {
	if opts.Wire {
		return "wpkgcodec"
	}
	return "pkgbyte"
}

// CodecPkg is the import qualifier of the codec packages for one format.
func (f SerializerFns) CodecPkg(opts GeneratorConfig) string {
	return f.codecPkg(opts)
}

// codecExpr qualifies the built-in codec expressions a config carries. A
// user-supplied expression is returned unchanged.
func (f SerializerFns) codecExpr(expr string, opts GeneratorConfig) string {
	for _, group := range []string{"varint", "scalar", "values"} {
		prefix := group + "."
		if !strings.HasPrefix(expr, prefix) {
			continue
		}
		return codecPackage(group, opts.Wire) + "." + strings.TrimPrefix(expr, prefix)
	}
	return expr
}
