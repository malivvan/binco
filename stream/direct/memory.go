package direct

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal"
	"github.com/malivvan/binco/stream"
)

// The fixed-width codecs delegate the byte-level work to internal/lew, which
// package stream/scalar shares. Each value is assembled in a local buffer and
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

// loadLE64 reads a 64-bit value from little-endian bytes.
func loadLE64[T binco.Integer64](r stream.Reader) (T, int, error) {
	return internal.Read64[T](r)
}

// loadLE32 reads a 32-bit value from little-endian bytes.
func loadLE32[T binco.Integer32](r stream.Reader) (T, int, error) {
	return internal.Read32[T](r)
}

// loadLE16 reads a 16-bit value from little-endian bytes.
func loadLE16[T binco.Integer16](r stream.Reader) (T, int, error) {
	return internal.Read16[T](r)
}

// loadLE8 reads an 8-bit values.
func loadLE8[T binco.Integer8](r stream.Reader) (T, int, error) {
	return internal.Read8[T](r)
}

// writeWord writes an int in the wire word width.
func writeWord(v int, w stream.Writer) (int, error) { return internal.WriteWord(w, v) }

// loadWord reads an int of the wire word width, reporting ErrOverflow when the
// host int is narrower than the values.
func loadWord(r stream.Reader) (int, int, error) { return internal.ReadWord(r) }

// wordSize reports the encoded width of an int.
func wordSize(v int) int { return binco.IntWordBytes }

// skipWord advances over an int of the wire word width.
func skipWord(r stream.Reader) (int, error) { return internal.SkipStreamWord(r) }

// writeWordUnsigned writes a uint in the wire word width.
func writeWordUnsigned(v uint, w stream.Writer) (int, error) {
	return internal.WriteWordUnsigned(w, v)
}

// loadWordUnsigned reads a uint of the wire word width, reporting ErrOverflow
// when the host uint is narrower than the values.
func loadWordUnsigned(r stream.Reader) (uint, int, error) {
	return internal.ReadWordUnsigned(r)
}

// wordUnsignedSize reports the encoded width of a uint.
func wordUnsignedSize(v uint) int { return binco.IntWordBytes }

// skipWordUnsigned advances over a uint of the wire word width.
func skipWordUnsigned(r stream.Reader) (int, error) { return internal.SkipStreamWordUnsigned(r) }
