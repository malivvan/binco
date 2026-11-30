// Package scalar encodes numbers, complex numbers and timestamps in a fixed
// number of little-endian bytes for a wire.Reader and wire.Writer; the bytes
// match pkg/byte/scalar.
package scalar

import (
	"encoding/binary"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	"math"
	"strconv"
	"time"
)

// Complex64 serializes a complex64 as its real and imaginary IEEE 754 parts.
var Complex64 = c64Codec{}

type c64Codec struct{}

func (s c64Codec) Marshal(v complex64, w wire.Writer) (n int, err error) {
	n, err = writeLE32(math.Float32bits(real(v)), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = writeLE32(math.Float32bits(imag(v)), w)
	return n + n1, err
}

func (s c64Codec) Unmarshal(r wire.Reader) (v complex64, n int, err error) {
	re, n, err := readLE32[uint32](r)
	if err != nil {
		return
	}
	im, n1, err := readLE32[uint32](r)
	n += n1
	if err != nil {
		return
	}
	return complex(math.Float32frombits(re), math.Float32frombits(im)), n, nil
}

func (s c64Codec) Size(v complex64) (size int) { return 2 * binco.Num32Size }

func (s c64Codec) Skip(r wire.Reader) (n int, err error) {
	if _, err = SkipInteger32(r); err != nil {
		return
	}
	n = binco.Num32Size
	var n1 int
	n1, err = SkipInteger32(r)
	return n + n1, err
}

// Complex128 serializes a complex128 as its real and imaginary IEEE 754 parts.
var Complex128 = c128Codec{}

type c128Codec struct{}

func (s c128Codec) Marshal(v complex128, w wire.Writer) (n int, err error) {
	n, err = writeLE64(math.Float64bits(real(v)), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = writeLE64(math.Float64bits(imag(v)), w)
	return n + n1, err
}

func (s c128Codec) Unmarshal(r wire.Reader) (v complex128, n int, err error) {
	re, n, err := readLE64[uint64](r)
	if err != nil {
		return
	}
	im, n1, err := readLE64[uint64](r)
	n += n1
	if err != nil {
		return
	}
	return complex(math.Float64frombits(re), math.Float64frombits(im)), n, nil
}

func (s c128Codec) Size(v complex128) (size int) { return 2 * binco.Num64Size }

func (s c128Codec) Skip(r wire.Reader) (n int, err error) {
	if _, err = SkipInteger64(r); err != nil {
		return
	}
	n = binco.Num64Size
	var n1 int
	n1, err = SkipInteger64(r)
	return n + n1, err
}

// Float64 serializes a float64 through its IEEE 754 bit pattern.
var Float64 = f64Codec{}

type f64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s f64Codec) FixedWidth() int { return binco.Num64Size }

func (f64Codec) Marshal(v float64, w wire.Writer) (n int, err error) {
	return writeLE64(math.Float64bits(v), w)
}

func (f64Codec) Unmarshal(r wire.Reader) (v float64, n int, err error) {
	uv, n, err := readLE64[uint64](r)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (f64Codec) Size(v float64) int {
	return widthOf64(v)
}

func (f64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE64(r)
}

// Float32 serializes a float32 through its IEEE 754 bit pattern.
var Float32 = f32Codec{}

type f32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s f32Codec) FixedWidth() int { return binco.Num32Size }

func (f32Codec) Marshal(v float32, w wire.Writer) (n int, err error) {
	return writeLE32(math.Float32bits(v), w)
}

func (f32Codec) Unmarshal(r wire.Reader) (v float32, n int, err error) {
	uv, n, err := readLE32[uint32](r)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (f32Codec) Size(v float32) int {
	return widthOf32(v)
}

func (f32Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE32(r)
}

// The codecs below assemble each value in a local buffer and write it with one
// call, or read it with one bounded read. The byte order is encoding/binary's
// explicit LittleEndian, so the wire form is little-endian on every host.

// writeLE64 writes a 64-bit value in little-endian order.
func writeLE64[T binco.Integer64](t T, w wire.Writer) (int, error) {
	var buf [binco.Num64Size]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(t))
	return w.Write(buf[:])
}

// writeLE32 writes a 32-bit value in little-endian order.
func writeLE32[T binco.Integer32](t T, w wire.Writer) (int, error) {
	var buf [binco.Num32Size]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(t))
	return w.Write(buf[:])
}

// writeLE16 writes a 16-bit value in little-endian order.
func writeLE16[T binco.Integer16](t T, w wire.Writer) (int, error) {
	var buf [binco.Num16Size]byte
	binary.LittleEndian.PutUint16(buf[:], uint16(t))
	return w.Write(buf[:])
}

