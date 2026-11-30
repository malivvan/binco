package values

import (
	"math"
	"unsafe"

	"github.com/malivvan/binco"

	"github.com/malivvan/binco/pkg/wire"
	varint "github.com/malivvan/binco/pkg/wire/codec/varint"
)

// NewSliceSerializer returns a slice serializer that encodes elements with elemSerializer.
//
// A SliceConfig replaces the length codec and validates lengths and elements;
// a nil field keeps the default.
func NewSliceSerializer[T any](elemSerializer wire.Serializer[T], conf *SliceConfig[T]) wire.Serializer[[]T] {
	cfg := configOf(conf)
	s := newListCodec(elemSerializer, cfg)
	if cfg.LenValidator != nil || cfg.ElemValidator != nil {
		return checkedSliceCodec[T]{sliceCodec: s, lenVl: cfg.LenValidator, elemVl: cfg.ElemValidator}
	}
	return s
}

func newListCodec[T any](elemSerializer wire.Serializer[T], cfg SliceConfig[T]) (
	s sliceCodec[T],
) {
	var lenSerializer wire.Serializer[int] = varint.PositiveInt
	if cfg.LenSerializer != nil {
		lenSerializer = cfg.LenSerializer
	}
	return sliceCodec[T]{
		elemSerializer: elemSerializer,
		lenSerializer:  lenSerializer,
	}
}

type sliceCodec[T any] struct {
	lenSerializer  wire.Serializer[int]
	elemSerializer wire.Serializer[T]
}

func (s sliceCodec[T]) Marshal(v []T, w wire.Writer) (n int, err error) {
	return MarshalSlice(v, s.elemSerializer, s.lenSerializer, w)
}

func (s sliceCodec[T]) Unmarshal(r wire.Reader) (v []T, n int, err error) {
	return UnmarshalSlice(s.elemSerializer, s.lenSerializer, r)
}

func (s sliceCodec[T]) Size(v []T) (size int) {
	return SizeSlice(v, s.elemSerializer, s.lenSerializer)
}

func (s sliceCodec[T]) Skip(r wire.Reader) (n int, err error) {
	return SkipSlice(s.elemSerializer, s.lenSerializer, r)
}

type checkedSliceCodec[T any] struct {
	sliceCodec[T]
	lenVl  binco.Validator[int]
	elemVl binco.Validator[T]
}

func (s checkedSliceCodec[T]) Unmarshal(r wire.Reader) (v []T, n int, err error) {
	return UnmarshalSliceValidated(s.elemSerializer, s.lenSerializer, s.lenVl, s.elemVl, r)
}

// rawBytes returns the memory of v as bytes, which is the wire form of a fixed
// width little-endian element.
func rawBytes[T any](v []T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(v))), len(v)*int(unsafe.Sizeof(*new(T))))
}

// MarshalSlice writes v, prefixed by its length, to w.
func MarshalSlice[T any](v []T, elemSerializer wire.Serializer[T],
	lenSerializer wire.Serializer[int], w wire.Writer) (n int, err error) {
	n, err = lenSerializer.Marshal(len(v), w)
	if err != nil {
		return
	}
	if _, ok := binco.FixedWidthOf[T](elemSerializer); ok {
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
// wire that announces a huge slice does not pre-allocate it. A length whose
// elements consume no bytes at all is capped by binco.MaxZeroSizeElements.
func UnmarshalSlice[T any](elemSerializer wire.Serializer[T],
	lenSerializer wire.Serializer[int], r wire.Reader) (v []T, n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	if width, ok := binco.FixedWidthOf[T](elemSerializer); ok {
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
// The bytes are collected as they arrive, so a declared length that the wire
// never delivers costs only what was actually sent.
func unmarshalFixedSlice[T any](r wire.Reader, n, length, width int) (
	v []T, end int, err error) {
	if length > math.MaxInt/width {
		return nil, n, binco.ErrTooLargeLength
	}
	total := length * width
	if total == 0 {
		return []T{}, n, nil
	}
	body, n1, err := wire.ReadFixed(r, total)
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
func SizeSlice[T any](v []T, elemSerializer wire.Serializer[T],
	lenSerializer wire.Serializer[int]) (size int) {
	size = lenSerializer.Size(len(v))
	if width, ok := binco.FixedWidthOf[T](elemSerializer); ok && len(v) <= math.MaxInt/width {
		return size + len(v)*width
	}
	for i := range v {
		size += elemSerializer.Size(v[i])
	}
	return
}

// SkipSlice advances over an encoded slice.
func SkipSlice[T any](elemSerializer wire.Serializer[T],
	lenSerializer wire.Serializer[int], r wire.Reader) (n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	if width, ok := binco.FixedWidthOf[T](elemSerializer); ok {
		if length > math.MaxInt/width {
			return n, binco.ErrTooLargeLength
		}
		var n1 int
		n1, err = wire.DiscardFixed(r, length*width)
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

// UnmarshalSliceValidated reads a slice and validates its length and elements.
func UnmarshalSliceValidated[T any](elemSerializer wire.Serializer[T],
	lenSerializer wire.Serializer[int], lenVl binco.Validator[int],
	elemVl binco.Validator[T], r wire.Reader) (v []T, n int, err error) {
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
		if width, ok := binco.FixedWidthOf[T](elemSerializer); ok {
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
