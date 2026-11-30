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
	"time"
)

func TestComplexWire(t *testing.T) {
	v := complex64(complex(1, 2))
	var buf bytes.Buffer
	if _, err := wire.Encode(wpkgcodec.Scalar.Complex64, &buf, v); err != nil {
		t.Fatal(err)
	}
	got, _, err := wire.Decode(wpkgcodec.Scalar.Complex64, bytes.NewReader(buf.Bytes()))
	if err != nil || got != v {
		t.Fatalf("round trip = (%v, %v)", got, err)
	}
}

func TestComplex128Wire(t *testing.T) {
	v := complex128(complex(3, -4))
	var buf bytes.Buffer
	if _, err := wire.Encode(wpkgcodec.Scalar.Complex128, &buf, v); err != nil {
		t.Fatal(err)
	}
	got, n, err := wire.Decode(wpkgcodec.Scalar.Complex128, bytes.NewReader(buf.Bytes()))
	if err != nil || got != v || n != 16 {
		t.Fatalf("complex128 = (%v, %d, %v)", got, n, err)
	}
	if n, err := wpkgcodec.Scalar.Complex128.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()))); err != nil || n != 16 {
		t.Fatalf("complex128 Skip = (%d, %v)", n, err)
	}
	if _, err := wpkgcodec.Scalar.Complex128.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()[:15]))); err == nil {
		t.Fatal("truncated complex128 Skip accepted")
	}
}

func TestComplex64SkipWire(t *testing.T) {
	var buf bytes.Buffer
	if _, err := wire.Encode(wpkgcodec.Scalar.Complex64, &buf, complex64(complex(1, 2))); err != nil {
		t.Fatal(err)
	}
	if n, err := wpkgcodec.Scalar.Complex64.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()))); err != nil || n != 8 {
		t.Fatalf("complex64 Skip = (%d, %v)", n, err)
	}
	if _, err := wpkgcodec.Scalar.Complex64.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()[:7]))); err == nil {
		t.Fatal("truncated complex64 Skip accepted")
	}
}

func TestComplexUnmarshalTruncated(t *testing.T) {
	if _, _, err := wpkgcodec.Scalar.Complex64.Unmarshal(wire.NewReader(bytes.NewReader(nil))); err == nil {
		t.Fatal("empty complex64 wire accepted")
	}
	if _, _, err := wpkgcodec.Scalar.Complex64.Unmarshal(wire.NewReader(bytes.NewReader(make([]byte, 7)))); err == nil {
		t.Fatal("truncated complex64 wire accepted")
	}
	if _, _, err := wpkgcodec.Scalar.Complex128.Unmarshal(wire.NewReader(bytes.NewReader(nil))); err == nil {
		t.Fatal("empty complex128 wire accepted")
	}
	if _, _, err := wpkgcodec.Scalar.Complex128.Unmarshal(wire.NewReader(bytes.NewReader(make([]byte, 15)))); err == nil {
		t.Fatal("truncated complex128 wire accepted")
	}
}

