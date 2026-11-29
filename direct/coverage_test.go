package direct_test

import (
	"errors"
	"testing"
	"time"

	"github.com/malivvan/binco"
	arropts "github.com/malivvan/binco/config/array"
	bslopts "github.com/malivvan/binco/config/bytes"
	stropts "github.com/malivvan/binco/config/string"
	"github.com/malivvan/binco/direct"
	"github.com/malivvan/binco/varint"
)

// TestFixedWidth checks the bulk-path width every scalar and timestamp codec
// reports. It must agree with Size, or a slice copy would use the wrong stride.
func TestFixedWidth(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.FixedWidth
		want int
	}{
		{"Byte", direct.Byte, 1},
		{"Uint8", direct.Uint8, 1},
		{"Uint16", direct.Uint16, 2},
		{"Uint32", direct.Uint32, 4},
		{"Uint64", direct.Uint64, 8},
		{"Uint", direct.Uint, 8},
		{"Int8", direct.Int8, 1},
		{"Int16", direct.Int16, 2},
		{"Int32", direct.Int32, 4},
		{"Int64", direct.Int64, 8},
		{"Int", direct.Int, 8},
		{"TimeUnix", direct.TimeUnix, 8},
		{"TimeUnixMilli", direct.TimeUnixMilli, 8},
		{"TimeUnixMicro", direct.TimeUnixMicro, 8},
		{"TimeUnixNano", direct.TimeUnixNano, 8},
		{"TimeUnixUTC", direct.TimeUnixUTC, 8},
		{"TimeUnixMilliUTC", direct.TimeUnixMilliUTC, 8},
		{"TimeUnixMicroUTC", direct.TimeUnixMicroUTC, 8},
		{"TimeUnixNanoUTC", direct.TimeUnixNanoUTC, 8},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.s.FixedWidth(); got != tc.want {
				t.Fatalf("FixedWidth() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestTimeUnmarshalRejectsTruncatedInput checks the error return of the timestamp
// codecs before they convert anything.
func TestTimeUnmarshalRejectsTruncatedInput(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.Serializer[time.Time]
	}{
		{"TimeUnix", direct.TimeUnix},
		{"TimeUnixMilli", direct.TimeUnixMilli},
		{"TimeUnixMicro", direct.TimeUnixMicro},
		{"TimeUnixNano", direct.TimeUnixNano},
		{"TimeUnixUTC", direct.TimeUnixUTC},
		{"TimeUnixMilliUTC", direct.TimeUnixMilliUTC},
		{"TimeUnixMicroUTC", direct.TimeUnixMicroUTC},
		{"TimeUnixNanoUTC", direct.TimeUnixNanoUTC},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := tc.s.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
				t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
			}
		})
	}
}

// TestCheckedTextReportsATruncatedLength checks the validating string and blob
// codecs' error return for an empty input.
func TestCheckedTextReportsATruncatedLength(t *testing.T) {
	never := binco.ValidatorFn[int](func(int) error { return nil })
	text := direct.NewStringSerializer(stropts.WithLenValidator(never))
	blob := direct.NewByteSliceSerializer(bslopts.WithLenValidator(never))

	if _, _, err := text.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked string Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := blob.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked blob Unmarshal(nil) = %v, want ErrTruncated", err)
	}
}

