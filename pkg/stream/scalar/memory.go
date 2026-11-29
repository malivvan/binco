package scalar

import (
	"encoding/binary"
	"strconv"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
)

// The codecs below assemble each value in a local buffer and write it with one
// call, or read it with one bounded read. The byte order is encoding/binary's
// explicit LittleEndian, so the stream form is little-endian on every host.

// writeLE64 writes a 64-bit value in little-endian order.
func writeLE64[T binco.Integer64](t T, w stream.Writer) (int, error) {
	var buf [binco.Num64Size]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(t))
	return w.Write(buf[:])
}

// writeLE32 writes a 32-bit value in little-endian order.
func writeLE32[T binco.Integer32](t T, w stream.Writer) (int, error) {
	var buf [binco.Num32Size]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(t))
	return w.Write(buf[:])
}

// writeLE16 writes a 16-bit value in little-endian order.
func writeLE16[T binco.Integer16](t T, w stream.Writer) (int, error) {
	var buf [binco.Num16Size]byte
	binary.LittleEndian.PutUint16(buf[:], uint16(t))
	return w.Write(buf[:])
}

// writeLE8 writes an 8-bit value.
func writeLE8[T binco.Integer8](t T, w stream.Writer) (int, error) {
	var buf [binco.Num8Size]byte
	buf[0] = byte(t)
	return w.Write(buf[:])
}

// readLE64 reads a 64-bit value from little-endian bytes.
func readLE64[T binco.Integer64](r stream.Reader) (t T, n int, err error) {
	var buf [binco.Num64Size]byte
	n, err = stream.ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint64(buf[:])), n, nil
}

// readLE32 reads a 32-bit value from little-endian bytes.
func readLE32[T binco.Integer32](r stream.Reader) (t T, n int, err error) {
	var buf [binco.Num32Size]byte
	n, err = stream.ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint32(buf[:])), n, nil
}

// readLE16 reads a 16-bit value from little-endian bytes.
func readLE16[T binco.Integer16](r stream.Reader) (t T, n int, err error) {
	var buf [binco.Num16Size]byte
	n, err = stream.ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint16(buf[:])), n, nil
}

// readLE8 reads an 8-bit value.
func readLE8[T binco.Integer8](r stream.Reader) (t T, n int, err error) {
	var buf [binco.Num8Size]byte
	n, err = stream.ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(buf[0]), n, nil
}

// skipFixed advances over size bytes.
//
// It reads the bytes, so an empty stream reports io.EOF and a partial value
// io.ErrUnexpectedEOF, the same distinction Unmarshal makes.
func skipFixed(r stream.Reader, size int) (int, error) {
	var buf [binco.Num64Size]byte
	return stream.ReadFull(r, buf[:size])
}

// skipLE64 advances over eight bytes.
func skipLE64(r stream.Reader) (int, error) { return skipFixed(r, binco.Num64Size) }

// skipLE32 advances over four bytes.
func skipLE32(r stream.Reader) (int, error) { return skipFixed(r, binco.Num32Size) }

// skipLE16 advances over two bytes.
func skipLE16(r stream.Reader) (int, error) { return skipFixed(r, binco.Num16Size) }

// skipLE8 advances over one byte.
func skipLE8(r stream.Reader) (int, error) { return skipFixed(r, binco.Num8Size) }

// widthOf64 is the encoded width of a 64-bit value.
func widthOf64[T binco.Num64](t T) int {
	return binco.Num64Size
}

// widthOf32 is the encoded width of a 32-bit value.
func widthOf32[T binco.Num32](t T) int {
	return binco.Num32Size
}

// writeWord writes an int in the stream word width.
func writeWord(v int, w stream.Writer) (int, error) { return writeLE64(int64(v), w) }

// readWord reads an int of the stream word width, reporting ErrOverflow when the
// host int is narrower than the value.
func readWord(r stream.Reader) (int, int, error) {
	raw, n, err := readLE64[int64](r)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.IntFromWord(raw, strconv.IntSize)
	return v, n, err
}

// wordSize reports the encoded width of an int.
func wordSize(v int) int { return binco.IntWordBytes }

// skipWord advances over an int of the stream word width.
//
// It reads the value, so a host that cannot hold it reports the same ErrOverflow
// that Unmarshal does.
func skipWord(r stream.Reader) (int, error) {
	_, n, err := readWord(r)
	return n, err
}

// writeWordUnsigned writes a uint in the stream word width.
func writeWordUnsigned(v uint, w stream.Writer) (int, error) { return writeLE64(uint64(v), w) }

// readWordUnsigned reads a uint of the stream word width, reporting ErrOverflow
// when the host uint is narrower than the value.
func readWordUnsigned(r stream.Reader) (uint, int, error) {
	raw, n, err := readLE64[uint64](r)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.UintFromWord(raw, strconv.IntSize)
	return v, n, err
}

// wordUnsignedSize reports the encoded width of a uint.
func wordUnsignedSize(v uint) int { return binco.IntWordBytes }

// skipWordUnsigned advances over a uint of the stream word width.
func skipWordUnsigned(r stream.Reader) (int, error) {
	_, n, err := readWordUnsigned(r)
	return n, err
}

// SkipInteger8 advances over one byte.
func SkipInteger8(r stream.Reader) (int, error) { return skipLE8(r) }

// SkipInteger16 advances over two little-endian bytes.
func SkipInteger16(r stream.Reader) (int, error) { return skipLE16(r) }

// SkipInteger32 advances over four little-endian bytes.
func SkipInteger32(r stream.Reader) (int, error) { return skipLE32(r) }

// SkipInteger64 advances over eight little-endian bytes.
func SkipInteger64(r stream.Reader) (int, error) { return skipLE64(r) }
