package byte

import "math"

// varintFloat64 serializes a float64 through its IEEE 754 bit pattern.
var varintFloat64 = varintF64Codec{}

type varintF64Codec struct{}

func (s varintF64Codec) Marshal(v float64, bs []byte) (n int) {
	return putUnsigned(math.Float64bits(v), bs)
}

func (s varintF64Codec) Unmarshal(bs []byte) (v float64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = math.Float64frombits(uv)
	return
}

func (s varintF64Codec) Size(v float64) (size int) {
	return unsignedLen(math.Float64bits(v))
}

func (s varintF64Codec) Skip(bs []byte) (n int, err error) {
	return varintUint64.Skip(bs)
}

// varintFloat32 serializes a float32 through its IEEE 754 bit pattern.
var varintFloat32 = varintF32Codec{}

type varintF32Codec struct{}

func (s varintF32Codec) Marshal(v float32, bs []byte) (n int) {
	return putUnsigned(math.Float32bits(v), bs)
}

func (s varintF32Codec) Unmarshal(bs []byte) (v float32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(bs)
	if err != nil {
		return
	}
	v = math.Float32frombits(uv)
	return
}

func (s varintF32Codec) Size(v float32) (size int) {
	return unsignedLen(math.Float32bits(v))
}

func (s varintF32Codec) Skip(bs []byte) (n int, err error) {
	return varintUint32.Skip(bs)
}
