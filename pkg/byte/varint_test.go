package byte_test

import (
	"errors"
	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
	"math"
	"reflect"
	"strconv"
	"testing"
)

func checkVarintRoundTrip[T any](t *testing.T, name string, s binco.Serializer[T], values []T) {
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
			t.Fatalf("%v: Unmarshal read %d bytes, want %d for %v", name, n2, size, v)
		}
		if !reflect.DeepEqual(got, v) {
			t.Fatalf("%v: round trip returned %v, want %v", name, got, v)
		}
		n3, err := s.Skip(bs)
		if err != nil {
			t.Fatalf("%v: Skip(%v): %v", name, bs, err)
		}
		if n3 != size {
			t.Fatalf("%v: Skip skipped %d bytes, want %d", name, n3, size)
		}

		if _, _, err = s.Unmarshal(append(bs, 0xFF)); err != nil {
			t.Fatalf("%v: Unmarshal with trailing bytes: %v", name, err)
		}
	}
}

func checkVarintEncoding[T any](t *testing.T, name string, s binco.Serializer[T], v T, want []byte) {
	t.Helper()
	got := make([]byte, s.Size(v))
	s.Marshal(v, got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v: Marshal(%v) = %v, want %v", name, v, got, want)
	}
}

func TestUnsigned(t *testing.T) {
	checkVarintRoundTrip(t, "uint8", pkgbyte.Varint.Uint8, []uint8{0, 1, 127, 128, 200, 255})
	checkVarintRoundTrip(t, "uint16", pkgbyte.Varint.Uint16, []uint16{0, 1, 127, 128, 300, 16383, 16384, math.MaxUint16})
	checkVarintRoundTrip(t, "uint32", pkgbyte.Varint.Uint32,
		[]uint32{0, 1, 127, 128, 1 << 28, 1<<28 - 1, math.MaxUint32})
	checkVarintRoundTrip(t, "uint64", pkgbyte.Varint.Uint64,
		[]uint64{0, 1, 127, 128, 1 << 56, 1<<56 - 1, math.MaxUint64})
	checkVarintRoundTrip(t, "uint", pkgbyte.Varint.Uint, []uint{0, 1, 1 << 28, math.MaxUint})
	checkVarintRoundTrip(t, "byte", pkgbyte.Varint.Byte, []byte{0, 1, 127, 128, 255})
}

func TestSigned(t *testing.T) {
	checkVarintRoundTrip(t, "int8", pkgbyte.Varint.Int8,
		[]int8{math.MinInt8, -64, -1, 0, 1, 63, math.MaxInt8})
	checkVarintRoundTrip(t, "int16", pkgbyte.Varint.Int16,
		[]int16{math.MinInt16, -1, 0, 1, math.MaxInt16})
	checkVarintRoundTrip(t, "int32", pkgbyte.Varint.Int32,
		[]int32{math.MinInt32, -1, 0, 1, math.MaxInt32})
	checkVarintRoundTrip(t, "int64", pkgbyte.Varint.Int64,
		[]int64{math.MinInt64, -1, 0, 1, math.MaxInt64})
	checkVarintRoundTrip(t, "int", pkgbyte.Varint.Int,
		[]int{math.MinInt, -1, 0, 1, math.MaxInt})
}

func TestPositiveSigned(t *testing.T) {
	checkVarintRoundTrip(t, "positive int8", pkgbyte.Varint.PositiveInt8, []int8{0, 1, 127})
	checkVarintRoundTrip(t, "positive int16", pkgbyte.Varint.PositiveInt16, []int16{0, 1, 300, math.MaxInt16})
	checkVarintRoundTrip(t, "positive int32", pkgbyte.Varint.PositiveInt32, []int32{0, 1, 300, math.MaxInt32})
	checkVarintRoundTrip(t, "positive int64", pkgbyte.Varint.PositiveInt64, []int64{0, 1, 300, math.MaxInt64})
	checkVarintRoundTrip(t, "positive int", pkgbyte.Varint.PositiveInt, []int{0, 1, 300, math.MaxInt})
}

