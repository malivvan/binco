package codec

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
)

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
