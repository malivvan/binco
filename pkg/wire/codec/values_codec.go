package codec

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
)

// valuesBool serializes a bool as a single byte.
var valuesBool = boolCodec{}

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
