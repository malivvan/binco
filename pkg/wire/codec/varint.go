package codec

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

// varintByte serializes a byte.
var varintByte = varintByteCodec{}

type varintByteCodec struct{}

func (varintByteCodec) Marshal(v byte, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (varintByteCodec) Unmarshal(r wire.Reader) (v byte, n int, err error) {
	return getUnsigned[byte](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte,
		r)
}

func (varintByteCodec) Size(v byte) (size int) {
	return unsignedLen(v)
}

func (varintByteCodec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

// varintUint8 serializes a uint8.
var varintUint8 = varintU8Codec{}

type varintU8Codec struct{}

func (varintU8Codec) Marshal(v uint8, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (varintU8Codec) Unmarshal(r wire.Reader) (v uint8, n int, err error) {
	return getUnsigned[uint8](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

func (varintU8Codec) Size(v uint8) int {
	return unsignedLen(v)
}

func (varintU8Codec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

// varintUint16 serializes a uint16.
var varintUint16 = varintU16Codec{}

type varintU16Codec struct{}

func (varintU16Codec) Marshal(v uint16, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (varintU16Codec) Unmarshal(r wire.Reader) (v uint16, n int, err error) {
	return getUnsigned[uint16](binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte, r)
}

func (varintU16Codec) Size(v uint16) int {
	return unsignedLen(v)
}

func (varintU16Codec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte, r)
}

// varintUint32 serializes a uint32.
var varintUint32 = varintU32Codec{}

type varintU32Codec struct{}

func (varintU32Codec) Marshal(v uint32, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (varintU32Codec) Unmarshal(r wire.Reader) (v uint32, n int, err error) {
	return getUnsigned[uint32](binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte, r)
}

func (varintU32Codec) Size(v uint32) int {
	return unsignedLen(v)
}

func (varintU32Codec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte, r)
}

// varintUint64 serializes a uint64.
var varintUint64 = varintU64Codec{}

type varintU64Codec struct{}

func (varintU64Codec) Marshal(v uint64, w wire.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (varintU64Codec) Unmarshal(r wire.Reader) (v uint64, n int, err error) {
	return getUnsigned[uint64](binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte, r)
}

func (varintU64Codec) Size(v uint64) int {
	return unsignedLen(v)
}

func (varintU64Codec) Skip(r wire.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte, r)
}

// varintUint serializes a uint. The wire width is always 64 bits, whatever the host
// word size is.
var varintUint = varintUintWordCodec{}

type varintUintWordCodec struct{}

func (varintUintWordCodec) Marshal(v uint, w wire.Writer) (n int, err error) {
	return varintUint64.Marshal(uint64(v), w)
}

func (varintUintWordCodec) Unmarshal(r wire.Reader) (v uint, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	v, err = binco.UintFromWord(uv, strconv.IntSize)
	return
}

func (varintUintWordCodec) Size(v uint) (size int) {
	return varintUint64.Size(uint64(v))
}

func (varintUintWordCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = varintUintWordCodec{}.Unmarshal(r)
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

// varintInt8 serializes an int8.
var varintInt8 = varintI8Codec{}

type varintI8Codec struct{}

func (varintI8Codec) Marshal(v int8, w wire.Writer) (n int, err error) {
	return putUnsigned(uint8(EncodeZigZag(v)), w)
}

func (varintI8Codec) Unmarshal(r wire.Reader) (v int8, n int, err error) {
	uv, n, err := varintUint8.Unmarshal(r)
	if err != nil {
		return
	}
	return int8(DecodeZigZag(uv)), n, nil
}

func (varintI8Codec) Size(v int8) (size int) {
	return varintUint8.Size(uint8(EncodeZigZag(v)))
}

func (varintI8Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint8.Skip(r)
}

// varintInt16 serializes an int16.
var varintInt16 = varintI16Codec{}

type varintI16Codec struct{}

func (varintI16Codec) Marshal(v int16, w wire.Writer) (n int, err error) {
	return putUnsigned(uint16(EncodeZigZag(v)), w)
}

func (varintI16Codec) Unmarshal(r wire.Reader) (v int16, n int, err error) {
	uv, n, err := varintUint16.Unmarshal(r)
	if err != nil {
		return
	}
	return int16(DecodeZigZag(uv)), n, nil
}

func (varintI16Codec) Size(v int16) (size int) {
	return varintUint16.Size(uint16(EncodeZigZag(v)))
}

func (varintI16Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint16.Skip(r)
}

// varintInt32 serializes an int32.
var varintInt32 = varintI32Codec{}

type varintI32Codec struct{}

func (varintI32Codec) Marshal(v int32, w wire.Writer) (n int, err error) {
	return putUnsigned(uint32(EncodeZigZag(v)), w)
}

func (varintI32Codec) Unmarshal(r wire.Reader) (v int32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(r)
	if err != nil {
		return
	}
	return int32(DecodeZigZag(uv)), n, nil
}

func (varintI32Codec) Size(v int32) int {
	return varintUint32.Size(uint32(EncodeZigZag(v)))
}

func (varintI32Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint32.Skip(r)
}

// varintInt64 serializes an int64.
var varintInt64 = varintI64Codec{}

type varintI64Codec struct{}

func (varintI64Codec) Marshal(v int64, w wire.Writer) (n int, err error) {
	return putUnsigned(uint64(EncodeZigZag(v)), w)
}

func (varintI64Codec) Unmarshal(r wire.Reader) (v int64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	return int64(DecodeZigZag(uv)), n, nil
}

func (varintI64Codec) Size(v int64) int {
	return unsignedLen(uint64(EncodeZigZag(v)))
}

func (varintI64Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint64.Skip(r)
}

// varintInt serializes an int. The wire width is always 64 bits, whatever the host
// word size is.
var varintInt = varintIntWordCodec{}

type varintIntWordCodec struct{}

func (varintIntWordCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	return putUnsigned(uint64(EncodeZigZag(int64(v))), w)
}

func (varintIntWordCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	iv := int64(DecodeZigZag(uv))
	v, err = binco.IntFromWord(iv, strconv.IntSize)
	return v, n, err
}

func (varintIntWordCodec) Size(v int) (size int) {
	return varintUint64.Size(uint64(EncodeZigZag(int64(v))))
}

func (varintIntWordCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = varintIntWordCodec{}.Unmarshal(r)
	return
}

// varintPositiveInt8 serializes a non-negative int8 without ZigZag mapping.
//
// A decoded value above math.MaxInt8 is reported as ErrOverflow instead of
// wrapping to a negative number; Marshal returns ErrOverflow for a negative
// value, and Size panics with it, matching the buffer codec.
var varintPositiveInt8 = varintPosI8Codec{}

type varintPosI8Codec struct{}

func (varintPosI8Codec) Marshal(v int8, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint8(v), w)
}

func (varintPosI8Codec) Unmarshal(r wire.Reader) (v int8, n int, err error) {
	uv, n, err := varintUint8.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt8 {
		return 0, n, binco.ErrOverflow
	}
	return int8(uv), n, nil
}

func (varintPosI8Codec) Size(v int8) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint8.Size(uint8(v))
}

func (varintPosI8Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPosI8Codec{}).Unmarshal(r)
	return
}

// varintPositiveInt16 serializes a non-negative int16 without ZigZag mapping.
var varintPositiveInt16 = varintPosI16Codec{}

type varintPosI16Codec struct{}

func (varintPosI16Codec) Marshal(v int16, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint16(v), w)
}

func (varintPosI16Codec) Unmarshal(r wire.Reader) (v int16, n int, err error) {
	uv, n, err := varintUint16.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt16 {
		return 0, n, binco.ErrOverflow
	}
	return int16(uv), n, nil
}

func (varintPosI16Codec) Size(v int16) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint16.Size(uint16(v))
}

func (varintPosI16Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPosI16Codec{}).Unmarshal(r)
	return
}

// varintPositiveInt32 serializes a non-negative int32 without ZigZag mapping.
var varintPositiveInt32 = varintPosI32Codec{}

type varintPosI32Codec struct{}

func (varintPosI32Codec) Marshal(v int32, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint32(v), w)
}

