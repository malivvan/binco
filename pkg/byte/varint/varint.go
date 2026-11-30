// Package varint encodes integers in a compact, variable-length form: LEB128
// for unsigned values, ZigZag-mapped LEB128 for signed values, and a
// positive-only family for lengths. Floats use the varint of their IEEE 754 bit
// pattern.
package varint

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

// Byte serializes a byte.
var Byte = byteCodec{}

type byteCodec struct{}

func (s byteCodec) Marshal(v byte, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s byteCodec) Unmarshal(bs []byte) (v byte, n int, err error) {
	return getUnsigned[byte](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, bs)
}

func (s byteCodec) Size(v byte) (size int) {
	return unsignedLen(v)
}

func (s byteCodec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, bs)
}

// Uint8 serializes a uint8.
var Uint8 = u8Codec{}

type u8Codec struct{}

func (s u8Codec) Marshal(v uint8, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s u8Codec) Unmarshal(bs []byte) (v uint8, n int, err error) {
	return getUnsigned[uint8](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte,
		bs)
}

func (s u8Codec) Size(v uint8) (size int) {
	return unsignedLen(v)
}

func (s u8Codec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, bs)
}

// Uint16 serializes a uint16.
var Uint16 = u16Codec{}

type u16Codec struct{}

func (s u16Codec) Marshal(v uint16, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s u16Codec) Unmarshal(bs []byte) (v uint16, n int, err error) {
	return getUnsigned[uint16](binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte,
		bs)
}

func (s u16Codec) Size(v uint16) (size int) {
	return unsignedLen(v)
}

func (s u16Codec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte, bs)
}

// Uint32 serializes a uint32.
var Uint32 = u32Codec{}

type u32Codec struct{}

func (s u32Codec) Marshal(v uint32, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s u32Codec) Unmarshal(bs []byte) (v uint32, n int, err error) {
	return getUnsigned[uint32](binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte,
		bs)
}

func (s u32Codec) Size(v uint32) (size int) {
	return unsignedLen(v)
}

func (s u32Codec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte, bs)
}

// Uint64 serializes a uint64.
var Uint64 = u64Codec{}

type u64Codec struct{}

func (s u64Codec) Marshal(v uint64, bs []byte) (n int) {
	return putUnsigned(v, bs)
}

func (s u64Codec) Unmarshal(bs []byte) (v uint64, n int, err error) {
	return getUnsigned[uint64](binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte,
		bs)
}

func (s u64Codec) Size(v uint64) (size int) {
	return unsignedLen(v)
}

func (s u64Codec) Skip(bs []byte) (n int, err error) {
	return skipUnsigned(binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte, bs)
}

// Uint serializes a uint. The wire width is always 64 bits, whatever the host
// word size is, so a payload written on amd64 reads back on a 32-bit build.
// Values that do not fit the host uint are reported as ErrOverflow.
var Uint = uintWordCodec{}

type uintWordCodec struct{}

func (s uintWordCodec) Marshal(v uint, bs []byte) (n int) {
	return Uint64.Marshal(uint64(v), bs)
}

func (s uintWordCodec) Unmarshal(bs []byte) (v uint, n int, err error) {
	uv, n, err := Uint64.Unmarshal(bs)
	if err != nil {
		return
	}
	v, err = binco.UintFromWord(uv, strconv.IntSize)
	return
}

func (s uintWordCodec) Size(v uint) (size int) {
	return Uint64.Size(uint64(v))
}

