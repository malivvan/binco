package values_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	sscalar "github.com/malivvan/binco/stream/scalar"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
)

// directEncodeStream encodes v and checks the size contract.
func directEncodeStream[T any](t *testing.T, s stream.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	n, err := s.Marshal(v, stream.NewWriter(&buf))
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
	serializer := svalues.NewArraySerializer[[3]int, int](svarint.Int, nil)
	v := [3]int{1, 2, 3}
	bs := directEncodeStream(t, serializer, v)
	if want := []byte{3, 2, 4, 6}; !bytes.Equal(bs, want) {
		t.Fatalf("Marshal = %v, want %v", bs, want)
	}
	got, n, err := serializer.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
	if err != nil || n != len(bs) || got != v {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if n, err = serializer.Skip(stream.NewReader(bytes.NewReader(bs))); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v), want %d bytes", n, err, len(bs))
	}

	sliceSerializer := svalues.NewSliceSerializer(svarint.Int, nil)
	short := directEncodeStream(t, sliceSerializer, []int{1, 2})
	if _, _, err = serializer.Unmarshal(stream.NewReader(bytes.NewReader(short))); err != binco.ErrWrongLength {
		t.Fatalf("Unmarshal of a shorter array returned %v, want ErrWrongLength", err)
	}
	long := directEncodeStream(t, sliceSerializer, []int{1, 2, 3, 4})
	if _, _, err = serializer.Unmarshal(stream.NewReader(bytes.NewReader(long))); err != binco.ErrWrongLength {
		t.Fatalf("Unmarshal of a longer array returned %v, want ErrWrongLength", err)
	}
}

func TestArrayEdgeCases(t *testing.T) {
	// A custom length codec replaces the default positive varint.
	rawLen := svalues.NewArraySerializer[[2]int, int](svarint.Int, &svalues.ArrayConfig[int]{LenSerializer: sscalar.Int})
	bs := directEncodeStream(t, rawLen, [2]int{1, 2})
	if len(bs) != sscalar.Int.Size(0)+2 || bs[0] != 2 {
		t.Fatalf("Marshal with a length codec = %v", bs)
	}
	got, n, err := rawLen.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
	if err != nil || n != len(bs) || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}

	// A zero-length array has no elements to decode.
	zero := svalues.NewArraySerializer[[0]int, int](svarint.Int, nil)
	zbs := directEncodeStream(t, zero, [0]int{})
	if len(zbs) != 1 || zbs[0] != 0 {
		t.Fatalf("Marshal of a zero-length array = %v", zbs)
	}
	if got, n, err := zero.Unmarshal(stream.NewReader(bytes.NewReader(zbs))); err != nil ||
		n != 1 || got != [0]int{} {
		t.Fatalf("Unmarshal of a zero-length array = (%v, %d, %v)", got, n, err)
	}

	// Skip applies the same length rule as Unmarshal: an array of another
	// length is rejected, not silently skipped.
	arr := svalues.NewArraySerializer[[3]int, int](svarint.Int, nil)
	abs := directEncodeStream(t, arr, [3]int{1, 2, 3})
	if n, err := arr.Skip(stream.NewReader(bytes.NewReader(abs))); err != nil || n != len(abs) {
		t.Fatalf("Skip = (%d, %v), want %d bytes", n, err, len(abs))
	}
	for _, length := range []int{2, 4} {
		other := directEncodeStream(t, svalues.NewArraySerializer[[2]int, int](svarint.Int, nil),
			[2]int{1, 2})
		if length == 4 {
			other = directEncodeStream(t, svalues.NewArraySerializer[[4]int, int](svarint.Int, nil),
				[4]int{1, 2, 3, 4})
		}
		if _, err := arr.Skip(stream.NewReader(bytes.NewReader(other))); !errors.Is(err, binco.ErrWrongLength) {
			t.Fatalf("Skip of a %d-element array = %v, want ErrWrongLength", length, err)
		}
	}
}

func TestValidArray(t *testing.T) {
	wantErr := errors.New("elem")
	serializer := svalues.NewArraySerializer[[2]int, int](svarint.Int,
		&svalues.ArrayConfig[int]{ElemValidator: binco.ValidatorFn[int](func(v int) error {
			if v < 0 {
				return wantErr
			}
			return nil
		})})
	if _, _, err := serializer.Unmarshal(stream.NewReader(bytes.NewReader(
		directEncodeStream(t, serializer, [2]int{-1, 1})))); !errors.Is(err, wantErr) {
		t.Fatalf("element validator returned %v, want %v", err, wantErr)
	}
	if got, _, err := serializer.Unmarshal(stream.NewReader(bytes.NewReader(
		directEncodeStream(t, serializer, [2]int{1, 2})))); err != nil || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %v)", got, err)
	}

	rawLen := svalues.NewArraySerializer[[2]int, int](svarint.Int,
		&svalues.ArrayConfig[int]{LenSerializer: sscalar.Int})
	bs := directEncodeStream(t, rawLen, [2]int{1, 2})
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
		{"not an array", func() { svalues.NewArraySerializer[int, int](svarint.Int, nil) }},
		{"wrong element", func() { svalues.NewArraySerializer[[2]int, string](svalues.String, nil) }},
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
	arrays := svalues.NewArraySerializer[[2]int, int](svarint.Int, nil)
	if _, _, err := arrays.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream = %v, want io.EOF", err)
	}

	// A signed length codec can produce a negative length.
	signed := svalues.NewArraySerializer[[2]int, int](svarint.Int,
		&svalues.ArrayConfig[int]{LenSerializer: svarint.Int})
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

