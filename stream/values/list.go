package values

import (
	"math"
	"unsafe"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal/fixedwidth"
	"github.com/malivvan/binco/internal/streamio"
	"github.com/malivvan/binco/stream"
	slopts "github.com/malivvan/binco/stream/config/slice"
	"github.com/malivvan/binco/stream/varnum"
)

// NewSliceSerializer returns a slice serializer that encodes elements with elemSerializer.
//
// Length and element validators passed through opts are honoured; there is no
// separate constructor to remember.
func NewSliceSerializer[T any](elemSerializer stream.Serializer[T], opts ...slopts.SetOption[T]) stream.Serializer[[]T] {
	o := slopts.Options[T]{}
	slopts.Apply(opts, &o)

	s := newListCodec(elemSerializer, o)
	if o.LenVl != nil || o.ElemVl != nil {
		return checkedList[T]{listCodec: s, lenVl: o.LenVl, elemVl: o.ElemVl}
	}
	return s
}

func newListCodec[T any](elemSerializer stream.Serializer[T], o slopts.Options[T]) (
	s listCodec[T],
) {
	var lenSerializer stream.Serializer[int] = varnum.PositiveInt
	if o.LenSerializer != nil {
		lenSerializer = o.LenSerializer
	}
	return listCodec[T]{
		elemSerializer: elemSerializer,
		lenSerializer:  lenSerializer,
	}
}

type listCodec[T any] struct {
	lenSerializer  stream.Serializer[int]
	elemSerializer stream.Serializer[T]
}

func (s listCodec[T]) Marshal(v []T, w stream.Writer) (n int, err error) {
	return MarshalSlice(v, s.elemSerializer, s.lenSerializer, w)
}

func (s listCodec[T]) Unmarshal(r stream.Reader) (v []T, n int, err error) {
	return UnmarshalSlice(s.elemSerializer, s.lenSerializer, r)
}

func (s listCodec[T]) Size(v []T) (size int) {
	return SizeSlice(v, s.elemSerializer, s.lenSerializer)
}

func (s listCodec[T]) Skip(r stream.Reader) (n int, err error) {
	return SkipSlice(s.elemSerializer, s.lenSerializer, r)
}

type checkedList[T any] struct {
	listCodec[T]
	lenVl  binco.Validator[int]
	elemVl binco.Validator[T]
}

func (s checkedList[T]) Unmarshal(r stream.Reader) (v []T, n int, err error) {
	return UnmarshalValidSlice(s.elemSerializer, s.lenSerializer, s.lenVl, s.elemVl, r)
}

// rawBytes returns the memory of v as bytes, which is the wire form of a fixed
// width little-endian element.
func rawBytes[T any](v []T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(v))), len(v)*int(unsafe.Sizeof(*new(T))))
}

// MarshalSlice writes v, prefixed by its length, to w.
func MarshalSlice[T any](v []T, elemSerializer stream.Serializer[T],
	lenSerializer stream.Serializer[int], w stream.Writer) (n int, err error) {
	n, err = lenSerializer.Marshal(len(v), w)
	if err != nil {
		return
	}
	if _, ok := fixedwidth.Of[T](elemSerializer); ok {
		if len(v) == 0 {
			return n, nil
		}
		var n1 int
		n1, err = w.Write(rawBytes(v))
		n += n1
		return
	}
	var n1 int
	for _, e := range v {
		n1, err = elemSerializer.Marshal(e, w)
		n += n1
		if err != nil {
			return
		}
	}
	return
}

// UnmarshalSlice reads a slice from r.
//
// The slice grows as elements arrive; the declared length is only a hint, so a
// stream that announces a huge slice does not pre-allocate it. A length whose
// elements consume no bytes at all is capped by binco.MaxZeroSizeElements.
func UnmarshalSlice[T any](elemSerializer stream.Serializer[T],
	lenSerializer stream.Serializer[int], r stream.Reader) (v []T, n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	if width, ok := fixedwidth.Of[T](elemSerializer); ok {
		return unmarshalFixedSlice[T](r, n, length, width)
	}
	v = make([]T, 0, hintLength(length))
	var n1 int

	var e T

	for range length {
		e, n1, err = elemSerializer.Unmarshal(r)
		n += n1
		if err != nil {
			return
		}
		v = append(v, e)
		if n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return nil, n, binco.ErrTooLargeLength
			}
			for len(v) < length {
				v = append(v, e)
			}
			return
		}
	}
	return
}

// unmarshalFixedSlice reads length elements of a fixed width.
//
// The bytes are collected as they arrive, so a declared length that the stream
// never delivers costs only what was actually sent.
func unmarshalFixedSlice[T any](r stream.Reader, n, length, width int) (
	v []T, end int, err error) {
	if length > math.MaxInt/width {
		return nil, n, binco.ErrTooLargeLength
	}
	total := length * width
	if total == 0 {
		return []T{}, n, nil
	}
	body, n1, err := streamio.ReadFixed(r, total)
	n += n1
	if err != nil {
		return nil, n, err
	}
	v = make([]T, length)
	copy(rawBytes(v), body)
	return v, n, nil
}

