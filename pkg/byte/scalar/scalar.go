// Package scalar encodes numbers, complex numbers and timestamps in a fixed
// number of little-endian bytes.
package scalar

import (
	"encoding/binary"
	"github.com/malivvan/binco"
	"math"
	"strconv"
	"time"
)

// Complex64 serializes a complex64 as its real and imaginary IEEE 754 parts,
// each little-endian.
var Complex64 = c64Codec{}

type c64Codec struct{}

// FixedWidth reports the encoded size of one value.
func (s c64Codec) FixedWidth() int { return 2 * binco.Num32Size }

func (s c64Codec) Marshal(v complex64, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 2*binco.Num32Size)
	putLE32(math.Float32bits(real(v)), bs)
	putLE32(math.Float32bits(imag(v)), bs[binco.Num32Size:])
	return 2 * binco.Num32Size
}

func (s c64Codec) Unmarshal(bs []byte) (v complex64, n int, err error) {
	if len(bs) < 2*binco.Num32Size {
		return 0, 0, binco.ErrTruncated
	}
	r, _, _ := readLE32[uint32](bs)
	i, _, _ := readLE32[uint32](bs[binco.Num32Size:])
	return complex(math.Float32frombits(r), math.Float32frombits(i)), 2 * binco.Num32Size, nil
}

func (s c64Codec) Size(v complex64) (size int) { return 2 * binco.Num32Size }

func (s c64Codec) Skip(bs []byte) (n int, err error) {
	if len(bs) < 2*binco.Num32Size {
		return 0, binco.ErrTruncated
	}
	return 2 * binco.Num32Size, nil
}

// Complex128 serializes a complex128 as its real and imaginary IEEE 754 parts,
// each little-endian.
var Complex128 = c128Codec{}

type c128Codec struct{}

// FixedWidth reports the encoded size of one value.
func (s c128Codec) FixedWidth() int { return 2 * binco.Num64Size }

func (s c128Codec) Marshal(v complex128, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 2*binco.Num64Size)
	putLE64(math.Float64bits(real(v)), bs)
	putLE64(math.Float64bits(imag(v)), bs[binco.Num64Size:])
	return 2 * binco.Num64Size
}

func (s c128Codec) Unmarshal(bs []byte) (v complex128, n int, err error) {
	if len(bs) < 2*binco.Num64Size {
		return 0, 0, binco.ErrTruncated
	}
	r, _, _ := readLE64[uint64](bs)
	i, _, _ := readLE64[uint64](bs[binco.Num64Size:])
	return complex(math.Float64frombits(r), math.Float64frombits(i)), 2 * binco.Num64Size, nil
}

func (s c128Codec) Size(v complex128) (size int) { return 2 * binco.Num64Size }

func (s c128Codec) Skip(bs []byte) (n int, err error) {
	if len(bs) < 2*binco.Num64Size {
		return 0, binco.ErrTruncated
	}
	return 2 * binco.Num64Size, nil
}

// Float64 serializes a float64 through its IEEE 754 bit pattern.
var Float64 = f64Codec{}

type f64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s f64Codec) FixedWidth() int { return binco.Num64Size }

func (s f64Codec) Marshal(v float64, bs []byte) (n int) {
	return putLE64(math.Float64bits(v), bs)
}

func (s f64Codec) Unmarshal(bs []byte) (v float64, n int, err error) {
	uv, n, err := readLE64[uint64](bs)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (s f64Codec) Size(v float64) (size int) {
	return binco.Num64Size
}

func (s f64Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger64(bs)
}

// Float32 serializes a float32 through its IEEE 754 bit pattern.
var Float32 = f32Codec{}

type f32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s f32Codec) FixedWidth() int { return binco.Num32Size }

func (s f32Codec) Marshal(v float32, bs []byte) (n int) {
	return putLE32(math.Float32bits(v), bs)
}

