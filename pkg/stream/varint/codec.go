// Package varint writes variable-length integers to a stream.
//
// The encoding matches the buffer codecs of pkg/varint, so a value written
// through one tree decodes through the other. A multi-byte value whose final
// byte is zero is rejected with binco.ErrNonCanonical, as in the buffer codecs.
package varint

import (
	"io"
	"math/bits"
	"strconv"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
)

// putUnsigned writes t to w in LEB128 form.
func putUnsigned[T binco.Unsigned](t T, w stream.Writer) (n int,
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
// An io.EOF at the first byte means the stream ended cleanly between values and
// is returned unchanged. An io.EOF after the value has started means the stream
// was truncated and is returned as io.ErrUnexpectedEOF, so a caller can tell a
// corrupt message from the end of the stream.
func getUnsigned[T binco.Unsigned](maxVarintLen int, maxLastByte byte,
	r stream.Reader,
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
func skipUnsigned(maxVarintLen int, maxLastByte byte, r stream.Reader) (n int,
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

// Byte serializes a byte.
var Byte = byteCodec{}

type byteCodec struct{}

func (byteCodec) Marshal(v byte, w stream.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (byteCodec) Unmarshal(r stream.Reader) (v byte, n int, err error) {
	return getUnsigned[byte](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte,
		r)
}

func (byteCodec) Size(v byte) (size int) {
	return unsignedLen(v)
}

func (byteCodec) Skip(r stream.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

// Uint8 serializes a uint8.
var Uint8 = u8Codec{}

type u8Codec struct{}

func (u8Codec) Marshal(v uint8, w stream.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (u8Codec) Unmarshal(r stream.Reader) (v uint8, n int, err error) {
	return getUnsigned[uint8](binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

func (u8Codec) Size(v uint8) int {
	return unsignedLen(v)
}

func (u8Codec) Skip(r stream.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint8MaxVarintLen, binco.Uint8MaxLastByte, r)
}

// Uint16 serializes a uint16.
var Uint16 = u16Codec{}

type u16Codec struct{}

func (u16Codec) Marshal(v uint16, w stream.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (u16Codec) Unmarshal(r stream.Reader) (v uint16, n int, err error) {
	return getUnsigned[uint16](binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte, r)
}

func (u16Codec) Size(v uint16) int {
	return unsignedLen(v)
}

func (u16Codec) Skip(r stream.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint16MaxVarintLen, binco.Uint16MaxLastByte, r)
}

// Uint32 serializes a uint32.
var Uint32 = u32Codec{}

type u32Codec struct{}

func (u32Codec) Marshal(v uint32, w stream.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (u32Codec) Unmarshal(r stream.Reader) (v uint32, n int, err error) {
	return getUnsigned[uint32](binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte, r)
}

func (u32Codec) Size(v uint32) int {
	return unsignedLen(v)
}

func (u32Codec) Skip(r stream.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint32MaxVarintLen, binco.Uint32MaxLastByte, r)
}

// Uint64 serializes a uint64.
var Uint64 = u64Codec{}

type u64Codec struct{}

func (u64Codec) Marshal(v uint64, w stream.Writer) (n int, err error) {
	return putUnsigned(v, w)
}

func (u64Codec) Unmarshal(r stream.Reader) (v uint64, n int, err error) {
	return getUnsigned[uint64](binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte, r)
}

func (u64Codec) Size(v uint64) int {
	return unsignedLen(v)
}

func (u64Codec) Skip(r stream.Reader) (n int, err error) {
	return skipUnsigned(binco.Uint64MaxVarintLen, binco.Uint64MaxLastByte, r)
}

// Uint serializes a uint. The stream width is always 64 bits, whatever the host
// word size is.
var Uint = uintWordCodec{}

type uintWordCodec struct{}

func (uintWordCodec) Marshal(v uint, w stream.Writer) (n int, err error) {
	return Uint64.Marshal(uint64(v), w)
}

func (uintWordCodec) Unmarshal(r stream.Reader) (v uint, n int, err error) {
	uv, n, err := Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	v, err = binco.UintFromWord(uv, strconv.IntSize)
	return
}

func (uintWordCodec) Size(v uint) (size int) {
	return Uint64.Size(uint64(v))
}

func (uintWordCodec) Skip(r stream.Reader) (n int, err error) {
	_, n, err = uintWordCodec{}.Unmarshal(r)
	return
}
