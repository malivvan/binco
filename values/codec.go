// Package values encodes the types that need more than a fixed-width number:
// bools, strings, byte slices, pointers, slices, maps and arrays.
//
// String and ByteSlice copy their value while decoding; StringView and
// ByteSliceView alias the input buffer instead. The view codecs emit the same
// bytes and are faster, but the value they return is only valid while the
// buffer is, and the buffer must not be modified.
//
// Lengths are written with varint.PositiveInt unless a serializer passes another
// length codec through options. Containers can be validated while decoding: a
// validator passed through options is run as soon as the length, key or element
// it describes has been decoded.
//
// Decoding is bounded by the input: a container grows as its elements are read
// instead of being allocated from the declared length, and a length whose
// elements consume no bytes at all is capped by binco.MaxZeroSizeElements.
// Slices of fixed-width scalars take a bulk copy path when the element codec
// reports binco.FixedWidth.

package values

import "github.com/malivvan/binco"

// Bool serializes a bool as a single byte.
var Bool = boolCodec{}

type boolCodec struct{}

func (s boolCodec) Marshal(v bool, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 1)
	if v {
		bs[0] = 1
	} else {
		bs[0] = 0
	}
	return 1
}

func (s boolCodec) Unmarshal(bs []byte) (v bool, n int, err error) {
	if len(bs) < 1 {
		return false, 0, binco.ErrTruncated
	}
	if bs[0] > 1 {
		return false, 0, binco.ErrWrongFormat
	}
	return bs[0] == 1, 1, nil
}

func (s boolCodec) Size(_ bool) (size int) {
	return 1
}

func (s boolCodec) Skip(bs []byte) (n int, err error) {
	return SkipBool(bs)
}

// SkipBool advances over an encoded bool.
func SkipBool(bs []byte) (n int, err error) {
	if len(bs) < 1 {
		return 0, binco.ErrTruncated
	}
	if bs[0] == 0 || bs[0] == 1 {
		return 1, nil
	}
	return 0, binco.ErrWrongFormat
}
