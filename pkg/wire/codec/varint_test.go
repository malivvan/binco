package codec_test

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
	"github.com/malivvan/binco/pkg/wire"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
	"io"
	"math"
	"reflect"
	"testing"
)

func encodeVarint[T any](t *testing.T, s wire.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	n, err := s.Marshal(v, wire.NewWriter(&buf))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if n != buf.Len() {
		t.Fatalf("Marshal reported %d bytes, wrote %d", n, buf.Len())
	}
	if n != s.Size(v) {
		t.Fatalf("Marshal wrote %d bytes, Size returned %d", n, s.Size(v))
	}
	return buf.Bytes()
}

func roundTripVarint[T any](t *testing.T, name string, s wire.Serializer[T], values []T) {
	t.Helper()
	for _, v := range values {
		bs := encodeVarint(t, s, v)

		got, n, err := s.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
		if err != nil {
			t.Fatalf("%v: Unmarshal(%v): %v", name, bs, err)
		}
		if n != len(bs) {
			t.Fatalf("%v: Unmarshal read %d bytes, want %d", name, n, len(bs))
		}
		if !reflect.DeepEqual(got, v) {
			t.Fatalf("%v: round trip returned %v, want %v", name, got, v)
		}

		r := bytes.NewReader(append(append([]byte{}, bs...), 0xAA))
		if n, err = s.Skip(wire.NewReader(r)); err != nil || n != len(bs) {
			t.Fatalf("%v: Skip returned (%d, %v), want (%d, nil)", name, n, err, len(bs))
		}
		if r.Len() != 1 {
			t.Fatalf("%v: Skip left %d bytes, want 1", name, r.Len())
		}
	}
}

func TestUnsigned(t *testing.T) {
	roundTripVarint(t, "uint8", wpkgcodec.Varint.Uint8, []uint8{0, 1, 127, 128, 200, 255})
	roundTripVarint(t, "uint16", wpkgcodec.Varint.Uint16,
		[]uint16{0, 1, 127, 128, 300, 16383, 16384, math.MaxUint16})
	roundTripVarint(t, "uint32", wpkgcodec.Varint.Uint32,
		[]uint32{0, 1, 128, 1 << 28, 1<<28 - 1, math.MaxUint32})
	roundTripVarint(t, "uint64", wpkgcodec.Varint.Uint64,
		[]uint64{0, 1, 128, 1 << 56, 1<<56 - 1, math.MaxUint64})
	roundTripVarint(t, "uint", wpkgcodec.Varint.Uint, []uint{0, 1, 1 << 28, math.MaxUint})
	roundTripVarint(t, "byte", wpkgcodec.Varint.Byte, []byte{0, 1, 127, 128, 255})
}

func TestSigned(t *testing.T) {
	roundTripVarint(t, "int8", wpkgcodec.Varint.Int8,
		[]int8{math.MinInt8, -64, -1, 0, 1, 63, math.MaxInt8})
	roundTripVarint(t, "int16", wpkgcodec.Varint.Int16,
		[]int16{math.MinInt16, -1, 0, 1, math.MaxInt16})
	roundTripVarint(t, "int32", wpkgcodec.Varint.Int32,
		[]int32{math.MinInt32, -1, 0, 1, math.MaxInt32})
	roundTripVarint(t, "int64", wpkgcodec.Varint.Int64,
		[]int64{math.MinInt64, -1, 0, 1, math.MaxInt64})
	roundTripVarint(t, "int", wpkgcodec.Varint.Int, []int{math.MinInt, -1, 0, 1, math.MaxInt})
}

func TestPositiveSigned(t *testing.T) {
	roundTripVarint(t, "positive int8", wpkgcodec.Varint.PositiveInt8, []int8{0, 1, 127})
	roundTripVarint(t, "positive int16", wpkgcodec.Varint.PositiveInt16,
		[]int16{0, 1, 300, math.MaxInt16})
	roundTripVarint(t, "positive int32", wpkgcodec.Varint.PositiveInt32,
		[]int32{0, 1, 300, math.MaxInt32})
	roundTripVarint(t, "positive int64", wpkgcodec.Varint.PositiveInt64,
		[]int64{0, 1, 300, math.MaxInt64})
	roundTripVarint(t, "positive int", wpkgcodec.Varint.PositiveInt, []int{0, 1, 300, math.MaxInt})
}

