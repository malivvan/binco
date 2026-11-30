package byte_test

import (
	"errors"
	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
	"math"
	"reflect"
	"testing"
	"time"
)

func TestComplex(t *testing.T) {
	c64 := complex64(complex(1, 2))
	bs := binco.Encode(pkgbyte.Scalar.Complex64, c64)
	if got, want := len(bs), 8; got != want {
		t.Fatalf("complex64 bytes = %d, want %d", got, want)
	}
	back, err := binco.Decode(pkgbyte.Scalar.Complex64, bs)
	if err != nil || back != c64 {
		t.Fatalf("complex64 round trip = (%v, %v)", back, err)
	}
	if n, err := pkgbyte.Scalar.Complex64.Skip(bs); err != nil || n != 8 {
		t.Fatalf("skip = (%d, %v)", n, err)
	}

	c128 := complex128(complex(3.5, -4.25))
	bs = binco.Encode(pkgbyte.Scalar.Complex128, c128)
	if got, want := len(bs), 16; got != want {
		t.Fatalf("complex128 bytes = %d, want %d", got, want)
	}
	back128, err := binco.Decode(pkgbyte.Scalar.Complex128, bs)
	if err != nil || back128 != c128 {
		t.Fatalf("complex128 round trip = (%v, %v)", back128, err)
	}
}

func TestComplexTruncated(t *testing.T) {
	if _, _, err := pkgbyte.Scalar.Complex64.Unmarshal(make([]byte, 7)); err == nil {
		t.Fatal("truncated complex64 accepted")
	}
	if _, _, err := pkgbyte.Scalar.Complex128.Unmarshal(make([]byte, 15)); err == nil {
		t.Fatal("truncated complex128 accepted")
	}
}

func TestComplexFixedWidthAndSkip(t *testing.T) {
	if pkgbyte.Scalar.Complex64.FixedWidth() != 8 || pkgbyte.Scalar.Complex128.FixedWidth() != 16 {
		t.Fatalf("complex widths = %d/%d", pkgbyte.Scalar.Complex64.FixedWidth(), pkgbyte.Scalar.Complex128.FixedWidth())
	}
	bs := binco.Encode(pkgbyte.Scalar.Complex64, complex64(complex(1, 2)))
	if n, err := pkgbyte.Scalar.Complex64.Skip(bs); err != nil || n != 8 {
		t.Fatalf("complex64 Skip = (%d, %v)", n, err)
	}
	if _, err := pkgbyte.Scalar.Complex64.Skip(bs[:7]); err == nil {
		t.Fatal("truncated complex64 Skip accepted")
	}
	bs = binco.Encode(pkgbyte.Scalar.Complex128, complex128(complex(3, 4)))
	if n, err := pkgbyte.Scalar.Complex128.Skip(bs); err != nil || n != 16 {
		t.Fatalf("complex128 Skip = (%d, %v)", n, err)
	}
	if _, err := pkgbyte.Scalar.Complex128.Skip(bs[:15]); err == nil {
		t.Fatal("truncated complex128 Skip accepted")
	}
}

