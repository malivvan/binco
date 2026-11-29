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

// ErrSchemaMismatch reports a payload whose schema fingerprint does not match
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