func TestFloat(t *testing.T) {
	roundTripVarint(t, "float64", wpkgcodec.Varint.Float64, []float64{0, 1.5, -1.5, 1e-9,
		math.MaxFloat64, math.SmallestNonzeroFloat64, math.Inf(1), math.Inf(-1)})
	roundTripVarint(t, "float32", wpkgcodec.Varint.Float32, []float32{0, 1.5, -1.5, 1e-9,
		math.MaxFloat32, math.SmallestNonzeroFloat32,
		float32(math.Inf(1)), float32(math.Inf(-1))})
}

func TestEncodings(t *testing.T) {
	tests := []struct {
		name   string
		wire   []byte
		buffer []byte
	}{
		{"uint64 0", encodeVarint(t, wpkgcodec.Varint.Uint64, 0), binco.Encode(pkgbyte.Varint.Uint64, 0)},
		{"uint64 128", encodeVarint(t, wpkgcodec.Varint.Uint64, 128), binco.Encode(pkgbyte.Varint.Uint64, 128)},
		{"uint64 max", encodeVarint(t, wpkgcodec.Varint.Uint64, math.MaxUint64),
			binco.Encode(pkgbyte.Varint.Uint64, math.MaxUint64)},
		{"uint8 255", encodeVarint(t, wpkgcodec.Varint.Uint8, 255), binco.Encode(pkgbyte.Varint.Uint8, 255)},
		{"uint16 16384", encodeVarint(t, wpkgcodec.Varint.Uint16, 16384),
			binco.Encode(pkgbyte.Varint.Uint16, 16384)},
		{"int64 -1", encodeVarint(t, wpkgcodec.Varint.Int64, -1), binco.Encode(pkgbyte.Varint.Int64, -1)},
		{"int64 300", encodeVarint(t, wpkgcodec.Varint.Int64, 300), binco.Encode(pkgbyte.Varint.Int64, 300)},
		{"int64 -300", encodeVarint(t, wpkgcodec.Varint.Int64, -300), binco.Encode(pkgbyte.Varint.Int64, -300)},
		{"positive int 300", encodeVarint(t, wpkgcodec.Varint.PositiveInt, 300),
			binco.Encode(pkgbyte.Varint.PositiveInt, 300)},
		{"float64 1.5", encodeVarint(t, wpkgcodec.Varint.Float64, 1.5),
			binco.Encode(pkgbyte.Varint.Float64, 1.5)},
		{"byte 7", encodeVarint(t, wpkgcodec.Varint.Byte, 7), binco.Encode(pkgbyte.Varint.Byte, 7)},
	}
	for _, tc := range tests {
		if !bytes.Equal(tc.wire, tc.buffer) {
			t.Fatalf("%v: wire %v != buffer %v", tc.name, tc.wire, tc.buffer)
		}
	}

	for _, tc := range []struct {
		name string
		got  []byte
		want []byte
	}{
		{"uint64 127", encodeVarint(t, wpkgcodec.Varint.Uint64, 127), []byte{127}},
		{"uint64 128", encodeVarint(t, wpkgcodec.Varint.Uint64, 128), []byte{128, 1}},
		{"uint64 300", encodeVarint(t, wpkgcodec.Varint.Uint64, 300), []byte{172, 2}},
		{"int64 0", encodeVarint(t, wpkgcodec.Varint.Int64, 0), []byte{0}},
		{"int64 -1", encodeVarint(t, wpkgcodec.Varint.Int64, -1), []byte{1}},
		{"int64 1", encodeVarint(t, wpkgcodec.Varint.Int64, 1), []byte{2}},
		{"int64 63", encodeVarint(t, wpkgcodec.Varint.Int64, 63), []byte{126}},
		{"int64 -64", encodeVarint(t, wpkgcodec.Varint.Int64, -64), []byte{127}},
		{"int64 64", encodeVarint(t, wpkgcodec.Varint.Int64, 64), []byte{128, 1}},
		{"int64 300", encodeVarint(t, wpkgcodec.Varint.Int64, 300), []byte{216, 4}},
	} {
		if !bytes.Equal(tc.got, tc.want) {
			t.Fatalf("%v: got %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

func TestUnmarshalErrors(t *testing.T) {
	reader := func(bs ...byte) wire.Reader {
		return wire.NewReader(bytes.NewReader(bs))
	}
	tests := []struct {
		name string
		err  error
		fn   func() error
	}{
		{"uint8 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.Uint8.Unmarshal(reader(0x80, 0x02))
			return err
		}},
		{"uint16 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.Uint16.Unmarshal(reader(0xFF, 0xFF, 0x04))
			return err
		}},
		{"uint32 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.Uint32.Unmarshal(reader(0xFF, 0xFF, 0xFF, 0xFF, 0x10))
			return err
		}},
		{"uint64 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.Uint64.Unmarshal(reader(
				0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x02))
			return err
		}},
		{"empty", io.EOF, func() error {
			_, _, err := wpkgcodec.Varint.Uint64.Unmarshal(reader())
			return err
		}},
		{"truncated", io.ErrUnexpectedEOF, func() error {
			_, _, err := wpkgcodec.Varint.Uint64.Unmarshal(reader(0x80))
			return err
		}},
		{"skip uint8 overflow", binco.ErrOverflow, func() error {
			_, err := wpkgcodec.Varint.Uint8.Skip(reader(0x80, 0x02))
			return err
		}},
		{"skip empty", io.EOF, func() error {
			_, err := wpkgcodec.Varint.Uint64.Skip(reader())
			return err
		}},
		{"skip truncated", io.ErrUnexpectedEOF, func() error {
			_, err := wpkgcodec.Varint.Uint64.Skip(reader(0x80))
			return err
		}},
		{"int8 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.Int8.Unmarshal(reader(0x80, 0x02))
			return err
		}},
		{"float64 empty", io.EOF, func() error {
			_, _, err := wpkgcodec.Varint.Float64.Unmarshal(reader())
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); !errors.Is(err, tc.err) {
				t.Fatalf("got %v, want %v", err, tc.err)
			}
		})
	}
}

