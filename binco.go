// Package binco is a binary serialization toolkit for schema-driven formats.
//
// A codec turns a value into bytes and back. Serializers write into a buffer the
// caller owns, so a steady-state program can reuse one buffer and allocate
// nothing while encoding. The same format is available over byte wires in the
// subpackage wire, is generated for user types by subpackage gen, and supports
// shared pointers, type identifiers and validation through the value package.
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
	"errors"
	"fmt"
	"slices"
)

// ErrorPrefix starts the text of every error raised by this module.
const ErrorPrefix = "binco: "

// ErrOverflow reports a value that does not fit the width of its type.
var ErrOverflow = errors.New(ErrorPrefix + "overflow")

// ErrNegativeLength reports a length that decoded as a negative number.
var ErrNegativeLength = errors.New(ErrorPrefix + "negative length")

// ErrWrongFormat reports a flag byte or shape the format does not define.
var ErrWrongFormat = errors.New(ErrorPrefix + "wrong format")

// ErrTooDeep reports a value nested deeper than MaxDepth. It bounds the
// recursion of pointer and reference codecs, so that hostile input cannot
// exhaust the stack.
var ErrTooDeep = errors.New(ErrorPrefix + "too deep")

// ErrNonCanonical reports a varint that is not written in its shortest form.
// Overlong encodings are rejected so that a value has exactly one byte
// representation, which keeps hashes, signatures and byte-wise comparisons
// meaningful.
var ErrNonCanonical = errors.New(ErrorPrefix + "non-canonical varint")

// ErrWrongSize reports a codec that wrote a different number of bytes than its
// Size method promised. It is a bug in the codec, not in the data; codecs that
// cannot return an error panic with it.
var ErrWrongSize = errors.New(ErrorPrefix + "size mismatch")

// ErrTrailingBytes reports input that continues after a complete value.
var ErrTrailingBytes = errors.New(ErrorPrefix + "trailing bytes")

// ErrPointerTypeMismatch reports a pointer identifier that was defined by a
// different type than the field reading it, such as an identifier that referred
// to an int being read back as a *string.
var ErrPointerTypeMismatch = errors.New(ErrorPrefix + "pointer type mismatch")

// ErrWrongArrayType reports that NewArraySerializer was built with type
// parameters that do not describe an array of the element type.
var ErrWrongArrayType = errors.New(ErrorPrefix + "wrong array type")

// ErrSchemaMismatch reports a payload whose schema hash does not match
// the one the serializer was generated for. NewSchemaSerializer raises it.
var ErrSchemaMismatch = errors.New(ErrorPrefix + "schema mismatch")

// MaxDepth is the deepest nesting of a recursive value a codec accepts before
// returning ErrTooDeep. values.NewPointerSerializer counts against it.
const MaxDepth = 1000

// MaxPointerDepth bounds the recursion of the plain pointer codec.
//
// Unlike values.NewPointerSerializer, which counts depth per decoded value, the
// plain pointer codec has no per-value state to hang the counter on, so it
// shares an atomic counter per serializer instance. The limit is therefore
// higher than MaxDepth
// (process-wide concurrent nesting must stay below it) but far below the depth
// at which the goroutine stack would overflow.
const MaxPointerDepth = 10000

// ErrTooLargeLength reports a length above the maximum the type allows.
var ErrTooLargeLength = errors.New(ErrorPrefix + "too large length")

// ErrTruncated reports input that ends inside a value.
//
// It is the error a decoder returns when the bytes that arrived are not enough
// for the value the schema describes. Encoders report a short output buffer with
// ErrBufferTooSmall instead, so the two failures are distinguishable.
var ErrTruncated = errors.New(ErrorPrefix + "truncated input")

// ErrBufferTooSmall reports an output buffer that cannot hold the value.
//
// Marshal has no error return, so it panics with this value. Every codec uses it,
// which lets a caller recognise a short buffer with one recover.
var ErrBufferTooSmall = errors.New(ErrorPrefix + "buffer too small")

// ErrWrongLength reports a length that does not match the type, such as a short array.
var ErrWrongLength = errors.New(ErrorPrefix + "wrong length")

// Serializer is the contract every codec in this module implements: encode into a caller-owned buffer, decode from one, report the encoded size, and skip a value.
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

// Marshal allocates a buffer of SizeBinco bytes and lets v fill it.
func Marshal(v Marshaller) (bs []byte) {
	bs = make([]byte, v.SizeBinco())
	checkWritten("marshaller", v.MarshalBinco(bs), len(bs))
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

// DecodeExact is Decode, but refuses input that continues after the value.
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