func (varintPosI32Codec) Unmarshal(r wire.Reader) (v int32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt32 {
		return 0, n, binco.ErrOverflow
	}
	return int32(uv), n, nil
}

func (varintPosI32Codec) Size(v int32) int {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint32.Size(uint32(v))
}

func (varintPosI32Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPosI32Codec{}).Unmarshal(r)
	return
}

// varintPositiveInt64 serializes a non-negative int64 without ZigZag mapping.
var varintPositiveInt64 = varintPosI64Codec{}

type varintPosI64Codec struct{}

func (varintPosI64Codec) Marshal(v int64, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return putUnsigned(uint64(v), w)
}

func (varintPosI64Codec) Unmarshal(r wire.Reader) (v int64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	if uv > math.MaxInt64 {
		return 0, n, binco.ErrOverflow
	}
	return int64(uv), n, nil
}

func (varintPosI64Codec) Size(v int64) int {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return unsignedLen(uint64(v))
}

func (varintPosI64Codec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPosI64Codec{}).Unmarshal(r)
	return
}

// varintPositiveInt serializes a non-negative int without ZigZag mapping.
//
// The wire width is always 64 bits; values that do not fit the host int are
// reported as ErrOverflow.
var varintPositiveInt = varintPositiveIntWordCodec{}

type varintPositiveIntWordCodec struct{}