func (s uintWordCodec) Skip(bs []byte) (n int, err error) {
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

// Int8 serializes an int8.
var Int8 = i8Codec{}

type i8Codec struct{}

func (s i8Codec) Marshal(v int8, bs []byte) (n int) {
	return putUnsigned(uint8(EncodeZigZag(v)), bs)
}

func (s i8Codec) Unmarshal(bs []byte) (v int8, n int, err error) {
	uv, n, err := Uint8.Unmarshal(bs)
	if err != nil {
		return
	}
	return int8(DecodeZigZag(uv)), n, nil
}

func (s i8Codec) Size(v int8) (size int) {
	return unsignedLen(uint8(EncodeZigZag(v)))
}

func (s i8Codec) Skip(bs []byte) (n int, err error) {
	return Uint8.Skip(bs)
}

// Int16 serializes an int16.
var Int16 = i16Codec{}

type i16Codec struct{}

func (s i16Codec) Marshal(v int16, bs []byte) (n int) {
	return putUnsigned(uint16(EncodeZigZag(v)), bs)
}

func (s i16Codec) Unmarshal(bs []byte) (v int16, n int, err error) {
	uv, n, err := Uint16.Unmarshal(bs)
	if err != nil {
		return
	}
	return int16(DecodeZigZag(uv)), n, nil
}

func (s i16Codec) Size(v int16) (size int) {
	return unsignedLen(uint16(EncodeZigZag(v)))
}

func (s i16Codec) Skip(bs []byte) (n int, err error) {
	return Uint16.Skip(bs)
}

// Int32 serializes an int32.
var Int32 = i32Codec{}

type i32Codec struct{}

func (s i32Codec) Marshal(v int32, bs []byte) (n int) {
	return putUnsigned(uint32(EncodeZigZag(v)), bs)
}

func (s i32Codec) Unmarshal(bs []byte) (v int32, n int, err error) {
	uv, n, err := Uint32.Unmarshal(bs)
	if err != nil {
		return
	}
	return int32(DecodeZigZag(uv)), n, nil
}

func (s i32Codec) Size(v int32) (size int) {
	return unsignedLen(uint32(EncodeZigZag(v)))
}

func (s i32Codec) Skip(bs []byte) (n int, err error) {
	return Uint32.Skip(bs)
}

// Int64 serializes an int64.
var Int64 = i64Codec{}

type i64Codec struct{}

func (s i64Codec) Marshal(v int64, bs []byte) (n int) {
	return putUnsigned(uint64(EncodeZigZag(v)), bs)
}

func (s i64Codec) Unmarshal(bs []byte) (v int64, n int, err error) {
	uv, n, err := Uint64.Unmarshal(bs)
	if err != nil {
		return
	}
	return int64(DecodeZigZag(uv)), n, nil
}

func (s i64Codec) Size(v int64) (size int) {
	return unsignedLen(uint64(EncodeZigZag(v)))
}

func (s i64Codec) Skip(bs []byte) (n int, err error) {
	return Uint64.Skip(bs)
}

// Int serializes an int. The wire width is always 64 bits, whatever the host
// word size is, so a payload written on amd64 reads back on a 32-bit build.
// Values that do not fit the host int are reported as ErrOverflow.
var Int = intWordCodec{}

type intWordCodec struct{}

func (s intWordCodec) Marshal(v int, bs []byte) (n int) {
	return putUnsigned(uint64(EncodeZigZag(int64(v))), bs)
}

func (s intWordCodec) Unmarshal(bs []byte) (v int, n int, err error) {
	uv, n, err := Uint64.Unmarshal(bs)
	if err != nil {
		return
	}
	iv := int64(DecodeZigZag(uv))
	v, err = binco.IntFromWord(iv, strconv.IntSize)
	return v, n, err
}

func (s intWordCodec) Size(v int) (size int) {
	return unsignedLen(uint64(EncodeZigZag(int64(v))))
}

func (s intWordCodec) Skip(bs []byte) (n int, err error) {
	// Decode so that a 32-bit host rejects a value it cannot hold here too.
	_, n, err = s.Unmarshal(bs)
	return
}

// PositiveInt8 serializes a non-negative int8 without ZigZag mapping.
//
// Unmarshalling a value above math.MaxInt8 returns ErrOverflow instead of
// wrapping to a negative number. Marshalling a negative value panics with
// ErrOverflow, because a positive codec cannot represent it.
var PositiveInt8 = posI8Codec{}

type posI8Codec struct{}

func (s posI8Codec) Marshal(v int8, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return putUnsigned(uint8(v), bs)
}

func (s posI8Codec) Unmarshal(bs []byte) (v int8, n int, err error) {
	uv, n, err := Uint8.Unmarshal(bs)
	if err != nil {
		return
	}
	if uv > math.MaxInt8 {
		return 0, n, binco.ErrOverflow
	}
	return int8(uv), n, nil
}

func (s posI8Codec) Size(v int8) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint8(v))
}

