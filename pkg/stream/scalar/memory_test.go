package scalar

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"strconv"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
)

func TestWordStream(t *testing.T) {
	var buf bytes.Buffer
	if n, err := writeWord(-300, &buf); err != nil || n != 8 {
		t.Fatalf("writeWord = (%d, %v)", n, err)
	}
	word := append([]byte(nil), buf.Bytes()...)
	if got, n, err := readWord(stream.NewReader(bytes.NewReader(word))); err != nil || n != 8 || got != -300 {
		t.Fatalf("readWord = (%d, %d, %v)", got, n, err)
	}
	if n, err := skipWord(stream.NewReader(bytes.NewReader(word))); err != nil || n != 8 {
		t.Fatalf("skipWord = (%d, %v)", n, err)
	}

	buf.Reset()
	if n, err := writeWordUnsigned(300, &buf); err != nil || n != 8 {
		t.Fatalf("writeWordUnsigned = (%d, %v)", n, err)
	}
	uword := append([]byte(nil), buf.Bytes()...)
	if got, n, err := readWordUnsigned(stream.NewReader(bytes.NewReader(uword))); err != nil || n != 8 || got != 300 {
		t.Fatalf("readWordUnsigned = (%d, %d, %v)", got, n, err)
	}
	if n, err := skipWordUnsigned(stream.NewReader(bytes.NewReader(uword))); err != nil || n != 8 {
		t.Fatalf("skipWordUnsigned = (%d, %v)", n, err)
	}

	// The stream value 2^63 does not fit a 32-bit host; readWord converts through
	// binco.IntFromWord, which reports ErrOverflow there, and skipWord reads so that
	// it reports the same error.
	big := make([]byte, 8)
	binary.LittleEndian.PutUint64(big, uint64(1)<<63)
	if strconv.IntSize == 32 {
		if _, _, err := readWord(stream.NewReader(bytes.NewReader(big))); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("readWord of 2^63 = %v, want ErrOverflow", err)
		}
		if _, err := skipWord(stream.NewReader(bytes.NewReader(big))); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("skipWord of 2^63 = %v, want ErrOverflow", err)
		}
		maxUint := make([]byte, 8)
		binary.LittleEndian.PutUint64(maxUint, math.MaxUint64)
		if _, _, err := readWordUnsigned(stream.NewReader(bytes.NewReader(maxUint))); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("readWordUnsigned of 2^64-1 = %v, want ErrOverflow", err)
		}
		if _, err := skipWordUnsigned(stream.NewReader(bytes.NewReader(maxUint))); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("skipWordUnsigned of 2^64-1 = %v, want ErrOverflow", err)
		}
	}
}

