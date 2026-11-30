// Package varint encodes integers in a compact, variable-length form for a
// wire.Reader and wire.Writer; the bytes match pkg/byte/varint.
package varint

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	"io"
	"math"
	"math/bits"
	"strconv"
)

// putUnsigned writes t to w in LEB128 form.
func putUnsigned[T binco.Unsigned](t T, w wire.Writer) (n int,
	err error,
) {
	if t < 0x80 {
		err = w.WriteByte(byte(t))
		if err != nil {
			return
		}
		return 1, nil
	}
	for t >= 0x80 {
		err = w.WriteByte(byte(t) | 0x80)
		if err != nil {
			return
		}
		t >>= 7
		n++
	}
	err = w.WriteByte(byte(t))
	if err != nil {
		return
	}
	n++
	return
}

// getUnsigned reads an unsigned varint of at most maxLen bytes.
//
// The encoding must be canonical: a multi-byte value whose final byte is zero
// is rejected with ErrNonCanonical, so every value has exactly one byte
// representation.
//
// An io.EOF at the first byte means the wire ended cleanly between values and
// is returned unchanged. An io.EOF after the value has started means the wire
// was truncated and is returned as io.ErrUnexpectedEOF, so a caller can tell a
// corrupt message from the end of the wire.
func getUnsigned[T binco.Unsigned](maxVarintLen int, maxLastByte byte,
	r wire.Reader,
) (t T, n int, err error) {
	var (
		b     byte
		shift int
	)
	for {
		b, err = r.ReadByte()
		if err != nil {
			if err == io.EOF && n > 0 {
				err = io.ErrUnexpectedEOF
			}
			return
		}
		n++
		if n == maxVarintLen && b > maxLastByte {
			return 0, n, binco.ErrOverflow
		}
		if b < 0x80 {
			if b == 0 && n > 1 {
				return 0, n, binco.ErrNonCanonical
			}
			t = t | T(b)<<shift
			return
		}
		t = t | T(b&0x7F)<<shift
		shift += 7
	}
}

// unsignedLen reports how many bytes t occupies once encoded.
func unsignedLen[T binco.Unsigned](t T) (size int) {
	return (bits.Len64(uint64(t)|1) + 6) / 7
}

// skipUnsigned advances over one encoded unsigned varint.
func skipUnsigned(maxVarintLen int, maxLastByte byte, r wire.Reader) (n int,
	err error,
) {
	var b byte
	for {
		b, err = r.ReadByte()
		if err != nil {
			if err == io.EOF && n > 0 {
				err = io.ErrUnexpectedEOF
			}
			return
		}
		n++

		if n == maxVarintLen && b > maxLastByte {
			err = binco.ErrOverflow
			return
		}
		if b < 0x80 {
			if b == 0 && n > 1 {
				err = binco.ErrNonCanonical
			}
			return
		}
	}
}

// Byte serializes a byte.
var Byte = byteCodec{}

type byteCodec struct{}

