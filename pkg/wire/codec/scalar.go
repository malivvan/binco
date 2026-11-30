package codec

import (
	"encoding/binary"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	"math"
	"strconv"
	"time"
)

// scalarComplex64 serializes a complex64 as its real and imaginary IEEE 754 parts.
var scalarComplex64 = scalarC64Codec{}

type scalarC64Codec struct{}

func (s scalarC64Codec) Marshal(v complex64, w wire.Writer) (n int, err error) {
	n, err = writeLE32(math.Float32bits(real(v)), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = writeLE32(math.Float32bits(imag(v)), w)
	return n + n1, err
}

func (s scalarC64Codec) Unmarshal(r wire.Reader) (v complex64, n int, err error) {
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

func (s scalarC64Codec) Size(v complex64) (size int) { return 2 * binco.Num32Size }

func (s scalarC64Codec) Skip(r wire.Reader) (n int, err error) {
	if _, err = SkipInteger32(r); err != nil {
		return
	}
	n = binco.Num32Size
	var n1 int
	n1, err = SkipInteger32(r)
	return n + n1, err
}

// scalarComplex128 serializes a complex128 as its real and imaginary IEEE 754 parts.
var scalarComplex128 = scalarC128Codec{}

type scalarC128Codec struct{}

func (s scalarC128Codec) Marshal(v complex128, w wire.Writer) (n int, err error) {
	n, err = writeLE64(math.Float64bits(real(v)), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = writeLE64(math.Float64bits(imag(v)), w)
	return n + n1, err
}

func (s scalarC128Codec) Unmarshal(r wire.Reader) (v complex128, n int, err error) {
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

func (s scalarC128Codec) Size(v complex128) (size int) { return 2 * binco.Num64Size }

func (s scalarC128Codec) Skip(r wire.Reader) (n int, err error) {
	if _, err = SkipInteger64(r); err != nil {
		return
	}
	n = binco.Num64Size
	var n1 int
	n1, err = SkipInteger64(r)
	return n + n1, err
}

// scalarFloat64 serializes a float64 through its IEEE 754 bit pattern.
var scalarFloat64 = scalarF64Codec{}

type scalarF64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarF64Codec) FixedWidth() int { return binco.Num64Size }

func (scalarF64Codec) Marshal(v float64, w wire.Writer) (n int, err error) {
	return writeLE64(math.Float64bits(v), w)
}

func (scalarF64Codec) Unmarshal(r wire.Reader) (v float64, n int, err error) {
	uv, n, err := readLE64[uint64](r)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (scalarF64Codec) Size(v float64) int {
	return widthOf64(v)
}

func (scalarF64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE64(r)
}

// scalarFloat32 serializes a float32 through its IEEE 754 bit pattern.
var scalarFloat32 = scalarF32Codec{}

type scalarF32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarF32Codec) FixedWidth() int { return binco.Num32Size }

func (scalarF32Codec) Marshal(v float32, w wire.Writer) (n int, err error) {
	return writeLE32(math.Float32bits(v), w)
}

func (scalarF32Codec) Unmarshal(r wire.Reader) (v float32, n int, err error) {
	uv, n, err := readLE32[uint32](r)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (scalarF32Codec) Size(v float32) int {
	return widthOf32(v)
}

func (scalarF32Codec) Skip(r wire.Reader) (n int, err error) {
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

// scalarByte serializes a byte.
var scalarByte = scalarByteCodec{}

type scalarByteCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarByteCodec) FixedWidth() int { return binco.Num8Size }

func (s scalarByteCodec) Marshal(v byte, w wire.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s scalarByteCodec) Unmarshal(r wire.Reader) (v byte, n int, err error) {
	return readLE8[byte](r)
}

func (s scalarByteCodec) Size(v byte) (n int) {
	return binco.Num8Size
}

func (s scalarByteCodec) Skip(r wire.Reader) (n int, err error) {
	return skipLE8(r)
}

// scalarUint8 serializes a uint8.
var scalarUint8 = scalarU8Codec{}

type scalarU8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarU8Codec) FixedWidth() int { return binco.Num8Size }

func (s scalarU8Codec) Marshal(v uint8, w wire.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s scalarU8Codec) Unmarshal(r wire.Reader) (v uint8, n int, err error) {
	return readLE8[uint8](r)
}

func (s scalarU8Codec) Size(v uint8) (n int) {
	return binco.Num8Size
}

func (s scalarU8Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE8(r)
}

// scalarUint16 serializes a uint16.
var scalarUint16 = scalarU16Codec{}

type scalarU16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarU16Codec) FixedWidth() int { return binco.Num16Size }

func (s scalarU16Codec) Marshal(v uint16, w wire.Writer) (n int, err error) {
	return writeLE16(v, w)
}

func (s scalarU16Codec) Unmarshal(r wire.Reader) (v uint16, n int, err error) {
	return readLE16[uint16](r)
}

func (s scalarU16Codec) Size(v uint16) (n int) {
	return binco.Num16Size
}

func (s scalarU16Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE16(r)
}

// scalarUint32 serializes a uint32.
var scalarUint32 = scalarU32Codec{}

type scalarU32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarU32Codec) FixedWidth() int { return binco.Num32Size }

func (s scalarU32Codec) Marshal(v uint32, w wire.Writer) (n int, err error) {
	return writeLE32(v, w)
}

func (s scalarU32Codec) Unmarshal(r wire.Reader) (v uint32, n int, err error) {
	return readLE32[uint32](r)
}

func (s scalarU32Codec) Size(v uint32) (n int) {
	return widthOf32(v)
}

func (s scalarU32Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE32(r)
}

// scalarUint64 serializes a uint64.
var scalarUint64 = scalarU64Codec{}

type scalarU64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarU64Codec) FixedWidth() int { return binco.Num64Size }