// TestFixedWidth checks the value that lets a slice of fixed-width elements be
// copied in one go. Every scalar and timestamp codec reports its stream width.
func TestFixedWidth(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.FixedWidth
		want int
	}{
		{"Byte", pkgbyte.Scalar.Byte, 1},
		{"Uint8", pkgbyte.Scalar.Uint8, 1},
		{"Uint16", pkgbyte.Scalar.Uint16, 2},
		{"Uint32", pkgbyte.Scalar.Uint32, 4},
		{"Uint64", pkgbyte.Scalar.Uint64, 8},
		{"Uint", pkgbyte.Scalar.Uint, 8},
		{"Int8", pkgbyte.Scalar.Int8, 1},
		{"Int16", pkgbyte.Scalar.Int16, 2},
		{"Int32", pkgbyte.Scalar.Int32, 4},
		{"Int64", pkgbyte.Scalar.Int64, 8},
		{"Int", pkgbyte.Scalar.Int, 8},
		{"Float32", pkgbyte.Scalar.Float32, 4},
		{"Float64", pkgbyte.Scalar.Float64, 8},
		{"TimeUnix", pkgbyte.Scalar.TimeUnix, 8},
		{"TimeUnixMilli", pkgbyte.Scalar.TimeUnixMilli, 8},
		{"TimeUnixMicro", pkgbyte.Scalar.TimeUnixMicro, 8},
		{"TimeUnixNano", pkgbyte.Scalar.TimeUnixNano, 8},
		{"TimeUnixUTC", pkgbyte.Scalar.TimeUnixUTC, 8},
		{"TimeUnixMilliUTC", pkgbyte.Scalar.TimeUnixMilliUTC, 8},
		{"TimeUnixMicroUTC", pkgbyte.Scalar.TimeUnixMicroUTC, 8},
		{"TimeUnixNanoUTC", pkgbyte.Scalar.TimeUnixNanoUTC, 8},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.s.FixedWidth(); got != tc.want {
				t.Fatalf("FixedWidth() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestTimeUnmarshalRejectsTruncatedInput checks the error every time codec
// returns before converting the timestamp.
func TestTimeUnmarshalRejectsTruncatedInput(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.Serializer[time.Time]
	}{
		{"TimeUnix", pkgbyte.Scalar.TimeUnix},
		{"TimeUnixMilli", pkgbyte.Scalar.TimeUnixMilli},
		{"TimeUnixMicro", pkgbyte.Scalar.TimeUnixMicro},
		{"TimeUnixNano", pkgbyte.Scalar.TimeUnixNano},
		{"TimeUnixUTC", pkgbyte.Scalar.TimeUnixUTC},
		{"TimeUnixMilliUTC", pkgbyte.Scalar.TimeUnixMilliUTC},
		{"TimeUnixMicroUTC", pkgbyte.Scalar.TimeUnixMicroUTC},
		{"TimeUnixNanoUTC", pkgbyte.Scalar.TimeUnixNanoUTC},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := tc.s.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
				t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
			}
		})
	}
}

func checkScalarRoundTrip[T any](t *testing.T, name string, s binco.Serializer[T], values []T) {
	t.Helper()
	for _, v := range values {
		size := s.Size(v)
		bs := make([]byte, size)
		n := s.Marshal(v, bs)
		if n != size {
			t.Fatalf("%v: Marshal wrote %d bytes, Size returned %d for %v", name, n, size, v)
		}
		got, n2, err := s.Unmarshal(bs)
		if err != nil {
			t.Fatalf("%v: Unmarshal(%v): %v", name, bs, err)
		}
		if n2 != size {
			t.Fatalf("%v: Unmarshal read %d bytes, want %d", name, n2, size)
		}
		if !reflect.DeepEqual(got, v) {
			t.Fatalf("%v: round trip returned %v, want %v", name, got, v)
		}
		n3, err := s.Skip(bs)
		if err != nil || n3 != size {
			t.Fatalf("%v: Skip returned (%d, %v), want (%d, nil)", name, n3, err, size)
		}
	}
}

func checkScalarEncoding[T any](t *testing.T, name string, s binco.Serializer[T], v T, want []byte) {
	t.Helper()
	got := make([]byte, s.Size(v))
	s.Marshal(v, got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v: Marshal(%v) = %v, want %v", name, v, got, want)
	}
}

func TestNumbers(t *testing.T) {
	checkScalarRoundTrip(t, "byte", pkgbyte.Scalar.Byte, []byte{0, 1, 127, 255})
	checkScalarRoundTrip(t, "uint8", pkgbyte.Scalar.Uint8, []uint8{0, 1, 255})
	checkScalarRoundTrip(t, "uint16", pkgbyte.Scalar.Uint16, []uint16{0, 1, math.MaxUint16})
	checkScalarRoundTrip(t, "uint32", pkgbyte.Scalar.Uint32, []uint32{0, 1, math.MaxUint32})
	checkScalarRoundTrip(t, "uint64", pkgbyte.Scalar.Uint64, []uint64{0, 1, math.MaxUint64})
	checkScalarRoundTrip(t, "uint", pkgbyte.Scalar.Uint, []uint{0, 1, math.MaxUint})
	checkScalarRoundTrip(t, "int8", pkgbyte.Scalar.Int8, []int8{math.MinInt8, -1, 0, math.MaxInt8})
	checkScalarRoundTrip(t, "int16", pkgbyte.Scalar.Int16, []int16{math.MinInt16, -1, 0, math.MaxInt16})
	checkScalarRoundTrip(t, "int32", pkgbyte.Scalar.Int32, []int32{math.MinInt32, -1, 0, math.MaxInt32})
	checkScalarRoundTrip(t, "int64", pkgbyte.Scalar.Int64, []int64{math.MinInt64, -1, 0, math.MaxInt64})
	checkScalarRoundTrip(t, "int", pkgbyte.Scalar.Int, []int{math.MinInt, -1, 0, math.MaxInt})
}

