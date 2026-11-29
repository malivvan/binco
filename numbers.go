package binco

import (
	"encoding/binary"
	"math"
	"unsafe"
)

// Num64Size is the width of a 64-bit value in bytes.
const Num64Size = 8

// Num32Size is the width of a 32-bit value in bytes.
const Num32Size = 4

// Num16Size is the width of a 16-bit value in bytes.
const Num16Size = 2

// Num8Size is the width of an 8-bit value in bytes.
const Num8Size = 1

// Signed constrains a type parameter to the signed integer types.
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Unsigned constrains a type parameter to the unsigned integer types.
type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Integer64 permits the integer types that are 64 bits wide.
type Integer64 interface {
	~uint | ~uint64 | ~int | ~int64
}

// Integer32 permits the integer types that are 32 bits wide.
type Integer32 interface {
	~uint | ~uint32 | ~int | ~int32
}

// Integer16 permits the integer types that are 16 bits wide.
type Integer16 interface {
	~uint16 | ~int16
}

// Integer8 permits the integer types that are 8 bits wide.
type Integer8 interface {
	~uint8 | ~int8
}

// Num64 permits 64-bit integers and float64.
type Num64 interface {
	~float64 | Integer64
}

// Num32 permits 32-bit integers and float32.
type Num32 interface {
	~float32 | Integer32
}

// Uint64MaxVarintLen is the longest varint encoding of a uint64.
const Uint64MaxVarintLen = 10

// Uint32MaxVarintLen is the longest varint encoding of a uint32.
const Uint32MaxVarintLen = 5

// Uint16MaxVarintLen is the longest varint encoding of a uint16.
const Uint16MaxVarintLen = 3

// Uint8MaxVarintLen is the longest varint encoding of a uint8.
const Uint8MaxVarintLen = 2

// Uint64MaxLastByte is the largest final byte of a uint64 varint.
const Uint64MaxLastByte byte = 1

// Uint32MaxLastByte is the largest final byte of a uint32 varint.
const Uint32MaxLastByte byte = 15

// Uint16MaxLastByte is the largest final byte of a uint16 varint.
const Uint16MaxLastByte byte = 3

// Uint8MaxLastByte is the largest final byte of a uint8 varint.
const Uint8MaxLastByte byte = 1

// IntWordBits is the stream width of the int and uint codecs.
//
// The width does not follow the host: an int is always encoded and decoded as
// a 64-bit value, and a 32-bit build reports ErrOverflow for values it cannot
// represent. A payload written on one architecture therefore reads back on
// every other one.
const IntWordBits = 64

// IntWordBytes is the stream width of int and uint in bytes.
const IntWordBytes = IntWordBits / 8

// IntFromWord narrows a 64-bit stream value to the host int, reporting ErrOverflow
// when it does not fit.
//
// width is the bit size of the destination int; callers pass strconv.IntSize.
// Making the width an argument keeps the 32-bit rule testable on a 64-bit
// host, where it would otherwise be unreachable code.
func IntFromWord(raw int64, width int) (int, error) {
	if width <= 32 && (raw < math.MinInt32 || raw > math.MaxInt32) {
		return 0, ErrOverflow
	}
	return int(raw), nil
}

// UintFromWord narrows a 64-bit stream value to the host uint, reporting ErrOverflow
// when it does not fit. It is the unsigned counterpart of IntFromWord.
func UintFromWord(raw uint64, width int) (uint, error) {
	if width <= 32 && raw > math.MaxUint32 {
		return 0, ErrOverflow
	}
	return uint(raw), nil
}

// FixedWidth is implemented by serializers whose encoded form of one value is
// exactly its little-endian memory representation.
//
// The slice codecs use it to replace one interface call per element with a
// single copy when the element type has that width. Implement it only for a
// codec that really writes the raw value: a codec that zig-zags, prefixes or
// copies must not claim it.
type FixedWidth interface {
	// FixedWidth reports the encoded size of one value in bytes.
	FixedWidth() int
}

// HostLittleEndian reports whether the host stores multi-byte values least
// significant byte first.
//
// The bulk slice path copies memory directly, which is only the stream format on a
// little-endian host; elsewhere the codecs fall back to the element serializer.
//
// The value comes from encoding/binary's build-tag-based NativeEndian, not from
// a pointer probe, so it is correct on every target Go supports.
var HostLittleEndian = binary.NativeEndian.Uint16([]byte{1, 0}) == 1

// FixedWidthOf reports the encoded width of one value when serializer writes raw
// little-endian values of exactly the size of T, which is the condition for the
// slice codecs to copy a whole slice in one step.
//
// It reports false when serializer does not implement FixedWidth, when the host
// is big-endian (so the raw bytes are not the stream format), and when the width
// it reports is not the size of T.
func FixedWidthOf[T any](serializer any) (width int, ok bool) {
	codec, isFixed := serializer.(FixedWidth)
	if !isFixed || !HostLittleEndian {
		return 0, false
	}
	width = codec.FixedWidth()
	if width <= 0 || int(unsafe.Sizeof(*new(T))) != width {
		return 0, false
	}
	return width, true
}