func (s f32Codec) Unmarshal(bs []byte) (v float32, n int, err error) {
	uv, n, err := readLE32[uint32](bs)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (s f32Codec) Size(v float32) (size int) {
	return binco.Num32Size
}

func (s f32Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger32(bs)
}

// The codecs below write and read the little-endian bytes themselves, through
// encoding/binary's explicit LittleEndian: the wire form is little-endian on
// every host, so no codec reinterprets host memory.

// putLE64 writes t as eight little-endian bytes.
func putLE64[T binco.Integer64](t T, bs []byte) int {
	binco.CheckWrite(bs, 0, binco.Num64Size)
	binary.LittleEndian.PutUint64(bs, uint64(t))
	return binco.Num64Size
}

// putLE32 writes t as four little-endian bytes.
func putLE32[T binco.Integer32](t T, bs []byte) int {
	binco.CheckWrite(bs, 0, binco.Num32Size)
	binary.LittleEndian.PutUint32(bs, uint32(t))
	return binco.Num32Size
}

// putLE16 writes t as two little-endian bytes.
func putLE16[T binco.Integer16](t T, bs []byte) int {
	binco.CheckWrite(bs, 0, binco.Num16Size)
	binary.LittleEndian.PutUint16(bs, uint16(t))
	return binco.Num16Size
}

// putLE8 writes t as a single byte.
func putLE8[T binco.Integer8](t T, bs []byte) int {
	binco.CheckWrite(bs, 0, binco.Num8Size)
	bs[0] = byte(t)
	return binco.Num8Size
}

// readLE64 reads eight little-endian bytes.
func readLE64[T binco.Integer64](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num64Size {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint64(bs)), binco.Num64Size, nil
}

// readLE32 reads four little-endian bytes.
func readLE32[T binco.Integer32](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num32Size {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint32(bs)), binco.Num32Size, nil
}

// readLE16 reads two little-endian bytes.
func readLE16[T binco.Integer16](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num16Size {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint16(bs)), binco.Num16Size, nil
}

// readLE8 reads a single byte.
func readLE8[T binco.Integer8](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num8Size {
		return t, 0, binco.ErrTruncated
	}
	return T(bs[0]), binco.Num8Size, nil
}

// SkipInteger64 advances over an eight-byte integer.
func SkipInteger64(bs []byte) (int, error) { return skipBytes(bs, binco.Num64Size) }

// SkipInteger32 advances over a four-byte integer.
func SkipInteger32(bs []byte) (int, error) { return skipBytes(bs, binco.Num32Size) }

// SkipInteger16 advances over a two-byte integer.
func SkipInteger16(bs []byte) (int, error) { return skipBytes(bs, binco.Num16Size) }

// SkipInteger8 advances over a one-byte integer.
func SkipInteger8(bs []byte) (int, error) { return skipBytes(bs, binco.Num8Size) }

// skipBytes advances over size bytes, or reports ErrTruncated when they are not
// there.
func skipBytes(bs []byte, size int) (int, error) {
	if len(bs) < size {
		return 0, binco.ErrTruncated
	}
	return size, nil
}

// wordSize is the encoded width of an int, and of a uint.
//
// The width is a constant that is resolved at compile time. As a package
// variable it would force every Int and Uint call through an indirect call the
// compiler could not inline or bounds-checkScalar-eliminate.
const wordSize = binco.IntWordBytes

// putWord writes an int in the wire word width.
func putWord(v int, bs []byte) int { return putLE64(int64(v), bs) }

// readWord reads an int of the wire word width and reports ErrOverflow when the
// host int is narrower than the value, as it is on 32-bit builds.
func readWord(bs []byte) (int, int, error) {
	raw, n, err := readLE64[int64](bs)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.IntFromWord(raw, strconv.IntSize)
	return v, n, err
}

// skipWord advances over an int of the wire word width.
//
// It reads the value, so a host that cannot hold it reports the same ErrOverflow
// that Unmarshal does.
func skipWord(bs []byte) (int, error) {
	_, n, err := readWord(bs)
	return n, err
}

// putWordUnsigned writes a uint in the wire word width.
func putWordUnsigned(v uint, bs []byte) int { return putLE64(uint64(v), bs) }

// readWordUnsigned reads a uint of the wire word width and reports ErrOverflow
// when the host uint is narrower than the value.
func readWordUnsigned(bs []byte) (uint, int, error) {
	raw, n, err := readLE64[uint64](bs)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.UintFromWord(raw, strconv.IntSize)
	return v, n, err
}

// skipWordUnsigned advances over a uint of the wire word width.
func skipWordUnsigned(bs []byte) (int, error) {
	_, n, err := readWordUnsigned(bs)
	return n, err
}

// Byte serializes a byte.
var Byte = byteCodec{}

type byteCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s byteCodec) FixedWidth() int { return binco.Num8Size }

func (s byteCodec) Marshal(v byte, bs []byte) (n int) {
	return putLE8(v, bs)
}

func (s byteCodec) Unmarshal(bs []byte) (v byte, n int, err error) {
	return readLE8[byte](bs)
}

func (s byteCodec) Size(v byte) (size int) {
	return binco.Num8Size
}

func (s byteCodec) Skip(bs []byte) (n int, err error) {
	return SkipInteger8(bs)
}

// Uint8 serializes a uint8.
var Uint8 = u8Codec{}