// TestFixedWidth checks the width every wire scalar and timestamp codec
// reports for the bulk slice path.
func TestFixedWidth(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.FixedWidth
		want int
	}{
		{"Byte", wpkgcodec.Scalar.Byte, 1},
		{"Uint8", wpkgcodec.Scalar.Uint8, 1},
		{"Uint16", wpkgcodec.Scalar.Uint16, 2},
		{"Uint32", wpkgcodec.Scalar.Uint32, 4},
		{"Uint64", wpkgcodec.Scalar.Uint64, 8},
		{"Uint", wpkgcodec.Scalar.Uint, 8},
		{"Int8", wpkgcodec.Scalar.Int8, 1},
		{"Int16", wpkgcodec.Scalar.Int16, 2},
		{"Int32", wpkgcodec.Scalar.Int32, 4},
		{"Int64", wpkgcodec.Scalar.Int64, 8},
		{"Int", wpkgcodec.Scalar.Int, 8},
		{"Float32", wpkgcodec.Scalar.Float32, 4},
		{"Float64", wpkgcodec.Scalar.Float64, 8},
		{"TimeUnix", wpkgcodec.Scalar.TimeUnix, 8},
		{"TimeUnixMilli", wpkgcodec.Scalar.TimeUnixMilli, 8},
		{"TimeUnixMicro", wpkgcodec.Scalar.TimeUnixMicro, 8},
		{"TimeUnixNano", wpkgcodec.Scalar.TimeUnixNano, 8},
		{"TimeUnixUTC", wpkgcodec.Scalar.TimeUnixUTC, 8},
		{"TimeUnixMilliUTC", wpkgcodec.Scalar.TimeUnixMilliUTC, 8},
		{"TimeUnixMicroUTC", wpkgcodec.Scalar.TimeUnixMicroUTC, 8},
		{"TimeUnixNanoUTC", wpkgcodec.Scalar.TimeUnixNanoUTC, 8},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.s.FixedWidth(); got != tc.want {
				t.Fatalf("FixedWidth() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestTimeUnmarshalRejectsAnEmptyWire checks the error every timestamp codec
// returns before converting anything.
func TestTimeUnmarshalRejectsAnEmptyWire(t *testing.T) {
	codecs := []struct {
		name string
		s    wire.Serializer[time.Time]
	}{
		{"TimeUnix", wpkgcodec.Scalar.TimeUnix},
		{"TimeUnixMilli", wpkgcodec.Scalar.TimeUnixMilli},
		{"TimeUnixMicro", wpkgcodec.Scalar.TimeUnixMicro},
		{"TimeUnixNano", wpkgcodec.Scalar.TimeUnixNano},
		{"TimeUnixUTC", wpkgcodec.Scalar.TimeUnixUTC},
		{"TimeUnixMilliUTC", wpkgcodec.Scalar.TimeUnixMilliUTC},
		{"TimeUnixMicroUTC", wpkgcodec.Scalar.TimeUnixMicroUTC},
		{"TimeUnixNanoUTC", wpkgcodec.Scalar.TimeUnixNanoUTC},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := tc.s.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
				t.Fatalf("Unmarshal of an empty wire = %v, want io.EOF", err)
			}
		})
	}
}

func TestSkipInteger(t *testing.T) {
	cases := []struct {
		name string
		fn   func(wire.Reader) (int, error)
		size int
	}{
		{"8", wpkgcodec.SkipInteger8, 1},
		{"16", wpkgcodec.SkipInteger16, 2},
		{"32", wpkgcodec.SkipInteger32, 4},
		{"64", wpkgcodec.SkipInteger64, 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := bytes.NewReader(append(make([]byte, tc.size), 0xaa))
			n, err := tc.fn(r)
			if err != nil || n != tc.size {
				t.Fatalf("skip = (%d, %v), want (%d, nil)", n, err, tc.size)
			}
			b, _ := r.ReadByte()
			if b != 0xaa {
				t.Fatalf("next byte = %#x, want 0xaa", b)
			}
		})
	}
}

func TestSkipIntegerTruncated(t *testing.T) {
	r := bytes.NewReader([]byte{1})
	if _, err := wpkgcodec.SkipInteger16(r); !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("skip = %v, want a truncation error", err)
	}
}