func TestFloat(t *testing.T) {
	floats := []float64{0, 1.5, -1.5, 1e-9, math.MaxFloat64, math.SmallestNonzeroFloat64,
		math.Inf(1), math.Inf(-1)}
	checkVarintRoundTrip(t, "float64", pkgbyte.Varint.Float64, floats)
	checkVarintRoundTrip(t, "float32", pkgbyte.Varint.Float32,
		[]float32{0, 1.5, -1.5, 1e-9, math.MaxFloat32, math.SmallestNonzeroFloat32,
			float32(math.Inf(1)), float32(math.Inf(-1))})
}

func TestEncodings(t *testing.T) {
	checkVarintEncoding(t, "uint64 0", pkgbyte.Varint.Uint64, 0, []byte{0})
	checkVarintEncoding(t, "uint64 127", pkgbyte.Varint.Uint64, 127, []byte{127})
	checkVarintEncoding(t, "uint64 128", pkgbyte.Varint.Uint64, 128, []byte{128, 1})
	checkVarintEncoding(t, "uint64 300", pkgbyte.Varint.Uint64, 300, []byte{172, 2})
	checkVarintEncoding(t, "uint8 255", pkgbyte.Varint.Uint8, 255, []byte{255, 1})
	checkVarintEncoding(t, "uint16 16384", pkgbyte.Varint.Uint16, 16384, []byte{128, 128, 1})
	checkVarintEncoding(t, "int64 0", pkgbyte.Varint.Int64, 0, []byte{0})
	checkVarintEncoding(t, "int64 -1", pkgbyte.Varint.Int64, -1, []byte{1})
	checkVarintEncoding(t, "int64 1", pkgbyte.Varint.Int64, 1, []byte{2})
	checkVarintEncoding(t, "int64 -2", pkgbyte.Varint.Int64, -2, []byte{3})
	checkVarintEncoding(t, "int64 63", pkgbyte.Varint.Int64, 63, []byte{126})
	checkVarintEncoding(t, "int64 -64", pkgbyte.Varint.Int64, -64, []byte{127})
	checkVarintEncoding(t, "int64 64", pkgbyte.Varint.Int64, 64, []byte{128, 1})
	checkVarintEncoding(t, "int64 300", pkgbyte.Varint.Int64, 300, []byte{216, 4})
	checkVarintEncoding(t, "positive int 300", pkgbyte.Varint.PositiveInt, 300, []byte{172, 2})
}

func TestUnmarshalErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		fn   func() error
	}{
		{"uint8 overflow", binco.ErrOverflow, func() error {
			_, _, err := pkgbyte.Varint.Uint8.Unmarshal([]byte{0x80, 0x02})
			return err
		}},
		{"uint16 overflow", binco.ErrOverflow, func() error {
			_, _, err := pkgbyte.Varint.Uint16.Unmarshal([]byte{0xFF, 0xFF, 0x04})
			return err
		}},
		{"uint32 overflow", binco.ErrOverflow, func() error {
			_, _, err := pkgbyte.Varint.Uint32.Unmarshal([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0x10})
			return err
		}},
		{"uint64 overflow", binco.ErrOverflow, func() error {
			_, _, err := pkgbyte.Varint.Uint64.Unmarshal([]byte{
				0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x02})
			return err
		}},
		{"uint64 too many bytes", binco.ErrOverflow, func() error {
			_, _, err := pkgbyte.Varint.Uint64.Unmarshal([]byte{
				0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x01})
			return err
		}},
		{"empty", binco.ErrTruncated, func() error {
			_, _, err := pkgbyte.Varint.Uint64.Unmarshal(nil)
			return err
		}},
		{"truncated", binco.ErrTruncated, func() error {
			_, _, err := pkgbyte.Varint.Uint64.Unmarshal([]byte{0x80})
			return err
		}},
		{"skip uint8 overflow", binco.ErrOverflow, func() error {
			_, err := pkgbyte.Varint.Uint8.Skip([]byte{0x80, 0x02})
			return err
		}},
		{"skip empty", binco.ErrTruncated, func() error {
			_, err := pkgbyte.Varint.Uint64.Skip(nil)
			return err
		}},
		{"skip truncated", binco.ErrTruncated, func() error {
			_, err := pkgbyte.Varint.Uint64.Skip([]byte{0x80})
			return err
		}},
		{"int8 overflow", binco.ErrOverflow, func() error {
			_, _, err := pkgbyte.Varint.Int8.Unmarshal([]byte{0x80, 0x02})
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != tc.err {
				t.Fatalf("got %v, want %v", err, tc.err)
			}
		})
	}
}

