package byte

import (
	"encoding/binary"
	"github.com/malivvan/binco"
	"math"
	"strconv"
	"time"
)

// scalarComplex64 serializes a complex64 as its real and imaginary IEEE 754 parts,
// each little-endian.
var scalarComplex64 = scalarC64Codec{}

type scalarC64Codec struct{}

// FixedWidth reports the encoded size of one value.
func (s scalarC64Codec) FixedWidth() int { return 2 * binco.Num32Size }

func (s scalarC64Codec) Marshal(v complex64, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 2*binco.Num32Size)
	putLE32(math.Float32bits(real(v)), bs)
	putLE32(math.Float32bits(imag(v)), bs[binco.Num32Size:])
	return 2 * binco.Num32Size
}

func (s scalarC64Codec) Unmarshal(bs []byte) (v complex64, n int, err error) {
	if len(bs) < 2*binco.Num32Size {
		return 0, 0, binco.ErrTruncated
	}
	r, _, _ := readLE32[uint32](bs)
	i, _, _ := readLE32[uint32](bs[binco.Num32Size:])
	return complex(math.Float32frombits(r), math.Float32frombits(i)), 2 * binco.Num32Size, nil
}

func (s scalarC64Codec) Size(v complex64) (size int) { return 2 * binco.Num32Size }

func (s scalarC64Codec) Skip(bs []byte) (n int, err error) {
	if len(bs) < 2*binco.Num32Size {
		return 0, binco.ErrTruncated
	}
	return 2 * binco.Num32Size, nil
}

// scalarComplex128 serializes a complex128 as its real and imaginary IEEE 754 parts,
// each little-endian.
var scalarComplex128 = scalarC128Codec{}

type scalarC128Codec struct{}

// FixedWidth reports the encoded size of one value.
func (s scalarC128Codec) FixedWidth() int { return 2 * binco.Num64Size }

func (s scalarC128Codec) Marshal(v complex128, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 2*binco.Num64Size)
	putLE64(math.Float64bits(real(v)), bs)
	putLE64(math.Float64bits(imag(v)), bs[binco.Num64Size:])
	return 2 * binco.Num64Size
}

func (s scalarC128Codec) Unmarshal(bs []byte) (v complex128, n int, err error) {
	if len(bs) < 2*binco.Num64Size {
		return 0, 0, binco.ErrTruncated
	}
	r, _, _ := readLE64[uint64](bs)
	i, _, _ := readLE64[uint64](bs[binco.Num64Size:])
	return complex(math.Float64frombits(r), math.Float64frombits(i)), 2 * binco.Num64Size, nil
}

func (s scalarC128Codec) Size(v complex128) (size int) { return 2 * binco.Num64Size }

func (s scalarC128Codec) Skip(bs []byte) (n int, err error) {
	if len(bs) < 2*binco.Num64Size {
		return 0, binco.ErrTruncated
	}
	return 2 * binco.Num64Size, nil
}

// scalarFloat64 serializes a float64 through its IEEE 754 bit pattern.
var scalarFloat64 = scalarF64Codec{}

type scalarF64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarF64Codec) FixedWidth() int { return binco.Num64Size }

func (s scalarF64Codec) Marshal(v float64, bs []byte) (n int) {
	return putLE64(math.Float64bits(v), bs)
}

func (s scalarF64Codec) Unmarshal(bs []byte) (v float64, n int, err error) {
	uv, n, err := readLE64[uint64](bs)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (s scalarF64Codec) Size(v float64) (size int) {
	return binco.Num64Size
}

func (s scalarF64Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger64(bs)
}

// scalarFloat32 serializes a float32 through its IEEE 754 bit pattern.
var scalarFloat32 = scalarF32Codec{}

type scalarF32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarF32Codec) FixedWidth() int { return binco.Num32Size }

func (s scalarF32Codec) Marshal(v float32, bs []byte) (n int) {
	return putLE32(math.Float32bits(v), bs)
}

func (s scalarF32Codec) Unmarshal(bs []byte) (v float32, n int, err error) {
	uv, n, err := readLE32[uint32](bs)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (s scalarF32Codec) Size(v float32) (size int) {
	return binco.Num32Size
}

func (s scalarF32Codec) Skip(bs []byte) (n int, err error) {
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
// variable it would force every scalarInt and scalarUint call through an indirect call the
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

// scalarByte serializes a byte.
var scalarByte = scalarByteCodec{}

type scalarByteCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarByteCodec) FixedWidth() int { return binco.Num8Size }

func (s scalarByteCodec) Marshal(v byte, bs []byte) (n int) {
	return putLE8(v, bs)
}

func (s scalarByteCodec) Unmarshal(bs []byte) (v byte, n int, err error) {
	return readLE8[byte](bs)
}

func (s scalarByteCodec) Size(v byte) (size int) {
	return binco.Num8Size
}

func (s scalarByteCodec) Skip(bs []byte) (n int, err error) {
	return SkipInteger8(bs)
}

// scalarUint8 serializes a uint8.
var scalarUint8 = scalarU8Codec{}

type scalarU8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarU8Codec) FixedWidth() int { return binco.Num8Size }

