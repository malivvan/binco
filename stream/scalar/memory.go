package scalar

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal"
	"github.com/malivvan/binco/stream"
)

// The fixed-width codecs delegate the byte-level work to internal/lew, which
// package stream/direct shares. Each value is assembled in a local buffer and
// written with one call, or read with one io.ReadFull.

// writeLE64 writes a 64-bit value in little-endian order.
func writeLE64[T binco.Integer64](t T, w stream.Writer) (int, error) {
	return internal.Write64(w, t)
}

// writeLE32 writes a 32-bit value in little-endian order.
func writeLE32[T binco.Integer32](t T, w stream.Writer) (int, error) {
	return internal.Write32(w, t)
}

// writeLE16 writes a 16-bit value in little-endian order.
func writeLE16[T binco.Integer16](t T, w stream.Writer) (int, error) {
	return internal.Write16(w, t)
}

// writeLE8 writes an 8-bit values.
func writeLE8[T binco.Integer8](t T, w stream.Writer) (int, error) {
	return internal.Write8(w, t)
}

// readLE64 reads a 64-bit value from little-endian bytes.
func readLE64[T binco.Integer64](r stream.Reader) (T, int, error) {
	return internal.Read64[T](r)
}

// readLE32 reads a 32-bit value from little-endian bytes.
func readLE32[T binco.Integer32](r stream.Reader) (T, int, error) {
	return internal.Read32[T](r)
}

// readLE16 reads a 16-bit value from little-endian bytes.
func readLE16[T binco.Integer16](r stream.Reader) (T, int, error) {
	return internal.Read16[T](r)
}

// readLE8 reads an 8-bit values.
func readLE8[T binco.Integer8](r stream.Reader) (T, int, error) {
	return internal.Read8[T](r)
}

// skipLE64 advances over eight bytes.
func skipLE64(r stream.Reader) (int, error) { return internal.SkipStream64(r) }

// skipLE32 advances over four bytes.
func skipLE32(r stream.Reader) (int, error) { return internal.SkipStream32(r) }

// skipLE16 advances over two bytes.
func skipLE16(r stream.Reader) (int, error) { return internal.SkipStream16(r) }

// skipLE8 advances over one byte.
func skipLE8(r stream.Reader) (int, error) { return internal.SkipStream8(r) }

// widthOf64 is the encoded width of a 64-bit values.
func widthOf64[T binco.Num64](t T) int {
	return binco.Num64RawSize
}

// widthOf32 is the encoded width of a 32-bit values.
func widthOf32[T binco.Num32](t T) int {
	return binco.Num32RawSize
}

// writeWord writes an int in the wire word width.
func writeWord(v int, w stream.Writer) (int, error) { return internal.WriteWord(w, v) }

// readWord reads an int of the wire word width, reporting ErrOverflow when the
// host int is narrower than the values.
func readWord(r stream.Reader) (int, int, error) { return internal.ReadWord(r) }

// wordSize reports the encoded width of an int.
func wordSize(v int) int { return binco.IntWordBytes }

// skipWord advances over an int of the wire word width.
func skipWord(r stream.Reader) (int, error) { return internal.SkipStreamWord(r) }

// writeWordUnsigned writes a uint in the wire word width.
func writeWordUnsigned(v uint, w stream.Writer) (int, error) {
	return internal.WriteWordUnsigned(w, v)
}

// readWordUnsigned reads a uint of the wire word width, reporting ErrOverflow
// when the host uint is narrower than the values.
func readWordUnsigned(r stream.Reader) (uint, int, error) {
	return internal.ReadWordUnsigned(r)
}

// wordUnsignedSize reports the encoded width of a uint.
func wordUnsignedSize(v uint) int { return binco.IntWordBytes }

// skipWordUnsigned advances over a uint of the wire word width.
func skipWordUnsigned(r stream.Reader) (int, error) { return internal.SkipStreamWordUnsigned(r) }

// SkipInteger8 advances over one byte.
func SkipInteger8(r stream.Reader) (int, error) { return internal.SkipStream8(r) }

// SkipInteger16 advances over two little-endian bytes.
func SkipInteger16(r stream.Reader) (int, error) { return internal.SkipStream16(r) }

// SkipInteger32 advances over four little-endian bytes.
func SkipInteger32(r stream.Reader) (int, error) { return internal.SkipStream32(r) }

// SkipInteger64 advances over eight little-endian bytes.
func SkipInteger64(r stream.Reader) (int, error) { return internal.SkipStream64(r) }
