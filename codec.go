// Package binco is a binary serialization toolkit for schema-driven formats.
//
// A codec turns a value into bytes and back. Serializers write into a buffer the
// caller owns, so a steady-state program can reuse one buffer and allocate
// nothing while encoding. The same format is available over byte wires in the
// subpackage wire, is generated for user types by subpackage emitter, and supports
// shared pointers, type identifiers and validation through the ptrmap, typeid
// and value packages.
//
// This package holds the pieces every codec shares: the Serializer and
// Marshaller interfaces, the Encode and Decode helpers, the error values, the
// type identifier, the validator interface, the pointer maps and the numeric
// constraints.
//
// Three guarantees apply to every codec in the module:
//
//   - A decoded length is checked without overflow and never drives an
//     allocation larger than the bytes that could hold it (see CheckLength and
//     AllocHint). Hostile input returns ErrTruncated instead of
//     exhausting memory or panicking.
//   - Marshal reports a short output buffer by panicking with
//     ErrBufferTooSmall, the same sentinel everywhere, so one recover can
//     recognise it. Input that ends inside a value is ErrTruncated instead.
//   - Recursive codecs stop at MaxDepth (or MaxPointerDepth) with ErrTooDeep
//     rather than exhausting the goroutine stack.
package binco

import (
	"fmt"
	"slices"
)

// Serializer is the contract every codec in this module implements: encode into a caller-owned buffer, decode from one, report the encoded size, and skip a values.
//
// Size and Marshal are separate calls, not one atomic operation: a value that is
// mutated between them (by another goroutine, or by a map that is written while
// it is being encoded) can make Marshal write past the buffer Size reported.
// Encode one immutable value, or hold the lock that protects it across both.
type Serializer[T any] interface {
	Marshal(t T, bs []byte) (n int)
	Unmarshal(bs []byte) (t T, n int, err error)
	Size(t T) (size int)
	Skip(bs []byte) (n int, err error)
}

// Marshaller lets a value encode itself, which is what binco.Marshal and generated code rely on.
type Marshaller interface {
	MarshalBinco(bs []byte) (n int)
	SizeBinco() (size int)
}

// MarshallerTyped is Marshaller with a type identifier in front of the payload.
type MarshallerTyped interface {
	MarshalTypedBinco(bs []byte) (n int)
	SizeTypedBinco() (size int)
}

// Marshal allocates a buffer of SizeBinco bytes and lets v fill it.
func Marshal(v Marshaller) (bs []byte) {
	bs = make([]byte, v.SizeBinco())
	checkWritten("marshaller", v.MarshalBinco(bs), len(bs))
	return
}

// MarshalTyped is Marshal with the type identifier included.
func MarshalTyped(v MarshallerTyped) (bs []byte) {
	bs = make([]byte, v.SizeTypedBinco())
	checkWritten("typed marshaller", v.MarshalTypedBinco(bs), len(bs))
	return
}

// Encode returns a fresh buffer holding the encoded v.
func Encode[T any](s Serializer[T], v T) (bs []byte) {
	bs = make([]byte, s.Size(v))
	checkWritten("serializer", s.Marshal(v, bs), len(bs))
	return
}

// checkWritten panics with ErrWrongSize when a codec wrote a different number
// of bytes than its Size method reported.
func checkWritten(kind string, n, size int) {
	if n != size {
		panic(fmt.Errorf("%w: %s wrote %d of %d bytes", ErrWrongSize, kind, n, size))
	}
}

// Decode unmarshals v and returns only the value and the error.
func Decode[T any](s Serializer[T], bs []byte) (v T, err error) {
	v, _, err = s.Unmarshal(bs)
	return
}

