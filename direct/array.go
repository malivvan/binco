// Package direct encodes and decodes through direct memory access.
//
// The codecs here produce the same bytes as scalar and value, but they hand
// out strings and byte slices that point into the input buffer instead of
// copying it. That makes them the fastest option in this module, at one cost: a
// decoded string or slice is only valid while its buffer is, and must not be
// modified. Reusing the buffer (for example through a sync.Pool of read
// buffers) silently mutates values that were already decoded, and any small
// string keeps the whole buffer alive.
//
// Fixed-width scalars are converted with encoding/binary, so the

package direct

import (
	"fmt"
	"reflect"
	unsafe_mod "unsafe"

	"github.com/malivvan/binco"
	arropts "github.com/malivvan/binco/config/array"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
)

// NewArraySerializer returns a serializer for the array type T, whose elements are encoded with the element serializer.
//
// T must be an array whose element type is exactly V; the constructor panics
// with binco.ErrWrongArrayType otherwise. Without that check an accidental
// `NewArraySerializer[[4]int32, int64]` would read and write out of bounds
// through unsafe.
//
// A WithElemValidator option is honoured; a WithLenSerializer option replaces
// the length codec.
func NewArraySerializer[T, V any](elemSerializer binco.Serializer[V],
	opts ...arropts.SetOption[V],
) binco.Serializer[T] {
	o := arropts.Options[V]{}
	arropts.Apply(opts, &o)

	return newArrayView[T, V](elemSerializer, o)
}

func newArrayView[T, V any](elemSerializer binco.Serializer[V],
	o arropts.Options[V],
) arrayView[T, V] {
	length := validateArrayType[T, V]()
	var lenSerializer binco.Serializer[int] = varint.PositiveInt
	if o.LenSerializer != nil {
		lenSerializer = o.LenSerializer
	}
	return arrayView[T, V]{
		length:         length,
		elemSerializer: elemSerializer,
		lenSerializer:  lenSerializer,
		lenVl:          lengthLimit(length),
		elemVl:         o.ElemVl,
	}
}

// validateArrayType reports the length of T after checking that T really is an
// array of V. Misuse is a programming error, so it panics at construction time
// rather than corrupting memory later.
func validateArrayType[T, V any]() (length int) {
	at := reflect.TypeFor[T]()
	vt := reflect.TypeFor[V]()
	if at.Kind() != reflect.Array {
		panic(fmt.Errorf("%w: %v is not an array", binco.ErrWrongArrayType, at))
	}
	if at.Elem() != vt {
		panic(fmt.Errorf("%w: %v does not hold %v", binco.ErrWrongArrayType, at, vt))
	}
	return at.Len()
}

type arrayView[T, V any] struct {
	length         int
	elemSerializer binco.Serializer[V]
	lenSerializer  binco.Serializer[int]
	lenVl          binco.Validator[int]
	elemVl         binco.Validator[V]
}

func (s arrayView[T, V]) Marshal(v T, bs []byte) (n int) {
	sl := unsafe_mod.Slice((*V)(unsafe_mod.Pointer(&v)), s.length)
	return values.MarshalSlice(sl, s.elemSerializer, s.lenSerializer, bs)
}

// Unmarshal checks the decoded length before it decodes or allocates anything,
// and decodes straight into the array memory instead of into a temporary slice.
func (s arrayView[T, V]) Unmarshal(bs []byte) (v T, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if length < 0 {
		return v, n, binco.ErrNegativeLength
	}
	if s.lenVl != nil {
		if err = s.lenVl.Validate(length); err != nil {
			return v, n, err
		}
	}
	// The length validator installed by newArrayView has already checked the
	// length against the array type, so only the empty array needs a shortcut.
	if s.length == 0 {
		return v, n, nil
	}
	sl := unsafe_mod.Slice((*V)(unsafe_mod.Pointer(&v)), s.length)
	var e V

	var n1 int

	for i := range s.length {
		e, n1, err = s.elemSerializer.Unmarshal(bs[n:])
		n += n1
		if err != nil {
			return v, n, err
		}
		if s.elemVl != nil {
			if err = s.elemVl.Validate(e); err != nil {
				return v, n, err
			}
		}
		sl[i] = e
	}
	return v, n, nil
}

func (s arrayView[T, V]) Size(v T) (size int) {
	sl := unsafe_mod.Slice((*V)(unsafe_mod.Pointer(&v)), s.length)
	return values.SizeSlice(sl, s.elemSerializer, s.lenSerializer)
}

// Skip advances over an encoded array.
//
// The decoded length is checked against the array type exactly as Unmarshal
// checks it, so an array of another length is rejected rather than silently
// skipped.
func (s arrayView[T, V]) Skip(bs []byte) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	if s.lenVl != nil {
		if err = s.lenVl.Validate(length); err != nil {
			return n, err
		}
	}
	var n1 int
	for range s.length {
		n1, err = s.elemSerializer.Skip(bs[n:])
		n += n1
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

func lengthLimit(length int) binco.ValidatorFn[int] {
	return func(t int) (err error) {
		if t != length {
			err = binco.ErrWrongLength
		}
		return
	}
}

// UnmarshalBudget decodes an array, charging its elements and raw bytes.
func (s arrayView[T, V]) UnmarshalBudget(bs []byte, budget *binco.Budget) (v T, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if length < 0 {
		return v, n, binco.ErrNegativeLength
	}
	if s.lenVl != nil {
		if err = s.lenVl.Validate(length); err != nil {
			return v, n, err
		}
	}
	if err = budget.AddElems(length); err != nil {
		return v, n, err
	}
	if s.length == 0 {
		return v, n, nil
	}
	sl := unsafe_mod.Slice((*V)(unsafe_mod.Pointer(&v)), s.length)
	var e V
	var n1 int
	for i := range s.length {
		e, n1, err = binco.UnmarshalBudget(s.elemSerializer, bs[n:], budget)
		n += n1
		if err != nil {
			return v, n, err
		}
		if s.elemVl != nil {
			if err = s.elemVl.Validate(e); err != nil {
				return v, n, err
			}
		}
		sl[i] = e
	}
	return v, n, nil
}

// SkipBudget advances over an array, charging its elements.
func (s arrayView[T, V]) SkipBudget(bs []byte, budget *binco.Budget) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	if s.lenVl != nil {
		if err = s.lenVl.Validate(length); err != nil {
			return n, err
		}
	}
	if err = budget.AddElems(length); err != nil {
		return n, err
	}
	var n1 int
	for range s.length {
		n1, err = binco.SkipBudget(s.elemSerializer, bs[n:], budget)
		n += n1
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