func (s scalarU64Codec) Marshal(v uint64, w wire.Writer) (n int, err error) {
	return writeLE64(v, w)
}

func (s scalarU64Codec) Unmarshal(r wire.Reader) (v uint64, n int, err error) {
	return readLE64[uint64](r)
}

func (s scalarU64Codec) Size(v uint64) (n int) {
	return widthOf64(v)
}

func (s scalarU64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE64(r)
}

// scalarUint serializes a uint. The wire width is always 64 bits, whatever the
// host word size is; values that do not fit the host uint are ErrOverflow.
var scalarUint = scalarUintWordCodec{}

type scalarUintWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarUintWordCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarUintWordCodec) Marshal(v uint, w wire.Writer) (n int, err error) {
	return writeWordUnsigned(v, w)
}

func (s scalarUintWordCodec) Unmarshal(r wire.Reader) (v uint, n int, err error) {
	return readWordUnsigned(r)
}

func (s scalarUintWordCodec) Size(v uint) (n int) {
	return wordUnsignedSize(v)
}

func (s scalarUintWordCodec) Skip(r wire.Reader) (n int, err error) {
	return skipWordUnsigned(r)
}

// scalarInt8 serializes an int8.
var scalarInt8 = scalarI8Codec{}

type scalarI8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarI8Codec) FixedWidth() int { return binco.Num8Size }

func (s scalarI8Codec) Marshal(v int8, w wire.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s scalarI8Codec) Unmarshal(r wire.Reader) (v int8, n int, err error) {
	return readLE8[int8](r)
}

func (s scalarI8Codec) Size(v int8) (n int) {
	return binco.Num8Size
}

func (s scalarI8Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE8(r)
}

// scalarInt16 serializes an int16.
var scalarInt16 = scalarI16Codec{}

type scalarI16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarI16Codec) FixedWidth() int { return binco.Num16Size }

func (s scalarI16Codec) Marshal(v int16, w wire.Writer) (n int, err error) {
	return writeLE16(v, w)
}

func (s scalarI16Codec) Unmarshal(r wire.Reader) (v int16, n int, err error) {
	return readLE16[int16](r)
}

func (s scalarI16Codec) Size(v int16) (n int) {
	return binco.Num16Size
}

func (s scalarI16Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE16(r)
}

// scalarInt32 serializes an int32.
var scalarInt32 = scalarI32Codec{}

type scalarI32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarI32Codec) FixedWidth() int { return binco.Num32Size }

func (s scalarI32Codec) Marshal(v int32, w wire.Writer) (n int, err error) {
	return writeLE32(v, w)
}

func (s scalarI32Codec) Unmarshal(r wire.Reader) (v int32, n int, err error) {
	return readLE32[int32](r)
}

func (s scalarI32Codec) Size(v int32) (n int) {
	return widthOf32(v)
}

func (s scalarI32Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE32(r)
}

// scalarInt64 serializes an int64.
var scalarInt64 = scalarI64Codec{}

type scalarI64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarI64Codec) FixedWidth() int { return binco.Num64Size }

func (s scalarI64Codec) Marshal(v int64, w wire.Writer) (n int, err error) {
	return writeLE64(v, w)
}

func (s scalarI64Codec) Unmarshal(r wire.Reader) (v int64, n int, err error) {
	return readLE64[int64](r)
}

