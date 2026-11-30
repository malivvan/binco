package codec

import (
	"math"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
)

// varintPositiveInt8 serializes a non-negative int8 without ZigZag mapping.
//
// A decoded value above math.MaxInt8 is reported as ErrOverflow instead of
// wrapping to a negative number; Marshal returns ErrOverflow for a negative
// value, and Size panics with it, matching the buffer codec.
var varintPositiveInt8 = varintPosI8Codec{}

type varintPosI8Codec struct{}

func (varintPosI8Codec) Marshal(v int8, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint8(v), w)
}

func (varintPosI8Codec) Unmarshal(r wire.Reader) (v int8, n int, err error) {
	uv, n, err := varintUint8.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt8 {
		return 0, n, binco.ErrOverflow
	}
	return int8(uv), n, nil
}

func (varintPosI8Codec) Size(v int8) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint8.Size(uint8(v))
}

func (varintPosI8Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPosI8Codec{}).Unmarshal(r)
	return
}

// varintPositiveInt16 serializes a non-negative int16 without ZigZag mapping.
var varintPositiveInt16 = varintPosI16Codec{}

type varintPosI16Codec struct{}

func (varintPosI16Codec) Marshal(v int16, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint16(v), w)
}

func (varintPosI16Codec) Unmarshal(r wire.Reader) (v int16, n int, err error) {
	uv, n, err := varintUint16.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt16 {
		return 0, n, binco.ErrOverflow
	}
	return int16(uv), n, nil
}

func (varintPosI16Codec) Size(v int16) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint16.Size(uint16(v))
}

func (varintPosI16Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPosI16Codec{}).Unmarshal(r)
	return
}

// varintPositiveInt32 serializes a non-negative int32 without ZigZag mapping.
var varintPositiveInt32 = varintPosI32Codec{}

type varintPosI32Codec struct{}

func (varintPosI32Codec) Marshal(v int32, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint32(v), w)
}

func (varintPosI32Codec) Unmarshal(r wire.Reader) (v int32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt32 {
		return 0, n, binco.ErrOverflow
	}
	return int32(uv), n, nil
}

func (varintPosI32Codec) Size(v int32) int {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint32.Size(uint32(v))
}

func (varintPosI32Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPosI32Codec{}).Unmarshal(r)
	return
}

// varintPositiveInt64 serializes a non-negative int64 without ZigZag mapping.
var varintPositiveInt64 = varintPosI64Codec{}

type varintPosI64Codec struct{}

func (varintPosI64Codec) Marshal(v int64, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint64(v), w)
}

func (varintPosI64Codec) Unmarshal(r wire.Reader) (v int64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt64 {
		return 0, n, binco.ErrOverflow
	}
	return int64(uv), n, nil
}

func (varintPosI64Codec) Size(v int64) int {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint64(v))
}

func (varintPosI64Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPosI64Codec{}).Unmarshal(r)
	return
}

// varintPositiveInt serializes a non-negative int without ZigZag mapping.
//
// The wire width is always 64 bits; values that do not fit the host int are
// reported as ErrOverflow.
var varintPositiveInt = varintPositiveIntWordCodec{}

type varintPositiveIntWordCodec struct{}

func (varintPositiveIntWordCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return varintUint64.Marshal(uint64(v), w)
}

func (varintPositiveIntWordCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	iv := int64(uv)
	if uv > math.MaxInt64 || int64(int(iv)) != iv {
		return 0, n, binco.ErrOverflow
	}
	return int(iv), n, nil
}

func (varintPositiveIntWordCodec) Size(v int) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint64.Size(uint64(v))
}

func (varintPositiveIntWordCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPositiveIntWordCodec{}).Unmarshal(r)
	return
}