type u8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u8Codec) FixedWidth() int { return binco.Num8Size }

func (s u8Codec) Marshal(v uint8, bs []byte) (n int) {
	return putLE8(v, bs)
}

func (s u8Codec) Unmarshal(bs []byte) (v uint8, n int, err error) {
	return readLE8[uint8](bs)
}

func (s u8Codec) Size(v uint8) (size int) {
	return binco.Num8Size
}

func (s u8Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger8(bs)
}

// Uint16 serializes a uint16.
var Uint16 = u16Codec{}

type u16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u16Codec) FixedWidth() int { return binco.Num16Size }

func (s u16Codec) Marshal(v uint16, bs []byte) (n int) {
	return putLE16(v, bs)
}

func (s u16Codec) Unmarshal(bs []byte) (v uint16, n int, err error) {
	return readLE16[uint16](bs)
}

func (s u16Codec) Size(v uint16) (size int) {
	return binco.Num16Size
}

func (s u16Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger16(bs)
}

// Uint32 serializes a uint32.
var Uint32 = u32Codec{}

type u32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u32Codec) FixedWidth() int { return binco.Num32Size }

func (s u32Codec) Marshal(v uint32, bs []byte) (n int) {
	return putLE32(v, bs)
}

func (s u32Codec) Unmarshal(bs []byte) (v uint32, n int, err error) {
	return readLE32[uint32](bs)
}

func (s u32Codec) Size(v uint32) (size int) {
	return binco.Num32Size
}

func (s u32Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger32(bs)
}

// Uint64 serializes a uint64.
var Uint64 = u64Codec{}

type u64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u64Codec) FixedWidth() int { return binco.Num64Size }

func (s u64Codec) Marshal(v uint64, bs []byte) (n int) {
	return putLE64(v, bs)
}

func (s u64Codec) Unmarshal(bs []byte) (v uint64, n int, err error) {
	return readLE64[uint64](bs)
}

func (s u64Codec) Size(v uint64) (size int) {
	return binco.Num64Size
}

func (s u64Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger64(bs)
}

// Uint serializes a uint. The wire width is always 64 bits, whatever the
// host word size is; values that do not fit the host uint are ErrOverflow.
var Uint = uintWordCodec{}

type uintWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s uintWordCodec) FixedWidth() int { return binco.Num64Size }

func (s uintWordCodec) Marshal(v uint, bs []byte) (n int) {
	return putWordUnsigned(v, bs)
}

func (s uintWordCodec) Unmarshal(bs []byte) (v uint, n int, err error) {
	return readWordUnsigned(bs)
}

func (s uintWordCodec) Size(v uint) (size int) {
	return wordSize
}

func (s uintWordCodec) Skip(bs []byte) (n int, err error) {
	return skipWordUnsigned(bs)
}

// Int8 serializes an int8.
var Int8 = i8Codec{}

type i8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i8Codec) FixedWidth() int { return binco.Num8Size }

func (s i8Codec) Marshal(v int8, bs []byte) (n int) {
	return putLE8[int8](v, bs)
}

func (s i8Codec) Unmarshal(bs []byte) (v int8, n int, err error) {
	return readLE8[int8](bs)
}

func (s i8Codec) Size(v int8) (size int) {
	return binco.Num8Size
}

func (s i8Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger8(bs)
}

// Int16 serializes an int16.
var Int16 = i16Codec{}

type i16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i16Codec) FixedWidth() int { return binco.Num16Size }

func (s i16Codec) Marshal(v int16, bs []byte) (n int) {
	return putLE16[int16](v, bs)
}

func (s i16Codec) Unmarshal(bs []byte) (v int16, n int, err error) {
	return readLE16[int16](bs)
}

func (s i16Codec) Size(v int16) (size int) {
	return binco.Num16Size
}

func (s i16Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger16(bs)
}

// Int32 serializes an int32.
var Int32 = i32Codec{}

type i32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i32Codec) FixedWidth() int { return binco.Num32Size }

func (s i32Codec) Marshal(v int32, bs []byte) (n int) {
	return putLE32[int32](v, bs)
}

func (s i32Codec) Unmarshal(bs []byte) (v int32, n int, err error) {
	return readLE32[int32](bs)
}

func (s i32Codec) Size(v int32) (size int) {
	return binco.Num32Size
}

func (s i32Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger32(bs)
}

// Int64 serializes an int64.
var Int64 = i64Codec{}

type i64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i64Codec) FixedWidth() int { return binco.Num64Size }

func (s i64Codec) Marshal(v int64, bs []byte) (n int) {
	return putLE64(v, bs)
}

