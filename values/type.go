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

// Type returns the identifier the serializer writes.
func (d TypedSerializer[T]) Type() binco.Type {
	return d.typ.Clone()
}

// Marshal writes the identifier followed by the value.
func (d TypedSerializer[T]) Marshal(t T, bs []byte) (n int) {
	n = Type.Marshal(d.typ, bs)
	n += d.serializer.Marshal(t, bs[n:])
	return
}

// Unmarshal reads the identifier, checks it and decodes the value.
func (d TypedSerializer[T]) Unmarshal(bs []byte) (t T, n int, err error) {
	typ, n, err := Type.Unmarshal(bs)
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
	size = Type.Size(d.typ)
	return size + d.serializer.Size(t)
}

// Skip advances over the identifier and the value.
func (d TypedSerializer[T]) Skip(bs []byte) (n int, err error) {
	typ, n, err := Type.Unmarshal(bs)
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

// Type encodes and decodes type identifiers.
//
// Identifiers are byte strings: Marshal panics with binco.ErrOverflow for the
// reserved empty identifier, and with binco.ErrTooLargeLength above
// binco.MaxTypeSize.
var Type = typeCodec{}

type typeCodec struct{}

func checkTypeLength(length int) error {
	switch {
	case length <= 0:
		return binco.ErrOverflow
	case length > binco.MaxTypeSize:
		return fmt.Errorf("%w: type identifier is %d bytes, maximum is %d",
			binco.ErrTooLargeLength, length, binco.MaxTypeSize)
	}
	return nil
}

func checkType(typ binco.Type) error { return checkTypeLength(len(typ)) }

func (s typeCodec) Marshal(typ binco.Type, bs []byte) (n int) {
	if err := checkType(typ); err != nil {
		panic(err)
	}
	n = varint.PositiveInt.Marshal(len(typ), bs)
	binco.CheckWrite(bs, n, len(typ))
	return n + copy(bs[n:], typ)
}

func (s typeCodec) Unmarshal(bs []byte) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return nil, n, err
	}
	if err = checkTypeLength(length); err != nil {
		return nil, n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return nil, n, err
	}
	typ = make(binco.Type, length)
	copy(typ, bs[n:n+length])
	return typ, n + length, nil
}

func (s typeCodec) Size(typ binco.Type) (size int) {
	if err := checkType(typ); err != nil {
		panic(err)
	}
	return varint.PositiveInt.Size(len(typ)) + len(typ)
}

func (s typeCodec) Skip(bs []byte) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return n, err
	}
	if err = checkTypeLength(length); err != nil {
		return n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return n, err
	}
	return n + length, nil
}

// OptionalType reads and writes the identifier an interface payload
// carries.
//
// It is Type with one difference: the empty identifier is reserved for a nil
// interface value, so it is written and decoded instead of being rejected. Every
// non-empty identifier behaves exactly like Type and produces the same
// bytes.
var OptionalType = optionalTypeCodec{}

type optionalTypeCodec struct{}

func (s optionalTypeCodec) Marshal(typ binco.Type, bs []byte) (n int) {
	if len(typ) == 0 {
		return varint.PositiveInt.Marshal(0, bs)
	}
	return Type.Marshal(typ, bs)
}

func (s optionalTypeCodec) Unmarshal(bs []byte) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return nil, n, err
	}
	if length == 0 {
		return nil, n, nil
	}
	if err = checkTypeLength(length); err != nil {
		return nil, n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return nil, n, err
	}
	typ = make(binco.Type, length)
	copy(typ, bs[n:n+length])
	return typ, n + length, nil
}

func (s optionalTypeCodec) Size(typ binco.Type) (size int) {
	if len(typ) == 0 {
		return varint.PositiveInt.Size(0)
	}
	return Type.Size(typ)
}

func (s optionalTypeCodec) Skip(bs []byte) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return n, err
	}
	if length == 0 {
		return n, nil
	}
	if err = checkTypeLength(length); err != nil {
		return n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return n, err
	}
	return n + length, nil
}