func (s scalarU8Codec) Marshal(v uint8, bs []byte) (n int) {
	return putLE8(v, bs)
}

func (s scalarU8Codec) Unmarshal(bs []byte) (v uint8, n int, err error) {
	return readLE8[uint8](bs)
}

func (s scalarU8Codec) Size(v uint8) (size int) {
	return binco.Num8Size
}

func (s scalarU8Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger8(bs)
}

// scalarUint16 serializes a uint16.
var scalarUint16 = scalarU16Codec{}

type scalarU16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarU16Codec) FixedWidth() int { return binco.Num16Size }

func (s scalarU16Codec) Marshal(v uint16, bs []byte) (n int) {
	return putLE16(v, bs)
}

func (s scalarU16Codec) Unmarshal(bs []byte) (v uint16, n int, err error) {
	return readLE16[uint16](bs)
}

func (s scalarU16Codec) Size(v uint16) (size int) {
	return binco.Num16Size
}

func (s scalarU16Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger16(bs)
}

// scalarUint32 serializes a uint32.
var scalarUint32 = scalarU32Codec{}

type scalarU32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarU32Codec) FixedWidth() int { return binco.Num32Size }

func (s scalarU32Codec) Marshal(v uint32, bs []byte) (n int) {
	return putLE32(v, bs)
}

func (s scalarU32Codec) Unmarshal(bs []byte) (v uint32, n int, err error) {
	return readLE32[uint32](bs)
}

func (s scalarU32Codec) Size(v uint32) (size int) {
	return binco.Num32Size
}

func (s scalarU32Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger32(bs)
}

// scalarUint64 serializes a uint64.
var scalarUint64 = scalarU64Codec{}

type scalarU64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarU64Codec) FixedWidth() int { return binco.Num64Size }

func (s scalarU64Codec) Marshal(v uint64, bs []byte) (n int) {
	return putLE64(v, bs)
}

func (s scalarU64Codec) Unmarshal(bs []byte) (v uint64, n int, err error) {
	return readLE64[uint64](bs)
}

func (s scalarU64Codec) Size(v uint64) (size int) {
	return binco.Num64Size
}

func (s scalarU64Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger64(bs)
}

// scalarUint serializes a uint. The wire width is always 64 bits, whatever the
// host word size is; values that do not fit the host uint are ErrOverflow.
var scalarUint = scalarUintWordCodec{}

type scalarUintWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarUintWordCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarUintWordCodec) Marshal(v uint, bs []byte) (n int) {
	return putWordUnsigned(v, bs)
}

func (s scalarUintWordCodec) Unmarshal(bs []byte) (v uint, n int, err error) {
	return readWordUnsigned(bs)
}

func (s scalarUintWordCodec) Size(v uint) (size int) {
	return wordSize
}

func (s scalarUintWordCodec) Skip(bs []byte) (n int, err error) {
	return skipWordUnsigned(bs)
}

// scalarInt8 serializes an int8.
var scalarInt8 = scalarI8Codec{}

type scalarI8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarI8Codec) FixedWidth() int { return binco.Num8Size }

func (s scalarI8Codec) Marshal(v int8, bs []byte) (n int) {
	return putLE8[int8](v, bs)
}

func (s scalarI8Codec) Unmarshal(bs []byte) (v int8, n int, err error) {
	return readLE8[int8](bs)
}

func (s scalarI8Codec) Size(v int8) (size int) {
	return binco.Num8Size
}

func (s scalarI8Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger8(bs)
}

// scalarInt16 serializes an int16.
var scalarInt16 = scalarI16Codec{}

type scalarI16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarI16Codec) FixedWidth() int { return binco.Num16Size }

func (s scalarI16Codec) Marshal(v int16, bs []byte) (n int) {
	return putLE16[int16](v, bs)
}

func (s scalarI16Codec) Unmarshal(bs []byte) (v int16, n int, err error) {
	return readLE16[int16](bs)
}

func (s scalarI16Codec) Size(v int16) (size int) {
	return binco.Num16Size
}

func (s scalarI16Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger16(bs)
}

// scalarInt32 serializes an int32.
var scalarInt32 = scalarI32Codec{}

type scalarI32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarI32Codec) FixedWidth() int { return binco.Num32Size }

func (s scalarI32Codec) Marshal(v int32, bs []byte) (n int) {
	return putLE32[int32](v, bs)
}

func (s scalarI32Codec) Unmarshal(bs []byte) (v int32, n int, err error) {
	return readLE32[int32](bs)
}

