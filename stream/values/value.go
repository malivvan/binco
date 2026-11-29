// Package values writes bools, strings, byte slices, pointers, slices, maps and
// arrays to a stream.
//
// A stream cannot hand out a view of bytes it has not read, so every string and
// byte slice is allocated while decoding; the buffer tree's zero-copy codecs
// (StringView, ByteSliceView) have no counterpart here.
//
// Lengths use varint.PositiveInt unless another length codec is passed through
// options. Validators passed through options run while data is decoded, which is
// how a reader protects itself from a length that does not match the payload.
package values