// TestShortInputStream checks the EOF rule for every reader and skipper: a value
// that started and was cut short is io.ErrUnexpectedEOF, while reading nothing
// at all is a clean io.EOF.
func TestShortInputStream(t *testing.T) {
	readers := []struct {
		name  string
		width int
		call  func(r stream.Reader) (int, error)
	}{
		{"Read8", 1, func(r stream.Reader) (int, error) { _, n, err := readLE8[uint8](r); return n, err }},
		{"Read16", 2, func(r stream.Reader) (int, error) { _, n, err := readLE16[uint16](r); return n, err }},
		{"Read32", 4, func(r stream.Reader) (int, error) { _, n, err := readLE32[uint32](r); return n, err }},
		{"Read64", 8, func(r stream.Reader) (int, error) { _, n, err := readLE64[uint64](r); return n, err }},
		{"ReadWord", 8, func(r stream.Reader) (int, error) { _, n, err := readWord(r); return n, err }},
		{"ReadWordUnsigned", 8, func(r stream.Reader) (int, error) { _, n, err := readWordUnsigned(r); return n, err }},
	}
	for _, tc := range readers {
		t.Run(tc.name, func(t *testing.T) {
			if tc.width == 1 {
				// A one-byte value that is absent has read nothing at all.
				if _, err := tc.call(stream.NewReader(bytes.NewReader(nil))); !errors.Is(err, io.EOF) {
					t.Fatalf("%s of an empty stream = %v, want io.EOF", tc.name, err)
				}
				return
			}
			if _, err := tc.call(stream.NewReader(bytes.NewReader(make([]byte, tc.width-1)))); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("%s of a truncated value = %v, want io.ErrUnexpectedEOF", tc.name, err)
			}
		})
	}

	skippers := []struct {
		name  string
		width int
		call  func(r stream.Reader) (int, error)
	}{
		{"Skip8", 1, func(r stream.Reader) (int, error) { return SkipInteger8(r) }},
		{"Skip16", 2, func(r stream.Reader) (int, error) { return SkipInteger16(r) }},
		{"Skip32", 4, func(r stream.Reader) (int, error) { return SkipInteger32(r) }},
		{"Skip64", 8, func(r stream.Reader) (int, error) { return SkipInteger64(r) }},
		{"SkipWord", 8, func(r stream.Reader) (int, error) { return skipWord(r) }},
		{"SkipWordUnsigned", 8, func(r stream.Reader) (int, error) { return skipWordUnsigned(r) }},
	}
	for _, tc := range skippers {
		t.Run(tc.name, func(t *testing.T) {
			// Nothing read at all is a clean end of stream.
			if _, err := tc.call(stream.NewReader(bytes.NewReader(nil))); !errors.Is(err, io.EOF) {
				t.Fatalf("%s of an empty stream = %v, want io.EOF", tc.name, err)
			}
			// A partially present value is unexpected EOF. A one-byte value
			// has no partial read, so there is nothing to distinguish there.
			if tc.width == 1 {
				return
			}
			if _, err := tc.call(stream.NewReader(bytes.NewReader(make([]byte, tc.width-1)))); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("%s of a truncated value = %v, want io.ErrUnexpectedEOF", tc.name, err)
			}
		})
	}
}

// TestSuccessfulSkips checks that every skipper consumes its width.
func TestSuccessfulSkips(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(r stream.Reader) (int, error)
		want int
	}{
		{"Skip8", func(r stream.Reader) (int, error) { return SkipInteger8(r) }, 1},
		{"Skip16", func(r stream.Reader) (int, error) { return SkipInteger16(r) }, 2},
		{"Skip32", func(r stream.Reader) (int, error) { return SkipInteger32(r) }, 4},
		{"Skip64", func(r stream.Reader) (int, error) { return SkipInteger64(r) }, 8},
	} {
		if n, err := tc.call(stream.NewReader(bytes.NewReader(make([]byte, tc.want)))); err != nil || n != tc.want {
			t.Fatalf("%s = (%d, %v), want (%d, nil)", tc.name, n, err, tc.want)
		}
	}
}

// errorWriter accepts nothing and returns a sentinel error.
type errorWriter struct{ err error }

func (w errorWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w errorWriter) WriteByte(c byte) error            { return w.err }
func (w errorWriter) WriteString(s string) (int, error) { return 0, w.err }

// TestWriterErrors checks that a failing writer surfaces its own error.
func TestWriterErrors(t *testing.T) {
	want := errors.New("disk full")
	w := errorWriter{err: want}
	writers := []struct {
		name string
		call func() (int, error)
	}{
		{"writeLE8", func() (int, error) { return writeLE8(uint8(1), w) }},
		{"writeLE16", func() (int, error) { return writeLE16(uint16(1), w) }},
		{"writeLE32", func() (int, error) { return writeLE32(uint32(1), w) }},
		{"writeLE64", func() (int, error) { return writeLE64(int64(1), w) }},
		{"writeWord", func() (int, error) { return writeWord(1, w) }},
		{"writeWordUnsigned", func() (int, error) { return writeWordUnsigned(1, w) }},
	}
	for _, tc := range writers {
		if _, err := tc.call(); !errors.Is(err, want) {
			t.Fatalf("%s = %v, want %v", tc.name, err, want)
		}
	}
}
