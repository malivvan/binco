package byte

import (
	"strconv"

	"github.com/malivvan/binco"
)

// EncodeZigZag maps a signed value onto the unsigned range, so that -1, 1, -2, 2 become 1, 2, 3, 4.
func EncodeZigZag[T binco.Signed](t T) T {
	if t < 0 {
		return ^(t << 1)
	}
	return t << 1
}

// DecodeZigZag is the inverse of EncodeZigZag.
func DecodeZigZag[T binco.Unsigned](t T) T {
	if t&1 == 1 {
		return ^(t >> 1)
	}
	return t >> 1
}

// varintInt8 serializes an int8.
var varintInt8 = varintI8Codec{}

type varintI8Codec struct{}

func (s varintI8Codec) Marshal(v int8, bs []byte) (n int) {
	return putUnsigned(uint8(EncodeZigZag(v)), bs)
}

func (s varintI8Codec) Unmarshal(bs []byte) (v int8, n int, err error) {
	uv, n, err := varintUint8.Unmarshal(bs)
	if err != nil {
		return
	}
	return int8(DecodeZigZag(uv)), n, nil
}

func (s varintI8Codec) Size(v int8) (size int) {
	return unsignedLen(uint8(EncodeZigZag(v)))
}

func (s varintI8Codec) Skip(bs []byte) (n int, err error) {
	return varintUint8.Skip(bs)
}

// varintInt16 serializes an int16.
var varintInt16 = varintI16Codec{}

type varintI16Codec struct{}

func (s varintI16Codec) Marshal(v int16, bs []byte) (n int) {
	return putUnsigned(uint16(EncodeZigZag(v)), bs)
}

func (s varintI16Codec) Unmarshal(bs []byte) (v int16, n int, err error) {
	uv, n, err := varintUint16.Unmarshal(bs)
	if err != nil {
		return
	}
	return int16(DecodeZigZag(uv)), n, nil
}

func (s varintI16Codec) Size(v int16) (size int) {
	return unsignedLen(uint16(EncodeZigZag(v)))
}

func (s varintI16Codec) Skip(bs []byte) (n int, err error) {
	return varintUint16.Skip(bs)
}

// varintInt32 serializes an int32.
var varintInt32 = varintI32Codec{}

type varintI32Codec struct{}

func (s varintI32Codec) Marshal(v int32, bs []byte) (n int) {
	return putUnsigned(uint32(EncodeZigZag(v)), bs)
}

func (s varintI32Codec) Unmarshal(bs []byte) (v int32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(bs)
	if err != nil {
		return
	}
	return int32(DecodeZigZag(uv)), n, nil
}

func (s varintI32Codec) Size(v int32) (size int) {
	return unsignedLen(uint32(EncodeZigZag(v)))
}

func (s varintI32Codec) Skip(bs []byte) (n int, err error) {
	return varintUint32.Skip(bs)
}

// varintInt64 serializes an int64.
var varintInt64 = varintI64Codec{}

type varintI64Codec struct{}

func (s varintI64Codec) Marshal(v int64, bs []byte) (n int) {
	return putUnsigned(uint64(EncodeZigZag(v)), bs)
}

func (s varintI64Codec) Unmarshal(bs []byte) (v int64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(bs)
	if err != nil {
		return
	}
	return int64(DecodeZigZag(uv)), n, nil
}

func (s varintI64Codec) Size(v int64) (size int) {
	return unsignedLen(uint64(EncodeZigZag(v)))
}

func (s varintI64Codec) Skip(bs []byte) (n int, err error) {
	return varintUint64.Skip(bs)
}

// varintInt serializes an int. The wire width is always 64 bits, whatever the host
// word size is, so a payload written on amd64 reads back on a 32-bit build.
// Values that do not fit the host int are reported as ErrOverflow.
var varintInt = varintIntWordCodec{}

type varintIntWordCodec struct{}

func (s varintIntWordCodec) Marshal(v int, bs []byte) (n int) {
	return putUnsigned(uint64(EncodeZigZag(int64(v))), bs)
}

func (s varintIntWordCodec) Unmarshal(bs []byte) (v int, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(bs)
	if err != nil {
		return
	}
	iv := int64(DecodeZigZag(uv))
	v, err = binco.IntFromWord(iv, strconv.IntSize)
	return v, n, err
}

func (s varintIntWordCodec) Size(v int) (size int) {
	return unsignedLen(uint64(EncodeZigZag(int64(v))))
}

func (s varintIntWordCodec) Skip(bs []byte) (n int, err error) {
	// Decode so that a 32-bit host rejects a value it cannot hold here too.
	_, n, err = s.Unmarshal(bs)
	return
}
