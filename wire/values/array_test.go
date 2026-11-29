package values_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
	wscalar "github.com/malivvan/binco/wire/scalar"
	wvalues "github.com/malivvan/binco/wire/values"
	wvarint "github.com/malivvan/binco/wire/varint"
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
	serializer := wvalues.NewArraySerializer[[3]int, int](wvarint.Int)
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

	sliceSerializer := wvalues.NewSliceSerializer(wvarint.Int)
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
	rawLen := wvalues.NewArraySerializer[[2]int, int](wvarint.Int, wvalues.WithArrayLenSerializer[int](wscalar.Int))
	bs := directEncodeWire(t, rawLen, [2]int{1, 2})
	if len(bs) != wscalar.Int.Size(0)+2 || bs[0] != 2 {
		t.Fatalf("Marshal with a length codec = %v", bs)
	}
	got, n, err := rawLen.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
	if err != nil || n != len(bs) || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}

	// A zero-length array has no elements to decode.
	zero := wvalues.NewArraySerializer[[0]int, int](wvarint.Int)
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
	arr := wvalues.NewArraySerializer[[3]int, int](wvarint.Int)
	abs := directEncodeWire(t, arr, [3]int{1, 2, 3})
	if n, err := arr.Skip(wire.NewReader(bytes.NewReader(abs))); err != nil || n != len(abs) {
		t.Fatalf("Skip = (%d, %v), want %d bytes", n, err, len(abs))
	}
	for _, length := range []int{2, 4} {
		other := directEncodeWire(t, wvalues.NewArraySerializer[[2]int, int](wvarint.Int),
			[2]int{1, 2})
		if length == 4 {
			other = directEncodeWire(t, wvalues.NewArraySerializer[[4]int, int](wvarint.Int),
				[4]int{1, 2, 3, 4})
		}
		if _, err := arr.Skip(wire.NewReader(bytes.NewReader(other))); !errors.Is(err, binco.ErrWrongLength) {
			t.Fatalf("Skip of a %d-element array = %v, want ErrWrongLength", length, err)
		}
	}
}

func TestValidArray(t *testing.T) {
	wantErr := errors.New("elem")
	serializer := wvalues.NewArraySerializer[[2]int, int](wvarint.Int,
		wvalues.WithArrayElemValidator[int](binco.ValidatorFn[int](func(v int) error {
			if v < 0 {
				return wantErr
			}
			return nil
		})))
	if _, _, err := serializer.Unmarshal(wire.NewReader(bytes.NewReader(
		directEncodeWire(t, serializer, [2]int{-1, 1})))); !errors.Is(err, wantErr) {
		t.Fatalf("element validator returned %v, want %v", err, wantErr)
	}
	if got, _, err := serializer.Unmarshal(wire.NewReader(bytes.NewReader(
		directEncodeWire(t, serializer, [2]int{1, 2})))); err != nil || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %v)", got, err)
	}

	rawLen := wvalues.NewArraySerializer[[2]int, int](wvarint.Int,
		wvalues.WithArrayLenSerializer[int](wscalar.Int))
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
		{"not an array", func() { wvalues.NewArraySerializer[int, int](wvarint.Int) }},
		{"wrong element", func() { wvalues.NewArraySerializer[[2]int, string](wvalues.String) }},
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
	arrays := wvalues.NewArraySerializer[[2]int, int](wvarint.Int)
	if _, _, err := arrays.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty wire = %v, want io.EOF", err)
	}

	// A signed length codec can produce a negative length.
	signed := wvalues.NewArraySerializer[[2]int, int](wvarint.Int,
		wvalues.WithArrayLenSerializer[int](wvarint.Int))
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

// directNegLen decodes a negative length, for the early-return paths.
type directNegLen struct{}

func (directNegLen) Marshal(int, wire.Writer) (int, error) { return 1, nil }
func (directNegLen) Unmarshal(wire.Reader) (int, int, error) {
	return -1, 1, nil
}
func (directNegLen) Size(int) int                  { return 1 }
func (directNegLen) Skip(wire.Reader) (int, error) { return 1, nil }

// directSkipErr reports an error from Skip.
type directSkipErr struct{}

func (directSkipErr) Marshal(int, wire.Writer) (int, error) { return 0, nil }
func (directSkipErr) Unmarshal(wire.Reader) (int, int, error) {
	return 0, 0, nil
}
func (directSkipErr) Size(int) int { return 0 }
func (directSkipErr) Skip(wire.Reader) (int, error) {
	return 0, errors.New("skip")
}

