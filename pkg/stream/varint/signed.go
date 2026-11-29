package varint

import (
	"strconv"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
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

// Int8 serializes an int8.
var Int8 = i8Codec{}

type i8Codec struct{}

func (i8Codec) Marshal(v int8, w stream.Writer) (n int, err error) {
	return putUnsigned(uint8(EncodeZigZag(v)), w)
}

func (i8Codec) Unmarshal(r stream.Reader) (v int8, n int, err error) {
	uv, n, err := Uint8.Unmarshal(r)
	if err != nil {
		return
	}
	return int8(DecodeZigZag(uv)), n, nil
}

func (i8Codec) Size(v int8) (size int) {
	return Uint8.Size(uint8(EncodeZigZag(v)))
}

func (i8Codec) Skip(r stream.Reader) (n int, err error) {
	return Uint8.Skip(r)
}

// Int16 serializes an int16.
var Int16 = i16Codec{}

type i16Codec struct{}

func (i16Codec) Marshal(v int16, w stream.Writer) (n int, err error) {
	return putUnsigned(uint16(EncodeZigZag(v)), w)
}

func (i16Codec) Unmarshal(r stream.Reader) (v int16, n int, err error) {
	uv, n, err := Uint16.Unmarshal(r)
	if err != nil {
		return
	}
	return int16(DecodeZigZag(uv)), n, nil
}

func (i16Codec) Size(v int16) (size int) {
	return Uint16.Size(uint16(EncodeZigZag(v)))
}

func (i16Codec) Skip(r stream.Reader) (n int, err error) {
	return Uint16.Skip(r)
}

// Int32 serializes an int32.
var Int32 = i32Codec{}

type i32Codec struct{}

func (i32Codec) Marshal(v int32, w stream.Writer) (n int, err error) {
	return putUnsigned(uint32(EncodeZigZag(v)), w)
}

func (i32Codec) Unmarshal(r stream.Reader) (v int32, n int, err error) {
	uv, n, err := Uint32.Unmarshal(r)
	if err != nil {
		return
	}
	return int32(DecodeZigZag(uv)), n, nil
}

func (i32Codec) Size(v int32) int {
	return Uint32.Size(uint32(EncodeZigZag(v)))
}

func (i32Codec) Skip(r stream.Reader) (n int, err error) {
	return Uint32.Skip(r)
}

// Int64 serializes an int64.
var Int64 = i64Codec{}

type i64Codec struct{}

func (i64Codec) Marshal(v int64, w stream.Writer) (n int, err error) {
	return putUnsigned(uint64(EncodeZigZag(v)), w)
}

func (i64Codec) Unmarshal(r stream.Reader) (v int64, n int, err error) {
	uv, n, err := Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	return int64(DecodeZigZag(uv)), n, nil
}

func (i64Codec) Size(v int64) int {
	return unsignedLen(uint64(EncodeZigZag(v)))
}

func (i64Codec) Skip(r stream.Reader) (n int, err error) {
	return Uint64.Skip(r)
}

// Int serializes an int. The stream width is always 64 bits, whatever the host
// word size is.
var Int = intWordCodec{}

type intWordCodec struct{}

func (intWordCodec) Marshal(v int, w stream.Writer) (n int, err error) {
	return putUnsigned(uint64(EncodeZigZag(int64(v))), w)
}

func (intWordCodec) Unmarshal(r stream.Reader) (v int, n int, err error) {
	uv, n, err := Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	iv := int64(DecodeZigZag(uv))
	v, err = binco.IntFromWord(iv, strconv.IntSize)
	return v, n, err
}

func (intWordCodec) Size(v int) (size int) {
	return Uint64.Size(uint64(EncodeZigZag(int64(v))))
}

func (intWordCodec) Skip(r stream.Reader) (n int, err error) {
	_, n, err = intWordCodec{}.Unmarshal(r)
	return
}
