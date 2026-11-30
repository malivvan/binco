package byte

import "github.com/malivvan/binco"

// Varint holds the variable-length integer codecs: LEB128 for unsigned values,
// ZigZag-mapped LEB128 for signed values, the PositiveInt codecs for lengths
// and identifiers, and the IEEE 754 bit-pattern codecs for floats.
var Varint = varintCodecs{
	Byte:          varintByte,
	Uint8:         varintUint8,
	Uint16:        varintUint16,
	Uint32:        varintUint32,
	Uint64:        varintUint64,
	Uint:          varintUint,
	Int8:          varintInt8,
	Int16:         varintInt16,
	Int32:         varintInt32,
	Int64:         varintInt64,
	Int:           varintInt,
	PositiveInt8:  varintPositiveInt8,
	PositiveInt16: varintPositiveInt16,
	PositiveInt32: varintPositiveInt32,
	PositiveInt64: varintPositiveInt64,
	PositiveInt:   varintPositiveInt,
	Float32:       varintFloat32,
	Float64:       varintFloat64,
}

type varintCodecs struct {
	Byte          varintByteCodec
	Uint8         varintU8Codec
	Uint16        varintU16Codec
	Uint32        varintU32Codec
	Uint64        varintU64Codec
	Uint          varintUintWordCodec
	Int8          varintI8Codec
	Int16         varintI16Codec
	Int32         varintI32Codec
	Int64         varintI64Codec
	Int           varintIntWordCodec
	PositiveInt8  varintPosI8Codec
	PositiveInt16 varintPosI16Codec
	PositiveInt32 varintPosI32Codec
	PositiveInt64 varintPosI64Codec
	PositiveInt   varintPositiveIntWordCodec
	Float32       varintF32Codec
	Float64       varintF64Codec
}

// Scalar holds the fixed-width little-endian codecs for numbers, complex
// numbers and timestamps. Each one implements binco.FixedWidth, so slices of
// them take the bulk path.
var Scalar = scalarCodecs{
	Byte:             scalarByte,
	Uint8:            scalarUint8,
	Uint16:           scalarUint16,
	Uint32:           scalarUint32,
	Uint64:           scalarUint64,
	Uint:             scalarUint,
	Int8:             scalarInt8,
	Int16:            scalarInt16,
	Int32:            scalarInt32,
	Int64:            scalarInt64,
	Int:              scalarInt,
	Float32:          scalarFloat32,
	Float64:          scalarFloat64,
	Complex64:        scalarComplex64,
	Complex128:       scalarComplex128,
	TimeUnix:         scalarTimeUnix,
	TimeUnixMilli:    scalarTimeUnixMilli,
	TimeUnixMicro:    scalarTimeUnixMicro,
	TimeUnixNano:     scalarTimeUnixNano,
	TimeUnixUTC:      scalarTimeUnixUTC,
	TimeUnixMilliUTC: scalarTimeUnixMilliUTC,
	TimeUnixMicroUTC: scalarTimeUnixMicroUTC,
	TimeUnixNanoUTC:  scalarTimeUnixNanoUTC,
}

type scalarCodecs struct {
	Byte             scalarByteCodec
	Uint8            scalarU8Codec
	Uint16           scalarU16Codec
	Uint32           scalarU32Codec
	Uint64           scalarU64Codec
	Uint             scalarUintWordCodec
	Int8             scalarI8Codec
	Int16            scalarI16Codec
	Int32            scalarI32Codec
	Int64            scalarI64Codec
	Int              scalarIntWordCodec
	Float32          scalarF32Codec
	Float64          scalarF64Codec
	Complex64        scalarC64Codec
	Complex128       scalarC128Codec
	TimeUnix         scalarUnixCodec
	TimeUnixMilli    scalarMilliCodec
	TimeUnixMicro    scalarMicroCodec
	TimeUnixNano     scalarNanoCodec
	TimeUnixUTC      scalarUnixUTCCodec
	TimeUnixMilliUTC scalarMilliUTCCodec
	TimeUnixMicroUTC scalarMicroUTCCodec
	TimeUnixNanoUTC  scalarNanoUTCCodec
}

// Values holds the codecs for bools, strings, byte slices and the zero-copy
// views. The plain codecs copy their value while decoding; the views alias the
// input buffer.
var Values = valuesCodecs{
	Bool:          valuesBool,
	String:        valuesString,
	ByteSlice:     valuesByteSlice,
	StringView:    valuesStringView,
	ByteSliceView: valuesByteSliceView,
}

type valuesCodecs struct {
	Bool          boolCodec
	String        binco.Serializer[string]
	ByteSlice     binco.Serializer[[]byte]
	StringView    binco.Serializer[string]
	ByteSliceView binco.Serializer[[]byte]
}