func (s i64Codec) Unmarshal(bs []byte) (v int64, n int, err error) {
	return readLE64[int64](bs)
}

func (s i64Codec) Size(v int64) (size int) {
	return binco.Num64Size
}

func (s i64Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger64(bs)
}

// Int serializes an int. The wire width is always 64 bits, whatever the
// host word size is; values that do not fit the host int are ErrOverflow.
var Int = intWordCodec{}

type intWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s intWordCodec) FixedWidth() int { return binco.Num64Size }

func (s intWordCodec) Marshal(v int, bs []byte) (n int) {
	return putWord(v, bs)
}

func (s intWordCodec) Unmarshal(bs []byte) (v int, n int, err error) {
	return readWord(bs)
}

func (s intWordCodec) Size(v int) (size int) {
	return wordSize
}

func (s intWordCodec) Skip(bs []byte) (n int, err error) {
	return skipWord(bs)
}

// TimeUnix serializes a time.Time as whole Unix seconds.
var TimeUnix = unixCodec{}

type unixCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s unixCodec) FixedWidth() int { return binco.Num64Size }

func (s unixCodec) Marshal(v time.Time, bs []byte) (n int) {
	return Int64.Marshal(v.Unix(), bs)
}

func (s unixCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	sec, n, err := Int64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = time.Unix(sec, 0).UTC()
	return
}

func (s unixCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s unixCodec) Skip(bs []byte) (n int, err error) {
	return Int64.Skip(bs)
}

// TimeUnixMilli serializes a time.Time as Unix milliseconds.
var TimeUnixMilli = milliCodec{}

type milliCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s milliCodec) FixedWidth() int { return binco.Num64Size }

func (s milliCodec) Marshal(v time.Time, bs []byte) (n int) {
	return Int64.Marshal(v.UnixMilli(), bs)
}

func (s milliCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	milli, n, err := Int64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = time.UnixMilli(milli).UTC()
	return
}

func (s milliCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s milliCodec) Skip(bs []byte) (n int, err error) {
	return Int64.Skip(bs)
}

// TimeUnixMicro serializes a time.Time as Unix microseconds.
var TimeUnixMicro = microCodec{}

type microCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s microCodec) FixedWidth() int { return binco.Num64Size }

func (s microCodec) Marshal(v time.Time, bs []byte) (n int) {
	return Int64.Marshal(v.UnixMicro(), bs)
}

func (s microCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	micro, n, err := Int64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = time.UnixMicro(micro).UTC()
	return
}

func (s microCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s microCodec) Skip(bs []byte) (n int, err error) {
	return Int64.Skip(bs)
}

// TimeUnixNano serializes a time.Time as Unix nanoseconds.
var TimeUnixNano = nanoCodec{}

type nanoCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s nanoCodec) FixedWidth() int { return binco.Num64Size }

func (s nanoCodec) Marshal(v time.Time, bs []byte) (n int) {
	return Int64.Marshal(v.UnixNano(), bs)
}

func (s nanoCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	nano, n, err := Int64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = time.Unix(0, nano).UTC()
	return
}

func (s nanoCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s nanoCodec) Skip(bs []byte) (n int, err error) {
	return Int64.Skip(bs)
}

// TimeUnixUTC is TimeUnix, but the decoded time is always in UTC.
var TimeUnixUTC = unixUTCCodec{}

type unixUTCCodec struct {
	unixCodec
}

func (s unixUTCCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	v, n, err = s.unixCodec.Unmarshal(bs)
	if err == nil {
		v = v.UTC()
	}
	return
}

// TimeUnixMilliUTC is TimeUnixMilli, but the decoded time is always in UTC.
var TimeUnixMilliUTC = milliUTCCodec{}

type milliUTCCodec struct {
	milliCodec
}

func (s milliUTCCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	v, n, err = s.milliCodec.Unmarshal(bs)
	if err == nil {
		v = v.UTC()
	}
	return
}

// TimeUnixMicroUTC is TimeUnixMicro, but the decoded time is always in UTC.
var TimeUnixMicroUTC = microUTCCodec{}

type microUTCCodec struct {
	microCodec
}

func (s microUTCCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	v, n, err = s.microCodec.Unmarshal(bs)
	if err == nil {
		v = v.UTC()
	}
	return
}

// TimeUnixNanoUTC is TimeUnixNano, but the decoded time is always in UTC.
var TimeUnixNanoUTC = nanoUTCCodec{}

type nanoUTCCodec struct {
	nanoCodec
}

func (s nanoUTCCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	v, n, err = s.nanoCodec.Unmarshal(bs)
	if err == nil {
		v = v.UTC()
	}
	return
}