// DecodeExact is Decode, but refuses input that continues after the values.
//
// Unmarshal deliberately ignores trailing bytes, which lets a caller decode the
// first field of a longer record. A protocol that carries exactly one value per
// message wants the opposite, and this is the variant that provides it: it
// returns ErrTrailingBytes instead of silently dropping the rest.
func DecodeExact[T any](s Serializer[T], bs []byte) (v T, err error) {
	var n int
	v, n, err = s.Unmarshal(bs)
	if err != nil {
		return
	}
	if n != len(bs) {
		err = ErrTrailingBytes
	}
	return
}

// AppendEncode appends the encoded form of v to dst and returns the grown
// slice.
//
// dst comes first, like in append. It is the form to use with a reusable
// buffer: Size is exact, so dst is grown once and no temporary allocation is
// needed.
func AppendEncode[T any](dst []byte, s Serializer[T], v T) []byte {
	size := s.Size(v)
	start := len(dst)
	dst = slices.Grow(dst, size)
	dst = dst[:start+size]
	if n := s.Marshal(v, dst[start:]); n != size {
		panic(fmt.Errorf("%w: serializer wrote %d of %d bytes", ErrWrongSize, n, size))
	}
	return dst
}

// AppendMarshal is AppendEncode for a value that encodes itself.
func AppendMarshal(dst []byte, v Marshaller) []byte {
	size := v.SizeBinco()
	start := len(dst)
	dst = slices.Grow(dst, size)
	dst = dst[:start+size]
	if n := v.MarshalBinco(dst[start:]); n != size {
		panic(fmt.Errorf("%w: marshaller wrote %d of %d bytes", ErrWrongSize, n, size))
	}
	return dst
}

// AppendMarshalTyped is AppendMarshal with the type identifier included.
func AppendMarshalTyped(dst []byte, v MarshallerTyped) []byte {
	size := v.SizeTypedBinco()
	start := len(dst)
	dst = slices.Grow(dst, size)
	dst = dst[:start+size]
	if n := v.MarshalTypedBinco(dst[start:]); n != size {
		panic(fmt.Errorf("%w: typed marshaller wrote %d of %d bytes", ErrWrongSize, n, size))
	}
	return dst
}

// BudgetUnmarshaler is implemented by serializers that can enforce a decode
// budget. A codec that does not implement it is decoded without accounting.
type BudgetUnmarshaler[T any] interface {
	Serializer[T]
	UnmarshalBudget(bs []byte, budget *Budget) (T, int, error)
}

// BudgetSkipper is implemented by serializers that can charge a budget while
// skipping. Skip charges the same bytes and elements as Unmarshal.
type BudgetSkipper interface {
	SkipBudget(bs []byte, budget *Budget) (int, error)
}

// UnmarshalBudget decodes through s, charging budget when s supports it.
func UnmarshalBudget[T any](s Serializer[T], bs []byte, budget *Budget) (v T, n int, err error) {
	if u, ok := any(s).(BudgetUnmarshaler[T]); ok {
		return u.UnmarshalBudget(bs, budget)
	}
	return s.Unmarshal(bs)
}

// SkipBudget skips through s, charging budget when s supports it.
func SkipBudget[T any](s Serializer[T], bs []byte, budget *Budget) (n int, err error) {
	if u, ok := any(s).(BudgetSkipper); ok {
		return u.SkipBudget(bs, budget)
	}
	return s.Skip(bs)
}

// DecodeBudget is Decode with a per-decode budget.
func DecodeBudget[T any](s Serializer[T], bs []byte, budget *Budget) (v T, err error) {
	v, _, err = UnmarshalBudget(s, bs, budget)
	return
}

// Validator inspects a decoded value, or a decoded length, and can reject the payload.
type Validator[T any] interface {
	Validate(t T) error
}

// ValidatorFn adapts a function to the Validator interface.
type ValidatorFn[T any] func(t T) (err error)

// Validate calls the function.
func (fn ValidatorFn[T]) Validate(t T) (err error) {
	return fn(t)
}

// Type identifies the type of a payload. It is written as a positive integer in front of the data.
type Type uint
