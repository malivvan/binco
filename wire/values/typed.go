package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
)

// TypedSerializer pairs a wire serializer with the type identifier written in front of its payloads.
type TypedSerializer[T any] struct {
	typ        binco.Type
	serializer wire.Serializer[T]
}

// NewTypedSerializer returns a typed serializer for typ that delegates the data to serializer.
func NewTypedSerializer[T any](typ binco.Type, serializer wire.Serializer[T]) TypedSerializer[T] {
	return TypedSerializer[T]{typ, serializer}
}

// Type returns the identifier the serializer writes.
func (s TypedSerializer[T]) Type() binco.Type {
	return s.typ
}

// Marshal writes the identifier followed by the values.
func (s TypedSerializer[T]) Marshal(v T, w wire.Writer) (n int, err error) {
	n, err = TypeID.Marshal(s.typ, w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.serializer.Marshal(v, w)
	n += n1
	return
}

// Unmarshal reads the identifier, checks it and decodes the values.
func (s TypedSerializer[T]) Unmarshal(r wire.Reader) (v T, n int, err error) {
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

// Size reports the encoded size of the identifier plus the values.
func (s TypedSerializer[T]) Size(v T) (size int) {
	size = TypeID.Size(s.typ)
	return size + s.serializer.Size(v)
}

// Skip advances over the identifier and the values.
func (s TypedSerializer[T]) Skip(r wire.Reader) (n int, err error) {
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
func (s TypedSerializer[T]) UnmarshalData(r wire.Reader) (v T, n int, err error) {
	return s.serializer.Unmarshal(r)
}

// SkipData advances over the value, assuming the identifier has already been read.
func (s TypedSerializer[T]) SkipData(r wire.Reader) (n int, err error) {
	return s.serializer.Skip(r)
}