func TestVarintMarshalPanicsOnSmallBuffer(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("Marshal did not panic on a too small buffer")
		}
	}()
	pkgbyte.Varint.Uint64.Marshal(math.MaxUint64, make([]byte, 1))
}

func TestZigZag(t *testing.T) {
	for _, v := range []int64{0, 1, -1, 2, -2, math.MaxInt64, math.MinInt64} {
		if got := int64(pkgbyte.DecodeZigZag(uint64(pkgbyte.EncodeZigZag(v)))); got != v {
			t.Fatalf("ZigZag round trip of %d returned %d", v, got)
		}
	}
}

// TestPositiveIntSizeRejectsNegative checks that Size refuses a value Marshal
// would refuse: a positive codec cannot encode a negative number.
func TestPositiveIntSizeRejectsNegative(t *testing.T) {
	codecs := []struct {
		name string
		call func()
	}{
		{"PositiveInt8", func() { pkgbyte.Varint.PositiveInt8.Size(-1) }},
		{"PositiveInt16", func() { pkgbyte.Varint.PositiveInt16.Size(-1) }},
		{"PositiveInt32", func() { pkgbyte.Varint.PositiveInt32.Size(-1) }},
		{"PositiveInt64", func() { pkgbyte.Varint.PositiveInt64.Size(-1) }},
		{"PositiveInt", func() { pkgbyte.Varint.PositiveInt.Size(-1) }},
	}
	for _, tc := range codecs {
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

// TestPositiveIntUnmarshalRejectsTruncatedInput checks the error return of every
// positive codec.
func TestPositiveIntUnmarshalRejectsTruncatedInput(t *testing.T) {
	codecs := []struct {
		name string
		call func() error
	}{
		{"PositiveInt8", func() error { _, _, err := pkgbyte.Varint.PositiveInt8.Unmarshal(nil); return err }},
		{"PositiveInt16", func() error { _, _, err := pkgbyte.Varint.PositiveInt16.Unmarshal(nil); return err }},
		{"PositiveInt32", func() error { _, _, err := pkgbyte.Varint.PositiveInt32.Unmarshal(nil); return err }},
		{"PositiveInt64", func() error { _, _, err := pkgbyte.Varint.PositiveInt64.Unmarshal(nil); return err }},
		{"PositiveInt", func() error { _, _, err := pkgbyte.Varint.PositiveInt.Unmarshal(nil); return err }},
		{"Uint", func() error { _, _, err := pkgbyte.Varint.Uint.Unmarshal(nil); return err }},
		{"Int", func() error { _, _, err := pkgbyte.Varint.Int.Unmarshal(nil); return err }},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, binco.ErrTruncated) {
				t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
			}
		})
	}
}

// TestSingleByteMarshalRejectsEmptyBuffer checks the one-byte fast path of the
// encoder, which checks the buffer itself instead of going through CheckWrite.
func TestSingleByteMarshalRejectsEmptyBuffer(t *testing.T) {
	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, binco.ErrBufferTooSmall) {
			t.Fatalf("panic value %v, want ErrBufferTooSmall", err)
		}
	}()
	pkgbyte.Varint.PositiveInt8.Marshal(1, nil)
}