func TestFloats(t *testing.T) {
	checkScalarRoundTrip(t, "float64", pkgbyte.Scalar.Float64,
		[]float64{0, 1.5, -1.5, math.MaxFloat64, math.SmallestNonzeroFloat64, math.Inf(1)})
	checkScalarRoundTrip(t, "float32", pkgbyte.Scalar.Float32,
		[]float32{0, 1.5, -1.5, math.MaxFloat32, math.SmallestNonzeroFloat32, float32(math.Inf(-1))})
}

func TestLittleEndianLayout(t *testing.T) {
	checkScalarEncoding(t, "uint64 40", pkgbyte.Scalar.Uint64, 40,
		[]byte{40, 0, 0, 0, 0, 0, 0, 0})
	checkScalarEncoding(t, "uint32 1", pkgbyte.Scalar.Uint32, 1, []byte{1, 0, 0, 0})
	checkScalarEncoding(t, "uint16 0x1234", pkgbyte.Scalar.Uint16, 0x1234, []byte{0x34, 0x12})
	checkScalarEncoding(t, "byte 7", pkgbyte.Scalar.Byte, 7, []byte{7})
	checkScalarEncoding(t, "int64 -1", pkgbyte.Scalar.Int64, -1,
		[]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
	checkScalarEncoding(t, "float64 1.0", pkgbyte.Scalar.Float64, 1.0,
		[]byte{0, 0, 0, 0, 0, 0, 0xF0, 0x3F})
}

func checkTimeRoundTrip(t *testing.T, name string, s binco.Serializer[time.Time],
	values []time.Time,
) {
	t.Helper()
	for _, v := range values {
		size := s.Size(v)
		bs := make([]byte, size)
		if n := s.Marshal(v, bs); n != size {
			t.Fatalf("%v: Marshal wrote %d bytes, Size returned %d", name, n, size)
		}
		got, n, err := s.Unmarshal(bs)
		if err != nil {
			t.Fatalf("%v: Unmarshal: %v", name, err)
		}
		if n != size {
			t.Fatalf("%v: Unmarshal read %d bytes, want %d", name, n, size)
		}
		if !got.Equal(v) {
			t.Fatalf("%v: round trip returned %v, want %v", name, got, v)
		}
		if n, err = s.Skip(bs); err != nil || n != size {
			t.Fatalf("%v: Skip returned (%d, %v), want (%d, nil)", name, n, err, size)
		}
	}
}

func TestTime(t *testing.T) {
	sec := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	milli := sec.Add(456 * time.Millisecond)
	micro := sec.Add(456789 * time.Microsecond)
	nano := sec.Add(456789123 * time.Nanosecond)

	checkTimeRoundTrip(t, "time unix", pkgbyte.Scalar.TimeUnix, []time.Time{sec})
	checkTimeRoundTrip(t, "time unix milli", pkgbyte.Scalar.TimeUnixMilli, []time.Time{milli})
	checkTimeRoundTrip(t, "time unix micro", pkgbyte.Scalar.TimeUnixMicro, []time.Time{micro})
	checkTimeRoundTrip(t, "time unix nano", pkgbyte.Scalar.TimeUnixNano, []time.Time{nano})
	checkTimeRoundTrip(t, "time unix utc", pkgbyte.Scalar.TimeUnixUTC, []time.Time{sec})
	checkTimeRoundTrip(t, "time unix milli utc", pkgbyte.Scalar.TimeUnixMilliUTC, []time.Time{milli})
	checkTimeRoundTrip(t, "time unix micro utc", pkgbyte.Scalar.TimeUnixMicroUTC, []time.Time{micro})
	checkTimeRoundTrip(t, "time unix nano utc", pkgbyte.Scalar.TimeUnixNanoUTC, []time.Time{nano})

	bs := binco.Encode(pkgbyte.Scalar.TimeUnix, sec.Add(500*time.Millisecond))
	got, err := binco.Decode(pkgbyte.Scalar.TimeUnix, bs)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !got.Equal(sec) {
		t.Fatalf("TimeUnix returned %v, want %v", got, sec)
	}

	loc := time.FixedZone("custom", 3*60*60)
	v := time.Date(2024, 5, 6, 7, 8, 9, 0, loc)
	got, err = binco.Decode(pkgbyte.Scalar.TimeUnixUTC, binco.Encode(pkgbyte.Scalar.TimeUnixUTC, v))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got.Location() != time.UTC {
		t.Fatalf("TimeUnixUTC returned a value in %v, want UTC", got.Location())
	}
	if !got.Equal(v) {
		t.Fatalf("TimeUnixUTC returned %v, want %v", got, v)
	}
}

func TestErrors(t *testing.T) {
	if _, _, err := pkgbyte.Scalar.Uint64.Unmarshal(make([]byte, 7)); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a short buffer returned %v", err)
	}
	if _, err := pkgbyte.Scalar.Uint64.Skip(make([]byte, 7)); err != binco.ErrTruncated {
		t.Fatalf("Skip of a short buffer returned %v", err)
	}
	if _, _, err := pkgbyte.Scalar.Int32.Unmarshal(make([]byte, 3)); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a short buffer returned %v", err)
	}
	if _, _, err := pkgbyte.Scalar.Int16.Unmarshal(make([]byte, 1)); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a short buffer returned %v", err)
	}
	if _, _, err := pkgbyte.Scalar.Int8.Unmarshal(nil); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of an empty buffer returned %v", err)
	}
}