// hintLength caps the initial capacity of a decoded container.
//
// The elements are appended as they are decoded, so the hint only saves a few
// growth steps; it must not turn a declared length into an allocation.
func hintLength(length int) int {
	const maxHint = 1024
	if length > maxHint {
		return maxHint
	}
	return length
}

// SizeSlice reports the encoded size of v.
func SizeSlice[T any](v []T, elemSerializer stream.Serializer[T],
	lenSerializer stream.Serializer[int]) (size int) {
	size = lenSerializer.Size(len(v))
	if width, ok := fixedwidth.Of[T](elemSerializer); ok && len(v) <= math.MaxInt/width {
		return size + len(v)*width
	}
	for i := range v {
		size += elemSerializer.Size(v[i])
	}
	return
}

// SkipSlice advances over an encoded slice.
func SkipSlice[T any](elemSerializer stream.Serializer[T],
	lenSerializer stream.Serializer[int], r stream.Reader) (n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	if width, ok := fixedwidth.Of[T](elemSerializer); ok {
		if length > math.MaxInt/width {
			return n, binco.ErrTooLargeLength
		}
		var n1 int
		n1, err = streamio.DiscardFixed(r, length*width)
		n += n1
		return n, err
	}
	var n1 int
	for range length {
		n1, err = elemSerializer.Skip(r)
		n += n1
		if err != nil {
			return
		}
		if n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return n, binco.ErrTooLargeLength
			}
			return
		}
	}
	return
}

// UnmarshalValidSlice reads a slice and validates its length and elements.
func UnmarshalValidSlice[T any](elemSerializer stream.Serializer[T],
	lenSerializer stream.Serializer[int], lenVl binco.Validator[int],
	elemVl binco.Validator[T], r stream.Reader) (v []T, n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	if lenVl != nil {
		if err = lenVl.Validate(length); err != nil {
			return
		}
	}
	if elemVl == nil {
		if width, ok := fixedwidth.Of[T](elemSerializer); ok {
			return unmarshalFixedSlice[T](r, n, length, width)
		}
	}
	v = make([]T, 0, hintLength(length))
	var n1 int

	var e T

	for range length {
		e, n1, err = elemSerializer.Unmarshal(r)
		n += n1
		if err != nil {
			return
		}
		if elemVl != nil {
			if err = elemVl.Validate(e); err != nil {
				return
			}
		}
		v = append(v, e)
		if n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return nil, n, binco.ErrTooLargeLength
			}
			for len(v) < length {
				v = append(v, e)
			}
			return
		}
	}
	return
}

// UnmarshalBudget decodes a slice, charging elements and nested values.
func (s listCodec[T]) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v []T, n int, err error) {
	return unmarshalSliceBudget(r, s.elemSerializer, s.lenSerializer, budget, nil)
}

// SkipBudget advances over a slice, charging its elements.
func (s listCodec[T]) SkipBudget(r stream.Reader, budget *binco.Budget) (n int, err error) {
	return skipSliceBudget(r, s.elemSerializer, s.lenSerializer, budget)
}

// UnmarshalBudget decodes a validated slice, charging its elements.
func (s checkedList[T]) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v []T, n int, err error) {
	return unmarshalSliceBudget(r, s.elemSerializer, s.lenSerializer, budget, s.elemVl)
}

func unmarshalSliceBudget[T any](r stream.Reader, elemSerializer stream.Serializer[T],
	lenSerializer stream.Serializer[int], budget *binco.Budget, elemVl binco.Validator[T],
) (v []T, n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	if err = budget.AddElems(length); err != nil {
		return nil, n, err
	}
	if width, ok := fixedwidth.Of[T](elemSerializer); ok && elemVl == nil {
		if length > math.MaxInt/width {
			return nil, n, binco.ErrTooLargeLength
		}
		if err = budget.AddBytes(length * width); err != nil {
			return nil, n, err
		}
		return unmarshalFixedSlice[T](r, n, length, width)
	}
	v = make([]T, 0, hintLength(length))
	var e T
	var n1 int
	for range length {
		e, n1, err = stream.UnmarshalBudget(elemSerializer, r, budget)
		n += n1
		if err != nil {
			return
		}
		if elemVl != nil {
			if err = elemVl.Validate(e); err != nil {
				return
			}
		}
		v = append(v, e)
		if n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return nil, n, binco.ErrTooLargeLength
			}
			for len(v) < length {
				v = append(v, e)
			}
			return
		}
	}
	return
}

func skipSliceBudget[T any](r stream.Reader, elemSerializer stream.Serializer[T],
	lenSerializer stream.Serializer[int], budget *binco.Budget,
) (n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	if err = budget.AddElems(length); err != nil {
		return n, err
	}
	if width, ok := fixedwidth.Of[T](elemSerializer); ok {
		if length > math.MaxInt/width {
			return n, binco.ErrTooLargeLength
		}
		if err = budget.AddBytes(length * width); err != nil {
			return n, err
		}
		var n1 int
		n1, err = streamio.DiscardFixed(r, length*width)
		n += n1
		return n, err
	}
	var n1 int
	for range length {
		n1, err = stream.SkipBudget(elemSerializer, r, budget)
		n += n1
		if err != nil {
			return
		}
		if n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return n, binco.ErrTooLargeLength
			}
			return
		}
	}
	return
}
