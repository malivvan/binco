package values_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
)

func TestArray(t *testing.T) {
	serializer := values.NewArraySerializer[[3]int, int](varint.Int, nil)
	v := [3]int{1, 2, 3}
	bs := binco.Encode(serializer, v)
	if want := []byte{3, 2, 4, 6}; !reflect.DeepEqual(bs, want) {
		t.Fatalf("Marshal = %v, want %v", bs, want)
	}
	if len(bs) != serializer.Size(v) {
		t.Fatalf("Size = %d, Marshal wrote %d", serializer.Size(v), len(bs))
	}
	got, n, err := serializer.Unmarshal(bs)
	if err != nil || n != len(bs) || got != v {
		t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
	}
	if n, err = serializer.Skip(bs); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	sliceSerializer := values.NewSliceSerializer(varint.Int, nil)
	short := binco.Encode(sliceSerializer, []int{1, 2})
	if _, _, err = serializer.Unmarshal(short); err != binco.ErrWrongLength {
		t.Fatalf("Unmarshal of a shorter array returned %v, want ErrWrongLength", err)
	}

	long := binco.Encode(sliceSerializer, []int{1, 2, 3, 4})
	if _, _, err = serializer.Unmarshal(long); err != binco.ErrWrongLength {
		t.Fatalf("Unmarshal of a longer array returned %v, want ErrWrongLength", err)
	}

	// Skip must apply the same length rule as Unmarshal: an array of another
	// length is not silently skipped.
	if _, err = serializer.Skip(short); err != binco.ErrWrongLength {
		t.Fatalf("Skip of a shorter array returned %v, want ErrWrongLength", err)
	}
	if _, err = serializer.Skip(long); err != binco.ErrWrongLength {
		t.Fatalf("Skip of a longer array returned %v, want ErrWrongLength", err)
	}

	zero := values.NewArraySerializer[[0]int, int](varint.Int, nil)
	zbs := binco.Encode(zero, [0]int{})
	if !reflect.DeepEqual(zbs, []byte{0}) {
		t.Fatalf("Marshal of a zero-length array = %v", zbs)
	}
	if _, _, err = zero.Unmarshal(zbs); err != nil {
		t.Fatalf("Unmarshal of a zero-length array: %v", err)
	}
}

func TestValidArray(t *testing.T) {
	wantErr := errors.New("elem")
	serializer := values.NewArraySerializer[[2]int, int](varint.Int,
		&values.ArrayConfig[int]{ElemValidator: binco.ValidatorFn[int](func(v int) error {
			if v < 0 {
				return wantErr
			}
			return nil
		})})
	if _, _, err := serializer.Unmarshal(binco.Encode(serializer, [2]int{-1, 1})); !errors.Is(err, wantErr) {
		t.Fatalf("element validator returned %v", err)
	}
	if got, err := binco.Decode(serializer, binco.Encode(serializer, [2]int{1, 2})); err != nil || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %v)", got, err)
	}

	rawSerializer := values.NewArraySerializer[[2]int, int](varint.Int,
		&values.ArrayConfig[int]{LenSerializer: scalar.Int})
	bs := binco.Encode(rawSerializer, [2]int{1, 2})
	if len(bs) != 10 || bs[0] != 2 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
}

func TestArrayWithLengthSerializer(t *testing.T) {
	serializer := values.NewArraySerializer[[2]int, int](varint.Int, &values.ArrayConfig[int]{LenSerializer: scalar.Int})
	bs := binco.Encode(serializer, [2]int{1, 2})
	if len(bs) != 10 || bs[0] != 2 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
	if got, err := binco.Decode(serializer, bs); err != nil || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %v)", got, err)
	}
}

// TestArraySerializerRejectsMismatchedTypes covers the construction-time type
// check: without it a mismatched pair read and wrote out of bounds through
// unsafe.
func TestArraySerializerRejectsMismatchedTypes(t *testing.T) {
	tests := []struct {
		name string
		fn   func()
	}{
		{"not an array", func() { values.NewArraySerializer[int32, int64](scalar.Int64, nil) }},
		{"wrong element type", func() { values.NewArraySerializer[[4]int32, int64](scalar.Int64, nil) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatal("NewArraySerializer accepted mismatched type parameters")
				}
				err, ok := r.(error)
				if !ok || !errors.Is(err, binco.ErrWrongArrayType) {
					t.Fatalf("panic value %v, want ErrWrongArrayType", r)
				}
			}()
			tc.fn()
		})
	}
}

