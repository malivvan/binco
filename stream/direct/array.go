package direct

import (
	"fmt"
	"reflect"
	unsafe_mod "unsafe"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	arropts "github.com/malivvan/binco/stream/config/array"
	"github.com/malivvan/binco/stream/values"
	"github.com/malivvan/binco/stream/varint"
)

// NewArraySerializer returns a serializer for the array type T, whose elements are encoded with the element serializer.
//
// T must be an array whose element type is exactly V; the constructor panics
// with binco.ErrWrongArrayType otherwise, so mismatched type parameters cannot
// read or write out of bounds through unsafe. A WithElemValidator option is
// honoured.
func NewArraySerializer[T, V any](elemSerializer stream.Serializer[V],
	opts ...arropts.SetOption[V],
) stream.Serializer[T] {
	o := arropts.Options[V]{}
	arropts.Apply(opts, &o)
	return newArrayView[T, V](elemSerializer, o)
}

func newArrayView[T, V any](elemSerializer stream.Serializer[V],
	o arropts.Options[V],
) arrayView[T, V] {
	length := validateArrayType[T, V]()
	var lenSerializer stream.Serializer[int] = varint.PositiveInt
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
// array of V.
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
	elemSerializer stream.Serializer[V]
	lenSerializer  stream.Serializer[int]
	lenVl          binco.Validator[int]
	elemVl         binco.Validator[V]
}

func (s arrayView[T, V]) Marshal(v T, w stream.Writer) (n int, err error) {
	sl := unsafe_mod.Slice((*V)(unsafe_mod.Pointer(&v)), s.length)
	return values.MarshalSlice(sl, s.elemSerializer, s.lenSerializer, w)
}

// Unmarshal checks the decoded length before it decodes anything, and fills the
// array memory directly instead of going through a temporary slice.
func (s arrayView[T, V]) Unmarshal(r stream.Reader) (v T, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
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
	// The length validator installed at construction has already checked the
	// length against the array type, so only the empty array needs a shortcut.
	if s.length == 0 {
		return v, n, nil
	}
	sl := unsafe_mod.Slice((*V)(unsafe_mod.Pointer(&v)), s.length)
	var e V

	var n1 int

	for i := range s.length {
		e, n1, err = s.elemSerializer.Unmarshal(r)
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
func (s arrayView[T, V]) Skip(r stream.Reader) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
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
		n1, err = s.elemSerializer.Skip(r)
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

// UnmarshalBudget decodes an array, charging elements and raw bytes.
func (s arrayView[T, V]) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v T, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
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
		e, n1, err = stream.UnmarshalBudget(s.elemSerializer, r, budget)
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
func (s arrayView[T, V]) SkipBudget(r stream.Reader, budget *binco.Budget) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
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
		n1, err = stream.SkipBudget(s.elemSerializer, r, budget)
		n += n1
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