func (varintPositiveIntWordCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	if v < 0 {
		return 0, binco.ErrOverflow
	}
	return varintUint64.Marshal(uint64(v), w)
}

func (varintPositiveIntWordCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	iv := int64(uv)
	if uv > math.MaxInt64 || int64(int(iv)) != iv {
		return 0, n, binco.ErrOverflow
	}
	return int(iv), n, nil
}

func (varintPositiveIntWordCodec) Size(v int) (size int) {
	if v < 0 {
		panic(binco.ErrOverflow)
	}
	return varintUint64.Size(uint64(v))
}

func (varintPositiveIntWordCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (varintPositiveIntWordCodec{}).Unmarshal(r)
	return
}

// varintFloat64 serializes a float64 through its IEEE 754 bit pattern.
var varintFloat64 = varintF64Codec{}

type varintF64Codec struct{}

func (varintF64Codec) Marshal(v float64, w wire.Writer) (n int, err error) {
	return putUnsigned(math.Float64bits(v), w)
}

func (varintF64Codec) Unmarshal(r wire.Reader) (v float64, n int, err error) {
	uv, n, err := varintUint64.Unmarshal(r)
	if err != nil {
		return
	}
	return math.Float64frombits(uv), n, nil
}

func (varintF64Codec) Size(v float64) int {
	return unsignedLen(math.Float64bits(v))
}

func (varintF64Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint64.Skip(r)
}

// varintFloat32 serializes a float32 through its IEEE 754 bit pattern.
var varintFloat32 = varintF32Codec{}

type varintF32Codec struct{}

func (varintF32Codec) Marshal(v float32, w wire.Writer) (n int, err error) {
	return putUnsigned(math.Float32bits(v), w)
}

func (varintF32Codec) Unmarshal(r wire.Reader) (v float32, n int, err error) {
	uv, n, err := varintUint32.Unmarshal(r)
	if err != nil {
		return
	}
	return math.Float32frombits(uv), n, nil
}

func (varintF32Codec) Size(v float32) int {
	return unsignedLen(math.Float32bits(v))
}

func (varintF32Codec) Skip(r wire.Reader) (n int, err error) {
	return varintUint32.Skip(r)
}