// directErrLen decodes a length with an error.
type directErrLen struct{}

func (directErrLen) Marshal(int, wire.Writer) (int, error) { return 1, nil }
func (directErrLen) Unmarshal(wire.Reader) (int, int, error) {
	return 0, 0, errors.New("len")
}
func (directErrLen) Size(int) int                  { return 1 }
func (directErrLen) Skip(wire.Reader) (int, error) { return 0, errors.New("len") }

func TestArrayBudget(t *testing.T) {
	var buf bytes.Buffer
	arr := wvalues.NewArraySerializer[[2]int, int](wvarint.Int)
	if _, err := wire.Encode(arr, &buf, [2]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(arr, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(arr, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array SkipBudget: %v", err)
	}
	if _, _, err := wire.UnmarshalBudget(arr, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("array over budget = %v", err)
	}
}

func TestArrayBudgetBranches(t *testing.T) {
	negArray := wvalues.NewArraySerializer[[2]int, int](wvarint.Int, wvalues.WithArrayLenSerializer[int](directNegLen{}))
	if _, _, err := wire.UnmarshalBudget(negArray, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative array = %v", err)
	}
	if _, err := wire.SkipBudget(negArray, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative array skip = %v", err)
	}
	array := wvalues.NewArraySerializer[[2]int, int](wvarint.Int)
	var wrongLen bytes.Buffer
	if _, err := wvarint.PositiveInt.Marshal(1, &wrongLen); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(array, wire.NewReader(bytes.NewReader(wrongLen.Bytes())), binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("wrong length = %v", err)
	}
	if _, err := wire.SkipBudget(array, wire.NewReader(bytes.NewReader(wrongLen.Bytes())), binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("wrong length skip = %v", err)
	}
	badElems := wvalues.NewArraySerializer[[2]int, int](wvarint.Int, wvalues.WithArrayElemValidator[int](binco.ValidatorFn[int](func(int) error { return errors.New("elem") })))
	var arrBuf bytes.Buffer
	if _, err := wire.Encode(array, &arrBuf, [2]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(badElems, wire.NewReader(bytes.NewReader(arrBuf.Bytes())), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array elem validator error not returned")
	}
	empty := wvalues.NewArraySerializer[[0]int, int](wvarint.Int)
	var emptyArr bytes.Buffer
	if _, err := wire.Encode(empty, &emptyArr, [0]int{}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(empty, wire.NewReader(bytes.NewReader(emptyArr.Bytes())), binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty array: %v", err)
	}
	skipError := wvalues.NewArraySerializer[[2]int, int](directSkipErr{})
	if _, err := wire.SkipBudget(skipError, wire.NewReader(bytes.NewReader([]byte{2, 0, 0})), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array skip error not returned")
	}
}

func TestArrayBudgetLengthErrors(t *testing.T) {
	arr := wvalues.NewArraySerializer[[2]int, int](wvarint.Int, wvalues.WithArrayLenSerializer[int](directErrLen{}))
	if _, _, err := wire.UnmarshalBudget(arr, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); err == nil {
		t.Fatal("array length error not returned")
	}
	if _, err := wire.SkipBudget(arr, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); err == nil {
		t.Fatal("array skip length error not returned")
	}
	normal := wvalues.NewArraySerializer[[2]int, int](wvarint.Int)
	var buf bytes.Buffer
	if _, err := wire.Encode(normal, &buf, [2]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := normal.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()[:1]))); err == nil {
		t.Fatal("array Skip truncated accepted")
	}
	neg := wvalues.NewArraySerializer[[2]int, int](wvarint.Int, wvalues.WithArrayLenSerializer[int](directNegLen{}))
	if _, err := neg.Skip(wire.NewReader(bytes.NewReader([]byte{0}))); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("array Skip negative = %v", err)
	}
	badElems := wvalues.NewArraySerializer[[2]int, int](wvarint.Int, wvalues.WithArrayElemValidator[int](binco.ValidatorFn[int](func(int) error { return errors.New("elem") })))
	if _, _, err := wire.UnmarshalBudget(badElems, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array element validator error not returned")
	}
	if _, err := wire.SkipBudget(wvalues.NewArraySerializer[[2]int, int](directSkipErr{}), wire.NewReader(bytes.NewReader([]byte{2, 0, 0})), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array element skip error not returned")
	}
}
