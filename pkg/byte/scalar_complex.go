package byte

import (
	"math"

	"github.com/malivvan/binco"
)

// scalarComplex64 serializes a complex64 as its real and imaginary IEEE 754 parts,
// each little-endian.
var scalarComplex64 = scalarC64Codec{}

type scalarC64Codec struct{}

// FixedWidth reports the encoded size of one value.
func (s scalarC64Codec) FixedWidth() int { return 2 * binco.Num32Size }

func (s scalarC64Codec) Marshal(v complex64, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 2*binco.Num32Size)
	putLE32(math.Float32bits(real(v)), bs)
	putLE32(math.Float32bits(imag(v)), bs[binco.Num32Size:])
	return 2 * binco.Num32Size
}

func (s scalarC64Codec) Unmarshal(bs []byte) (v complex64, n int, err error) {
	if len(bs) < 2*binco.Num32Size {
		return 0, 0, binco.ErrTruncated
	}
	r, _, _ := readLE32[uint32](bs)
	i, _, _ := readLE32[uint32](bs[binco.Num32Size:])
	return complex(math.Float32frombits(r), math.Float32frombits(i)), 2 * binco.Num32Size, nil
}

func (s scalarC64Codec) Size(v complex64) (size int) { return 2 * binco.Num32Size }

func (s scalarC64Codec) Skip(bs []byte) (n int, err error) {
	if len(bs) < 2*binco.Num32Size {
		return 0, binco.ErrTruncated
	}
	return 2 * binco.Num32Size, nil
}

// scalarComplex128 serializes a complex128 as its real and imaginary IEEE 754 parts,
// each little-endian.
var scalarComplex128 = scalarC128Codec{}

type scalarC128Codec struct{}

// FixedWidth reports the encoded size of one value.
func (s scalarC128Codec) FixedWidth() int { return 2 * binco.Num64Size }

func (s scalarC128Codec) Marshal(v complex128, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 2*binco.Num64Size)
	putLE64(math.Float64bits(real(v)), bs)
	putLE64(math.Float64bits(imag(v)), bs[binco.Num64Size:])
	return 2 * binco.Num64Size
}

func (s scalarC128Codec) Unmarshal(bs []byte) (v complex128, n int, err error) {
	if len(bs) < 2*binco.Num64Size {
		return 0, 0, binco.ErrTruncated
	}
	r, _, _ := readLE64[uint64](bs)
	i, _, _ := readLE64[uint64](bs[binco.Num64Size:])
	return complex(math.Float64frombits(r), math.Float64frombits(i)), 2 * binco.Num64Size, nil
}

func (s scalarC128Codec) Size(v complex128) (size int) { return 2 * binco.Num64Size }

func (s scalarC128Codec) Skip(bs []byte) (n int, err error) {
	if len(bs) < 2*binco.Num64Size {
		return 0, binco.ErrTruncated
	}
	return 2 * binco.Num64Size, nil
}
