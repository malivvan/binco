package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
)

// Bool serializes a bool as a single byte.
var Bool = boolCodec{}

type boolCodec struct{}

func (boolCodec) Marshal(v bool, w stream.Writer) (n int, err error) {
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

func (boolCodec) Unmarshal(r stream.Reader) (v bool, n int, err error) {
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

func (boolCodec) Skip(r stream.Reader) (n int, err error) {
	return SkipBool(r)
}

// SizeBool reports the encoded size of a bool.
func SizeBool(v bool) (size int) {
	return 1
}

// SkipBool advances over an encoded bool.
func SkipBool(r stream.Reader) (n int, err error) {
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