type varintFlakyWriter struct {
	remaining int
	err       error
}

func (w *varintFlakyWriter) WriteByte(c byte) error {
	if w.remaining <= 0 {
		return w.err
	}
	w.remaining--
	return nil
}

func (w *varintFlakyWriter) Write(p []byte) (int, error) {
	if w.remaining <= 0 {
		return 0, w.err
	}
	if len(p) <= w.remaining {
		w.remaining -= len(p)
		return len(p), nil
	}
	n := w.remaining
	w.remaining = 0
	return n, w.err
}

func (w *varintFlakyWriter) WriteString(s string) (int, error) {
	if w.remaining <= 0 {
		return 0, w.err
	}
	w.remaining--
	return len(s), nil
}

type varintFailingWriter struct{ err error }

func (w varintFailingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w varintFailingWriter) WriteByte(c byte) error            { return w.err }
func (w varintFailingWriter) WriteString(s string) (int, error) { return 0, w.err }

func TestVarintWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	for _, tc := range []struct {
		name string
		fn   func(w wire.Writer) (int, error)
	}{
		{"uint64", func(w wire.Writer) (int, error) { return wpkgcodec.Varint.Uint64.Marshal(300, w) }},
		{"uint8", func(w wire.Writer) (int, error) { return wpkgcodec.Varint.Uint8.Marshal(200, w) }},
		{"int64", func(w wire.Writer) (int, error) { return wpkgcodec.Varint.Int64.Marshal(-300, w) }},
		{"float32", func(w wire.Writer) (int, error) { return wpkgcodec.Varint.Float32.Marshal(1.5, w) }},
	} {
		if _, err := tc.fn(varintFailingWriter{err: want}); !errors.Is(err, want) {
			t.Fatalf("%v: got %v, want %v", tc.name, err, want)
		}
	}
}

func TestVarintWriterErrorInTheMiddle(t *testing.T) {
	want := errors.New("write failed")

	if _, err := wpkgcodec.Varint.Uint64.Marshal(300, &varintFlakyWriter{remaining: 1, err: want}); !errors.Is(err, want) {
		t.Fatalf("Uint64: got %v, want %v", err, want)
	}

	if _, err := wpkgcodec.Varint.Int64.Marshal(-300, &varintFlakyWriter{remaining: 1, err: want}); !errors.Is(err, want) {
		t.Fatalf("Int64: got %v, want %v", err, want)
	}

	if _, err := wpkgcodec.Varint.Uint8.Marshal(7, &varintFlakyWriter{remaining: 0, err: want}); !errors.Is(err, want) {
		t.Fatalf("Uint8: got %v, want %v", err, want)
	}
}