// TestPositiveIntRejectsOutOfRangeInput checks the range checkVarint each positive
// codec applies before narrowing the decoded value.
func TestPositiveIntRejectsOutOfRangeInput(t *testing.T) {
	codecs := []struct {
		name    string
		payload []byte
		call    func([]byte) error
	}{
		{"PositiveInt16", []byte{0x80, 0x80, 0x02}, func(bs []byte) error { // 32768
			_, _, err := pkgbyte.Varint.PositiveInt16.Unmarshal(bs)
			return err
		}},
		{"PositiveInt32", []byte{0x80, 0x80, 0x80, 0x80, 0x08}, func(bs []byte) error { // 1<<31
			_, _, err := pkgbyte.Varint.PositiveInt32.Unmarshal(bs)
			return err
		}},
		{"PositiveInt64", []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}, func(bs []byte) error { // 1<<63
			_, _, err := pkgbyte.Varint.PositiveInt64.Unmarshal(bs)
			return err
		}},
		{"PositiveInt", []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}, func(bs []byte) error {
			_, _, err := pkgbyte.Varint.PositiveInt.Unmarshal(bs)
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

// TestNonCanonicalVarintsAreRejected covers S8: "80 80 80 00" used to decode to
// zero, so a value had more than one byte representation.
func TestNonCanonicalVarintsAreRejected(t *testing.T) {
	overlong := []byte{0x80, 0x80, 0x80, 0x00}
	if _, _, err := pkgbyte.Varint.Uint64.Unmarshal(overlong); !errors.Is(err, binco.ErrNonCanonical) {
		t.Fatalf("Unmarshal returned %v, want ErrNonCanonical", err)
	}
	if _, err := pkgbyte.Varint.Uint64.Skip(overlong); !errors.Is(err, binco.ErrNonCanonical) {
		t.Fatalf("Skip returned %v, want ErrNonCanonical", err)
	}
	if _, _, err := pkgbyte.Varint.Int.Unmarshal(overlong); !errors.Is(err, binco.ErrNonCanonical) {
		t.Fatalf("Int.Unmarshal returned %v, want ErrNonCanonical", err)
	}

	// The canonical form of zero is a single byte and still decodes.
	if got, n, err := pkgbyte.Varint.Uint64.Unmarshal([]byte{0x00}); err != nil || n != 1 || got != 0 {
		t.Fatalf("Unmarshal of canonical zero = (%d, %d, %v)", got, n, err)
	}
}

// TestPositiveIntDoesNotWrap covers S8: PositiveInt8 used to return -56 for the
// byte string c8 01 (200).
func TestPositiveIntDoesNotWrap(t *testing.T) {
	if _, _, err := pkgbyte.Varint.PositiveInt8.Unmarshal([]byte{0xc8, 0x01}); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("PositiveInt8.Unmarshal returned %v, want ErrOverflow", err)
	}
	if _, _, err := pkgbyte.Varint.PositiveInt16.Unmarshal([]byte{0xff, 0xff, 0x04}); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("PositiveInt16.Unmarshal returned %v, want ErrOverflow", err)
	}
	if _, _, err := pkgbyte.Varint.PositiveInt32.Unmarshal(
		[]byte{0xff, 0xff, 0xff, 0xff, 0x10}); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("PositiveInt32.Unmarshal returned %v, want ErrOverflow", err)
	}

	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{"PositiveInt8", func() { pkgbyte.Varint.PositiveInt8.Marshal(-1, make([]byte, 2)) }},
		{"PositiveInt16", func() { pkgbyte.Varint.PositiveInt16.Marshal(-1, make([]byte, 3)) }},
		{"PositiveInt32", func() { pkgbyte.Varint.PositiveInt32.Marshal(-1, make([]byte, 5)) }},
		{"PositiveInt64", func() { pkgbyte.Varint.PositiveInt64.Marshal(-1, make([]byte, 10)) }},
		{"PositiveInt", func() { pkgbyte.Varint.PositiveInt.Marshal(-1, make([]byte, 10)) }},
	} {
		t.Run(tc.name+" marshal negative", func(t *testing.T) {
			defer func() {
				if r := recover(); !errors.Is(toError(r), binco.ErrOverflow) {
					t.Fatalf("panic value %v, want ErrOverflow", r)
				}
			}()
			tc.fn()
		})
	}
}

func toError(v any) error {
	err, _ := v.(error)
	return err
}

// TestWordWidthIsHostIndependent covers D6: int and uint are encoded as 64 bits
// on every architecture, so a payload means the same on every host.
//
// A 32-bit build cannot hold the value, so there the checkVarint is that the host
// width is not silently truncated: decoding reports ErrOverflow instead.
func TestWordWidthIsHostIndependent(t *testing.T) {
	big := uint64(1) << 40
	bs := binco.Encode(pkgbyte.Varint.Uint64, big)
	if got, err := binco.Decode(pkgbyte.Varint.Uint64, bs); err != nil || got != big {
		t.Fatalf("uint64 payload = (%d, %v)", got, err)
	}
	if strconv.IntSize == 64 {
		if got, err := binco.Decode(pkgbyte.Varint.Uint, bs); err != nil || uint64(got) != big {
			t.Fatalf("uint payload = (%d, %v)", got, err)
		}
		if got := pkgbyte.Varint.Uint.Size(uint(big)); got != 6 {
			t.Fatalf("Uint.Size = %d, want 6 (a 64-bit value)", got)
		}
	} else if _, _, err := pkgbyte.Varint.Uint.Unmarshal(bs); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Uint.Unmarshal of a 64-bit value on a 32-bit host returned %v, want ErrOverflow", err)
	}
	if got, err := binco.Decode(pkgbyte.Varint.Int64, binco.Encode(pkgbyte.Varint.Int64, int64(big))); err != nil || got != int64(big) {
		t.Fatalf("int64 payload = (%d, %v)", got, err)
	}
}

