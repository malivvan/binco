// Package binco is a binary serialization toolkit for schema-driven formats.
//
// A codec turns a value into bytes and back. Serializers write into a buffer the
// caller owns, so a steady-state program can reuse one buffer and allocate
// nothing while encoding. The same format is available over byte streams in the
// subpackage stream, is generated for user types by subpackage gen, and supports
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
	"math"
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
// to an int being read back as a *string. It is not the payload-level mistake
// that WrongTypeError reports.
var ErrPointerTypeMismatch = errors.New(ErrorPrefix + "pointer type mismatch")

// ErrNilInterface reports a nil interface value where a concrete
// implementation was required. It is reserved for custom codecs; generated
// codecs encode a nil interface as the reserved identifier 0.
var ErrNilInterface = errors.New(ErrorPrefix + "nil interface")

// ErrWrongArrayType reports that NewArraySerializer was built with type
// parameters that do not describe an array of the element type.
var ErrWrongArrayType = errors.New(ErrorPrefix + "wrong array type")

// ErrSchemaMismatch reports a payload whose schema fingerprint does not match
// the one the serializer was generated for. NewSchemaSerializer raises it.
var ErrSchemaMismatch = errors.New(ErrorPrefix + "schema mismatch")

// ErrDuplicateType reports two types that resolve to the same type identifier,
// or two declarations that would receive the same generated name.
var ErrDuplicateType = errors.New(ErrorPrefix + "duplicate type")

// MaxDepth is the deepest nesting of a recursive value a codec accepts before
// returning ErrTooDeep. values.NewPointerSerializer and the generated interface
// dispatchers count against it.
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

// ErrBudgetExceeded reports a decode that exceeded its byte or element budget.
var ErrBudgetExceeded = errors.New(ErrorPrefix + "budget exceeded")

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

// UnexpectedTypeError reports a type identifier that the reader does not know.
type UnexpectedTypeError struct {
	typ Type
}

// NewUnexpectedTypeError builds an UnexpectedTypeError for typ.
func NewUnexpectedTypeError(typ Type) UnexpectedTypeError {
	return UnexpectedTypeError{typ: typ.Clone()}
}

// TypeID returns the identifier that was read.
func (e UnexpectedTypeError) TypeID() Type {
	return e.typ.Clone()
}

// Error implements error.
func (e UnexpectedTypeError) Error() string {
	return fmt.Sprintf(ErrorPrefix+"unexpected type %s", e.typ.String())
}

// WrongTypeError reports a payload written as a different type than the one expected.
type WrongTypeError struct {
	expected Type
	actual   Type
}

// NewWrongTypeError builds a WrongTypeError.
func NewWrongTypeError(expected, actual Type) WrongTypeError {
	return WrongTypeError{expected: expected.Clone(), actual: actual.Clone()}
}

// Expected returns the identifier the reader was built for.
func (e WrongTypeError) Expected() Type {
	return e.expected.Clone()
}

// Actual returns the identifier found in the payload.
func (e WrongTypeError) Actual() Type {
	return e.actual.Clone()
}

// Error implements error.
func (e WrongTypeError) Error() string {
	return fmt.Sprintf(ErrorPrefix+"wrong type, expected %s, got %s",
		e.expected.String(), e.actual.String())
}

// Budget is a caller-owned limit on the total bytes and container elements one
// decode may consume.
//
// A nil *Budget means no accounting. A zero or negative maximum means that
// dimension is unlimited. A Budget is not safe for concurrent use: create one
// per decode (or per goroutine) and call Reset before reusing it.
type Budget struct {
	maxBytes int64
	maxElems int64
	bytes    int64
	elems    int64
}

// NewBudget returns a budget allowing maxBytes decoded bytes and maxElems
// container elements. A maximum <= 0 means unlimited in that dimension.
func NewBudget(maxBytes, maxElems int64) *Budget {
	return &Budget{maxBytes: maxBytes, maxElems: maxElems}
}

// Reset returns the running totals to zero.
func (b *Budget) Reset() {
	if b == nil {
		return
	}
	b.bytes = 0
	b.elems = 0
}

// AddBytes charges n decoded bytes and reports ErrBudgetExceeded above the
// byte limit.
func (b *Budget) AddBytes(n int) error {
	if b == nil {
		return nil
	}
	if n < 0 {
		return ErrNegativeLength
	}
	if b.maxBytes > 0 && (int64(n) > b.maxBytes || b.bytes > b.maxBytes-int64(n)) {
		return fmt.Errorf("%w: %d bytes exceed the %d-byte budget", ErrBudgetExceeded, b.bytes+int64(n), b.maxBytes)
	}
	b.bytes += int64(n)
	return nil
}

// AddElems charges n decoded container elements and reports
// ErrBudgetExceeded above the element limit.
func (b *Budget) AddElems(n int) error {
	if b == nil {
		return nil
	}
	if n < 0 {
		return ErrNegativeLength
	}
	if b.maxElems > 0 && (int64(n) > b.maxElems || b.elems > b.maxElems-int64(n)) {
		return fmt.Errorf("%w: %d elements exceed the %d-element budget", ErrBudgetExceeded, b.elems+int64(n), b.maxElems)
	}
	b.elems += int64(n)
	return nil
}

// Bytes returns the number of bytes charged so far.
func (b *Budget) Bytes() int64 {
	if b == nil {
		return 0
	}
	return b.bytes
}

// Elems returns the number of elements charged so far.
func (b *Budget) Elems() int64 {
	if b == nil {
		return 0
	}
	return b.elems
}

// CheckLengthBudget is CheckLength plus a budget charge for the body.
func CheckLengthBudget(bs []byte, n, length int, b *Budget) error {
	if err := CheckLength(bs, n, length); err != nil {
		return err
	}
	return b.AddBytes(length)
}

// CheckLengthElemBudget is CheckLengthElem plus a budget charge for the
// elements and their raw bytes.
func CheckLengthElemBudget(bs []byte, n, length, elemSize int, b *Budget) error {
	if err := CheckLengthElem(bs, n, length, elemSize); err != nil {
		return err
	}
	if err := b.AddElems(length); err != nil {
		return err
	}
	if elemSize > 0 && length > math.MaxInt/elemSize {
		return ErrTooLargeLength
	}
	return b.AddBytes(length * elemSize)
}
