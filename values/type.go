package values

import (
	"fmt"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/varint"
)

// TypedSerializer pairs a serializer with the type identifier written in front of its payloads.
type TypedSerializer[T any] struct {
	typ        binco.Type
	serializer binco.Serializer[T]
}

// NewTypedSerializer returns a typed serializer for typ that delegates the data to the wrapped serializer.
func NewTypedSerializer[T any](typ binco.Type, serializer binco.Serializer[T]) TypedSerializer[T] {
	return TypedSerializer[T]{typ: typ.Clone(), serializer: serializer}
}

// TypeID returns the identifier the serializer writes.
func (d TypedSerializer[T]) TypeID() binco.Type {
	return d.typ.Clone()
}

// Marshal writes the identifier followed by the value.
func (d TypedSerializer[T]) Marshal(t T, bs []byte) (n int) {
	n = TypeID.Marshal(d.typ, bs)
	n += d.serializer.Marshal(t, bs[n:])
	return
}

// Unmarshal reads the identifier, checks it and decodes the value.
func (d TypedSerializer[T]) Unmarshal(bs []byte) (t T, n int, err error) {
	typ, n, err := TypeID.Unmarshal(bs)
	if err != nil {
		return
	}
	if !typ.Equal(d.typ) {
		err = binco.NewWrongTypeError(d.typ, typ)
		return
	}
	var n1 int
	t, n1, err = d.UnmarshalData(bs[n:])
	n += n1
	return
}

// Size reports the encoded size of the identifier plus the value.
func (d TypedSerializer[T]) Size(t T) (size int) {
	size = TypeID.Size(d.typ)
	return size + d.serializer.Size(t)
}

// Skip advances over the identifier and the value.
func (d TypedSerializer[T]) Skip(bs []byte) (n int, err error) {
	typ, n, err := TypeID.Unmarshal(bs)
	if err != nil {
		return
	}
	if !typ.Equal(d.typ) {
		err = binco.NewWrongTypeError(d.typ, typ)
		return
	}
	var n1 int
	n1, err = d.serializer.Skip(bs[n:])
	n += n1
	return
}

// UnmarshalData decodes the value, assuming the identifier has already been read.
func (d TypedSerializer[T]) UnmarshalData(bs []byte) (t T, n int, err error) {
	return d.serializer.Unmarshal(bs)
}

// SkipData advances over the value, assuming the identifier has already been read.
func (d TypedSerializer[T]) SkipData(bs []byte) (n int, err error) {
	return d.serializer.Skip(bs)
}

// TypeID encodes and decodes type identifiers.
//
// Identifiers are byte strings: Marshal panics with binco.ErrOverflow for the
// reserved empty identifier, and with binco.ErrTooLargeLength above
// binco.MaxTypeIDSize.
var TypeID = typeIDCodec{}

type typeIDCodec struct{}

func checkTypeIDLength(length int) error {
	switch {
	case length <= 0:
		return binco.ErrOverflow
	case length > binco.MaxTypeIDSize:
		return fmt.Errorf("%w: type identifier is %d bytes, maximum is %d",
			binco.ErrTooLargeLength, length, binco.MaxTypeIDSize)
	}
	return nil
}

func checkTypeID(typ binco.Type) error { return checkTypeIDLength(len(typ)) }

func (s typeIDCodec) Marshal(typ binco.Type, bs []byte) (n int) {
	if err := checkTypeID(typ); err != nil {
		panic(err)
	}
	n = varint.PositiveInt.Marshal(len(typ), bs)
	binco.CheckWrite(bs, n, len(typ))
	return n + copy(bs[n:], typ)
}

func (s typeIDCodec) Unmarshal(bs []byte) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return nil, n, err
	}
	if err = checkTypeIDLength(length); err != nil {
		return nil, n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return nil, n, err
	}
	typ = make(binco.Type, length)
	copy(typ, bs[n:n+length])
	return typ, n + length, nil
}

func (s typeIDCodec) Size(typ binco.Type) (size int) {
	if err := checkTypeID(typ); err != nil {
		panic(err)
	}
	return varint.PositiveInt.Size(len(typ)) + len(typ)
}

func (s typeIDCodec) Skip(bs []byte) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return n, err
	}
	if err = checkTypeIDLength(length); err != nil {
		return n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return n, err
	}
	return n + length, nil
}

// OptionalTypeID reads and writes the identifier an interface payload
// carries.
//
// It is TypeID with one difference: the empty identifier is reserved for a nil
// interface value, so it is written and decoded instead of being rejected. Every
// non-empty identifier behaves exactly like TypeID and produces the same
// bytes.
var OptionalTypeID = optionalTypeIDCodec{}

type optionalTypeIDCodec struct{}

func (s optionalTypeIDCodec) Marshal(typ binco.Type, bs []byte) (n int) {
	if len(typ) == 0 {
		return varint.PositiveInt.Marshal(0, bs)
	}
	return TypeID.Marshal(typ, bs)
}

func (s optionalTypeIDCodec) Unmarshal(bs []byte) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return nil, n, err
	}
	if length == 0 {
		return nil, n, nil
	}
	if err = checkTypeIDLength(length); err != nil {
		return nil, n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return nil, n, err
	}
	typ = make(binco.Type, length)
	copy(typ, bs[n:n+length])
	return typ, n + length, nil
}

func (s optionalTypeIDCodec) Size(typ binco.Type) (size int) {
	if len(typ) == 0 {
		return varint.PositiveInt.Size(0)
	}
	return TypeID.Size(typ)
}

func (s optionalTypeIDCodec) Skip(bs []byte) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return n, err
	}
	if length == 0 {
		return n, nil
	}
	if err = checkTypeIDLength(length); err != nil {
		return n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return n, err
	}
	return n + length, nil
}
