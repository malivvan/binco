package byte

import (
	"math"

	"github.com/malivvan/binco"
)

// scalarFloat64 serializes a float64 through its IEEE 754 bit pattern.
var scalarFloat64 = scalarF64Codec{}

type scalarF64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarF64Codec) FixedWidth() int { return binco.Num64Size }

func (s scalarF64Codec) Marshal(v float64, bs []byte) (n int) {
	return putLE64(math.Float64bits(v), bs)
}

func (s scalarF64Codec) Unmarshal(bs []byte) (v float64, n int, err error) {
	uv, n, err := readLE64[uint64](bs)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (s scalarF64Codec) Size(v float64) (size int) {
	return binco.Num64Size
}

func (s scalarF64Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger64(bs)
}

// scalarFloat32 serializes a float32 through its IEEE 754 bit pattern.
var scalarFloat32 = scalarF32Codec{}

type scalarF32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarF32Codec) FixedWidth() int { return binco.Num32Size }

func (s scalarF32Codec) Marshal(v float32, bs []byte) (n int) {
	return putLE32(math.Float32bits(v), bs)
}

func (s scalarF32Codec) Unmarshal(bs []byte) (v float32, n int, err error) {
	uv, n, err := readLE32[uint32](bs)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (s scalarF32Codec) Size(v float32) (size int) {
	return binco.Num32Size
}

func (s scalarF32Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger32(bs)
}