func (byteCodec) Marshal(v byte, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (byteCodec) Unmarshal(r wire.Reader) (v byte, n int, err error) {
	return getUnsigned[byte](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte,
		r)
}

func (byteCodec) Size(v byte) (size int) {
	return unsignedLen(v)
}

func (byteCodec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

// Uint8 serializes a uint8.
var Uint8 = u8Codec{}

type u8Codec struct{}

func (u8Codec) Marshal(v uint8, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (u8Codec) Unmarshal(r wire.Reader) (v uint8, n int, err error) {
	return getUnsigned[uint8](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

func (u8Codec) Size(v uint8) int {
	return unsignedLen(v)
}

func (u8Codec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

// Uint16 serializes a uint16.
var Uint16 = u16Codec{}

type u16Codec struct{}

func (u16Codec) Marshal(v uint16, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (u16Codec) Unmarshal(r wire.Reader) (v uint16, n int, err error) {
	return getUnsigned[uint16](binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte, r)
}

func (u16Codec) Size(v uint16) int {
	return unsignedLen(v)
}

func (u16Codec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte, r)
}

// Uint32 serializes a uint32.
var Uint32 = u32Codec{}

type u32Codec struct{}

func (u32Codec) Marshal(v uint32, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (u32Codec) Unmarshal(r wire.Reader) (v uint32, n int, err error) {
	return getUnsigned[uint32](binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte, r)
}

func (u32Codec) Size(v uint32) int {
	return unsignedLen(v)
}

func (u32Codec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte, r)
}

// Uint64 serializes a uint64.
var Uint64 = u64Codec{}

type u64Codec struct{}

func (u64Codec) Marshal(v uint64, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (u64Codec) Unmarshal(r wire.Reader) (v uint64, n int, err error) {
	return getUnsigned[uint64](binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte, r)
}

func (u64Codec) Size(v uint64) int {
	return unsignedLen(v)
}

func (u64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte, r)
}

// Uint serializes a uint. The wire width is always 64 bits, whatever the host
// word size is.
var Uint = uintWordCodec{}

type uintWordCodec struct{}

func (uintWordCodec) Marshal(v uint, w wire.Writer) (n int, err error) {
	return Uint64.Marshal(uint64(v), w)
}

func (uintWordCodec) Unmarshal(r wire.Reader) (v uint, n int, err error) {
	uv, n, err := Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	v, err = binco.UintFromWord(uv, strconv.IntSize)
	return
}

func (uintWordCodec) Size(v uint) (size int) {
	return Uint64.Size(uint64(v))
}

func (uintWordCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = uintWordCodec{}.Unmarshal(r)
	return
}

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

func (i8Codec) Marshal(v int8, w wire.Writer) (n int, err error) {
	return putUnsigned(uint8(EncodeZigZag(v)), w)
}

func (i8Codec) Unmarshal(r wire.Reader) (v int8, n int, err error) {
	uv, n, err := Uint8.Unmarshal(r)
	if err != nil {
		return
	}
	return int8(DecodeZigZag(uv)), n, nil
}

func (i8Codec) Size(v int8) (size int) {
	return Uint8.Size(uint8(EncodeZigZag(v)))
}

func (i8Codec) Skip(r wire.Reader) (n int, err error) {
	return Uint8.Skip(r)
}

// Int16 serializes an int16.
var Int16 = i16Codec{}

type i16Codec struct{}

func (i16Codec) Marshal(v int16, w wire.Writer) (n int, err error) {
	return putUnsigned(uint16(EncodeZigZag(v)), w)
}

func (i16Codec) Unmarshal(r wire.Reader) (v int16, n int, err error) {
	uv, n, err := Uint16.Unmarshal(r)
	if err != nil {
		return
	}
	return int16(DecodeZigZag(uv)), n, nil
}

func (i16Codec) Size(v int16) (size int) {
	return Uint16.Size(uint16(EncodeZigZag(v)))
}

func (i16Codec) Skip(r wire.Reader) (n int, err error) {
	return Uint16.Skip(r)
}

// Int32 serializes an int32.
var Int32 = i32Codec{}

type i32Codec struct{}

func (i32Codec) Marshal(v int32, w wire.Writer) (n int, err error) {
	return putUnsigned(uint32(EncodeZigZag(v)), w)
}

func (i32Codec) Unmarshal(r wire.Reader) (v int32, n int, err error) {
	uv, n, err := Uint32.Unmarshal(r)
	if err != nil {
		return
	}
	return int32(DecodeZigZag(uv)), n, nil
}

func (i32Codec) Size(v int32) int {
	return Uint32.Size(uint32(EncodeZigZag(v)))
}

func (i32Codec) Skip(r wire.Reader) (n int, err error) {
	return Uint32.Skip(r)
}

// Int64 serializes an int64.
var Int64 = i64Codec{}

type i64Codec struct{}

func (i64Codec) Marshal(v int64, w wire.Writer) (n int, err error) {
	return putUnsigned(uint64(EncodeZigZag(v)), w)
}

func (i64Codec) Unmarshal(r wire.Reader) (v int64, n int, err error) {
	uv, n, err := Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	return int64(DecodeZigZag(uv)), n, nil
}

func (i64Codec) Size(v int64) int {
	return unsignedLen(uint64(EncodeZigZag(v)))
}

func (i64Codec) Skip(r wire.Reader) (n int, err error) {
	return Uint64.Skip(r)
}

// Int serializes an int. The wire width is always 64 bits, whatever the host
// word size is.
var Int = intWordCodec{}

type intWordCodec struct{}

func (intWordCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	return putUnsigned(uint64(EncodeZigZag(int64(v))), w)
}

func (intWordCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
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

func (intWordCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = intWordCodec{}.Unmarshal(r)
	return
}

// PositiveInt8 serializes a non-negative int8 without ZigZag mapping.
//
// A decoded value above math.MaxInt8 is reported as ErrOverflow instead of
// wrapping to a negative number; Marshal returns ErrOverflow for a negative
// value, and Size panics with it, matching the buffer codec.
var PositiveInt8 = posI8Codec{}

type posI8Codec struct{}

func (posI8Codec) Marshal(v int8, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint8(v), w)
}

func (posI8Codec) Unmarshal(r wire.Reader) (v int8, n int, err error) {
	uv, n, err := Uint8.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt8 {
		return 0, n, binco.ErrOverflow
	}
	return int8(uv), n, nil
}

func (posI8Codec) Size(v int8) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return Uint8.Size(uint8(v))
}

func (posI8Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (posI8Codec{}).Unmarshal(r)
	return
}

// PositiveInt16 serializes a non-negative int16 without ZigZag mapping.
var PositiveInt16 = posI16Codec{}

type posI16Codec struct{}

func (posI16Codec) Marshal(v int16, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint16(v), w)
}

func (posI16Codec) Unmarshal(r wire.Reader) (v int16, n int, err error) {
	uv, n, err := Uint16.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt16 {
		return 0, n, binco.ErrOverflow
	}
	return int16(uv), n, nil
}

func (posI16Codec) Size(v int16) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return Uint16.Size(uint16(v))
}

func (posI16Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (posI16Codec{}).Unmarshal(r)
	return
}

// PositiveInt32 serializes a non-negative int32 without ZigZag mapping.
var PositiveInt32 = posI32Codec{}

type posI32Codec struct{}

func (posI32Codec) Marshal(v int32, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint32(v), w)
}

func (posI32Codec) Unmarshal(r wire.Reader) (v int32, n int, err error) {
	uv, n, err := Uint32.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt32 {
		return 0, n, binco.ErrOverflow
	}
	return int32(uv), n, nil
}

func (posI32Codec) Size(v int32) int {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return Uint32.Size(uint32(v))
}

func (posI32Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (posI32Codec{}).Unmarshal(r)
	return
}

// PositiveInt64 serializes a non-negative int64 without ZigZag mapping.
var PositiveInt64 = posI64Codec{}

type posI64Codec struct{}

func (posI64Codec) Marshal(v int64, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint64(v), w)
}

func (posI64Codec) Unmarshal(r wire.Reader) (v int64, n int, err error) {
	uv, n, err := Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt64 {
		return 0, n, binco.ErrOverflow
	}
	return int64(uv), n, nil
}

func (posI64Codec) Size(v int64) int {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint64(v))
}

