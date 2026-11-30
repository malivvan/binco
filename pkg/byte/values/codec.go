// Package values encodes bools, strings, byte slices, slices, maps, arrays and
// pointers. StringView and ByteSliceView alias the input buffer; the plain
// codecs copy their value while decoding.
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
