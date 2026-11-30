package codec

import (
	"math"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
)

// scalarFloat64 serializes a float64 through its IEEE 754 bit pattern.
var scalarFloat64 = scalarF64Codec{}

type scalarF64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarF64Codec) FixedWidth() int { return binco.Num64Size }

func (scalarF64Codec) Marshal(v float64, w wire.Writer) (n int, err error) {
	return writeLE64(math.Float64bits(v), w)
}

func (scalarF64Codec) Unmarshal(r wire.Reader) (v float64, n int, err error) {
	uv, n, err := readLE64[uint64](r)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (scalarF64Codec) Size(v float64) int {
	return widthOf64(v)
}

func (scalarF64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE64(r)
}

// scalarFloat32 serializes a float32 through its IEEE 754 bit pattern.
var scalarFloat32 = scalarF32Codec{}

type scalarF32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarF32Codec) FixedWidth() int { return binco.Num32Size }

func (scalarF32Codec) Marshal(v float32, w wire.Writer) (n int, err error) {
	return writeLE32(math.Float32bits(v), w)
}

func (scalarF32Codec) Unmarshal(r wire.Reader) (v float32, n int, err error) {
	uv, n, err := readLE32[uint32](r)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (scalarF32Codec) Size(v float32) int {
	return widthOf32(v)
}

func (scalarF32Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE32(r)
}
