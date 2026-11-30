// Package varint writes variable-length integers to a wire.
//
// The encoding matches the buffer codecs of pkg/varint, so a value written
// through one tree decodes through the other. A multi-byte value whose final
// byte is zero is rejected with binco.ErrNonCanonical, as in the buffer codecs.
package codec

import (
	"io"
	"math/bits"
	"strconv"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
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