func encodeScalar[T any](t *testing.T, s wire.Serializer[T], v T) []byte {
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

func roundTripScalar[T any](t *testing.T, name string, s wire.Serializer[T], values []T) {
	t.Helper()
	for _, v := range values {
		bs := encodeScalar(t, s, v)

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

func TestNumbers(t *testing.T) {
	roundTripScalar(t, "byte", wpkgcodec.Scalar.Byte, []byte{0, 1, 127, 255})
	roundTripScalar(t, "uint8", wpkgcodec.Scalar.Uint8, []uint8{0, 1, 255})
	roundTripScalar(t, "uint16", wpkgcodec.Scalar.Uint16, []uint16{0, 1, math.MaxUint16})
	roundTripScalar(t, "uint32", wpkgcodec.Scalar.Uint32, []uint32{0, 1, math.MaxUint32})
	roundTripScalar(t, "uint64", wpkgcodec.Scalar.Uint64, []uint64{0, 1, math.MaxUint64})
	roundTripScalar(t, "uint", wpkgcodec.Scalar.Uint, []uint{0, 1, math.MaxUint})
	roundTripScalar(t, "int8", wpkgcodec.Scalar.Int8, []int8{math.MinInt8, -1, 0, math.MaxInt8})
	roundTripScalar(t, "int16", wpkgcodec.Scalar.Int16, []int16{math.MinInt16, -1, 0, math.MaxInt16})
	roundTripScalar(t, "int32", wpkgcodec.Scalar.Int32, []int32{math.MinInt32, -1, 0, math.MaxInt32})
	roundTripScalar(t, "int64", wpkgcodec.Scalar.Int64, []int64{math.MinInt64, -1, 0, math.MaxInt64})
	roundTripScalar(t, "int", wpkgcodec.Scalar.Int, []int{math.MinInt, -1, 0, math.MaxInt})
}

func TestFloats(t *testing.T) {
	roundTripScalar(t, "float64", wpkgcodec.Scalar.Float64, []float64{0, 1.5, -1.5, math.MaxFloat64,
		math.SmallestNonzeroFloat64, math.Inf(1), math.Inf(-1)})
	roundTripScalar(t, "float32", wpkgcodec.Scalar.Float32, []float32{0, 1.5, -1.5, math.MaxFloat32,
		math.SmallestNonzeroFloat32, float32(math.Inf(1))})
}

func TestLayout(t *testing.T) {
	tests := []struct {
		name   string
		wire   []byte
		buffer []byte
		want   []byte
	}{
		{"uint64 40", encodeScalar(t, wpkgcodec.Scalar.Uint64, 40), binco.Encode(pkgbyte.Scalar.Uint64, 40),
			[]byte{40, 0, 0, 0, 0, 0, 0, 0}},
		{"uint64 max", encodeScalar(t, wpkgcodec.Scalar.Uint64, math.MaxUint64),
			binco.Encode(pkgbyte.Scalar.Uint64, math.MaxUint64),
			[]byte{255, 255, 255, 255, 255, 255, 255, 255}},
		{"uint32 1", encodeScalar(t, wpkgcodec.Scalar.Uint32, 1), binco.Encode(pkgbyte.Scalar.Uint32, 1),
			[]byte{1, 0, 0, 0}},
		{"uint16 0x1234", encodeScalar(t, wpkgcodec.Scalar.Uint16, 0x1234), binco.Encode(pkgbyte.Scalar.Uint16, 0x1234),
			[]byte{0x34, 0x12}},
		{"int64 -1", encodeScalar(t, wpkgcodec.Scalar.Int64, -1), binco.Encode(pkgbyte.Scalar.Int64, -1),
			[]byte{255, 255, 255, 255, 255, 255, 255, 255}},
		{"float64 1.0", encodeScalar(t, wpkgcodec.Scalar.Float64, 1.0), binco.Encode(pkgbyte.Scalar.Float64, 1.0),
			[]byte{0, 0, 0, 0, 0, 0, 0xF0, 0x3F}},
		{"float32 1.5", encodeScalar(t, wpkgcodec.Scalar.Float32, 1.5), binco.Encode(pkgbyte.Scalar.Float32, 1.5),
			[]byte{0, 0, 0xC0, 0x3F}},
	}
	for _, tc := range tests {
		if !bytes.Equal(tc.wire, tc.buffer) {
			t.Fatalf("%v: wire %v != buffer %v", tc.name, tc.wire, tc.buffer)
		}
		if !bytes.Equal(tc.wire, tc.want) {
			t.Fatalf("%v: got %v, want %v", tc.name, tc.wire, tc.want)
		}
	}
}

func TestTime(t *testing.T) {
	sec := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	values := []time.Time{
		sec,
		sec.Add(456 * time.Millisecond),
		sec.Add(456789 * time.Microsecond),
		sec.Add(456789123 * time.Nanosecond),
	}
	serializers := []struct {
		name   string
		wire   wire.Serializer[time.Time]
		buffer binco.Serializer[time.Time]
	}{
		{"unix", wpkgcodec.Scalar.TimeUnix, pkgbyte.Scalar.TimeUnix},
		{"unix milli", wpkgcodec.Scalar.TimeUnixMilli, pkgbyte.Scalar.TimeUnixMilli},
		{"unix micro", wpkgcodec.Scalar.TimeUnixMicro, pkgbyte.Scalar.TimeUnixMicro},
		{"unix nano", wpkgcodec.Scalar.TimeUnixNano, pkgbyte.Scalar.TimeUnixNano},
		{"unix utc", wpkgcodec.Scalar.TimeUnixUTC, pkgbyte.Scalar.TimeUnixUTC},
		{"unix milli utc", wpkgcodec.Scalar.TimeUnixMilliUTC, pkgbyte.Scalar.TimeUnixMilliUTC},
		{"unix micro utc", wpkgcodec.Scalar.TimeUnixMicroUTC, pkgbyte.Scalar.TimeUnixMicroUTC},
		{"unix nano utc", wpkgcodec.Scalar.TimeUnixNanoUTC, pkgbyte.Scalar.TimeUnixNanoUTC},
	}
	for _, serializer := range serializers {
		for _, v := range values {
			wireBS := encodeScalar(t, serializer.wire, v)
			if bufferBS := binco.Encode(serializer.buffer, v); !bytes.Equal(wireBS, bufferBS) {
				t.Fatalf("%v: wire %v != buffer %v", serializer.name, wireBS, bufferBS)
			}

			got, n, err := serializer.wire.Unmarshal(wire.NewReader(bytes.NewReader(wireBS)))
			if err != nil {
				t.Fatalf("%v: Unmarshal: %v", serializer.name, err)
			}
			if n != len(wireBS) {
				t.Fatalf("%v: Unmarshal read %d bytes, want %d", serializer.name, n, len(wireBS))
			}
			if n, err = serializer.wire.Skip(wire.NewReader(bytes.NewReader(wireBS))); err != nil || n != len(wireBS) {
				t.Fatalf("%v: Skip returned (%d, %v), want (%d, nil)", serializer.name, n, err, len(wireBS))
			}

			if serializer.name == "unix nano" || serializer.name == "unix nano utc" {
				if !got.Equal(v) {
					t.Fatalf("%v: round trip returned %v, want %v", serializer.name, got, v)
				}
			} else if got.Unix() != v.Unix() {
				t.Fatalf("%v: round trip returned %v, want %v", serializer.name, got, v)
			}
		}
	}

	v := time.Date(2024, 5, 6, 7, 8, 9, 0, time.FixedZone("custom", 3*60*60))
	got, _, err := wpkgcodec.Scalar.TimeUnixUTC.Unmarshal(wire.NewReader(
		bytes.NewReader(encodeScalar(t, wpkgcodec.Scalar.TimeUnixUTC, v))))
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got.Location() != time.UTC || !got.Equal(v) {
		t.Fatalf("TimeUnixUTC returned %v in %v", got, got.Location())
	}
}

func TestErrors(t *testing.T) {
	reader := func(bs ...byte) wire.Reader {
		return wire.NewReader(bytes.NewReader(bs))
	}
	tests := []struct {
		name string
		err  error
		fn   func() error
	}{
		{"uint64 empty", io.EOF, func() error {
			_, _, err := wpkgcodec.Scalar.Uint64.Unmarshal(reader())
			return err
		}},

		{"uint16 truncated", io.ErrUnexpectedEOF, func() error {
			_, _, err := wpkgcodec.Scalar.Uint16.Unmarshal(reader(1))
			return err
		}},
		{"int8 empty", io.EOF, func() error {
			_, _, err := wpkgcodec.Scalar.Int8.Unmarshal(reader())
			return err
		}},
		{"float64 truncated", io.ErrUnexpectedEOF, func() error {
			_, _, err := wpkgcodec.Scalar.Float64.Unmarshal(reader(1, 2, 3))
			return err
		}},
		{"time empty", io.EOF, func() error {
			_, _, err := wpkgcodec.Scalar.TimeUnix.Unmarshal(reader())
			return err
		}},
		{"skip empty", io.EOF, func() error {
			_, err := wpkgcodec.Scalar.Uint64.Skip(reader())
			return err
		}},
		{"skip truncated", io.ErrUnexpectedEOF, func() error {
			_, err := wpkgcodec.Scalar.Int32.Skip(reader(1, 2))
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

type scalarFlakyWriter struct {
	remaining int
	err       error
}

func (w *scalarFlakyWriter) WriteByte(c byte) error {
	if w.remaining <= 0 {
		return w.err
	}
	w.remaining--
	return nil
}

func (w *scalarFlakyWriter) Write(p []byte) (int, error) {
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

func (w *scalarFlakyWriter) WriteString(s string) (int, error) {
	if w.remaining <= 0 {
		return 0, w.err
	}
	w.remaining--
	return len(s), nil
}

type scalarFailingWriter struct{ err error }

func (w scalarFailingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w scalarFailingWriter) WriteByte(c byte) error            { return w.err }
func (w scalarFailingWriter) WriteString(s string) (int, error) { return 0, w.err }

func TestPartialReads(t *testing.T) {
	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	tests := []struct {
		name  string
		fn    func(r wire.Reader) (int, error)
		bytes []byte
	}{
		{"uint64", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Uint64.Unmarshal(r)
			return n, err
		}, encodeScalar(t, wpkgcodec.Scalar.Uint64, math.MaxUint64)},
		{"int32", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Int32.Unmarshal(r)
			return n, err
		}, encodeScalar(t, wpkgcodec.Scalar.Int32, math.MinInt32)},
		{"float64", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Float64.Unmarshal(r)
			return n, err
		}, encodeScalar(t, wpkgcodec.Scalar.Float64, 1.5)},
		{"time", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.TimeUnix.Unmarshal(r)
			return n, err
		}, encodeScalar(t, wpkgcodec.Scalar.TimeUnix, ts)},
	}
	for _, tc := range tests {
		for length := 0; length < len(tc.bytes); length++ {
			n, err := tc.fn(wire.NewReader(bytes.NewReader(tc.bytes[:length])))
			want := io.ErrUnexpectedEOF
			if length == 0 {
				want = io.EOF
			}
			if !errors.Is(err, want) {
				t.Fatalf("%v truncated to %d bytes: got (%d, %v), want %v", tc.name, length, n, err, want)
			}
			if n != length {
				t.Fatalf("%v truncated to %d bytes: read %d bytes", tc.name, length, n)
			}
		}

		if _, err := tc.fn(wire.NewReader(bytes.NewReader(tc.bytes))); err != nil {
			t.Fatalf("%v: %v", tc.name, err)
		}
	}
}

func TestScalarWriterErrorInTheMiddle(t *testing.T) {
	want := errors.New("write failed")
	for _, tc := range []struct {
		name      string
		remaining int
		fn        func(w wire.Writer) (int, error)
	}{
		{"uint64", 3, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint64.Marshal(1, w) }},
		{"int32", 3, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Int32.Marshal(1, w) }},
		{"uint16", 1, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint16.Marshal(1, w) }},
		{"float64", 3, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Float64.Marshal(1.5, w) }},
	} {

		w := &scalarFlakyWriter{remaining: tc.remaining, err: want}
		if _, err := tc.fn(w); !errors.Is(err, want) {
			t.Fatalf("%v: got %v, want %v", tc.name, err, want)
		}
	}
}

func TestScalarWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	for _, tc := range []struct {
		name string
		fn   func(w wire.Writer) (int, error)
	}{
		{"byte", func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Byte.Marshal(1, w) }},
		{"uint16", func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint16.Marshal(1, w) }},
		{"uint64", func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint64.Marshal(1, w) }},
		{"int", func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Int.Marshal(1, w) }},
		{"float64", func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Float64.Marshal(1.5, w) }},
		{"time", func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.TimeUnix.Marshal(ts, w) }},
	} {
		if _, err := tc.fn(scalarFailingWriter{err: want}); !errors.Is(err, want) {
			t.Fatalf("%v: got %v, want %v", tc.name, err, want)
		}
	}
}

func TestWriterFailsAtEveryByte(t *testing.T) {
	boom := errors.New("write failed")
	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)

	tests := []struct {
		name  string
		bytes int
		fn    func(w wire.Writer) (int, error)
	}{
		{"uint64", 8, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint64.Marshal(1<<40, w) }},
		{"int64", 8, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Int64.Marshal(-1, w) }},
		{"float64", 8, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Float64.Marshal(1.5, w) }},
		{"time", 8, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.TimeUnix.Marshal(ts, w) }},
		{"uint32", 4, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint32.Marshal(1<<20, w) }},
		{"int32", 4, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Int32.Marshal(-1, w) }},
		{"float32", 4, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Float32.Marshal(1.5, w) }},
		{"uint16", 2, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint16.Marshal(300, w) }},
		{"int16", 2, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Int16.Marshal(-1, w) }},
		{"uint8", 1, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint8.Marshal(1, w) }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for remaining := 0; remaining < tc.bytes; remaining++ {
				w := &scalarFlakyWriter{remaining: remaining, err: boom}
				if _, err := tc.fn(w); !errors.Is(err, boom) {
					t.Fatalf("%d of %d bytes written: got %v, want %v",
						remaining, tc.bytes, err, boom)
				}
			}
		})
	}
}

func TestReaderFailsMidValue(t *testing.T) {
	one := func() wire.Reader {
		return wire.NewReader(&oneByteReader{})
	}
	tests := []struct {
		name string
		fn   func(r wire.Reader) (int, error)
	}{
		{"uint16", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Uint16.Unmarshal(r)
			return n, err
		}},
		{"float32", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Float32.Unmarshal(r)
			return n, err
		}},
		{"float64", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Float64.Unmarshal(r)
			return n, err
		}},
		{"time", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.TimeUnix.Unmarshal(r)
			return n, err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.fn(one()); err == nil {
				t.Fatal("Unmarshal of a short wire returned no error")
			}
		})
	}
}

// oneByteReader returns a single zero byte and then EOF.
type oneByteReader struct{ read bool }

func (r *oneByteReader) Read(p []byte) (int, error) {
	if r.read {
		return 0, errors.New("eof")
	}
	r.read = true
	p[0] = 0
	return 1, nil
}

func (r *oneByteReader) ReadByte() (byte, error) {
	if r.read {
		return 0, errors.New("eof")
	}
	r.read = true
	return 0, nil
}
