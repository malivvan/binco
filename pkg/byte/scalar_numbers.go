package byte

import "github.com/malivvan/binco"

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