// writeLE8 writes an 8-bit value.
func writeLE8[T binco.Integer8](t T, w wire.Writer) (int, error) {
	var buf [binco.Num8Size]byte
	buf[0] = byte(t)
	return w.Write(buf[:])
}

// readLE64 reads a 64-bit value from little-endian bytes.
func readLE64[T binco.Integer64](r wire.Reader) (t T, n int, err error) {
	var buf [binco.Num64Size]byte
	n, err = wire.ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint64(buf[:])), n, nil
}

// readLE32 reads a 32-bit value from little-endian bytes.
func readLE32[T binco.Integer32](r wire.Reader) (t T, n int, err error) {
	var buf [binco.Num32Size]byte
	n, err = wire.ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint32(buf[:])), n, nil
}

// readLE16 reads a 16-bit value from little-endian bytes.
func readLE16[T binco.Integer16](r wire.Reader) (t T, n int, err error) {
	var buf [binco.Num16Size]byte
	n, err = wire.ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint16(buf[:])), n, nil
}

// readLE8 reads an 8-bit value.
func readLE8[T binco.Integer8](r wire.Reader) (t T, n int, err error) {
	var buf [binco.Num8Size]byte
	n, err = wire.ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(buf[0]), n, nil
}

// skipFixed advances over size bytes.
//
// It reads the bytes, so an empty wire reports io.EOF and a partial value
// io.ErrUnexpectedEOF, the same distinction Unmarshal makes.
func skipFixed(r wire.Reader, size int) (int, error) {
	var buf [binco.Num64Size]byte
	return wire.ReadFull(r, buf[:size])
}

// skipLE64 advances over eight bytes.
func skipLE64(r wire.Reader) (int, error) { return skipFixed(r, binco.Num64Size) }

// skipLE32 advances over four bytes.
func skipLE32(r wire.Reader) (int, error) { return skipFixed(r, binco.Num32Size) }

// skipLE16 advances over two bytes.
func skipLE16(r wire.Reader) (int, error) { return skipFixed(r, binco.Num16Size) }

// skipLE8 advances over one byte.
func skipLE8(r wire.Reader) (int, error) { return skipFixed(r, binco.Num8Size) }

// widthOf64 is the encoded width of a 64-bit value.
func widthOf64[T binco.Num64](t T) int {
	return binco.Num64Size
}

// widthOf32 is the encoded width of a 32-bit value.
func widthOf32[T binco.Num32](t T) int {
	return binco.Num32Size
}

// writeWord writes an int in the wire word width.
func writeWord(v int, w wire.Writer) (int, error) { return writeLE64(int64(v), w) }

// readWord reads an int of the wire word width, reporting ErrOverflow when the
// host int is narrower than the value.
func readWord(r wire.Reader) (int, int, error) {
	raw, n, err := readLE64[int64](r)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.IntFromWord(raw, strconv.IntSize)
	return v, n, err
}

// wordSize reports the encoded width of an int.
func wordSize(v int) int { return binco.IntWordBytes }

// skipWord advances over an int of the wire word width.
//
// It reads the value, so a host that cannot hold it reports the same ErrOverflow
// that Unmarshal does.
func skipWord(r wire.Reader) (int, error) {
	_, n, err := readWord(r)
	return n, err
}

// writeWordUnsigned writes a uint in the wire word width.
func writeWordUnsigned(v uint, w wire.Writer) (int, error) { return writeLE64(uint64(v), w) }

// readWordUnsigned reads a uint of the wire word width, reporting ErrOverflow
// when the host uint is narrower than the value.
func readWordUnsigned(r wire.Reader) (uint, int, error) {
	raw, n, err := readLE64[uint64](r)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.UintFromWord(raw, strconv.IntSize)
	return v, n, err
}

// wordUnsignedSize reports the encoded width of a uint.
func wordUnsignedSize(v uint) int { return binco.IntWordBytes }

// skipWordUnsigned advances over a uint of the wire word width.
func skipWordUnsigned(r wire.Reader) (int, error) {
	_, n, err := readWordUnsigned(r)
	return n, err
}

// SkipInteger8 advances over one byte.
func SkipInteger8(r wire.Reader) (int, error) { return skipLE8(r) }

// SkipInteger16 advances over two little-endian bytes.
func SkipInteger16(r wire.Reader) (int, error) { return skipLE16(r) }

// SkipInteger32 advances over four little-endian bytes.
func SkipInteger32(r wire.Reader) (int, error) { return skipLE32(r) }

