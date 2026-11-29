package gen

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"reflect"
	"strconv"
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
	gopts     GeneratorConfig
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

func (b Builder) parseVersions(vops VersionConfig) ([]FullName, error) {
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

func (b Builder) parseImpls(iops InterfaceConfig) ([]FullName, error) {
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
			Gops:      b.gopts,
		}
	}
	return fields
}

func (b Builder) checkFields(t reflect.Type, sops StructConfig) (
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
	tops TypeConfig,
) (err error) {
	if err = validateTypeConfig(tops); err != nil {
		return
	}
	op := NewCollectAnonOp(m, b.converter)
	return Scan(ScanConfig{}, name, op, tops)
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
func (b Builder) BuildAnonType(name FullName, tops TypeConfig) (
	anonType AnonType, ok bool, err error) {
	if err = validateTypeConfig(tops); err != nil {
		return
	}
	op := NewMakeAnonOp(b.converter)

	if err = Scan(ScanConfig{}, name, op, tops); err != nil {
		if err != ErrStop {
			return
		}
		err = nil
	}
	anonType, ok = op.AnonType()
	return
}

// BuildTimeType describes a defined type that wraps time.Time.
func (b Builder) BuildTimeType(t reflect.Type, sops StructConfig,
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
	tops := TypeConfig{Validator: sops.Validator}
	if sops.UnderlyingTime != nil {
		tops.TimeUnit = sops.UnderlyingTime.Unit
	}
	if err = validateTypeConfig(tops); err != nil {
		return
	}

	name, err := b.parseTypeName(t)
	if err != nil {
		return definedType, err
	}
	definedType.FullName = name
	definedType.UnderlyingTypeName = "time.Time"
	definedType.Tops = tops
	definedType.Gops = b.gopts
	return
}

// BuildVersionedType describes a type with several versions.
func (b Builder) BuildVersionedType(t reflect.Type, vops VersionConfig) (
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
	versionedType.Gops = b.gopts
	return
}

// BuildInterfaceType describes an interface and its implementations.
func (b Builder) BuildInterfaceType(t reflect.Type, iops InterfaceConfig) (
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
	interfaceType.Gops = b.gopts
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
	tp.Gops = b.gopts
	return
}

// BuildStructType describes a struct, its fields and its schema fingerprint.
func (b Builder) BuildStructType(t reflect.Type, sops StructConfig) (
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
		if err = validateTypeConfig(sops.Fields[i].typeConfig()); err != nil {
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
	structType.Gops = b.gopts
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
	if t.PkgPath() == string(b.gopts.PkgPath) {
		return nil
	}
	for i := range t.NumField() {
		if name := t.Field(i).Name; !t.Field(i).IsExported() {
			return fmt.Errorf("%v has the unexported field %q; a struct from another package can only be generated when every field is exported", t, name)
		}
	}
	return nil
}

// schemaFingerprint hashes the field names and stream types in declaration order.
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
func (b Builder) BuildDefinedType(t reflect.Type, tops TypeConfig) (
	definedTime DefinedType, err error) {
	if !IsDefinedBasic(t) {
		err = b.notDefinedTypeError(t)
		return
	}
	if err = validateTypeConfig(tops); err != nil {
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
	definedTime.Gops = b.gopts
	return
}

// NewBuilder returns a builder that names types through converter; a nil conf
// selects every default.
func NewBuilder(converter NameConverter, conf *GeneratorConfig) Builder {
	return Builder{converter, configOf(conf)}
}

// NameConverter rewrites Go type names so that the generated code refers to them correctly.
type NameConverter interface {
	ConvertToFullName(cname CompleteName) (fname FullName, err error)
	ConvertToRelativeName(fname FullName) (rname RelativeName, err error)
}

// validateTypeConfig rejects validator expressions that are not Go expressions.
//
// The expressions are copied into generated source, so checking them here keeps
// the failure next to the option that caused it.
func validateTypeConfig(tops TypeConfig) (err error) {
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

// CollectAnonOp walks a type name and records every anonymous serializer the generator must declare.
type CollectAnonOp struct {
	m             map[AnonSerializerName]AnonType
	firstAnonType *AnonType
	converter     NameConverter
}

func (o *CollectAnonOp) validatorExpr(name FullName, vl string) (string, error) {
	relName, err := o.converter.ConvertToRelativeName(name)
	if err != nil {
		return "", err
	}
	return "binco.ValidatorFn[" + string(relName) + "](" + vl + ")", nil
}

func (o *CollectAnonOp) putToMap(anonType AnonType) {
	if o.firstAnonType == nil {
		o.firstAnonType = &anonType
	}
	o.m[anonType.SerializerName] = anonType
}

func (o *CollectAnonOp) makeMapType(t TypeInfo[FullName],
	tops TypeConfig,
) (d AnonType, ok bool, err error) {
	if usesAnyName(t.KeyType) {
		return d, false, NewAnyMapKeyError()
	}
	var (
		lenSerializer = "nil"
		lenVl         = "nil"
		keyVl         = "nil"
		elemVl        = "nil"
	)
	if tops.LenEncoding != NumEncodingUndefined {
		lenSerializer = tops.LenEncoding.LenSerializer()
	}
	if tops.LenValidator != "" {
		if lenVl, err = o.validatorExpr("int", tops.LenValidator); err != nil {
			return d, false, err
		}
	}
	if tops.KeyValidator != "" {
		if keyVl, err = o.validatorExpr(t.KeyType, tops.KeyValidator); err != nil {
			return d, false, err
		}
	}
	if tops.ElemValidator != "" {
		if elemVl, err = o.validatorExpr(t.ElemType, tops.ElemValidator); err != nil {
			return d, false, err
		}
	}
	return AnonType{
		SerializerName: hashedName(AnonKindMap, t, tops),
		Kind:           AnonKindMap,
		LenSerializer:  lenSerializer,
		LenVl:          lenVl,
		KeyType:        t.KeyType,
		KeyVl:          keyVl,
		ElemType:       t.ElemType,
		ElemVl:         elemVl,
	}, true, nil
}

func (o *CollectAnonOp) makeSliceType(t TypeInfo[FullName],
	tops TypeConfig) (d AnonType, ok bool, err error) {
	var (
		lenSerializer = "nil"
		lenVl         = "nil"
		elemVl        = "nil"
	)
	if tops.LenEncoding != NumEncodingUndefined {
		lenSerializer = tops.LenEncoding.LenSerializer()
	}
	if tops.LenValidator != "" {
		if lenVl, err = o.validatorExpr("int", tops.LenValidator); err != nil {
			return d, false, err
		}
	}
	if tops.ElemValidator != "" {
		if elemVl, err = o.validatorExpr(t.ElemType, tops.ElemValidator); err != nil {
			return d, false, err
		}
	}
	return AnonType{
		SerializerName: hashedName(AnonKindSlice, t, tops),
		Kind:           AnonKindSlice,
		LenSerializer:  lenSerializer,
		LenVl:          lenVl,
		ElemType:       t.ElemType,
		ElemVl:         elemVl,
	}, true, nil
}

func (o *CollectAnonOp) makeByteSliceType(t TypeInfo[FullName],
	tops TypeConfig,
) (d AnonType, ok bool, err error) {
	if tops.LenEncoding != NumEncodingUndefined ||
		tops.LenValidator != "" {
		var (
			lenSerializer = "nil"
			lenVl         = "nil"
		)
		if tops.LenEncoding != NumEncodingUndefined {
			lenSerializer = tops.LenEncoding.LenSerializer()
		}
		if tops.LenValidator != "" {
			if lenVl, err = o.validatorExpr("int", tops.LenValidator); err != nil {
				return d, false, err
			}
		}
		return AnonType{
			SerializerName: hashedName(AnonKindByteSlice, t, tops),
			Kind:           AnonKindByteSlice,
			LenSerializer:  lenSerializer,
			LenVl:          lenVl,
		}, true, nil
	}
	return
}

func (o *CollectAnonOp) makeArrayType(t TypeInfo[FullName],
	tops TypeConfig,
) (d AnonType, ok bool, err error) {
	var (
		lenSerializer = "nil"
		elemVl        = "nil"
	)
	if tops.LenEncoding != NumEncodingUndefined {
		lenSerializer = tops.LenEncoding.LenSerializer()
	}
	if tops.ElemValidator != "" {
		if elemVl, err = o.validatorExpr(t.ElemType, tops.ElemValidator); err != nil {
			return d, false, err
		}
	}
	return AnonType{
		SerializerName: hashedName(AnonKindArray, t, tops),
		Kind:           AnonKindArray,
		ArrType:        MakeFullName(t.Package, t.Name),
		ArrLength:      t.ArrLength,
		LenSerializer:  lenSerializer,
		ElemType:       t.ElemType,
		ElemVl:         elemVl,
	}, true, nil
}

func (o *CollectAnonOp) makePrimType(t TypeInfo[FullName],
	tops TypeConfig,
) (d AnonType, ok bool, err error) {
	if string(t.Name) == "string" {
		lenSerializer := "nil"
		if tops.LenEncoding != NumEncodingUndefined &&
			tops.LenEncoding != NumEncodingVarintPositive {
			lenSerializer = tops.LenEncoding.LenSerializer()
			ok = true
		}
		lenVl := "nil"
		if tops.LenValidator != "" {
			if lenVl, err = o.validatorExpr("int", tops.LenValidator); err != nil {
				return d, false, err
			}
			ok = true
		}
		if ok {
			return AnonType{
				SerializerName: hashedName(AnonKindString, t, tops),
				Kind:           AnonKindString,
				LenSerializer:  lenSerializer,
				LenVl:          lenVl,
			}, ok, nil
		}
	}
	return
}

func (o *CollectAnonOp) makePtrType(t TypeInfo[FullName],
	tops TypeConfig,
) (d AnonType, ok bool, err error) {
	str := t.Stars + string(MakeFullName(t.Package, t.Name))
	return AnonType{
		SerializerName: hashedName(AnonKindPtr, t, tops),
		ElemType:       FullName(stripStar(str)),
		Kind:           AnonKindPtr,
	}, true, nil
}

func (o *CollectAnonOp) processPtrType(typeInfo TypeInfo[FullName],
	tops TypeConfig) (err error) {
	d, _, _ := o.makePtrType(typeInfo, tops)
	o.putToMap(d)
	typeInfo.Stars = stripStar(typeInfo.Stars)
	return o.ProcessType(typeInfo, TypeConfig{})
}

// FirstAnonType returns the first anonymous serializer the collector met.
func (o *CollectAnonOp) FirstAnonType() *AnonType {
	return o.firstAnonType
}

// ProcessRightSquare closes a container in the scanned name.
func (o *CollectAnonOp) ProcessRightSquare() {}

// ProcessComma separates the key and element types of a map.
func (o *CollectAnonOp) ProcessComma() {}

// ProcessLeftSquare opens a container in the scanned name.
func (o *CollectAnonOp) ProcessLeftSquare() {}

// ProcessType records the anonymous serializer a type needs.
func (o *CollectAnonOp) ProcessType(typeInfo TypeInfo[FullName],
	tops TypeConfig) (err error) {
	var (
		anonType AnonType
		ok       bool
	)
	if typeInfo.Stars != "" {
		return o.processPtrType(typeInfo, tops)
	}
	// KindAny has no case on purpose: the empty interface is encoded by the
	// generated union (anyBinco), not by an anonymous container serializer.
	switch typeInfo.Kind {
	case KindPrim:
		anonType, ok, err = o.makePrimType(typeInfo, tops)
	case KindArray:
		anonType, ok, err = o.makeArrayType(typeInfo, tops)
	case KindSlice:
		if typeInfo.ElemType == "byte" || typeInfo.ElemType == "uint8" {
			anonType, ok, err = o.makeByteSliceType(typeInfo, tops)
		} else {
			anonType, ok, err = o.makeSliceType(typeInfo, tops)
		}
	case KindMap:
		anonType, ok, err = o.makeMapType(typeInfo, tops)
	}
	if err != nil {
		return err
	}
	if ok {
		o.putToMap(anonType)
	}
	return
}

// NewCollectAnonOp returns a collector that writes into m.
func NewCollectAnonOp(m map[AnonSerializerName]AnonType,
	converter NameConverter) *CollectAnonOp {
	return &CollectAnonOp{m: m, converter: converter}
}

// MakeAnonDataOp stops at the first anonymous serializer it meets, which is what a single field needs.
type MakeAnonDataOp struct {
	*CollectAnonOp
	anonType AnonType
	ok       bool
}

// AnonType returns the anonymous serializer the probe found.
func (o *MakeAnonDataOp) AnonType() (anonType AnonType, ok bool) {
	return o.anonType, o.ok
}

// ProcessType stops the scan once the first anonymous serializer is known.
func (o *MakeAnonDataOp) ProcessType(t TypeInfo[FullName],
	tops TypeConfig) (err error) {
	if err = o.CollectAnonOp.ProcessType(t, tops); err != nil {
		return
	}
	if anonType := o.FirstAnonType(); anonType != nil {
		o.anonType = *anonType
		o.ok = true
	}
	return ErrStop
}

// NewMakeAnonOp returns a probe that reports the first anonymous type of a name.
func NewMakeAnonOp(converter NameConverter) *MakeAnonDataOp {
	m := map[AnonSerializerName]AnonType{}
	return &MakeAnonDataOp{CollectAnonOp: NewCollectAnonOp(m, converter)}
}

// hashedName derives a stable, unique name from everything that changes the
// generated code of an anonymous serializer.
//
// The name keys the map of one serializer per distinct definition, so every
// dimension the templates read has to be part of it. Hashing the package of the
// length encoding was not enough: the default, varint.Int and varint.PositiveInt
// live in one package but produce different bytes. The array length was not part
// of the name at all, so [3]int and [4]int collapsed into one serializer and the
// generated code did not compile.
func hashedName(kind AnonKind, t TypeInfo[FullName],
	tops TypeConfig) AnonSerializerName {
	var b strings.Builder
	for _, part := range []string{
		kind.String(),
		string(t.Name),
		string(t.PkgPath),
		string(t.Package),
		t.Stars,
		string(t.ElemType),
		string(t.KeyType),
		t.ArrLength,
		tops.LenEncoding.LenSerializer(),
		tops.LenValidator,
		tops.ElemValidator,
		tops.KeyValidator,
	} {
		b.WriteString(part)
		b.WriteByte(0)
	}
	// SHA-256 truncated to 128 bits: the name only has to be unique and stable,
	// but md5 is flagged by every linter and offers no collision guarantee.
	sum := sha256.Sum256([]byte(b.String()))
	return AnonSerializerName(kind.String() + IdentifierEncoding.EncodeToString(sum[:16]))
}

// stripStar removes one leading star.
func stripStar(s string) string {
	return strings.TrimPrefix(s, "*")
}

// ErrStop tells the scanner to stop: the probe already has its answer.
var ErrStop = errors.New("stop")

// anyProbe records whether a scanned name mentions the empty interface.
type anyProbe struct{ saw bool }

func (p *anyProbe) ProcessType(t TypeInfo[FullName],
	tops TypeConfig,
) error {
	if t.Kind == KindAny {
		p.saw = true
	}
	return nil
}

func (p *anyProbe) ProcessLeftSquare()  {}
func (p *anyProbe) ProcessComma()       {}
func (p *anyProbe) ProcessRightSquare() {}

// usesAnyName reports whether name mentions the empty interface anywhere.
func usesAnyName(name FullName) bool {
	p := &anyProbe{}
	_ = Scan(ScanConfig{}, name, p, TypeConfig{})
	return p.saw
}

// IdentifierEncoding replaces the characters that base64 shares with Go syntax, so a hash can be used in an identifier.
var IdentifierEncoding = keywordEncoding{
	PlusSign:  "Σ",
	SlashSign: "Δ",
	EqualSign: "Ξ",
}

// keywordEncoding is the replacement set for base64 output.
type keywordEncoding struct {
	PlusSign  string
	SlashSign string
	EqualSign string
}

func (e keywordEncoding) EncodeToString(bs []byte) string {
	str := base64.StdEncoding.EncodeToString(bs)
	str = strings.ReplaceAll(str, "+", e.PlusSign)
	str = strings.ReplaceAll(str, "/", e.SlashSign)
	return strings.ReplaceAll(str, "=", e.EqualSign)
}

// NewUnexpectedDefinedTypeError tells the caller to use AddDefinedType.
func NewUnexpectedDefinedTypeError(t reflect.Type) error {
	return fmt.Errorf("use the Generator.AddDefinedType method for the %v type",
		t)
}

// NewUnexpectedStructTypeError tells the caller to use AddStruct.
func NewUnexpectedStructTypeError(t reflect.Type) error {
	return fmt.Errorf("use the Generator.AddStruct method for the %v type", t)
}

// NewUnexpectedInterfaceTypeError tells the caller to use AddInterface.
func NewUnexpectedInterfaceTypeError(t reflect.Type) error {
	return fmt.Errorf("use the Generator.AddInterface method for the %v type",
		t)
}

// NewUnsupportedTypeError reports a type the generator cannot handle.
func NewUnsupportedTypeError(t reflect.Type) error {
	return fmt.Errorf("unsupported %v type", t)
}

// NewNotStructError reports a type that is not a defined struct.
func NewNotStructError(t reflect.Type) error {
	return fmt.Errorf("requires a defined struct, but %v is not", t)
}

// NewNotTimeUnderlyingError reports a type that does not wrap time.Time.
func NewNotTimeUnderlyingError(t reflect.Type) error {
	return fmt.Errorf("%v does not have time.Time as its underlying type; gen.StructConfig.UnderlyingTime needs a defined wrapper such as type Stamp time.Time", t)
}

// NewWrongFieldsCountError reports a FieldConfig count that does not match the struct.
func NewWrongFieldsCountError(want int) error {
	return fmt.Errorf("not enough field configs, want %v", want)
}

// NewAnyWithoutImplsError reports an interface{} serializer without implementations.
func NewAnyWithoutImplsError() error {
	return fmt.Errorf("an interface{} serializer needs at least one implementation; add one to gen.InterfaceRegisterConfig.StructImpls or DefinedTypeImpls")
}

// NewAnyMapKeyError reports an interface{} map key.
//
// A decoded key would hold a value of one of the registered types, and a type
// that is not comparable would panic inside the map assignment, so the shape is
// rejected while the type is generated instead of on hostile input.
func NewAnyMapKeyError() error {
	return fmt.Errorf("an interface{} cannot be a map key; a decoded key may hold a dynamic type that is not comparable, so use a concrete key type")
}

// ValidateExpr checks that expr is a single Go expression.
//
// Validators and migrations are copied into generated source verbatim, so a
// typo would otherwise surface only at the final format step as a generic
// "code generation failed". Checking here names the offending option instead.
func ValidateExpr(option, expr string) error {
	if expr == "" {
		return nil
	}
	if _, err := parser.ParseExpr(expr); err != nil {
		return fmt.Errorf("%s %s is not a Go expression: %w",
			option, strconv.Quote(expr), err)
	}
	return nil
}

// ValidateIdent checks that name is a single Go identifier.
func ValidateIdent(option, name string) error {
	if name == "" {
		return nil
	}
	if !token.IsIdentifier(name) {
		return fmt.Errorf("%s %s is not a Go identifier", option, strconv.Quote(name))
	}
	return nil
}
