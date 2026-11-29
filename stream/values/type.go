package values

import (
	"fmt"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/varint"
)

// TypedSerializer pairs a stream serializer with the type identifier written in front of its payloads.
type TypedSerializer[T any] struct {
	typ        binco.Type
	serializer stream.Serializer[T]
}

// NewTypedSerializer returns a typed serializer for typ that delegates the data to serializer.
func NewTypedSerializer[T any](typ binco.Type, serializer stream.Serializer[T]) TypedSerializer[T] {
	return TypedSerializer[T]{typ: typ.Clone(), serializer: serializer}
}

// Type returns the identifier the serializer writes.
func (s TypedSerializer[T]) Type() binco.Type {
	return s.typ.Clone()
}

// Marshal writes the identifier followed by the value.
func (s TypedSerializer[T]) Marshal(v T, w stream.Writer) (n int, err error) {
	n, err = Type.Marshal(s.typ, w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.serializer.Marshal(v, w)
	n += n1
	return
}

// Unmarshal reads the identifier, checks it and decodes the value.
func (s TypedSerializer[T]) Unmarshal(r stream.Reader) (v T, n int, err error) {
	typ, n, err := Type.Unmarshal(r)
	if err != nil {
		return
	}
	if !typ.Equal(s.typ) {
		err = binco.NewWrongTypeError(s.typ, typ)
		return
	}
	var n1 int
	v, n1, err = s.UnmarshalData(r)
	n += n1
	return
}

// Size reports the encoded size of the identifier plus the value.
func (s TypedSerializer[T]) Size(v T) (size int) {
	size = Type.Size(s.typ)
	return size + s.serializer.Size(v)
}

// Skip advances over the identifier and the value.
func (s TypedSerializer[T]) Skip(r stream.Reader) (n int, err error) {
	typ, n, err := Type.Unmarshal(r)
	if err != nil {
		return
	}
	if !typ.Equal(s.typ) {
		err = binco.NewWrongTypeError(s.typ, typ)
		return
	}
	n1, err := s.SkipData(r)
	n += n1
	return
}

// UnmarshalData decodes the value, assuming the identifier has already been read.
func (s TypedSerializer[T]) UnmarshalData(r stream.Reader) (v T, n int, err error) {
	return s.serializer.Unmarshal(r)
}

// SkipData advances over the value, assuming the identifier has already been read.
func (s TypedSerializer[T]) SkipData(r stream.Reader) (n int, err error) {
	return s.serializer.Skip(r)
}

// Type reads and writes type identifiers.
//
// Identifiers are byte strings: Marshal returns binco.ErrOverflow for the
// reserved empty identifier, and binco.ErrTooLargeLength above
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

func (s typeCodec) Marshal(typ binco.Type, w stream.Writer) (n int, err error) {
	if err = checkType(typ); err != nil {
		return 0, err
	}
	n, err = varint.PositiveInt.Marshal(len(typ), w)
	if err != nil {
		return n, err
	}
	var n1 int
	n1, err = w.Write(typ)
	return n + n1, err
}

func (s typeCodec) Unmarshal(r stream.Reader) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(r)
	if err != nil {
		return nil, n, err
	}
	if err = checkTypeLength(length); err != nil {
		return nil, n, err
	}
	var body []byte
	var n1 int
	body, n1, err = stream.ReadFixed(r, length)
	n += n1
	if err != nil {
		return nil, n, err
	}
	return binco.Type(body), n, nil
}

func (s typeCodec) Size(typ binco.Type) (size int) {
	if err := checkType(typ); err != nil {
		panic(err)
	}
	return varint.PositiveInt.Size(len(typ)) + len(typ)
}

func (s typeCodec) Skip(r stream.Reader) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(r)
	if err != nil {
		return n, err
	}
	if err = checkTypeLength(length); err != nil {
		return n, err
	}
	var n1 int
	n1, err = stream.DiscardFixed(r, length)
	return n + n1, err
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

func (optionalTypeCodec) Marshal(typ binco.Type, w stream.Writer) (n int, err error) {
	if len(typ) == 0 {
		return varint.PositiveInt.Marshal(0, w)
	}
	return Type.Marshal(typ, w)
}

func (optionalTypeCodec) Unmarshal(r stream.Reader) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(r)
	if err != nil {
		return nil, n, err
	}
	if length == 0 {
		return nil, n, nil
	}
	if err = checkTypeLength(length); err != nil {
		return nil, n, err
	}
	var body []byte
	var n1 int
	body, n1, err = stream.ReadFixed(r, length)
	n += n1
	if err != nil {
		return nil, n, err
	}
	return binco.Type(body), n, nil
}

func (optionalTypeCodec) Size(typ binco.Type) (size int) {
	if len(typ) == 0 {
		return varint.PositiveInt.Size(0)
	}
	return Type.Size(typ)
}

func (optionalTypeCodec) Skip(r stream.Reader) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(r)
	if err != nil {
		return n, err
	}
	if length == 0 {
		return n, nil
	}
	if err = checkTypeLength(length); err != nil {
		return n, err
	}
	var n1 int
	n1, err = stream.DiscardFixed(r, length)
	return n + n1, err
}
