// Package values writes bools, strings, byte slices, pointers, slices, maps and
// arrays to a wire.
//
// A wire cannot hand out a view of bytes it has not read, so every string and
// byte slice is allocated while decoding; the buffer tree's zero-copy codecs
// (StringView, ByteSliceView) have no counterpart here.
//
// Lengths use varint.PositiveInt unless another length codec is passed through
// options. Validators passed through options run while data is decoded, which is
// how a reader protects itself from a length that does not match the payload.

package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
)

// Bool serializes a bool as a single byte.
var Bool = boolCodec{}

type boolCodec struct{}

func (boolCodec) Marshal(v bool, w wire.Writer) (n int, err error) {
	if v {
		err = w.WriteByte(1)
	} else {
		err = w.WriteByte(0)
	}
	if err != nil {
		return
	}
	n = 1
	return
}

func (boolCodec) Unmarshal(r wire.Reader) (v bool, n int, err error) {
	b, err := r.ReadByte()
	if err != nil {
		return
	}
	n = 1
	if b > 1 {
		err = binco.ErrWrongFormat
		return
	}
	v = b == 1
	return
}

func (boolCodec) Size(v bool) (size int) {
	return SizeBool(v)
}

func (boolCodec) Skip(r wire.Reader) (n int, err error) {
	return SkipBool(r)
}

// SizeBool reports the encoded size of a bool.
func SizeBool(v bool) (size int) {
	return 1
}

// SkipBool advances over an encoded bool.
func SkipBool(r wire.Reader) (n int, err error) {
	b, err := r.ReadByte()
	if err != nil {
		return
	}
	n = 1
	if b > 1 {
		err = binco.ErrWrongFormat
	}
	return
}