func (directNegLen) Marshal(int, stream.Writer) (int, error) { return 1, nil }
func (directNegLen) Unmarshal(stream.Reader) (int, int, error) {
	return -1, 1, nil
}
func (directNegLen) Size(int) int                    { return 1 }
func (directNegLen) Skip(stream.Reader) (int, error) { return 1, nil }

// directSkipErr reports an error from Skip.
type directSkipErr struct{}

func (directSkipErr) Marshal(int, stream.Writer) (int, error) { return 0, nil }
func (directSkipErr) Unmarshal(stream.Reader) (int, int, error) {
	return 0, 0, nil
}
func (directSkipErr) Size(int) int { return 0 }
func (directSkipErr) Skip(stream.Reader) (int, error) {
	return 0, errors.New("skip")
}

// directErrLen decodes a length with an error.
type directErrLen struct{}

func (directErrLen) Marshal(int, stream.Writer) (int, error) { return 1, nil }
func (directErrLen) Unmarshal(stream.Reader) (int, int, error) {
	return 0, 0, errors.New("len")
}
func (directErrLen) Size(int) int                    { return 1 }
func (directErrLen) Skip(stream.Reader) (int, error) { return 0, errors.New("len") }

func TestArrayBudget(t *testing.T) {
	var buf bytes.Buffer
	arr := svalues.NewArraySerializer[[2]int, int](svarint.Int, nil)
	if _, err := stream.Encode(arr, &buf, [2]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(arr, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array UnmarshalBudget: %v", err)
	}
	if _, err := stream.SkipBudget(arr, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array SkipBudget: %v", err)
	}
	if _, _, err := stream.UnmarshalBudget(arr, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("array over budget = %v", err)
	}
}

func TestArrayBudgetBranches(t *testing.T) {
	negArray := svalues.NewArraySerializer[[2]int, int](svarint.Int, &svalues.ArrayConfig[int]{LenSerializer: directNegLen{}})
	if _, _, err := stream.UnmarshalBudget(negArray, stream.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative array = %v", err)
	}
	if _, err := stream.SkipBudget(negArray, stream.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative array skip = %v", err)
	}
	array := svalues.NewArraySerializer[[2]int, int](svarint.Int, nil)
	var wrongLen bytes.Buffer
	if _, err := svarint.PositiveInt.Marshal(1, &wrongLen); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(array, stream.NewReader(bytes.NewReader(wrongLen.Bytes())), binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("wrong length = %v", err)
	}
	if _, err := stream.SkipBudget(array, stream.NewReader(bytes.NewReader(wrongLen.Bytes())), binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("wrong length skip = %v", err)
	}
	badElems := svalues.NewArraySerializer[[2]int, int](svarint.Int, &svalues.ArrayConfig[int]{ElemValidator: binco.ValidatorFn[int](func(int) error { return errors.New("elem") })})
	var arrBuf bytes.Buffer
	if _, err := stream.Encode(array, &arrBuf, [2]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(badElems, stream.NewReader(bytes.NewReader(arrBuf.Bytes())), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array elem validator error not returned")
	}
	empty := svalues.NewArraySerializer[[0]int, int](svarint.Int, nil)
	var emptyArr bytes.Buffer
	if _, err := stream.Encode(empty, &emptyArr, [0]int{}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(empty, stream.NewReader(bytes.NewReader(emptyArr.Bytes())), binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty array: %v", err)
	}
	skipError := svalues.NewArraySerializer[[2]int, int](directSkipErr{}, nil)
	if _, err := stream.SkipBudget(skipError, stream.NewReader(bytes.NewReader([]byte{2, 0, 0})), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array skip error not returned")
	}
}

func TestArrayBudgetLengthErrors(t *testing.T) {
	arr := svalues.NewArraySerializer[[2]int, int](svarint.Int, &svalues.ArrayConfig[int]{LenSerializer: directErrLen{}})
	if _, _, err := stream.UnmarshalBudget(arr, stream.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); err == nil {
		t.Fatal("array length error not returned")
	}
	if _, err := stream.SkipBudget(arr, stream.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); err == nil {
		t.Fatal("array skip length error not returned")
	}
	normal := svalues.NewArraySerializer[[2]int, int](svarint.Int, nil)
	var buf bytes.Buffer
	if _, err := stream.Encode(normal, &buf, [2]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := normal.Skip(stream.NewReader(bytes.NewReader(buf.Bytes()[:1]))); err == nil {
		t.Fatal("array Skip truncated accepted")
	}
	neg := svalues.NewArraySerializer[[2]int, int](svarint.Int, &svalues.ArrayConfig[int]{LenSerializer: directNegLen{}})
	if _, err := neg.Skip(stream.NewReader(bytes.NewReader([]byte{0}))); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("array Skip negative = %v", err)
	}
	badElems := svalues.NewArraySerializer[[2]int, int](svarint.Int, &svalues.ArrayConfig[int]{ElemValidator: binco.ValidatorFn[int](func(int) error { return errors.New("elem") })})
	if _, _, err := stream.UnmarshalBudget(badElems, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array element validator error not returned")
	}
	if _, err := stream.SkipBudget(svalues.NewArraySerializer[[2]int, int](directSkipErr{}, nil), stream.NewReader(bytes.NewReader([]byte{2, 0, 0})), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array element skip error not returned")
	}
}
