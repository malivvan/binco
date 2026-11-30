// Package codec encodes values one byte at a time into a stream.
//
// It is the wire side of binco's two implementations and emits the same bytes
// as pkg/byte. The codecs are grouped by encoding family: Varint holds the
// variable-length integer codecs, Scalar the fixed-width little-endian codecs
// for numbers, complex numbers and times, and Values the codecs for bools,
// strings and byte slices. The container and pointer serializers are
// package-level constructors because they take a config and an element codec of
// their own.
//
// A wire cannot hand out a view of bytes it has not read, so every string and
// byte slice is allocated while decoding; the buffer tree's zero-copy codecs
// (StringView, ByteSliceView) have no counterpart here.
//
// Lengths use Varint.PositiveInt unless another length codec is passed through
// options. Validators passed through options run while data is decoded, which is
// how a reader protects itself from a length that does not match the payload.
package codec