func TestUnmarshalErrorPropagation(t *testing.T) {
	reader := func(bs ...byte) wire.Reader {
		return wire.NewReader(bytes.NewReader(bs))
	}
	tests := []struct {
		name string
		err  error
		fn   func() error
	}{
		{"int16 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.Int16.Unmarshal(reader(0xFF, 0xFF, 0x04))
			return err
		}},
		{"int32 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.Int32.Unmarshal(reader(0xFF, 0xFF, 0xFF, 0xFF, 0x10))
			return err
		}},
		{"int64 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.Int64.Unmarshal(reader(
				0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x02))
			return err
		}},
		{"int empty", io.EOF, func() error {
			_, _, err := wpkgcodec.Varint.Int.Unmarshal(reader())
			return err
		}},
		{"float32 empty", io.EOF, func() error {
			_, _, err := wpkgcodec.Varint.Float32.Unmarshal(reader())
			return err
		}},
		{"positive int8 overflow", binco.ErrOverflow, func() error {
			_, _, err := wpkgcodec.Varint.PositiveInt8.Unmarshal(reader(0x80, 0x02))
			return err
		}},
		{"skip positive int8 overflow", binco.ErrOverflow, func() error {
			_, err := wpkgcodec.Varint.PositiveInt8.Skip(reader(0x80, 0x02))
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); !errors.Is(err, tc.err) {
				t.Fatalf("got %v, want %v", err, tc.err)
			}
		})
	}
}

func TestZigZag(t *testing.T) {
	for _, v := range []int64{0, 1, -1, 2, -2, math.MaxInt64, math.MinInt64} {
		if got := int64(wpkgcodec.DecodeZigZag(uint64(wpkgcodec.EncodeZigZag(v)))); got != v {
			t.Fatalf("ZigZag round trip of %d returned %d", v, got)
		}
	}
}

// TestPositiveIntRejectsNegativeValues checks that the positive codecs refuse to
// write a negative number instead of encoding it as a huge unsigned value.
func TestPositiveIntRejectsNegativeValues(t *testing.T) {
	calls := []struct {
		name string
		call func() (int, error)
	}{
		{"PositiveInt8", func() (int, error) { return wpkgcodec.Varint.PositiveInt8.Marshal(-1, &bytes.Buffer{}) }},
		{"PositiveInt16", func() (int, error) { return wpkgcodec.Varint.PositiveInt16.Marshal(-1, &bytes.Buffer{}) }},
		{"PositiveInt32", func() (int, error) { return wpkgcodec.Varint.PositiveInt32.Marshal(-1, &bytes.Buffer{}) }},
		{"PositiveInt64", func() (int, error) { return wpkgcodec.Varint.PositiveInt64.Marshal(-1, &bytes.Buffer{}) }},
		{"PositiveInt", func() (int, error) { return wpkgcodec.Varint.PositiveInt.Marshal(-1, &bytes.Buffer{}) }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.call(); !errors.Is(err, binco.ErrOverflow) {
				t.Fatalf("Marshal(-1) = %v, want ErrOverflow", err)
			}
		})
	}
}

// TestPositiveIntUnmarshalRejectsAnEmptyWire checks the error return of every
// positive codec.
func TestPositiveIntUnmarshalRejectsAnEmptyWire(t *testing.T) {
	codecs := []struct {
		name string
		call func() error
	}{
		{"PositiveInt8", func() error { _, _, err := wpkgcodec.Varint.PositiveInt8.Unmarshal(bytes.NewReader(nil)); return err }},
		{"PositiveInt16", func() error { _, _, err := wpkgcodec.Varint.PositiveInt16.Unmarshal(bytes.NewReader(nil)); return err }},
		{"PositiveInt32", func() error { _, _, err := wpkgcodec.Varint.PositiveInt32.Unmarshal(bytes.NewReader(nil)); return err }},
		{"PositiveInt64", func() error { _, _, err := wpkgcodec.Varint.PositiveInt64.Unmarshal(bytes.NewReader(nil)); return err }},
		{"PositiveInt", func() error { _, _, err := wpkgcodec.Varint.PositiveInt.Unmarshal(bytes.NewReader(nil)); return err }},
		{"Uint", func() error { _, _, err := wpkgcodec.Varint.Uint.Unmarshal(bytes.NewReader(nil)); return err }},
		{"Int", func() error { _, _, err := wpkgcodec.Varint.Int.Unmarshal(bytes.NewReader(nil)); return err }},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, io.EOF) {
				t.Fatalf("Unmarshal of an empty wire = %v, want io.EOF", err)
			}
		})
	}
}

