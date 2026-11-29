package typeid

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
)

// Serializer pairs a streaming serializer with the type identifier written in front of its payloads.
type Serializer[T any] struct {
	typ        binco.Type
	serializer stream.Serializer[T]
}

// NewSerializer returns a typed serializer for typ that delegates the data to serializer.
func NewSerializer[T any](typ binco.Type, serializer stream.Serializer[T]) Serializer[T] {
	return Serializer[T]{typ, serializer}
}

// Type returns the identifier the serializer writes.
func (s Serializer[T]) Type() binco.Type {
	return s.typ
}

// Marshal writes the identifier followed by the values.
func (s Serializer[T]) Marshal(v T, w stream.Writer) (n int, err error) {
	n, err = TypeSerializer.Marshal(s.typ, w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.serializer.Marshal(v, w)
	n += n1
	return
}

// Unmarshal reads the identifier, checks it and decodes the values.
func (s Serializer[T]) Unmarshal(r stream.Reader) (v T, n int, err error) {
	typ, n, err := TypeSerializer.Unmarshal(r)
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
func (s Serializer[T]) Size(v T) (size int) {
	size = TypeSerializer.Size(s.typ)
	return size + s.serializer.Size(v)
}

// Skip advances over the identifier and the values.
func (s Serializer[T]) Skip(r stream.Reader) (n int, err error) {
	typ, n, err := TypeSerializer.Unmarshal(r)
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
func (s Serializer[T]) UnmarshalData(r stream.Reader) (v T, n int, err error) {
	return s.serializer.Unmarshal(r)
}

// SkipData advances over the value, assuming the identifier has already been read.
func (s Serializer[T]) SkipData(r stream.Reader) (n int, err error) {
	return s.serializer.Skip(r)
}
