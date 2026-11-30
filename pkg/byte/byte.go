// Package byte encodes values into byte slices.
//
// It is the buffer side of binco's two implementations. The codecs are grouped
// by encoding family: Varint holds the variable-length integer codecs, Scalar
// the fixed-width little-endian codecs for numbers, complex numbers and times,
// and Values the codecs for bools, strings, byte slices and their zero-copy
// views. The container and pointer serializers are package-level constructors
// because they take a config and an element codec of their own.
//
// The same values are encoded by the wire package (pkg/wire/codec) one byte at a
// time; both trees emit identical bytes.
package byte
