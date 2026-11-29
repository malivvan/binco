package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/varint"
	"math"
)

// TypedSerializer pairs a stream serializer with the type identifier written in front of its payloads.
type TypedSerializer[T any] struct {
	typ        binco.Type
	serializer stream.Serializer[T]
}

// NewTypedSerializer returns a typed serializer for typ that delegates the data to serializer.
func NewTypedSerializer[T any](typ binco.Type, serializer stream.Serializer[T]) TypedSerializer[T] {
	return TypedSerializer[T]{typ, serializer}
}

// TypeID returns the identifier the serializer writes.
func (s TypedSerializer[T]) TypeID() binco.Type {
	return s.typ
}

// Marshal writes the identifier followed by the value.
func (s TypedSerializer[T]) Marshal(v T, w stream.Writer) (n int, err error) {
	n, err = TypeID.Marshal(s.typ, w)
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
	typ, n, err := TypeID.Unmarshal(r)
	if err != nil {
		return
	}
	if typ != s.typ {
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
	size = TypeID.Size(s.typ)
	return size + s.serializer.Size(v)
}

// Skip advances over the identifier and the value.
func (s TypedSerializer[T]) Skip(r stream.Reader) (n int, err error) {
	typ, n, err := TypeID.Unmarshal(r)
	if err != nil {
		return
	}
	if typ != s.typ {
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

// TypeID reads and writes type identifiers.
//
// Identifiers are positive: Marshal returns binco.ErrOverflow for a zero or
// zero value, which would otherwise be written as a huge unsigned number.
var TypeID = typeIDCodec{}

type typeIDCodec struct{}

func (s typeIDCodec) Marshal(typ binco.Type, w stream.Writer) (n int, err error) {
	if typ == 0 {
		return 0, binco.ErrOverflow
	}
	return varint.PositiveInt64.Marshal(int64(typ), w)
}

func (s typeIDCodec) Unmarshal(r stream.Reader) (typ binco.Type, n int, err error) {
	num, n, err := varint.PositiveInt64.Unmarshal(r)
	if err != nil {
		return
	}
	if num <= 0 || int64(binco.Type(num)) != num {
		return 0, n, binco.ErrOverflow
	}
	typ = binco.Type(num)
	return
}

func (s typeIDCodec) Size(typ binco.Type) (size int) {
	if typ == 0 {
		panic(binco.ErrOverflow)
	}
	return varint.PositiveInt64.Size(int64(typ))
}

func (s typeIDCodec) Skip(r stream.Reader) (n int, err error) {
	// The identifier is read through Unmarshal so that Skip applies the same
	// range checks: a value Unmarshal rejects is not silently skipped.
	_, n, err = s.Unmarshal(r)
	return
}

// OptionalTypeID reads and writes the identifier an interface payload
// carries.
//
// It is TypeID with one difference: identifier zero is reserved for a nil
// interface value, so it is written and decoded instead of being rejected. Every
// non-zero identifier behaves exactly like TypeID and produces the same
// bytes.
var OptionalTypeID = optionalTypeIDCodec{}

type optionalTypeIDCodec struct{}

func (optionalTypeIDCodec) Marshal(typ binco.Type, w stream.Writer) (n int, err error) {
	return varint.PositiveInt64.Marshal(int64(typ), w)
}

func (optionalTypeIDCodec) Unmarshal(r stream.Reader) (typ binco.Type, n int, err error) {
	num, n, err := varint.Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	// The identifier has the range of the plain Type codec, plus zero: above
	// MaxInt64 is rejected, and on a 32-bit host a value that does not fit
	// binco.Type is rejected instead of being truncated.
	if num > math.MaxInt64 || int64(binco.Type(num)) != int64(num) {
		return 0, n, binco.ErrOverflow
	}
	return binco.Type(num), n, nil
}

func (optionalTypeIDCodec) Size(typ binco.Type) (size int) {
	return varint.PositiveInt64.Size(int64(typ))
}

func (optionalTypeIDCodec) Skip(r stream.Reader) (n int, err error) {
	_, n, err = (optionalTypeIDCodec{}).Unmarshal(r)
	return
}