func (posI64Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (posI64Codec{}).Unmarshal(r)
	return
}

// PositiveInt serializes a non-negative int without ZigZag mapping.
//
// The wire width is always 64 bits; values that do not fit the host int are
// reported as ErrOverflow.
var PositiveInt = positiveIntWordCodec{}

type positiveIntWordCodec struct{}

func (positiveIntWordCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return Uint64.Marshal(uint64(v), w)
}

func (positiveIntWordCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	uv, n, err := Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	iv := int64(uv)
	if uv > math.MaxInt64 || int64(int(iv)) != iv {
		return 0, n, binco.ErrOverflow
	}
	return int(iv), n, nil
}

func (positiveIntWordCodec) Size(v int) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return Uint64.Size(uint64(v))
}

func (positiveIntWordCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (positiveIntWordCodec{}).Unmarshal(r)
	return
}

// Float64 serializes a float64 through its IEEE 754 bit pattern.
var Float64 = f64Codec{}

type f64Codec struct{}

func (f64Codec) Marshal(v float64, w wire.Writer) (n int, err error) {
	return putUnsigned(math.Float64bits(v), w)
}

func (f64Codec) Unmarshal(r wire.Reader) (v float64, n int, err error) {
	uv, n, err := Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (f64Codec) Size(v float64) int {
	return unsignedLen(math.Float64bits(v))
}

func (f64Codec) Skip(r wire.Reader) (n int, err error) {
	return Uint64.Skip(r)
}

// Float32 serializes a float32 through its IEEE 754 bit pattern.
var Float32 = f32Codec{}

type f32Codec struct{}

func (f32Codec) Marshal(v float32, w wire.Writer) (n int, err error) {
	return putUnsigned(math.Float32bits(v), w)
}

func (f32Codec) Unmarshal(r wire.Reader) (v float32, n int, err error) {
	uv, n, err := Uint32.Unmarshal(r)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (f32Codec) Size(v float32) int {
	return unsignedLen(math.Float32bits(v))
}

func (f32Codec) Skip(r wire.Reader) (n int, err error) {
	return Uint32.Skip(r)
}
