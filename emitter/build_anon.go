package emitter

import (
	"crypto/sha256"
	"errors"
	"strings"
)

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
	tops TypeOptions,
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
	if tops.LenEnc != NumEncodingUndefined {
		lenSerializer = tops.LenEnc.LenSerializer()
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
	tops TypeOptions) (d AnonType, ok bool, err error) {
	var (
		lenSerializer = "nil"
		lenVl         = "nil"
		elemVl        = "nil"
	)
	if tops.LenEnc != NumEncodingUndefined {
		lenSerializer = tops.LenEnc.LenSerializer()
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
	tops TypeOptions,
) (d AnonType, ok bool, err error) {
	if tops.LenEnc != NumEncodingUndefined ||
		tops.LenValidator != "" {
		var (
			lenSerializer = "nil"
			lenVl         = "nil"
		)
		if tops.LenEnc != NumEncodingUndefined {
			lenSerializer = tops.LenEnc.LenSerializer()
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
	tops TypeOptions,
) (d AnonType, ok bool, err error) {
	var (
		lenSerializer = "nil"
		elemVl        = "nil"
	)
	if tops.LenEnc != NumEncodingUndefined {
		lenSerializer = tops.LenEnc.LenSerializer()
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
	tops TypeOptions,
) (d AnonType, ok bool, err error) {
	if string(t.Name) == "string" {
		lenSerializer := "nil"
		if tops.LenEnc != NumEncodingUndefined &&
			tops.LenEnc != NumEncodingVarintPositive {
			lenSerializer = tops.LenEnc.LenSerializer()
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
	tops TypeOptions,
) (d AnonType, ok bool, err error) {
	str := t.Stars + string(MakeFullName(t.Package, t.Name))
	return AnonType{
		SerializerName: hashedName(AnonKindPtr, t, tops),
		ElemType:       FullName(stripStar(str)),
		Kind:           AnonKindPtr,
	}, true, nil
}

func (o *CollectAnonOp) processPtrType(typeInfo TypeInfo[FullName],
	tops TypeOptions) (err error) {
	d, _, _ := o.makePtrType(typeInfo, tops)
	o.putToMap(d)
	typeInfo.Stars = stripStar(typeInfo.Stars)
	return o.ProcessType(typeInfo, TypeOptions{})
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
	tops TypeOptions) (err error) {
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
	tops TypeOptions) (err error) {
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
	tops TypeOptions) AnonSerializerName {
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
		tops.LenEnc.LenSerializer(),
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
	return AnonSerializerName(kind.String() + Base64KeywordEncoding.EncodeToString(sum[:16]))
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
	tops TypeOptions,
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
	_ = Scan(Config{}, name, p, TypeOptions{})
	return p.saw
}