// TestPositiveIntRejectsOutOfRangeInput checks the range check each positive
// codec applies before narrowing the decoded value.
func TestPositiveIntRejectsOutOfRangeInput(t *testing.T) {
	codecs := []struct {
		name    string
		payload []byte
		call    func([]byte) error
	}{
		{"PositiveInt8", []byte{0xc8, 0x01}, func(bs []byte) error { // 200
			_, _, err := wpkgcodec.Varint.PositiveInt8.Unmarshal(bytes.NewReader(bs))
			return err
		}},
		{"PositiveInt16", []byte{0x80, 0x80, 0x02}, func(bs []byte) error { // 32768
			_, _, err := wpkgcodec.Varint.PositiveInt16.Unmarshal(bytes.NewReader(bs))
			return err
		}},
		{"PositiveInt32", []byte{0x80, 0x80, 0x80, 0x80, 0x08}, func(bs []byte) error { // 1<<31
			_, _, err := wpkgcodec.Varint.PositiveInt32.Unmarshal(bytes.NewReader(bs))
			return err
		}},
		{"PositiveInt64", []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}, func(bs []byte) error { // 1<<63
			_, _, err := wpkgcodec.Varint.PositiveInt64.Unmarshal(bytes.NewReader(bs))
			return err
		}},
		{"PositiveInt", []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}, func(bs []byte) error {
			_, _, err := wpkgcodec.Varint.PositiveInt.Unmarshal(bytes.NewReader(bs))
			return err
		}},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(tc.payload); !errors.Is(err, binco.ErrOverflow) {
				t.Fatalf("Unmarshal(%v) = %v, want ErrOverflow", tc.payload, err)
			}
		})
	}
}

// TestNonCanonicalVarintsAreRejected checks the shortest-form rule on the read
// and the skip path.
func TestNonCanonicalVarintsAreRejected(t *testing.T) {
	// 0x80 0x00 is zero written in two bytes.
	payload := []byte{0x80, 0x00}
	if _, _, err := wpkgcodec.Varint.PositiveInt.Unmarshal(bytes.NewReader(payload)); !errors.Is(err, binco.ErrNonCanonical) {
		t.Fatalf("Unmarshal = %v, want ErrNonCanonical", err)
	}
	// Uint64.Skip uses the dedicated skip loop; the positive codecs delegate to
	// Unmarshal, so both paths are covered.
	if _, err := wpkgcodec.Varint.Uint64.Skip(bytes.NewReader(payload)); !errors.Is(err, binco.ErrNonCanonical) {
		t.Fatalf("Skip = %v, want ErrNonCanonical", err)
	}
}

// TestPositiveIntSizePanicsOnNegative checks that Size reports a negative value
// the same way the buffer codec does: Size has no error return, so it panics
// with ErrOverflow instead of returning the size of the huge unsigned value.
func TestPositiveIntSizePanicsOnNegative(t *testing.T) {
	calls := []struct {
		name string
		call func()
	}{
		{"PositiveInt8", func() { wpkgcodec.Varint.PositiveInt8.Size(-1) }},
		{"PositiveInt16", func() { wpkgcodec.Varint.PositiveInt16.Size(-1) }},
		{"PositiveInt32", func() { wpkgcodec.Varint.PositiveInt32.Size(-1) }},
		{"PositiveInt64", func() { wpkgcodec.Varint.PositiveInt64.Size(-1) }},
		{"PositiveInt", func() { wpkgcodec.Varint.PositiveInt.Size(-1) }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, binco.ErrOverflow) {
					t.Fatalf("panic value %v, want ErrOverflow", err)
				}
			}()
			tc.call()
		})
	}
}
