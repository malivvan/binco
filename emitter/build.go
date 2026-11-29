package emitter

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// This file turns reflect types into the specifications the templates render.
//
// It validates that a type can be declared at all (a defined type is not a
// struct, a struct is not an interface, and so on), derives the names the
// templates need, and collects the anonymous serializers that a struct or a
// defined type requires because one of its fields is a container or a pointer.

// Builder converts reflect types into the specifications the templates render.
type Builder struct {
	converter NameConverter
	gops      GeneratorOptions
}

func (b Builder) notInterfaceError(t reflect.Type) error {
	switch {
	case IsDefinedBasic(t):
		return NewUnexpectedDefinedTypeError(t)
	case IsDefinedStruct(t):
		return NewUnexpectedStructTypeError(t)
	default:
		return NewUnsupportedTypeError(t)
	}
}

func (b Builder) notStructError(t reflect.Type) error {
	switch {
	case IsDefinedBasic(t):
		return NewUnexpectedDefinedTypeError(t)
	case IsDefinedNonEmptyInterface(t):
		return NewUnexpectedInterfaceTypeError(t)
	default:
		return NewUnsupportedTypeError(t)
	}
}

func (b Builder) notDefinedTypeError(t reflect.Type) error {
	switch {
	case IsDefinedStruct(t):
		return NewUnexpectedStructTypeError(t)
	case IsDefinedNonEmptyInterface(t):
		return NewUnexpectedInterfaceTypeError(t)
	default:
		return NewUnsupportedTypeError(t)
	}
}

func (b Builder) parseVersions(vops VersionOptions) ([]FullName, error) {
	versions := make([]FullName, len(vops.Versions))
	for i, version := range vops.Versions {
		name, err := b.parseTypeName(version.Type)
		if err != nil {
			return nil, err
		}
		versions[i] = name
	}
	return versions, nil
}

func (b Builder) parseImpls(iops InterfaceOptions) ([]FullName, error) {
	impls := make([]FullName, len(iops.Impls))
	for i, impl := range iops.Impls {
		name, err := b.parseTypeName(impl)
		if err != nil {
			return nil, err
		}
		impls[i] = name
	}
	return impls, nil
}

func (b Builder) parseFieldNames(t reflect.Type) ([]FullName, error) {
	fieldNames := make([]FullName, t.NumField())
	for i := range t.NumField() {
		name, err := b.parseTypeName(t.Field(i).Type)
		if err != nil {
			return nil, err
		}
		fieldNames[i] = name
	}
	return fieldNames, nil
}

func (b Builder) parseUnderlyingTypeName(t reflect.Type) (FullName, error) {
	// BuildDefinedType has already checked that t is a defined basic type, and
	// every basic type has an underlying name.
	cname, _ := BaseTypeCompleteName(t)
	return b.converter.ConvertToFullName(cname)
}

func (b Builder) parseTypeName(t reflect.Type) (FullName, error) {
	cname, err := TypeCompleteName(t)
	if err != nil {
		return "", err
	}
	return b.converter.ConvertToFullName(cname)
}

func (b Builder) makeFields(t reflect.Type, fieldNames []FullName) []FieldType {
	fields := make([]FieldType, len(fieldNames))
	for i := range fieldNames {
		fields[i] = FieldType{
			FullName:  fieldNames[i],
			FieldName: t.Field(i).Name,
			Index:     i,
			Gops:      b.gops,
		}
	}
	return fields
}

func (b Builder) checkFields(t reflect.Type, sops StructOptions) (
	err error,
) {
	if len(sops.Fields) == 0 {
		return
	}
	var (
		want   = t.NumField()
		actual = len(sops.Fields)
	)
	if actual != want {
		err = NewWrongFieldsCountError(want)
	}
	return
}

