package scalar

import (
	"math"

	"github.com/malivvan/binco"
)

// Complex64 serializes a complex64 as its real and imaginary IEEE 754 parts,
// each little-endian.
var Complex64 = c64Codec{}

type c64Codec struct{}

// FixedWidth reports the encoded size of one values.
func (s c64Codec) FixedWidth() int { return 2 * binco.Num32RawSize }

func (s c64Codec) Marshal(v complex64, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 2*binco.Num32RawSize)
	putLE32(math.Float32bits(real(v)), bs)
	putLE32(math.Float32bits(imag(v)), bs[binco.Num32RawSize:])
	return 2 * binco.Num32RawSize
}

func (s c64Codec) Unmarshal(bs []byte) (v complex64, n int, err error) {
	if len(bs) < 2*binco.Num32RawSize {
		return 0, 0, binco.ErrTruncated
	}
	r, _, _ := readLE32[uint32](bs)
	i, _, _ := readLE32[uint32](bs[binco.Num32RawSize:])
	return complex(math.Float32frombits(r), math.Float32frombits(i)), 2 * binco.Num32RawSize, nil
}

func (s c64Codec) Size(v complex64) (size int) { return 2 * binco.Num32RawSize }

func (s c64Codec) Skip(bs []byte) (n int, err error) {
	if len(bs) < 2*binco.Num32RawSize {
		return 0, binco.ErrTruncated
	}
	return 2 * binco.Num32RawSize, nil
}

// Complex128 serializes a complex128 as its real and imaginary IEEE 754 parts,
// each little-endian.
var Complex128 = c128Codec{}

type c128Codec struct{}

// FixedWidth reports the encoded size of one values.
func (s c128Codec) FixedWidth() int { return 2 * binco.Num64RawSize }

func (s c128Codec) Marshal(v complex128, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 2*binco.Num64RawSize)
	putLE64(math.Float64bits(real(v)), bs)
	putLE64(math.Float64bits(imag(v)), bs[binco.Num64RawSize:])
	return 2 * binco.Num64RawSize
}

func (s c128Codec) Unmarshal(bs []byte) (v complex128, n int, err error) {
	if len(bs) < 2*binco.Num64RawSize {
		return 0, 0, binco.ErrTruncated
	}
	r, _, _ := readLE64[uint64](bs)
	i, _, _ := readLE64[uint64](bs[binco.Num64RawSize:])
	return complex(math.Float64frombits(r), math.Float64frombits(i)), 2 * binco.Num64RawSize, nil
}

func (s c128Codec) Size(v complex128) (size int) { return 2 * binco.Num64RawSize }

func (s c128Codec) Skip(bs []byte) (n int, err error) {
	if len(bs) < 2*binco.Num64RawSize {
		return 0, binco.ErrTruncated
	}
	return 2 * binco.Num64RawSize, nil
}