func (s scalarI64Codec) Size(v int64) (n int) {
	return widthOf64(v)
}

func (s scalarI64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipLE64(r)
}

// scalarInt serializes an int. The wire width is always 64 bits, whatever the
// host word size is; values that do not fit the host int are ErrOverflow.
var scalarInt = scalarIntWordCodec{}

type scalarIntWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarIntWordCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarIntWordCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	return writeWord(v, w)
}

func (s scalarIntWordCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	return readWord(r)
}

func (s scalarIntWordCodec) Size(v int) (n int) {
	return wordSize(v)
}

func (s scalarIntWordCodec) Skip(r wire.Reader) (n int, err error) {
	return skipWord(r)
}

// scalarTimeUnix serializes a time.Time as whole Unix seconds.
var scalarTimeUnix = scalarUnixCodec{}

type scalarUnixCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarUnixCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarUnixCodec) Marshal(v time.Time, w wire.Writer) (n int, err error) {
	return scalarInt64.Marshal(v.Unix(), w)
}

func (s scalarUnixCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	sec, n, err := scalarInt64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.Unix(sec, 0).UTC()
	return
}

func (s scalarUnixCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarUnixCodec) Skip(r wire.Reader) (n int, err error) {
	return scalarInt64.Skip(r)
}

// scalarTimeUnixMilli serializes a time.Time as Unix milliseconds.
var scalarTimeUnixMilli = scalarMilliCodec{}

type scalarMilliCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarMilliCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarMilliCodec) Marshal(v time.Time, w wire.Writer) (n int,
	err error,
) {
	return scalarInt64.Marshal(v.UnixMilli(), w)
}

func (s scalarMilliCodec) Unmarshal(r wire.Reader) (v time.Time, n int,
	err error,
) {
	milli, n, err := scalarInt64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.UnixMilli(milli).UTC()
	return
}

func (s scalarMilliCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarMilliCodec) Skip(r wire.Reader) (n int, err error) {
	return scalarInt64.Skip(r)
}

// scalarTimeUnixMicro serializes a time.Time as Unix microseconds.
var scalarTimeUnixMicro = scalarMicroCodec{}

type scalarMicroCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarMicroCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarMicroCodec) Marshal(v time.Time, w wire.Writer) (n int,
	err error,
) {
	return scalarInt64.Marshal(v.UnixMicro(), w)
}

func (s scalarMicroCodec) Unmarshal(r wire.Reader) (v time.Time, n int,
	err error,
) {
	micro, n, err := scalarInt64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.UnixMicro(micro).UTC()
	return
}

func (s scalarMicroCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarMicroCodec) Skip(r wire.Reader) (n int, err error) {
	return scalarInt64.Skip(r)
}

// scalarTimeUnixNano serializes a time.Time as Unix nanoseconds.
var scalarTimeUnixNano = scalarNanoCodec{}

type scalarNanoCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarNanoCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarNanoCodec) Marshal(v time.Time, w wire.Writer) (n int, err error) {
	return scalarInt64.Marshal(v.UnixNano(), w)
}

func (s scalarNanoCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	nano, n, err := scalarInt64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.Unix(0, nano).UTC()
	return
}

func (s scalarNanoCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarNanoCodec) Skip(r wire.Reader) (n int, err error) {
	return scalarInt64.Skip(r)
}

// scalarTimeUnixUTC is scalarTimeUnix, but the decoded time is always in UTC.
var scalarTimeUnixUTC = scalarUnixUTCCodec{}

type scalarUnixUTCCodec struct {
	scalarUnixCodec
}

func (s scalarUnixUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.scalarUnixCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}

// scalarTimeUnixMilliUTC is scalarTimeUnixMilli, but the decoded time is always in UTC.
var scalarTimeUnixMilliUTC = scalarMilliUTCCodec{}

type scalarMilliUTCCodec struct {
	scalarMilliCodec
}

func (s scalarMilliUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.scalarMilliCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}

// scalarTimeUnixMicroUTC is scalarTimeUnixMicro, but the decoded time is always in UTC.
var scalarTimeUnixMicroUTC = scalarMicroUTCCodec{}

type scalarMicroUTCCodec struct {
	scalarMicroCodec
}

func (s scalarMicroUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.scalarMicroCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}

// scalarTimeUnixNanoUTC is scalarTimeUnixNano, but the decoded time is always in UTC.
var scalarTimeUnixNanoUTC = scalarNanoUTCCodec{}

type scalarNanoUTCCodec struct {
	scalarNanoCodec
}

func (s scalarNanoUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.scalarNanoCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}
