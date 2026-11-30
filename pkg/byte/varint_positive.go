package byte

import (
	"math"

	"github.com/malivvan/binco"
)

// varintPositiveInt8 serializes a non-negative int8 without ZigZag mapping.
//
// Unmarshalling a value above math.MaxInt8 returns ErrOverflow instead of
// wrapping to a negative number. Marshalling a negative value panics with
// ErrOverflow, because a positive codec cannot represent it.
var varintPositiveInt8 = varintPosI8Codec{}

type varintPosI8Codec struct{}

func (s varintPosI8Codec) Marshal(v int8, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return putUnsigned(uint8(v), bs)
}

func (s varintPosI8Codec) Unmarshal(bs []byte) (v int8, n int, err error) {
	uv, n, err := varintUint8.Unmarshal(bs)
	if err != nil {
		return
	}
	if uv > math.MaxInt8 {
		return 0, n, binco.ErrOverflow
	}
	return int8(uv), n, nil
}

func (s varintPosI8Codec) Size(v int8) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint8(v))
}

func (s varintPosI8Codec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// varintPositiveInt16 serializes a non-negative int16 without ZigZag mapping.
var varintPositiveInt16 = varintPosI16Codec{}

type varintPosI16Codec struct{}

func (s varintPosI16Codec) Marshal(v int16, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return putUnsigned(uint16(v), bs)
}

func (s varintPosI16Codec) Unmarshal(bs []byte) (v int16, n int, err error) {
	uv, n, err := varintUint16.Unmarshal(bs)
	if err != nil {
		return
	}
	if uv > math.MaxInt16 {
		return 0, n, binco.ErrOverflow
	}
	return int16(uv), n, nil
}

func (s varintPosI16Codec) Size(v int16) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint16(v))
}

func (s varintPosI16Codec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// varintPositiveInt32 serializes a non-negative int32 without ZigZag mapping.
var varintPositiveInt32 = varintPosI32Codec{}

type varintPosI32Codec struct{}

func (s varintPosI32Codec) Marshal(v int32, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return putUnsigned(uint32(v), bs)
}

func (s varintPosI32Codec) Unmarshal(bs []byte) (v int32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(bs)
	if err != nil {
		return
	}
	if uv > math.MaxInt32 {
		return 0, n, binco.ErrOverflow
	}
	return int32(uv), n, nil
}

func (s varintPosI32Codec) Size(v int32) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint32(v))
}

func (s varintPosI32Codec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// varintPositiveInt64 serializes a non-negative int64 without ZigZag mapping.
var varintPositiveInt64 = varintPosI64Codec{}

type varintPosI64Codec struct{}

func (s varintPosI64Codec) Marshal(v int64, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return putUnsigned(uint64(v), bs)
}

func (s varintPosI64Codec) Unmarshal(bs []byte) (v int64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(bs)
	if err != nil {
		return
	}
	if uv > math.MaxInt64 {
		return 0, n, binco.ErrOverflow
	}
	return int64(uv), n, nil
}

func (s varintPosI64Codec) Size(v int64) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint64(v))
}

func (s varintPosI64Codec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// varintPositiveInt serializes a non-negative int without ZigZag mapping.
//
// The wire width is always 64 bits. A value that does not fit the host int, or
// a negative value, is reported as ErrOverflow.
var varintPositiveInt = varintPositiveIntWordCodec{}

type varintPositiveIntWordCodec struct{}

func (s varintPositiveIntWordCodec) Marshal(v int, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint64.Marshal(uint64(v), bs)
}

func (s varintPositiveIntWordCodec) Unmarshal(bs []byte) (v int, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(bs)
	if err != nil {
		return
	}
	iv := int64(uv)
	if uv > math.MaxInt64 || int64(int(iv)) != iv {
		return 0, n, binco.ErrOverflow
	}
	return int(iv), n, nil
}

func (s varintPositiveIntWordCodec) Size(v int) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint64.Size(uint64(v))
}

func (s varintPositiveIntWordCodec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}
