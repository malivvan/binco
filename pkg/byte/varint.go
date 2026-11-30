package byte

import (
	"github.com/malivvan/binco"
	"math"
	"math/bits"
	"strconv"
)

// putUnsigned stores t in LEB128 form and returns the number of bytes written.
func putUnsigned[T binco.Unsigned](t T, bs []byte) (n int) {
	if t < 0x80 {
		if len(bs) < 1 {
			panic(binco.ErrBufferTooSmall)
		}
		bs[0] = byte(t)
		return 1
	}
	binco.CheckWrite(bs, 0, unsignedLen(t))
	for t >= 0x80 {
		bs[n] = byte(t) | 0x80
		t >>= 7
		n++
	}
	bs[n] = byte(t)
	return n + 1
}

// getUnsigned reads an unsigned varint of at most maxLen bytes.
//
// The encoding must be canonical: a multi-byte value whose final byte is zero
// is rejected with ErrNonCanonical, so every value has exactly one byte
// representation. Without that rule "80 80 80 00" and "00" would both decode
// to zero, which breaks hashing, signing and de-duplication by bytes.
func getUnsigned[T binco.Unsigned](maxVarintLen int, maxLastByte byte,
	bs []byte,
) (t T, n int, err error) {
	if len(bs) == 0 {
		err = binco.ErrTruncated
		return
	}
	if bs[0] < 0x80 {
		return T(bs[0]), 1, nil
	}
	var (
		b     byte
		shift int
	)
	for n, b = range bs {
		n++
		if n == maxVarintLen && b > maxLastByte {
			return 0, n, binco.ErrOverflow
		}
		if b < 0x80 {
			if b == 0 {
				return 0, n, binco.ErrNonCanonical
			}
			t = t | T(b)<<shift
			return
		}
		t = t | T(b&0x7F)<<shift
		shift += 7
	}
	return 0, n, binco.ErrTruncated
}

// unsignedLen reports how many bytes t occupies once encoded.
func unsignedLen[T binco.Unsigned](t T) (size int) {
	return (bits.Len64(uint64(t)|1) + 6) / 7
}

// skipUnsigned advances over one encoded unsigned varint, applying the same
// canonical and overflow rules as getUnsigned.
func skipUnsigned(maxVarintLen int, maxLastByte byte, bs []byte) (n int,
	err error,
) {
	if len(bs) == 0 {
		err = binco.ErrTruncated
		return
	}
	for i := range bs {
		if i+1 == maxVarintLen && bs[i] > maxLastByte {
			return i + 1, binco.ErrOverflow
		}
		if bs[i] < 0x80 {
			if bs[i] == 0 && i > 0 {
				return i + 1, binco.ErrNonCanonical
			}
			return i + 1, nil
		}
	}
	return len(bs), binco.ErrTruncated
}

// varintByte serializes a byte.
var varintByte = varintByteCodec{}

type varintByteCodec struct{}

func (s varintByteCodec) Marshal(v byte, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s varintByteCodec) Unmarshal(bs []byte) (v byte, n int, err error) {
	return getUnsigned[byte](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, bs)
}

func (s varintByteCodec) Size(v byte) (size int) {
	return unsignedLen(v)
}

func (s varintByteCodec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, bs)
}

// varintUint8 serializes a uint8.
var varintUint8 = varintU8Codec{}

type varintU8Codec struct{}

func (s varintU8Codec) Marshal(v uint8, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s varintU8Codec) Unmarshal(bs []byte) (v uint8, n int, err error) {
	return getUnsigned[uint8](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte,
		bs)
}

func (s varintU8Codec) Size(v uint8) (size int) {
	return unsignedLen(v)
}

func (s varintU8Codec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, bs)
}

// varintUint16 serializes a uint16.
var varintUint16 = varintU16Codec{}

type varintU16Codec struct{}

func (s varintU16Codec) Marshal(v uint16, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s varintU16Codec) Unmarshal(bs []byte) (v uint16, n int, err error) {
	return getUnsigned[uint16](binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte,
		bs)
}

func (s varintU16Codec) Size(v uint16) (size int) {
	return unsignedLen(v)
}

func (s varintU16Codec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte, bs)
}

// varintUint32 serializes a uint32.
var varintUint32 = varintU32Codec{}

type varintU32Codec struct{}

func (s varintU32Codec) Marshal(v uint32, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s varintU32Codec) Unmarshal(bs []byte) (v uint32, n int, err error) {
	return getUnsigned[uint32](binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte,
		bs)
}

func (s varintU32Codec) Size(v uint32) (size int) {
	return unsignedLen(v)
}

func (s varintU32Codec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte, bs)
}

// varintUint64 serializes a uint64.
var varintUint64 = varintU64Codec{}

type varintU64Codec struct{}

func (s varintU64Codec) Marshal(v uint64, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s varintU64Codec) Unmarshal(bs []byte) (v uint64, n int, err error) {
	return getUnsigned[uint64](binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte,
		bs)
}

func (s varintU64Codec) Size(v uint64) (size int) {
	return unsignedLen(v)
}

func (s varintU64Codec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte, bs)
}

// varintUint serializes a uint. The wire width is always 64 bits, whatever the host
// word size is, so a payload written on amd64 reads back on a 32-bit build.
// Values that do not fit the host uint are reported as ErrOverflow.
var varintUint = varintUintWordCodec{}

type varintUintWordCodec struct{}

func (s varintUintWordCodec) Marshal(v uint, bs []byte) (n int) {
	return varintUint64.Marshal(uint64(v), bs)
}

func (s varintUintWordCodec) Unmarshal(bs []byte) (v uint, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(bs)
	if err != nil {
		return
	}
	v, err = binco.UintFromWord(uv, strconv.IntSize)
	return
}

func (s varintUintWordCodec) Size(v uint) (size int) {
	return varintUint64.Size(uint64(v))
}

func (s varintUintWordCodec) Skip(bs []byte) (n int, err error) {
	// Decode so that a value the host uint cannot hold is an error here just as
	// it is in Unmarshal.
	_, n, err = s.Unmarshal(bs)
	return
}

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