func (s scalarI32Codec) Size(v int32) (size int) {
	return binco.Num32Size
}

func (s scalarI32Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger32(bs)
}

// scalarInt64 serializes an int64.
var scalarInt64 = scalarI64Codec{}

type scalarI64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarI64Codec) FixedWidth() int { return binco.Num64Size }

func (s scalarI64Codec) Marshal(v int64, bs []byte) (n int) {
	return putLE64(v, bs)
}

func (s scalarI64Codec) Unmarshal(bs []byte) (v int64, n int, err error) {
	return readLE64[int64](bs)
}

func (s scalarI64Codec) Size(v int64) (size int) {
	return binco.Num64Size
}

func (s scalarI64Codec) Skip(bs []byte) (n int, err error) {
	return SkipInteger64(bs)
}

// scalarInt serializes an int. The wire width is always 64 bits, whatever the
// host word size is; values that do not fit the host int are ErrOverflow.
var scalarInt = scalarIntWordCodec{}

type scalarIntWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarIntWordCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarIntWordCodec) Marshal(v int, bs []byte) (n int) {
	return putWord(v, bs)
}

func (s scalarIntWordCodec) Unmarshal(bs []byte) (v int, n int, err error) {
	return readWord(bs)
}

func (s scalarIntWordCodec) Size(v int) (size int) {
	return wordSize
}

func (s scalarIntWordCodec) Skip(bs []byte) (n int, err error) {
	return skipWord(bs)
}

// scalarTimeUnix serializes a time.Time as whole Unix seconds.
var scalarTimeUnix = scalarUnixCodec{}

type scalarUnixCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarUnixCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarUnixCodec) Marshal(v time.Time, bs []byte) (n int) {
	return scalarInt64.Marshal(v.Unix(), bs)
}

func (s scalarUnixCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	sec, n, err := scalarInt64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = time.Unix(sec, 0).UTC()
	return
}

func (s scalarUnixCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarUnixCodec) Skip(bs []byte) (n int, err error) {
	return scalarInt64.Skip(bs)
}

// scalarTimeUnixMilli serializes a time.Time as Unix milliseconds.
var scalarTimeUnixMilli = scalarMilliCodec{}

type scalarMilliCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarMilliCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarMilliCodec) Marshal(v time.Time, bs []byte) (n int) {
	return scalarInt64.Marshal(v.UnixMilli(), bs)
}

func (s scalarMilliCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	milli, n, err := scalarInt64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = time.UnixMilli(milli).UTC()
	return
}

func (s scalarMilliCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarMilliCodec) Skip(bs []byte) (n int, err error) {
	return scalarInt64.Skip(bs)
}

// scalarTimeUnixMicro serializes a time.Time as Unix microseconds.
var scalarTimeUnixMicro = scalarMicroCodec{}

type scalarMicroCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarMicroCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarMicroCodec) Marshal(v time.Time, bs []byte) (n int) {
	return scalarInt64.Marshal(v.UnixMicro(), bs)
}

func (s scalarMicroCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	micro, n, err := scalarInt64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = time.UnixMicro(micro).UTC()
	return
}

func (s scalarMicroCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarMicroCodec) Skip(bs []byte) (n int, err error) {
	return scalarInt64.Skip(bs)
}

// scalarTimeUnixNano serializes a time.Time as Unix nanoseconds.
var scalarTimeUnixNano = scalarNanoCodec{}

type scalarNanoCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarNanoCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarNanoCodec) Marshal(v time.Time, bs []byte) (n int) {
	return scalarInt64.Marshal(v.UnixNano(), bs)
}

func (s scalarNanoCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	nano, n, err := scalarInt64.Unmarshal(bs)
	if err != nil {
		return
	}
	v = time.Unix(0, nano).UTC()
	return
}

func (s scalarNanoCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarNanoCodec) Skip(bs []byte) (n int, err error) {
	return scalarInt64.Skip(bs)
}

// scalarTimeUnixUTC is scalarTimeUnix, but the decoded time is always in UTC.
var scalarTimeUnixUTC = scalarUnixUTCCodec{}

type scalarUnixUTCCodec struct {
	scalarUnixCodec
}

func (s scalarUnixUTCCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	v, n, err = s.scalarUnixCodec.Unmarshal(bs)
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

func (s scalarMilliUTCCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	v, n, err = s.scalarMilliCodec.Unmarshal(bs)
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

func (s scalarMicroUTCCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	v, n, err = s.scalarMicroCodec.Unmarshal(bs)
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

func (s scalarNanoUTCCodec) Unmarshal(bs []byte) (v time.Time, n int, err error) {
	v, n, err = s.scalarNanoCodec.Unmarshal(bs)
	if err == nil {
		v = v.UTC()
	}
	return
}
