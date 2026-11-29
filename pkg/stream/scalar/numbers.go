package scalar

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
)

// Byte serializes a byte.
var Byte = byteCodec{}

type byteCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s byteCodec) FixedWidth() int { return binco.Num8Size }

func (s byteCodec) Marshal(v byte, w stream.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s byteCodec) Unmarshal(r stream.Reader) (v byte, n int, err error) {
	return readLE8[byte](r)
}

func (s byteCodec) Size(v byte) (n int) {
	return binco.Num8Size
}

func (s byteCodec) Skip(r stream.Reader) (n int, err error) {
	return skipLE8(r)
}

// Uint8 serializes a uint8.
var Uint8 = u8Codec{}

type u8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u8Codec) FixedWidth() int { return binco.Num8Size }

func (s u8Codec) Marshal(v uint8, w stream.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s u8Codec) Unmarshal(r stream.Reader) (v uint8, n int, err error) {
	return readLE8[uint8](r)
}

func (s u8Codec) Size(v uint8) (n int) {
	return binco.Num8Size
}

func (s u8Codec) Skip(r stream.Reader) (n int, err error) {
	return skipLE8(r)
}

// Uint16 serializes a uint16.
var Uint16 = u16Codec{}

type u16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u16Codec) FixedWidth() int { return binco.Num16Size }

func (s u16Codec) Marshal(v uint16, w stream.Writer) (n int, err error) {
	return writeLE16(v, w)
}

func (s u16Codec) Unmarshal(r stream.Reader) (v uint16, n int, err error) {
	return readLE16[uint16](r)
}

func (s u16Codec) Size(v uint16) (n int) {
	return binco.Num16Size
}

func (s u16Codec) Skip(r stream.Reader) (n int, err error) {
	return skipLE16(r)
}

// Uint32 serializes a uint32.
var Uint32 = u32Codec{}

type u32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u32Codec) FixedWidth() int { return binco.Num32Size }

func (s u32Codec) Marshal(v uint32, w stream.Writer) (n int, err error) {
	return writeLE32(v, w)
}

func (s u32Codec) Unmarshal(r stream.Reader) (v uint32, n int, err error) {
	return readLE32[uint32](r)
}

func (s u32Codec) Size(v uint32) (n int) {
	return widthOf32(v)
}

func (s u32Codec) Skip(r stream.Reader) (n int, err error) {
	return skipLE32(r)
}

// Uint64 serializes a uint64.
var Uint64 = u64Codec{}

type u64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s u64Codec) FixedWidth() int { return binco.Num64Size }

func (s u64Codec) Marshal(v uint64, w stream.Writer) (n int, err error) {
	return writeLE64(v, w)
}

func (s u64Codec) Unmarshal(r stream.Reader) (v uint64, n int, err error) {
	return readLE64[uint64](r)
}

func (s u64Codec) Size(v uint64) (n int) {
	return widthOf64(v)
}

func (s u64Codec) Skip(r stream.Reader) (n int, err error) {
	return skipLE64(r)
}

// Uint serializes a uint. The stream width is always 64 bits, whatever the
// host word size is; values that do not fit the host uint are ErrOverflow.
var Uint = uintWordCodec{}

type uintWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s uintWordCodec) FixedWidth() int { return binco.Num64Size }

func (s uintWordCodec) Marshal(v uint, w stream.Writer) (n int, err error) {
	return writeWordUnsigned(v, w)
}

func (s uintWordCodec) Unmarshal(r stream.Reader) (v uint, n int, err error) {
	return readWordUnsigned(r)
}

func (s uintWordCodec) Size(v uint) (n int) {
	return wordUnsignedSize(v)
}

func (s uintWordCodec) Skip(r stream.Reader) (n int, err error) {
	return skipWordUnsigned(r)
}

// Int8 serializes an int8.
var Int8 = i8Codec{}

type i8Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i8Codec) FixedWidth() int { return binco.Num8Size }

func (s i8Codec) Marshal(v int8, w stream.Writer) (n int, err error) {
	return writeLE8(v, w)
}

func (s i8Codec) Unmarshal(r stream.Reader) (v int8, n int, err error) {
	return readLE8[int8](r)
}

func (s i8Codec) Size(v int8) (n int) {
	return binco.Num8Size
}

func (s i8Codec) Skip(r stream.Reader) (n int, err error) {
	return skipLE8(r)
}

// Int16 serializes an int16.
var Int16 = i16Codec{}

type i16Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i16Codec) FixedWidth() int { return binco.Num16Size }

func (s i16Codec) Marshal(v int16, w stream.Writer) (n int, err error) {
	return writeLE16(v, w)
}

func (s i16Codec) Unmarshal(r stream.Reader) (v int16, n int, err error) {
	return readLE16[int16](r)
}

func (s i16Codec) Size(v int16) (n int) {
	return binco.Num16Size
}

func (s i16Codec) Skip(r stream.Reader) (n int, err error) {
	return skipLE16(r)
}

// Int32 serializes an int32.
var Int32 = i32Codec{}

type i32Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i32Codec) FixedWidth() int { return binco.Num32Size }

func (s i32Codec) Marshal(v int32, w stream.Writer) (n int, err error) {
	return writeLE32(v, w)
}

func (s i32Codec) Unmarshal(r stream.Reader) (v int32, n int, err error) {
	return readLE32[int32](r)
}

func (s i32Codec) Size(v int32) (n int) {
	return widthOf32(v)
}

func (s i32Codec) Skip(r stream.Reader) (n int, err error) {
	return skipLE32(r)
}

// Int64 serializes an int64.
var Int64 = i64Codec{}

type i64Codec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s i64Codec) FixedWidth() int { return binco.Num64Size }

func (s i64Codec) Marshal(v int64, w stream.Writer) (n int, err error) {
	return writeLE64(v, w)
}

func (s i64Codec) Unmarshal(r stream.Reader) (v int64, n int, err error) {
	return readLE64[int64](r)
}

func (s i64Codec) Size(v int64) (n int) {
	return widthOf64(v)
}

func (s i64Codec) Skip(r stream.Reader) (n int, err error) {
	return skipLE64(r)
}

// Int serializes an int. The stream width is always 64 bits, whatever the
// host word size is; values that do not fit the host int are ErrOverflow.
var Int = intWordCodec{}

type intWordCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s intWordCodec) FixedWidth() int { return binco.Num64Size }

func (s intWordCodec) Marshal(v int, w stream.Writer) (n int, err error) {
	return writeWord(v, w)
}

func (s intWordCodec) Unmarshal(r stream.Reader) (v int, n int, err error) {
	return readWord(r)
}

func (s intWordCodec) Size(v int) (n int) {
	return wordSize(v)
}

func (s intWordCodec) Skip(r stream.Reader) (n int, err error) {
	return skipWord(r)
}