// CollectAnonTypes records the anonymous serializers a type name needs.
func (b Builder) CollectAnonTypes(name FullName,
	m map[AnonSerializerName]AnonType,
	tops TypeOptions,
) (err error) {
	if err = validateTypeOptions(tops); err != nil {
		return
	}
	op := NewCollectAnonOp(m, b.converter)
	return Scan(Config{}, name, op, tops)
}

// UsesAny reports whether the type name mentions the empty interface.
//
// A type that holds any needs the interface serializer declared by
// RegisterInterface(reflect.TypeFor[any](), ...). A name the scanner cannot
// parse reports false; the caller's own scan reports that error.
func (b Builder) UsesAny(name FullName) bool {
	return usesAnyName(name)
}

// BuildAnonType returns the anonymous serializer a type name needs, if any.
func (b Builder) BuildAnonType(name FullName, tops TypeOptions) (
	anonType AnonType, ok bool, err error) {
	if err = validateTypeOptions(tops); err != nil {
		return
	}
	op := NewMakeAnonOp(b.converter)

	if err = Scan(Config{}, name, op, tops); err != nil {
		if err != ErrStop {
			return
		}
		err = nil
	}
	anonType, ok = op.AnonType()
	return
}

// BuildTimeType describes a defined type that wraps time.Time.
func (b Builder) BuildTimeType(t reflect.Type, uops UnderlyingTimeOptions,
	validator string,
) (definedType DefinedType, err error) {
	if !IsDefinedStruct(t) {
		err = NewNotStructError(t)
		return
	}
	timeType := reflect.TypeFor[time.Time]()
	if !t.ConvertibleTo(timeType) || !timeType.ConvertibleTo(t) {
		err = NewNotTimeUnderlyingError(t)
		return
	}
	var tops TypeOptions
	ApplyTypeOptions(&tops,
		WithTimeUnit(uops.TimeUnit),
		WithTypeValidator(validator),
	)
	if err = validateTypeOptions(tops); err != nil {
		return
	}

	name, err := b.parseTypeName(t)
	if err != nil {
		return definedType, err
	}
	definedType.FullName = name
	definedType.UnderlyingTypeName = "time.Time"
	definedType.Tops = tops
	definedType.Gops = b.gops
	return
}

// BuildVersionedType describes a type with several versions.
func (b Builder) BuildVersionedType(t reflect.Type, vops VersionOptions) (
	versionedType VersionedType, err error,
) {
	if !IsDefined(t) {
		err = b.notInterfaceError(t)
		return
	}
	typeName, err := b.parseTypeName(t)
	if err != nil {
		return versionedType, err
	}
	versions, err := b.parseVersions(vops)
	if err != nil {
		return versionedType, err
	}
	for _, version := range vops.Versions {
		if err = ValidateExpr("migration", version.Migration); err != nil {
			return
		}
	}
	versionedType.FullName = typeName
	versionedType.Versions = versions
	versionedType.Vops = vops
	versionedType.Gops = b.gops
	return
}

// BuildInterfaceType describes an interface and its implementations.
func (b Builder) BuildInterfaceType(t reflect.Type, iops InterfaceOptions) (
	interfaceType InterfaceType, err error,
) {
	if !IsDefinedInterface(t) && !IsAny(t) {
		err = b.notInterfaceError(t)
		return
	}
	if IsAny(t) && len(iops.Impls) == 0 {
		err = NewAnyWithoutImplsError()
		return
	}
	typeName, err := b.parseTypeName(t)
	if err != nil {
		return interfaceType, err
	}
	impls, err := b.parseImpls(iops)
	if err != nil {
		return interfaceType, err
	}
	interfaceType.FullName = typeName
	interfaceType.Impls = impls
	interfaceType.Iops = iops
	interfaceType.Gops = b.gops
	return
}

// BuildTyped describes the typed serializer of a type.
func (b Builder) BuildTyped(t reflect.Type) (
	tp Type, err error,
) {
	if !IsDefinedBasic(t) && !IsDefinedStruct(t) &&
		!IsDefinedNonEmptyInterface(t) {
		err = NewUnsupportedTypeError(t)
		return
	}
	tp.FullName, err = b.parseTypeName(t)
	tp.Gops = b.gops
	return
}