// SkipInteger64 advances over eight little-endian bytes.
func SkipInteger64(r wire.Reader) (int, error) { return skipLE64(r) }

// Byte serializes a byte.
var Byte = byteCodec{}

type byteCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s byteCodec) FixedWidth() int { return binco.Num8Size }

func (s byteCodec) Marshal(v byte, w wire.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s byteCodec) Unmarshal(r wire.Reader) (v byte, n int, err error) {
	return readLE8[byte](r)
}

func (s byteCodec) Size(v byte) (n int) {
	return binco.Num8Size
}

func (s byteCodec) Skip(r wire.Reader) (n int, err error) {
	return skipLE8(r)
}

// Uint8 serializes a uint8.
var Uint8 = u8Codec{}

type u8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u8Codec) FixedWidth() int { return binco.Num8Size }

func (s u8Codec) Marshal(v uint8, w wire.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s u8Codec) Unmarshal(r wire.Reader) (v uint8, n int, err error) {
	return readLE8[uint8](r)
}

func (s u8Codec) Size(v uint8) (n int) {
	return binco.Num8Size
}

func (s u8Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE8(r)
}

// Uint16 serializes a uint16.
var Uint16 = u16Codec{}

type u16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u16Codec) FixedWidth() int { return binco.Num16Size }

func (s u16Codec) Marshal(v uint16, w wire.Writer) (n int, err error) {
	return writeLE16(v, w)
}

func (s u16Codec) Unmarshal(r wire.Reader) (v uint16, n int, err error) {
	return readLE16[uint16](r)
}

func (s u16Codec) Size(v uint16) (n int) {
	return binco.Num16Size
}

func (s u16Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE16(r)
}

// Uint32 serializes a uint32.
var Uint32 = u32Codec{}

type u32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u32Codec) FixedWidth() int { return binco.Num32Size }

func (s u32Codec) Marshal(v uint32, w wire.Writer) (n int, err error) {
	return writeLE32(v, w)
}

func (s u32Codec) Unmarshal(r wire.Reader) (v uint32, n int, err error) {
	return readLE32[uint32](r)
}

func (s u32Codec) Size(v uint32) (n int) {
	return widthOf32(v)
}

func (s u32Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE32(r)
}

// Uint64 serializes a uint64.
var Uint64 = u64Codec{}

type u64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u64Codec) FixedWidth() int { return binco.Num64Size }

func (s u64Codec) Marshal(v uint64, w wire.Writer) (n int, err error) {
	return writeLE64(v, w)
}

func (s u64Codec) Unmarshal(r wire.Reader) (v uint64, n int, err error) {
	return readLE64[uint64](r)
}

func (s u64Codec) Size(v uint64) (n int) {
	return widthOf64(v)
}

func (s u64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE64(r)
}

// Uint serializes a uint. The wire width is always 64 bits, whatever the
// host word size is; values that do not fit the host uint are ErrOverflow.
var Uint = uintWordCodec{}

type uintWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s uintWordCodec) FixedWidth() int { return binco.Num64Size }

func (s uintWordCodec) Marshal(v uint, w wire.Writer) (n int, err error) {
	return writeWordUnsigned(v, w)
}

func (s uintWordCodec) Unmarshal(r wire.Reader) (v uint, n int, err error) {
	return readWordUnsigned(r)
}

func (s uintWordCodec) Size(v uint) (n int) {
	return wordUnsignedSize(v)
}

func (s uintWordCodec) Skip(r wire.Reader) (n int, err error) {
	return skipWordUnsigned(r)
}

// Int8 serializes an int8.
var Int8 = i8Codec{}

type i8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i8Codec) FixedWidth() int { return binco.Num8Size }

func (s i8Codec) Marshal(v int8, w wire.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s i8Codec) Unmarshal(r wire.Reader) (v int8, n int, err error) {
	return readLE8[int8](r)
}

func (s i8Codec) Size(v int8) (n int) {
	return binco.Num8Size
}

func (s i8Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE8(r)
}

// Int16 serializes an int16.
var Int16 = i16Codec{}

type i16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i16Codec) FixedWidth() int { return binco.Num16Size }

func (s i16Codec) Marshal(v int16, w wire.Writer) (n int, err error) {
	return writeLE16(v, w)
}

func (s i16Codec) Unmarshal(r wire.Reader) (v int16, n int, err error) {
	return readLE16[int16](r)
}

func (s i16Codec) Size(v int16) (n int) {
	return binco.Num16Size
}

func (s i16Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE16(r)
}