// TestArrayUnmarshalErrors covers the array decoder's early returns: a missing
// length, a negative length, a mismatched length and the empty array.
func TestArrayUnmarshalErrors(t *testing.T) {
	arrays := direct.NewArraySerializer[[2]int, int](varint.Int)
	if _, _, err := arrays.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := arrays.Unmarshal(binco.Encode(varint.PositiveInt, 1)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("Unmarshal of a shorter array = %v, want ErrWrongLength", err)
	}

	// A signed length codec can produce a negative length; the array codec must
	// reject it before reading anything.
	signed := direct.NewArraySerializer[[2]int, int](varint.Int,
		arropts.WithLenSerializer[int](varint.Int))
	if _, _, err := signed.Unmarshal(binco.Encode(varint.Int, -1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}

	// The empty array accepts exactly the zero length, and its built-in length
	// validator rejects anything else.
	empty := direct.NewArraySerializer[[0]int, int](varint.Int)
	if _, n, err := empty.Unmarshal(binco.Encode(varint.PositiveInt, 0)); err != nil || n != 1 {
		t.Fatalf("Unmarshal of an empty array = (%d, %v)", n, err)
	}
	if _, _, err := empty.Unmarshal(binco.Encode(varint.PositiveInt, 1)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("Unmarshal of a non-empty payload into [0]int = %v, want ErrWrongLength", err)
	}
}

func TestDirectBudget(t *testing.T) {
	s := direct.String
	bs := binco.Encode(s, "hello")
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("string DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(s, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("string SkipBudget: %v", err)
	}
	checked := direct.NewStringSerializer(stropts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, err := binco.DecodeBudget(checked, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked string DecodeBudget: %v", err)
	}
	blob := direct.ByteSlice
	bbs := binco.Encode(blob, []byte("hello"))
	if _, err := binco.DecodeBudget(blob, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(blob, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob SkipBudget: %v", err)
	}
	checkedBlob := direct.NewByteSliceSerializer(bslopts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, err := binco.DecodeBudget(checkedBlob, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob DecodeBudget: %v", err)
	}
	arr := direct.NewArraySerializer[[2]int, int](varint.Int)
	abs := binco.Encode(arr, [2]int{1, 2})
	if _, err := binco.DecodeBudget(arr, abs, binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(arr, abs, binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array SkipBudget: %v", err)
	}
}

func TestDirectBudgetErrors(t *testing.T) {
	bs := binco.Encode(direct.String, "hello")
	if _, err := binco.DecodeBudget(direct.String, bs, binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("string over = %v", err)
	}
	if _, err := binco.DecodeBudget(direct.String, bs[:1], binco.NewBudget(10, 0)); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("string truncated = %v", err)
	}
	arr := direct.NewArraySerializer[[2]int, int](varint.Int)
	abs := binco.Encode(arr, [2]int{1, 2})
	if _, err := binco.DecodeBudget(arr, abs, binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("array over = %v", err)
	}
}

type skipErrorSerializer struct{}

func (skipErrorSerializer) Marshal(int, []byte) int { return 0 }
func (skipErrorSerializer) Unmarshal([]byte) (int, int, error) {
	return 0, 0, nil
}
func (skipErrorSerializer) Size(int) int { return 0 }
func (skipErrorSerializer) Skip([]byte) (int, error) {
	return 0, errors.New("skip")
}

func TestDirectBudgetBranchCoverage(t *testing.T) {
	bad := binco.ValidatorFn[int](func(int) error { return errors.New("bad") })
	negText := direct.NewStringSerializer(stropts.WithLenSerializer(negativeLenSerializer{}))
	if _, err := binco.DecodeBudget(negText, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative text = %v", err)
	}
	if _, err := binco.SkipBudget(negText, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative text skip = %v", err)
	}
	checkedText := direct.NewStringSerializer(stropts.WithLenValidator(bad))
	textBS := binco.Encode(direct.String, "x")
	if _, err := binco.DecodeBudget(checkedText, textBS, binco.NewBudget(0, 0)); !errors.Is(err, errors.New("bad")) && err == nil {
		t.Fatal("validator error not returned")
	}
	emptyText := binco.Encode(direct.String, "")
	if _, err := binco.DecodeBudget(direct.String, emptyText, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty text: %v", err)
	}
	negBlob := direct.NewByteSliceSerializer(bslopts.WithLenSerializer(negativeLenSerializer{}))
	if _, err := binco.DecodeBudget(negBlob, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative blob = %v", err)
	}
	if _, err := binco.SkipBudget(negBlob, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative blob skip = %v", err)
	}
	checkedBlob := direct.NewByteSliceSerializer(bslopts.WithLenValidator(bad))
	if _, err := binco.DecodeBudget(checkedBlob, binco.Encode(direct.ByteSlice, []byte("x")), binco.NewBudget(0, 0)); err == nil {
		t.Fatal("blob validator error not returned")
	}
	if _, err := binco.DecodeBudget(direct.ByteSlice, binco.Encode(direct.ByteSlice, nil), binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty blob: %v", err)
	}

	negArray := direct.NewArraySerializer[[2]int, int](varint.Int, arropts.WithLenSerializer[int](negativeLenSerializer{}))
	if _, err := binco.DecodeBudget(negArray, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative array = %v", err)
	}
	if _, err := binco.SkipBudget(negArray, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative array skip = %v", err)
	}
	array := direct.NewArraySerializer[[2]int, int](varint.Int)
	wrongLen := make([]byte, 1)
	varint.PositiveInt.Marshal(1, wrongLen)
	if _, err := binco.DecodeBudget(array, wrongLen, binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("wrong array length = %v", err)
	}
	if _, err := binco.SkipBudget(array, wrongLen, binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("wrong array skip length = %v", err)
	}
	badElems := direct.NewArraySerializer[[2]int, int](varint.Int, arropts.WithElemValidator[int](binco.ValidatorFn[int](func(int) error { return errors.New("elem") })))
	if _, err := binco.DecodeBudget(badElems, binco.Encode(array, [2]int{1, 2}), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array element validator error not returned")
	}
	emptyArray := direct.NewArraySerializer[[0]int, int](varint.Int)
	if _, err := binco.DecodeBudget(emptyArray, binco.Encode(emptyArray, [0]int{}), binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty array: %v", err)
	}
	skipErr := direct.NewArraySerializer[[2]int, int](skipErrorSerializer{})
	if _, err := binco.SkipBudget(skipErr, make([]byte, 1), binco.NewBudget(0, 2)); err == nil {
		t.Fatal("array skip error not returned")
	}
}

type errorLenSerializer struct{}

func (errorLenSerializer) Marshal(int, []byte) int { return 1 }
func (errorLenSerializer) Unmarshal([]byte) (int, int, error) {
	return 0, 0, errors.New("len")
}
func (errorLenSerializer) Size(int) int             { return 1 }
func (errorLenSerializer) Skip([]byte) (int, error) { return 0, errors.New("len") }

func TestDirectBudgetLengthErrors(t *testing.T) {
	text := direct.NewStringSerializer(stropts.WithLenSerializer(errorLenSerializer{}))
	if _, err := binco.DecodeBudget(text, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("text length error not returned")
	}
	if _, err := binco.SkipBudget(text, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("text skip length error not returned")
	}
	blob := direct.NewByteSliceSerializer(bslopts.WithLenSerializer(errorLenSerializer{}))
	if _, err := binco.DecodeBudget(blob, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("blob length error not returned")
	}
	if _, err := binco.SkipBudget(blob, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("blob skip length error not returned")
	}
	arr := direct.NewArraySerializer[[2]int, int](varint.Int, arropts.WithLenSerializer[int](errorLenSerializer{}))
	if _, err := binco.DecodeBudget(arr, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("array length error not returned")
	}
	if _, err := binco.SkipBudget(arr, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("array skip length error not returned")
	}

	normal := direct.NewArraySerializer[[2]int, int](varint.Int)
	valid := binco.Encode(normal, [2]int{1, 2})
	if _, err := normal.Skip(valid[:0]); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("array Skip truncated = %v", err)
	}
	neg := direct.NewArraySerializer[[2]int, int](varint.Int, arropts.WithLenSerializer[int](negativeLenSerializer{}))
	if _, err := neg.Skip([]byte{0}); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("array Skip negative = %v", err)
	}
	if _, _, err := binco.UnmarshalBudget(neg, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("array UnmarshalBudget negative = %v", err)
	}
	badElems := direct.NewArraySerializer[[2]int, int](varint.Int, arropts.WithElemValidator[int](binco.ValidatorFn[int](func(int) error { return errors.New("elem") })))
	if _, _, err := badElems.Unmarshal(valid); err == nil {
		t.Fatal("array element validator error not returned")
	}
	skipErr := direct.NewArraySerializer[[2]int, int](skipErrorSerializer{})
	if _, err := skipErr.Skip([]byte{2, 0, 0}); err == nil {
		t.Fatal("array element skip error not returned")
	}
}