// TestArrayUnmarshalErrors covers the array decoder's early returns: a missing
// length, a negative length, a mismatched length and the empty array.
func TestArrayUnmarshalErrors(t *testing.T) {
	arrays := values.NewArraySerializer[[2]int, int](varint.Int, nil)
	if _, _, err := arrays.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := arrays.Unmarshal(binco.Encode(varint.PositiveInt, 1)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("Unmarshal of a shorter array = %v, want ErrWrongLength", err)
	}

	// A signed length codec can produce a negative length; the array codec must
	// reject it before reading anything.
	signed := values.NewArraySerializer[[2]int, int](varint.Int,
		&values.ArrayConfig[int]{LenSerializer: varint.Int})
	if _, _, err := signed.Unmarshal(binco.Encode(varint.Int, -1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}

	// The empty array accepts exactly the zero length, and its built-in length
	// validator rejects anything else.
	empty := values.NewArraySerializer[[0]int, int](varint.Int, nil)
	if _, n, err := empty.Unmarshal(binco.Encode(varint.PositiveInt, 0)); err != nil || n != 1 {
		t.Fatalf("Unmarshal of an empty array = (%d, %v)", n, err)
	}
	if _, _, err := empty.Unmarshal(binco.Encode(varint.PositiveInt, 1)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("Unmarshal of a non-empty payload into [0]int = %v, want ErrWrongLength", err)
	}
	if _, err := empty.Skip(binco.Encode(varint.PositiveInt, 1)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("Skip of a non-empty payload into [0]int = %v, want ErrWrongLength", err)
	}
}

func TestArrayBudget(t *testing.T) {
	arr := values.NewArraySerializer[[2]int, int](varint.Int, nil)
	abs := binco.Encode(arr, [2]int{1, 2})
	if _, err := binco.DecodeBudget(arr, abs, binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(arr, abs, binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array SkipBudget: %v", err)
	}
	if _, err := binco.DecodeBudget(arr, abs, binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("array over = %v", err)
	}
}

func TestArrayBudgetBranches(t *testing.T) {
	negArray := values.NewArraySerializer[[2]int, int](varint.Int, &values.ArrayConfig[int]{LenSerializer: negativeLenSerializer{}})
	if _, err := binco.DecodeBudget(negArray, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative array = %v", err)
	}
	if _, err := binco.SkipBudget(negArray, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative array skip = %v", err)
	}
	array := values.NewArraySerializer[[2]int, int](varint.Int, nil)
	wrongLen := make([]byte, 1)
	varint.PositiveInt.Marshal(1, wrongLen)
	if _, err := binco.DecodeBudget(array, wrongLen, binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("wrong array length = %v", err)
	}
	if _, err := binco.SkipBudget(array, wrongLen, binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("wrong array skip length = %v", err)
	}
	badElems := values.NewArraySerializer[[2]int, int](varint.Int, &values.ArrayConfig[int]{ElemValidator: binco.ValidatorFn[int](func(int) error { return errors.New("elem") })})
	if _, err := binco.DecodeBudget(badElems, binco.Encode(array, [2]int{1, 2}), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array element validator error not returned")
	}
	emptyArray := values.NewArraySerializer[[0]int, int](varint.Int, nil)
	if _, err := binco.DecodeBudget(emptyArray, binco.Encode(emptyArray, [0]int{}), binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty array: %v", err)
	}
	skipErr := values.NewArraySerializer[[2]int, int](skipErrorSerializer{}, nil)
	if _, err := binco.SkipBudget(skipErr, make([]byte, 1), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array skip error not returned")
	}
}

func TestArrayLengthErrors(t *testing.T) {
	arr := values.NewArraySerializer[[2]int, int](varint.Int, &values.ArrayConfig[int]{LenSerializer: lengthErrorSerializer{}})
	if _, err := binco.DecodeBudget(arr, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("array length error not returned")
	}
	if _, err := binco.SkipBudget(arr, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("array skip length error not returned")
	}

	normal := values.NewArraySerializer[[2]int, int](varint.Int, nil)
	valid := binco.Encode(normal, [2]int{1, 2})
	if _, err := normal.Skip(valid[:0]); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("array Skip truncated = %v", err)
	}
	neg := values.NewArraySerializer[[2]int, int](varint.Int, &values.ArrayConfig[int]{LenSerializer: negativeLenSerializer{}})
	if _, err := neg.Skip([]byte{0}); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("array Skip negative = %v", err)
	}
	if _, _, err := binco.UnmarshalBudget(neg, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("array UnmarshalBudget negative = %v", err)
	}
	badElems := values.NewArraySerializer[[2]int, int](varint.Int, &values.ArrayConfig[int]{ElemValidator: binco.ValidatorFn[int](func(int) error { return errors.New("elem") })})
	if _, _, err := badElems.Unmarshal(valid); err == nil {
		t.Fatal("array element validator error not returned")
	}
	skipErr := values.NewArraySerializer[[2]int, int](skipErrorSerializer{}, nil)
	if _, err := skipErr.Skip([]byte{2, 0, 0}); err == nil {
		t.Fatal("array element skip error not returned")
	}
}

// skipErrorSerializer reports an error from Skip, for the array skip paths.
type skipErrorSerializer struct{}

func (skipErrorSerializer) Marshal(int, []byte) int { return 0 }
func (skipErrorSerializer) Unmarshal([]byte) (int, int, error) {
	return 0, 0, nil
}
func (skipErrorSerializer) Size(int) int { return 0 }
func (skipErrorSerializer) Skip([]byte) (int, error) {
	return 1, errors.New("skip")
}
