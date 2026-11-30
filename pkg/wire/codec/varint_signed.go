package codec

import (
	"strconv"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
)

// EncodeZigZag maps a signed value onto the unsigned range, so that -1, 1, -2, 2 become 1, 2, 3, 4.
func EncodeZigZag[T binco.Signed](t T) T {
	if t < 0 {
		return ^(t << 1)
	} else {
		return t << 1
	}
}

// DecodeZigZag is the inverse of EncodeZigZag.
func DecodeZigZag[T binco.Unsigned](t T) T {
	if t&1 == 1 {
		return ^(t >> 1)
	} else {
		return t >> 1
	}
}

// varintInt8 serializes an int8.
var varintInt8 = varintI8Codec{}

type varintI8Codec struct{}

func (varintI8Codec) Marshal(v int8, w wire.Writer) (n int, err error) {
	return putUnsigned(uint8(EncodeZigZag(v)), w)
}

func (varintI8Codec) Unmarshal(r wire.Reader) (v int8, n int, err error) {
	uv, n, err := varintUint8.Unmarshal(r)
	if err != nil {
		return
	}
	return int8(DecodeZigZag(uv)), n, nil
}

func (varintI8Codec) Size(v int8) (size int) {
	return varintUint8.Size(uint8(EncodeZigZag(v)))
}

func (varintI8Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint8.Skip(r)
}

// varintInt16 serializes an int16.
var varintInt16 = varintI16Codec{}

type varintI16Codec struct{}

func (varintI16Codec) Marshal(v int16, w wire.Writer) (n int, err error) {
	return putUnsigned(uint16(EncodeZigZag(v)), w)
}

func (varintI16Codec) Unmarshal(r wire.Reader) (v int16, n int, err error) {
	uv, n, err := varintUint16.Unmarshal(r)
	if err != nil {
		return
	}
	return int16(DecodeZigZag(uv)), n, nil
}

func (varintI16Codec) Size(v int16) (size int) {
	return varintUint16.Size(uint16(EncodeZigZag(v)))
}

func (varintI16Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint16.Skip(r)
}

// varintInt32 serializes an int32.
var varintInt32 = varintI32Codec{}

type varintI32Codec struct{}

func (varintI32Codec) Marshal(v int32, w wire.Writer) (n int, err error) {
	return putUnsigned(uint32(EncodeZigZag(v)), w)
}

func (varintI32Codec) Unmarshal(r wire.Reader) (v int32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(r)
	if err != nil {
		return
	}
	return int32(DecodeZigZag(uv)), n, nil
}

func (varintI32Codec) Size(v int32) int {
	return varintUint32.Size(uint32(EncodeZigZag(v)))
}

func (varintI32Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint32.Skip(r)
}

// varintInt64 serializes an int64.
var varintInt64 = varintI64Codec{}

type varintI64Codec struct{}

func (varintI64Codec) Marshal(v int64, w wire.Writer) (n int, err error) {
	return putUnsigned(uint64(EncodeZigZag(v)), w)
}

func (varintI64Codec) Unmarshal(r wire.Reader) (v int64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	return int64(DecodeZigZag(uv)), n, nil
}

func (varintI64Codec) Size(v int64) int {
	return unsignedLen(uint64(EncodeZigZag(v)))
}

func (varintI64Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint64.Skip(r)
}

// varintInt serializes an int. The wire width is always 64 bits, whatever the host
// word size is.
var varintInt = varintIntWordCodec{}

type varintIntWordCodec struct{}

func (varintIntWordCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	return putUnsigned(uint64(EncodeZigZag(int64(v))), w)
}

func (varintIntWordCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	iv := int64(DecodeZigZag(uv))
	v, err = binco.IntFromWord(iv, strconv.IntSize)
	return v, n, err
}

func (varintIntWordCodec) Size(v int) (size int) {
	return varintUint64.Size(uint64(EncodeZigZag(int64(v))))
}

func (varintIntWordCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = varintIntWordCodec{}.Unmarshal(r)
	return
}
