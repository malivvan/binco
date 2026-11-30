package codec_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
)

// directEncodeWire encodes v and checks the size contract.
func directEncodeWire[T any](t *testing.T, s wire.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	n, err := s.Marshal(v, wire.NewWriter(&buf))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if n != buf.Len() || n != s.Size(v) {
		t.Fatalf("Marshal wrote %d bytes, buffer has %d, Size returned %d",
			n, buf.Len(), s.Size(v))
	}
	return buf.Bytes()
}

func TestArray(t *testing.T) {
	serializer := wpkgcodec.NewArraySerializer[[3]int, int](wpkgcodec.Varint.Int, nil)
	v := [3]int{1, 2, 3}
	bs := directEncodeWire(t, serializer, v)
	if want := []byte{3, 2, 4, 6}; !bytes.Equal(bs, want) {
		t.Fatalf("Marshal = %v, want %v", bs, want)
	}
	got, n, err := serializer.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
	if err != nil || n != len(bs) || got != v {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if n, err = serializer.Skip(wire.NewReader(bytes.NewReader(bs))); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v), want %d bytes", n, err, len(bs))
	}

	sliceSerializer := wpkgcodec.NewSliceSerializer(wpkgcodec.Varint.Int, nil)
	short := directEncodeWire(t, sliceSerializer, []int{1, 2})
	if _, _, err = serializer.Unmarshal(wire.NewReader(bytes.NewReader(short))); err != binco.ErrWrongLength {
		t.Fatalf("Unmarshal of a shorter array returned %v, want ErrWrongLength", err)
	}
	long := directEncodeWire(t, sliceSerializer, []int{1, 2, 3, 4})
	if _, _, err = serializer.Unmarshal(wire.NewReader(bytes.NewReader(long))); err != binco.ErrWrongLength {
		t.Fatalf("Unmarshal of a longer array returned %v, want ErrWrongLength", err)
	}
}

func TestArrayEdgeCases(t *testing.T) {
	// A custom length codec replaces the default positive varint.
	rawLen := wpkgcodec.NewArraySerializer[[2]int, int](wpkgcodec.Varint.Int, &wpkgcodec.ArrayConfig[int]{LenSerializer: wpkgcodec.Scalar.Int})
	bs := directEncodeWire(t, rawLen, [2]int{1, 2})
	if len(bs) != wpkgcodec.Scalar.Int.Size(0)+2 || bs[0] != 2 {
		t.Fatalf("Marshal with a length codec = %v", bs)
	}
	got, n, err := rawLen.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
	if err != nil || n != len(bs) || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}

	// A zero-length array has no elements to decode.
	zero := wpkgcodec.NewArraySerializer[[0]int, int](wpkgcodec.Varint.Int, nil)
	zbs := directEncodeWire(t, zero, [0]int{})
	if len(zbs) != 1 || zbs[0] != 0 {
		t.Fatalf("Marshal of a zero-length array = %v", zbs)
	}
	if got, n, err := zero.Unmarshal(wire.NewReader(bytes.NewReader(zbs))); err != nil ||
		n != 1 || got != [0]int{} {
		t.Fatalf("Unmarshal of a zero-length array = (%v, %d, %v)", got, n, err)
	}

	// Skip applies the same length rule as Unmarshal: an array of another
	// length is rejected, not silently skipped.
	arr := wpkgcodec.NewArraySerializer[[3]int, int](wpkgcodec.Varint.Int, nil)
	abs := directEncodeWire(t, arr, [3]int{1, 2, 3})
	if n, err := arr.Skip(wire.NewReader(bytes.NewReader(abs))); err != nil || n != len(abs) {
		t.Fatalf("Skip = (%d, %v), want %d bytes", n, err, len(abs))
	}
	for _, length := range []int{2, 4} {
		other := directEncodeWire(t, wpkgcodec.NewArraySerializer[[2]int, int](wpkgcodec.Varint.Int, nil),
			[2]int{1, 2})
		if length == 4 {
			other = directEncodeWire(t, wpkgcodec.NewArraySerializer[[4]int, int](wpkgcodec.Varint.Int, nil),
				[4]int{1, 2, 3, 4})
		}
		if _, err := arr.Skip(wire.NewReader(bytes.NewReader(other))); !errors.Is(err, binco.ErrWrongLength) {
			t.Fatalf("Skip of a %d-element array = %v, want ErrWrongLength", length, err)
		}
	}
}

func TestValidArray(t *testing.T) {
	wantErr := errors.New("elem")
	serializer := wpkgcodec.NewArraySerializer[[2]int, int](wpkgcodec.Varint.Int,
		&wpkgcodec.ArrayConfig[int]{ElemValidator: binco.ValidatorFn[int](func(v int) error {
			if v < 0 {
				return wantErr
			}
			return nil
		})})
	if _, _, err := serializer.Unmarshal(wire.NewReader(bytes.NewReader(
		directEncodeWire(t, serializer, [2]int{-1, 1})))); !errors.Is(err, wantErr) {
		t.Fatalf("element validator returned %v, want %v", err, wantErr)
	}
	if got, _, err := serializer.Unmarshal(wire.NewReader(bytes.NewReader(
		directEncodeWire(t, serializer, [2]int{1, 2})))); err != nil || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %v)", got, err)
	}

	rawLen := wpkgcodec.NewArraySerializer[[2]int, int](wpkgcodec.Varint.Int,
		&wpkgcodec.ArrayConfig[int]{LenSerializer: wpkgcodec.Scalar.Int})
	bs := directEncodeWire(t, rawLen, [2]int{1, 2})
	if len(bs) != 10 || bs[0] != 2 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
}

// TestArraySerializerRejectsMismatchedTypes checks the construction-time type
// check: a non-array and an array of the wrong element type both panic.
func TestArraySerializerRejectsMismatchedTypes(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"not an array", func() { wpkgcodec.NewArraySerializer[int, int](wpkgcodec.Varint.Int, nil) }},
		{"wrong element", func() { wpkgcodec.NewArraySerializer[[2]int, string](wpkgcodec.Values.String, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, binco.ErrWrongArrayType) {
					t.Fatalf("panic value %v, want ErrWrongArrayType", err)
				}
			}()
			tc.call()
		})
	}
}

// TestArrayUnmarshalErrors covers the array decoder's early returns.
func TestArrayUnmarshalErrors(t *testing.T) {
	arrays := wpkgcodec.NewArraySerializer[[2]int, int](wpkgcodec.Varint.Int, nil)
	if _, _, err := arrays.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty wire = %v, want io.EOF", err)
	}

	// A signed length codec can produce a negative length.
	signed := wpkgcodec.NewArraySerializer[[2]int, int](wpkgcodec.Varint.Int,
		&wpkgcodec.ArrayConfig[int]{LenSerializer: wpkgcodec.Varint.Int})
	if _, _, err := signed.Unmarshal(bytes.NewReader([]byte{1})); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}

	// The built-in validator rejects a length that does not match the type.
	if _, _, err := arrays.Unmarshal(bytes.NewReader([]byte{1})); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("Unmarshal of a shorter array = %v, want ErrWrongLength", err)
	}

	// A matching length with no element bytes reports the element error.
	if _, _, err := arrays.Unmarshal(bytes.NewReader([]byte{2})); err == nil {
		t.Fatal("Unmarshal of a length without elements returned nil")
	}
}