func TestTruncatedEncodings(t *testing.T) {
	// A leading continuation byte with nothing after it: every codec runs out
	// of input before the encoding ends.
	truncated := []byte{0x80}

	tests := []struct {
		name string
		fn   func() error
	}{
		{"uint8", func() error { _, _, err := pkgbyte.Varint.Uint8.Unmarshal(truncated); return err }},
		{"uint16", func() error { _, _, err := pkgbyte.Varint.Uint16.Unmarshal(truncated); return err }},
		{"uint32", func() error { _, _, err := pkgbyte.Varint.Uint32.Unmarshal(truncated); return err }},
		{"uint64", func() error { _, _, err := pkgbyte.Varint.Uint64.Unmarshal(truncated); return err }},
		{"uint", func() error { _, _, err := pkgbyte.Varint.Uint.Unmarshal(truncated); return err }},
		{"int8", func() error { _, _, err := pkgbyte.Varint.Int8.Unmarshal(truncated); return err }},
		{"int16", func() error { _, _, err := pkgbyte.Varint.Int16.Unmarshal(truncated); return err }},
		{"int32", func() error { _, _, err := pkgbyte.Varint.Int32.Unmarshal(truncated); return err }},
		{"int64", func() error { _, _, err := pkgbyte.Varint.Int64.Unmarshal(truncated); return err }},
		{"int", func() error { _, _, err := pkgbyte.Varint.Int.Unmarshal(truncated); return err }},
		{"positive int8", func() error { _, _, err := pkgbyte.Varint.PositiveInt8.Unmarshal(truncated); return err }},
		{"positive int64", func() error { _, _, err := pkgbyte.Varint.PositiveInt64.Unmarshal(truncated); return err }},
		{"positive int", func() error { _, _, err := pkgbyte.Varint.PositiveInt.Unmarshal(truncated); return err }},
		{"float64", func() error { _, _, err := pkgbyte.Varint.Float64.Unmarshal(truncated); return err }},
		{"float32", func() error { _, _, err := pkgbyte.Varint.Float32.Unmarshal(truncated); return err }},
		{"skip uint64", func() error { _, err := pkgbyte.Varint.Uint64.Skip(truncated); return err }},
		{"skip negative", func() error { _, err := pkgbyte.Varint.PositiveInt8.Skip([]byte{0xFF}); return err }},
		{"skip float64", func() error { _, err := pkgbyte.Varint.Float64.Skip(truncated); return err }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != binco.ErrTruncated {
				t.Fatalf("got %v, want ErrTruncated", err)
			}
		})
	}
}

func TestOverlongEncodings(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"uint8", func() error { _, _, err := pkgbyte.Varint.Uint8.Unmarshal([]byte{0x80, 0x02}); return err }},
		{"uint16", func() error { _, _, err := pkgbyte.Varint.Uint16.Unmarshal([]byte{0x80, 0x80, 0x04}); return err }},
		{"uint32", func() error {
			_, _, err := pkgbyte.Varint.Uint32.Unmarshal([]byte{0x80, 0x80, 0x80, 0x80, 0x10})
			return err
		}},
		{"uint64", func() error {
			_, _, err := pkgbyte.Varint.Uint64.Unmarshal([]byte{
				0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02,
			})
			return err
		}},
		{"int8", func() error { _, _, err := pkgbyte.Varint.Int8.Unmarshal([]byte{0x80, 0x02}); return err }},
		{"positive int8", func() error {
			_, _, err := pkgbyte.Varint.PositiveInt8.Unmarshal([]byte{0x80, 0x02})
			return err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != binco.ErrOverflow {
				t.Fatalf("got %v, want ErrOverflow", err)
			}
		})
	}
}