// Int32 serializes an int32.
var Int32 = i32Codec{}

type i32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i32Codec) FixedWidth() int { return binco.Num32Size }

func (s i32Codec) Marshal(v int32, w wire.Writer) (n int, err error) {
	return writeLE32(v, w)
}

func (s i32Codec) Unmarshal(r wire.Reader) (v int32, n int, err error) {
	return readLE32[int32](r)
}

func (s i32Codec) Size(v int32) (n int) {
	return widthOf32(v)
}

func (s i32Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE32(r)
}

// Int64 serializes an int64.
var Int64 = i64Codec{}

type i64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i64Codec) FixedWidth() int { return binco.Num64Size }

func (s i64Codec) Marshal(v int64, w wire.Writer) (n int, err error) {
	return writeLE64(v, w)
}

func (s i64Codec) Unmarshal(r wire.Reader) (v int64, n int, err error) {
	return readLE64[int64](r)
}

func (s i64Codec) Size(v int64) (n int) {
	return widthOf64(v)
}

func (s i64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE64(r)
}

// Int serializes an int. The wire width is always 64 bits, whatever the
// host word size is; values that do not fit the host int are ErrOverflow.
var Int = intWordCodec{}

type intWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s intWordCodec) FixedWidth() int { return binco.Num64Size }

func (s intWordCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	return writeWord(v, w)
}

func (s intWordCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	return readWord(r)
}

func (s intWordCodec) Size(v int) (n int) {
	return wordSize(v)
}

func (s intWordCodec) Skip(r wire.Reader) (n int, err error) {
	return skipWord(r)
}

// TimeUnix serializes a time.Time as whole Unix seconds.
var TimeUnix = unixCodec{}

type unixCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s unixCodec) FixedWidth() int { return binco.Num64Size }

func (s unixCodec) Marshal(v time.Time, w wire.Writer) (n int, err error) {
	return Int64.Marshal(v.Unix(), w)
}

func (s unixCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	sec, n, err := Int64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.Unix(sec, 0).UTC()
	return
}

func (s unixCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s unixCodec) Skip(r wire.Reader) (n int, err error) {
	return Int64.Skip(r)
}

// TimeUnixMilli serializes a time.Time as Unix milliseconds.
var TimeUnixMilli = milliCodec{}

type milliCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s milliCodec) FixedWidth() int { return binco.Num64Size }

func (s milliCodec) Marshal(v time.Time, w wire.Writer) (n int,
	err error,
) {
	return Int64.Marshal(v.UnixMilli(), w)
}

func (s milliCodec) Unmarshal(r wire.Reader) (v time.Time, n int,
	err error,
) {
	milli, n, err := Int64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.UnixMilli(milli).UTC()
	return
}

func (s milliCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s milliCodec) Skip(r wire.Reader) (n int, err error) {
	return Int64.Skip(r)
}

// TimeUnixMicro serializes a time.Time as Unix microseconds.
var TimeUnixMicro = microCodec{}

type microCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s microCodec) FixedWidth() int { return binco.Num64Size }

func (s microCodec) Marshal(v time.Time, w wire.Writer) (n int,
	err error,
) {
	return Int64.Marshal(v.UnixMicro(), w)
}

func (s microCodec) Unmarshal(r wire.Reader) (v time.Time, n int,
	err error,
) {
	micro, n, err := Int64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.UnixMicro(micro).UTC()
	return
}

func (s microCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s microCodec) Skip(r wire.Reader) (n int, err error) {
	return Int64.Skip(r)
}

// TimeUnixNano serializes a time.Time as Unix nanoseconds.
var TimeUnixNano = nanoCodec{}

type nanoCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s nanoCodec) FixedWidth() int { return binco.Num64Size }

func (s nanoCodec) Marshal(v time.Time, w wire.Writer) (n int, err error) {
	return Int64.Marshal(v.UnixNano(), w)
}

func (s nanoCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	nano, n, err := Int64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.Unix(0, nano).UTC()
	return
}

func (s nanoCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s nanoCodec) Skip(r wire.Reader) (n int, err error) {
	return Int64.Skip(r)
}

// TimeUnixUTC is TimeUnix, but the decoded time is always in UTC.
var TimeUnixUTC = unixUTCCodec{}

type unixUTCCodec struct {
	unixCodec
}

func (s unixUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.unixCodec.Unmarshal(r)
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

func (s milliUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.milliCodec.Unmarshal(r)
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

func (s microUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.microCodec.Unmarshal(r)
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

func (s nanoUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.nanoCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}