func TestScalarMarshalPanicsOnSmallBuffer(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("Marshal did not panic on a too small buffer")
		}
	}()
	pkgbyte.Scalar.Uint64.Marshal(1, make([]byte, 7))
}

func TestTruncatedInputs(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"float64.Unmarshal", func() error {
			for i := 0; i < binco.Num64Size; i++ {
				if _, _, err := pkgbyte.Scalar.Float64.Unmarshal(make([]byte, i)); err != binco.ErrTruncated {
					return err
				}
			}
			return nil
		}},
		{"float32.Unmarshal", func() error {
			for i := 0; i < binco.Num32Size; i++ {
				if _, _, err := pkgbyte.Scalar.Float32.Unmarshal(make([]byte, i)); err != binco.ErrTruncated {
					return err
				}
			}
			return nil
		}},
		{"time.Unmarshal", func() error {
			for i := 0; i < binco.Num64Size; i++ {
				if _, _, err := pkgbyte.Scalar.TimeUnix.Unmarshal(make([]byte, i)); err != binco.ErrTruncated {
					return err
				}
			}
			return nil
		}},
		{"SkipInteger64", func() error {
			if _, err := pkgbyte.SkipInteger64(make([]byte, 7)); err != binco.ErrTruncated {
				return err
			}
			return nil
		}},
		{"SkipInteger32", func() error {
			if _, err := pkgbyte.SkipInteger32(make([]byte, 3)); err != binco.ErrTruncated {
				return err
			}
			return nil
		}},
		{"SkipInteger16", func() error {
			if _, err := pkgbyte.SkipInteger16(make([]byte, 1)); err != binco.ErrTruncated {
				return err
			}
			return nil
		}},
		{"SkipInteger8", func() error {
			if _, err := pkgbyte.SkipInteger8(nil); err != binco.ErrTruncated {
				return err
			}
			return nil
		}},
		{"float64.Skip", func() error {
			if _, err := pkgbyte.Scalar.Float64.Skip(make([]byte, 7)); err != binco.ErrTruncated {
				return err
			}
			return nil
		}},
		{"float32.Skip", func() error {
			if _, err := pkgbyte.Scalar.Float32.Skip(make([]byte, 3)); err != binco.ErrTruncated {
				return err
			}
			return nil
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != nil {
				t.Fatalf("%v: got %v, want ErrTruncated", tc.name, err)
			}
		})
	}
}
