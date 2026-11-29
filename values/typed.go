package values

import "github.com/malivvan/binco"

// TypedSerializer pairs a serializer with the type identifier written in front of its payloads.
type TypedSerializer[T any] struct {
	typ        binco.Type
	serializer binco.Serializer[T]
}

// NewTypedSerializer returns a typed serializer for typ that delegates the data to the wrapped serializer.
func NewTypedSerializer[T any](typ binco.Type, serializer binco.Serializer[T]) TypedSerializer[T] {
	return TypedSerializer[T]{typ, serializer}
}

// Type returns the identifier the serializer writes.
func (d TypedSerializer[T]) Type() binco.Type {
	return d.typ
}

// Marshal writes the identifier followed by the values.
func (d TypedSerializer[T]) Marshal(t T, bs []byte) (n int) {
	n = TypeID.Marshal(d.typ, bs)
	n += d.serializer.Marshal(t, bs[n:])
	return
}

// Unmarshal reads the identifier, checks it and decodes the values.
func (d TypedSerializer[T]) Unmarshal(bs []byte) (t T, n int, err error) {
	typ, n, err := TypeID.Unmarshal(bs)
	if err != nil {
		return
	}
	if typ != d.typ {
		err = binco.NewWrongTypeError(d.typ, typ)
		return
	}
	var n1 int
	t, n1, err = d.UnmarshalData(bs[n:])
	n += n1
	return
}

// Size reports the encoded size of the identifier plus the values.
func (d TypedSerializer[T]) Size(t T) (size int) {
	size = TypeID.Size(d.typ)
	return size + d.serializer.Size(t)
}

// Skip advances over the identifier and the values.
func (d TypedSerializer[T]) Skip(bs []byte) (n int, err error) {
	typ, n, err := TypeID.Unmarshal(bs)
	if err != nil {
		return
	}
	if typ != d.typ {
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
