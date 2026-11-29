package varint_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/varint"
)

func checkRoundTrip[T any](t *testing.T, name string, s binco.Serializer[T], values []T) {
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

func checkEncoding[T any](t *testing.T, name string, s binco.Serializer[T], v T, want []byte) {
	t.Helper()
	got := make([]byte, s.Size(v))
	s.Marshal(v, got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v: Marshal(%v) = %v, want %v", name, v, got, want)
	}
}

func TestUnsigned(t *testing.T) {
	checkRoundTrip(t, "uint8", varint.Uint8, []uint8{0, 1, 127, 128, 200, 255})
	checkRoundTrip(t, "uint16", varint.Uint16, []uint16{0, 1, 127, 128, 300, 16383, 16384, math.MaxUint16})
	checkRoundTrip(t, "uint32", varint.Uint32,
		[]uint32{0, 1, 127, 128, 1 << 28, 1<<28 - 1, math.MaxUint32})
	checkRoundTrip(t, "uint64", varint.Uint64,
		[]uint64{0, 1, 127, 128, 1 << 56, 1<<56 - 1, math.MaxUint64})
	checkRoundTrip(t, "uint", varint.Uint, []uint{0, 1, 1 << 28, math.MaxUint})
	checkRoundTrip(t, "byte", varint.Byte, []byte{0, 1, 127, 128, 255})
}

func TestSigned(t *testing.T) {
	checkRoundTrip(t, "int8", varint.Int8,
		[]int8{math.MinInt8, -64, -1, 0, 1, 63, math.MaxInt8})
	checkRoundTrip(t, "int16", varint.Int16,
		[]int16{math.MinInt16, -1, 0, 1, math.MaxInt16})
	checkRoundTrip(t, "int32", varint.Int32,
		[]int32{math.MinInt32, -1, 0, 1, math.MaxInt32})
	checkRoundTrip(t, "int64", varint.Int64,
		[]int64{math.MinInt64, -1, 0, 1, math.MaxInt64})
	checkRoundTrip(t, "int", varint.Int,
		[]int{math.MinInt, -1, 0, 1, math.MaxInt})
}

func TestPositiveSigned(t *testing.T) {
	checkRoundTrip(t, "positive int8", varint.PositiveInt8, []int8{0, 1, 127})
	checkRoundTrip(t, "positive int16", varint.PositiveInt16, []int16{0, 1, 300, math.MaxInt16})
	checkRoundTrip(t, "positive int32", varint.PositiveInt32, []int32{0, 1, 300, math.MaxInt32})
	checkRoundTrip(t, "positive int64", varint.PositiveInt64, []int64{0, 1, 300, math.MaxInt64})
	checkRoundTrip(t, "positive int", varint.PositiveInt, []int{0, 1, 300, math.MaxInt})
}

func TestFloat(t *testing.T) {
	floats := []float64{0, 1.5, -1.5, 1e-9, math.MaxFloat64, math.SmallestNonzeroFloat64,
		math.Inf(1), math.Inf(-1)}
	checkRoundTrip(t, "float64", varint.Float64, floats)
	checkRoundTrip(t, "float32", varint.Float32,
		[]float32{0, 1.5, -1.5, 1e-9, math.MaxFloat32, math.SmallestNonzeroFloat32,
			float32(math.Inf(1)), float32(math.Inf(-1))})
}

func TestEncodings(t *testing.T) {
	checkEncoding(t, "uint64 0", varint.Uint64, 0, []byte{0})
	checkEncoding(t, "uint64 127", varint.Uint64, 127, []byte{127})
	checkEncoding(t, "uint64 128", varint.Uint64, 128, []byte{128, 1})
	checkEncoding(t, "uint64 300", varint.Uint64, 300, []byte{172, 2})
	checkEncoding(t, "uint8 255", varint.Uint8, 255, []byte{255, 1})
	checkEncoding(t, "uint16 16384", varint.Uint16, 16384, []byte{128, 128, 1})
	checkEncoding(t, "int64 0", varint.Int64, 0, []byte{0})
	checkEncoding(t, "int64 -1", varint.Int64, -1, []byte{1})
	checkEncoding(t, "int64 1", varint.Int64, 1, []byte{2})
	checkEncoding(t, "int64 -2", varint.Int64, -2, []byte{3})
	checkEncoding(t, "int64 63", varint.Int64, 63, []byte{126})
	checkEncoding(t, "int64 -64", varint.Int64, -64, []byte{127})
	checkEncoding(t, "int64 64", varint.Int64, 64, []byte{128, 1})
	checkEncoding(t, "int64 300", varint.Int64, 300, []byte{216, 4})
	checkEncoding(t, "positive int 300", varint.PositiveInt, 300, []byte{172, 2})
}

func TestUnmarshalErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		fn   func() error
	}{
		{"uint8 overflow", binco.ErrOverflow, func() error {
			_, _, err := varint.Uint8.Unmarshal([]byte{0x80, 0x02})
			return err
		}},
		{"uint16 overflow", binco.ErrOverflow, func() error {
			_, _, err := varint.Uint16.Unmarshal([]byte{0xFF, 0xFF, 0x04})
			return err
		}},
		{"uint32 overflow", binco.ErrOverflow, func() error {
			_, _, err := varint.Uint32.Unmarshal([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0x10})
			return err
		}},
		{"uint64 overflow", binco.ErrOverflow, func() error {
			_, _, err := varint.Uint64.Unmarshal([]byte{
				0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x02})
			return err
		}},
		{"uint64 too many bytes", binco.ErrOverflow, func() error {
			_, _, err := varint.Uint64.Unmarshal([]byte{
				0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x01})
			return err
		}},
		{"empty", binco.ErrTruncated, func() error {
			_, _, err := varint.Uint64.Unmarshal(nil)
			return err
		}},
		{"truncated", binco.ErrTruncated, func() error {
			_, _, err := varint.Uint64.Unmarshal([]byte{0x80})
			return err
		}},
		{"skip uint8 overflow", binco.ErrOverflow, func() error {
			_, err := varint.Uint8.Skip([]byte{0x80, 0x02})
			return err
		}},
		{"skip empty", binco.ErrTruncated, func() error {
			_, err := varint.Uint64.Skip(nil)
			return err
		}},
		{"skip truncated", binco.ErrTruncated, func() error {
			_, err := varint.Uint64.Skip([]byte{0x80})
			return err
		}},
		{"int8 overflow", binco.ErrOverflow, func() error {
			_, _, err := varint.Int8.Unmarshal([]byte{0x80, 0x02})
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

func TestMarshalPanicsOnSmallBuffer(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("Marshal did not panic on a too small buffer")
		}
	}()
	varint.Uint64.Marshal(math.MaxUint64, make([]byte, 1))
}

func TestZigZag(t *testing.T) {
	for _, v := range []int64{0, 1, -1, 2, -2, math.MaxInt64, math.MinInt64} {
		if got := int64(varint.DecodeZigZag(uint64(varint.EncodeZigZag(v)))); got != v {
			t.Fatalf("ZigZag round trip of %d returned %d", v, got)
		}
	}
}
