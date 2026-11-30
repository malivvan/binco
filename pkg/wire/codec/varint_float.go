package codec

import (
	"math"

	"github.com/malivvan/binco/pkg/wire"
)

// varintFloat64 serializes a float64 through its IEEE 754 bit pattern.
var varintFloat64 = varintF64Codec{}

type varintF64Codec struct{}

func (varintF64Codec) Marshal(v float64, w wire.Writer) (n int, err error) {
	return putUnsigned(math.Float64bits(v), w)
}

func (varintF64Codec) Unmarshal(r wire.Reader) (v float64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (varintF64Codec) Size(v float64) int {
	return unsignedLen(math.Float64bits(v))
}

func (varintF64Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint64.Skip(r)
}

// varintFloat32 serializes a float32 through its IEEE 754 bit pattern.
var varintFloat32 = varintF32Codec{}

type varintF32Codec struct{}

func (varintF32Codec) Marshal(v float32, w wire.Writer) (n int, err error) {
	return putUnsigned(math.Float32bits(v), w)
}

func (varintF32Codec) Unmarshal(r wire.Reader) (v float32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(r)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (varintF32Codec) Size(v float32) int {
	return unsignedLen(math.Float32bits(v))
}

func (varintF32Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint32.Skip(r)
}