func (s posI8Codec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// PositiveInt16 serializes a non-negative int16 without ZigZag mapping.
var PositiveInt16 = posI16Codec{}

type posI16Codec struct{}

func (s posI16Codec) Marshal(v int16, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return putUnsigned(uint16(v), bs)
}

func (s posI16Codec) Unmarshal(bs []byte) (v int16, n int, err error) {
	uv, n, err := Uint16.Unmarshal(bs)
	if err != nil {
		return
	}
	if uv > math.MaxInt16 {
		return 0, n, binco.ErrOverflow
	}
	return int16(uv), n, nil
}

func (s posI16Codec) Size(v int16) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint16(v))
}

func (s posI16Codec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// PositiveInt32 serializes a non-negative int32 without ZigZag mapping.
var PositiveInt32 = posI32Codec{}

type posI32Codec struct{}

func (s posI32Codec) Marshal(v int32, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return putUnsigned(uint32(v), bs)
}

func (s posI32Codec) Unmarshal(bs []byte) (v int32, n int, err error) {
	uv, n, err := Uint32.Unmarshal(bs)
	if err != nil {
		return
	}
	if uv > math.MaxInt32 {
		return 0, n, binco.ErrOverflow
	}
	return int32(uv), n, nil
}

func (s posI32Codec) Size(v int32) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint32(v))
}

func (s posI32Codec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// PositiveInt64 serializes a non-negative int64 without ZigZag mapping.
var PositiveInt64 = posI64Codec{}

type posI64Codec struct{}

func (s posI64Codec) Marshal(v int64, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return putUnsigned(uint64(v), bs)
}

func (s posI64Codec) Unmarshal(bs []byte) (v int64, n int, err error) {
	uv, n, err := Uint64.Unmarshal(bs)
	if err != nil {
		return
	}
	if uv > math.MaxInt64 {
		return 0, n, binco.ErrOverflow
	}
	return int64(uv), n, nil
}

func (s posI64Codec) Size(v int64) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint64(v))
}

func (s posI64Codec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// PositiveInt serializes a non-negative int without ZigZag mapping.
//
// The wire width is always 64 bits. A value that does not fit the host int, or
// a negative value, is reported as ErrOverflow.
var PositiveInt = positiveIntWordCodec{}

type positiveIntWordCodec struct{}

func (s positiveIntWordCodec) Marshal(v int, bs []byte) (n int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return Uint64.Marshal(uint64(v), bs)
}

func (s positiveIntWordCodec) Unmarshal(bs []byte) (v int, n int, err error) {
	uv, n, err := Uint64.Unmarshal(bs)
	if err != nil {
		return
	}
	iv := int64(uv)
	if uv > math.MaxInt64 || int64(int(iv)) != iv {
		return 0, n, binco.ErrOverflow
	}
	return int(iv), n, nil
}

func (s positiveIntWordCodec) Size(v int) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return Uint64.Size(uint64(v))
}

func (s positiveIntWordCodec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}

// Float64 serializes a float64 through its IEEE 754 bit pattern.
var Float64 = f64Codec{}

type f64Codec struct{}

func (s f64Codec) Marshal(v float64, bs []byte) (n int) {
	return putUnsigned(math.Float64bits(v), bs)
}

func (s f64Codec) Unmarshal(bs []byte) (v float64, n int, err error) {
	uv, n, err := Uint64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = math.Float64frombits(uv)
	return
}

func (s f64Codec) Size(v float64) (size int) {
	return unsignedLen(math.Float64bits(v))
}

func (s f64Codec) Skip(bs []byte) (n int, err error) {
	return Uint64.Skip(bs)
}

// Float32 serializes a float32 through its IEEE 754 bit pattern.
var Float32 = f32Codec{}

type f32Codec struct{}

func (s f32Codec) Marshal(v float32, bs []byte) (n int) {
	return putUnsigned(math.Float32bits(v), bs)
}

func (s f32Codec) Unmarshal(bs []byte) (v float32, n int, err error) {
	uv, n, err := Uint32.Unmarshal(bs)
	if err != nil {
		return
	}
	v = math.Float32frombits(uv)
	return
}

func (s f32Codec) Size(v float32) (size int) {
	return unsignedLen(math.Float32bits(v))
}

func (s f32Codec) Skip(bs []byte) (n int, err error) {
	return Uint32.Skip(bs)
}
