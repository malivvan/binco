package scalar

import (
	"encoding/binary"
	"strconv"

	"github.com/malivvan/binco"
)

// The codecs below write and read the little-endian bytes themselves, through
// encoding/binary's explicit LittleEndian: the wire form is little-endian on
// every host, so no codec reinterprets host memory.

// putLE64 writes t as eight little-endian bytes.
func putLE64[T binco.Integer64](t T, bs []byte) int {
	binco.CheckWrite(bs, 0, binco.Num64RawSize)
	binary.LittleEndian.PutUint64(bs, uint64(t))
	return binco.Num64RawSize
}

// putLE32 writes t as four little-endian bytes.
func putLE32[T binco.Integer32](t T, bs []byte) int {
	binco.CheckWrite(bs, 0, binco.Num32RawSize)
	binary.LittleEndian.PutUint32(bs, uint32(t))
	return binco.Num32RawSize
}

// putLE16 writes t as two little-endian bytes.
func putLE16[T binco.Integer16](t T, bs []byte) int {
	binco.CheckWrite(bs, 0, binco.Num16RawSize)
	binary.LittleEndian.PutUint16(bs, uint16(t))
	return binco.Num16RawSize
}

// putLE8 writes t as a single byte.
func putLE8[T binco.Integer8](t T, bs []byte) int {
	binco.CheckWrite(bs, 0, binco.Num8RawSize)
	bs[0] = byte(t)
	return binco.Num8RawSize
}

// readLE64 reads eight little-endian bytes.
func readLE64[T binco.Integer64](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num64RawSize {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint64(bs)), binco.Num64RawSize, nil
}

// readLE32 reads four little-endian bytes.
func readLE32[T binco.Integer32](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num32RawSize {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint32(bs)), binco.Num32RawSize, nil
}

// readLE16 reads two little-endian bytes.
func readLE16[T binco.Integer16](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num16RawSize {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint16(bs)), binco.Num16RawSize, nil
}

// readLE8 reads a single byte.
func readLE8[T binco.Integer8](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num8RawSize {
		return t, 0, binco.ErrTruncated
	}
	return T(bs[0]), binco.Num8RawSize, nil
}

// SkipInteger64 advances over an eight-byte integer.
func SkipInteger64(bs []byte) (int, error) { return skipBytes(bs, binco.Num64RawSize) }

// SkipInteger32 advances over a four-byte integer.
func SkipInteger32(bs []byte) (int, error) { return skipBytes(bs, binco.Num32RawSize) }

// SkipInteger16 advances over a two-byte integer.
func SkipInteger16(bs []byte) (int, error) { return skipBytes(bs, binco.Num16RawSize) }

// SkipInteger8 advances over a one-byte integer.
func SkipInteger8(bs []byte) (int, error) { return skipBytes(bs, binco.Num8RawSize) }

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
// The width is a constant that is resolved at compile time. It used to be a
// package variable chosen in init, which forced every Int and Uint call through
// an indirect call the compiler could not inline or bounds-check-eliminate.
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
	v, err := binco.WordInt(raw, strconv.IntSize)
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
	v, err := binco.WordUint(raw, strconv.IntSize)
	return v, n, err
}

// skipWordUnsigned advances over a uint of the wire word width.
func skipWordUnsigned(bs []byte) (int, error) {
	_, n, err := readWordUnsigned(bs)
	return n, err
}