// BuildStructType describes a struct, its fields and its schema fingerprint.
func (b Builder) BuildStructType(t reflect.Type, sops StructOptions) (
	structType StructType, err error,
) {
	if !IsDefinedStruct(t) {
		err = b.notStructError(t)
		return
	}
	if err = b.checkFields(t, sops); err != nil {
		return
	}
	if err = ValidateExpr("struct validator", sops.Validator); err != nil {
		return
	}
	for i := range sops.Fields {
		if err = validateTypeOptions(sops.Fields[i].Type); err != nil {
			return
		}
	}
	if err = b.checkUnexported(t); err != nil {
		return
	}
	typeName, err := b.parseTypeName(t)
	if err != nil {
		return structType, err
	}
	fieldNames, err := b.parseFieldNames(t)
	if err != nil {
		return structType, err
	}
	structType.FullName = typeName
	structType.Fields = b.makeFields(t, fieldNames)
	structType.Sops = sops
	structType.Gops = b.gops
	structType.Fingerprint = schemaFingerprint(structType.Fields)
	return
}

// checkUnexported rejects a foreign struct with unexported fields.
//
// Generated code lives in the target package, so it cannot read or write an
// unexported field of a struct declared elsewhere. Catching it here reports the
// type that cannot be generated instead of failing later with a compile error
// inside the generated file.
func (b Builder) checkUnexported(t reflect.Type) error {
	if t.PkgPath() == string(b.gops.PkgPath) {
		return nil
	}
	for i := range t.NumField() {
		if name := t.Field(i).Name; !t.Field(i).IsExported() {
			return fmt.Errorf("%v has the unexported field %q; a struct from another package can only be generated when every field is exported", t, name)
		}
	}
	return nil
}

// schemaFingerprint hashes the field names and wire types in declaration order.
func schemaFingerprint(fields []FieldType) string {
	var b strings.Builder
	for _, f := range fields {
		b.WriteString(f.FieldName)
		b.WriteByte(':')
		b.WriteString(string(f.FullName))
		b.WriteByte('\n')
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// BuildDefinedType describes a defined type and its underlying type.
func (b Builder) BuildDefinedType(t reflect.Type, tops TypeOptions) (
	definedTime DefinedType, err error) {
	if !IsDefinedBasic(t) {
		err = b.notDefinedTypeError(t)
		return
	}
	if err = validateTypeOptions(tops); err != nil {
		return
	}
	typeName, err := b.parseTypeName(t)
	if err != nil {
		return definedTime, err
	}
	underlyingTypeName, err := b.parseUnderlyingTypeName(t)
	if err != nil {
		return definedTime, err
	}
	definedTime.FullName = typeName
	definedTime.UnderlyingTypeName = underlyingTypeName
	definedTime.Tops = tops
	definedTime.Gops = b.gops
	return
}

// NewBuilder returns a builder that names types through converter.
func NewBuilder(converter NameConverter, gops GeneratorOptions) Builder {
	return Builder{converter, gops}
}

// NameConverter rewrites Go type names so that the generated code refers to them correctly.
type NameConverter interface {
	ConvertToFullName(cname CompleteName) (fname FullName, err error)
	ConvertToRelativeName(fname FullName) (rname RelativeName, err error)
}

// validateTypeOptions rejects validator expressions that are not Go expressions.
//
// The expressions are copied into generated source, so checking them here keeps
// the failure next to the option that caused it.
func validateTypeOptions(tops TypeOptions) (err error) {
	for _, item := range []struct {
		option string
		expr   string
	}{
		{"validator", tops.Validator},
		{"length validator", tops.LenValidator},
		{"element validator", tops.ElemValidator},
		{"key validator", tops.KeyValidator},
	} {
		if err = ValidateExpr(item.option, item.expr); err != nil {
			return
		}
	}
	return
}
