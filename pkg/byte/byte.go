// Package byte encodes values into byte slices.
//
// It is the buffer side of binco's two implementations. The codecs are grouped
// by encoding family: Varint holds the variable-length integer codecs, Scalar
// the fixed-width little-endian codecs for numbers, complex numbers and times,
// and Values the codecs for bools, strings, byte slices and their zero-copy
// views. The container and pointer serializers are package-level constructors
// because they take a config and an element codec of their own.
//
// Values.String and Values.ByteSlice copy their value while decoding;
// Values.StringView and Values.ByteSliceView alias the input buffer instead.
// The view codecs emit the same bytes and are faster, but the returned value is
// valid only while the buffer is, and the buffer must not be modified.
//
// Lengths are written with Varint.PositiveInt unless a serializer passes another
// length codec through options. Containers can be validated while decoding: a
// validator passed through options runs as soon as the length, key or element it
// describes has been decoded.
//
// Decoding is bounded by the input: a container grows as its elements are read
// instead of being allocated from the declared length, and a length whose
// elements consume no bytes at all is capped by binco.MaxZeroSizeElements.
// Slices of fixed-width scalars take a bulk copy path when the element codec
// reports binco.FixedWidth.
//
// The same values are encoded by pkg/wire/codec one byte at a time; both trees
// emit identical bytes.
package byte
