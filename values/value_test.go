package values_test

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func BenchmarkSliceMarshalFixedWidth(b *testing.B) {
	serializer := values.NewSliceSerializer(scalar.Int32, nil)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if n := serializer.Marshal(v, bs); n != len(bs) {
			b.Fatalf("wrote %d of %d", n, len(bs))
		}
	}
}

func BenchmarkSliceSkipFixedWidth(b *testing.B) {
	serializer := values.NewSliceSerializer(scalar.Int32, nil)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	serializer.Marshal(v, bs)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := serializer.Skip(bs); err != nil {
			b.Fatal(err)
		}
	}
}

func TestFixedWidthSliceSkipAllocations(t *testing.T) {
	serializer := values.NewSliceSerializer(scalar.Int32, nil)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	serializer.Marshal(v, bs)
	allocs := testing.AllocsPerRun(1000, func() {
		if _, err := serializer.Skip(bs); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("fixed-width Skip allocated %v times per run", allocs)
	}
}

func BenchmarkStringViewUnmarshal(b *testing.B) {
	bs := binco.Encode(values.StringView, "hello world")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, _, err := values.StringView.Unmarshal(bs); err != nil {
			b.Fatal(err)
		}
	}
}

// TestStringViewUnmarshalAllocations pins the point of the view codecs: decoding
// a string that aliases the buffer allocates nothing.
func TestStringViewUnmarshalAllocations(t *testing.T) {
	bs := binco.Encode(values.StringView, "hello world")
	allocs := testing.AllocsPerRun(1000, func() {
		if _, _, err := values.StringView.Unmarshal(bs); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("string view Unmarshal allocated %v times per run", allocs)
	}
}

func TestDecodeBudgetNestedElements(t *testing.T) {
	s := values.NewSliceSerializer(values.NewSliceSerializer(values.String, nil), nil)
	v := [][]string{{"a", "b"}, {"c"}}
	bs := binco.Encode(s, v)

	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget = %v, want ErrBudgetExceeded", err)
	}
	b := binco.NewBudget(0, 5)
	got, err := binco.DecodeBudget(s, bs, b)
	if err != nil {
		t.Fatalf("DecodeBudget with enough elements: %v", err)
	}
	if len(got) != len(v) {
		t.Fatalf("got %v, want %v", got, v)
	}
	if b.Elems() != 5 {
		t.Fatalf("budget charged %d elements, want 5", b.Elems())
	}
	b.Reset()
	if b.Elems() != 0 {
		t.Fatalf("Reset left %d elements", b.Elems())
	}
}

func TestDecodeBudgetBytes(t *testing.T) {
	s := values.NewSliceSerializer(values.String, nil)
	bs := binco.Encode(s, []string{"abc", "def"})
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(5, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget = %v, want ErrBudgetExceeded", err)
	}
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(6, 0)); err != nil {
		t.Fatalf("DecodeBudget with exact bytes: %v", err)
	}
}

func TestDecodeBudgetNilIsNoOp(t *testing.T) {
	s := values.NewSliceSerializer(values.String, nil)
	bs := binco.Encode(s, []string{"abc"})
	if _, err := binco.DecodeBudget(s, bs, nil); err != nil {
		t.Fatalf("nil budget: %v", err)
	}
}

func TestBudgetCheckedBlobsAndMaps(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	text := values.NewStringSerializer(&values.StringConfig{LenValidator: valid})
	blob := values.NewByteSliceSerializer(&values.BytesConfig{LenValidator: valid})
	for _, tc := range []struct {
		name       string
		serializer binco.Serializer[string]
	}{
		{"text", text},
		{"plain", values.String},
	} {
		bs := binco.Encode(tc.serializer, "hello")
		if got, err := binco.DecodeBudget(tc.serializer, bs, binco.NewBudget(5, 0)); err != nil || got != "hello" {
			t.Fatalf("%s DecodeBudget = (%q, %v)", tc.name, got, err)
		}
		if _, err := binco.DecodeBudget(tc.serializer, bs, binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", tc.name, err)
		}
		if _, err := binco.SkipBudget(tc.serializer, bs, binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s SkipBudget = %v", tc.name, err)
		}
	}
	bs := binco.Encode(blob, []byte("hello"))
	if _, err := binco.DecodeBudget(blob, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(blob, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob SkipBudget: %v", err)
	}
}

func TestBudgetMaps(t *testing.T) {
	key := values.String
	val := values.String
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	pathValid := binco.ValidatorFn[string](func(string) error { return nil })
	plain := values.NewMapSerializer(key, val, nil)
	checked := values.NewMapSerializer(key, val, &values.MapConfig[string, string]{LenValidator: valid, KeyValidator: pathValid, ValueValidator: pathValid})
	sorted := values.NewSortedMapSerializer(key, val, nil)
	m := map[string]string{"a": "one", "b": "two"}
	for _, tc := range []struct {
		name       string
		serializer binco.Serializer[map[string]string]
	}{
		{"plain", plain},
		{"checked", checked},
		{"sorted", sorted},
	} {
		bs := binco.Encode(tc.serializer, m)
		got, err := binco.DecodeBudget(tc.serializer, bs, binco.NewBudget(0, 10))
		if err != nil || len(got) != 2 {
			t.Fatalf("%s DecodeBudget = (%v, %v)", tc.name, got, err)
		}
		if _, err := binco.DecodeBudget(tc.serializer, bs, binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over element budget = %v", tc.name, err)
		}
		if _, err := binco.SkipBudget(tc.serializer, bs, binco.NewBudget(0, 2)); err != nil {
			t.Fatalf("%s SkipBudget = %v", tc.name, err)
		}
	}
}

func TestBudgetSlicesAndValidators(t *testing.T) {
	valid := binco.ValidatorFn[string](func(string) error { return nil })
	s := values.NewSliceSerializer(values.String, &values.SliceConfig[string]{ElemValidator: valid})
	bs := binco.Encode(s, []string{"a", "b"})
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice budget: %v", err)
	}
	if _, err := binco.SkipBudget(s, bs, binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice SkipBudget: %v", err)
	}
	fixedSlice := values.NewSliceSerializer(scalar.Int32, nil)
	fbs := binco.Encode(fixedSlice, []int32{1, 2, 3})
	if _, err := binco.DecodeBudget(fixedSlice, fbs, binco.NewBudget(100, 3)); err != nil {
		t.Fatalf("fixed-width slice budget: %v", err)
	}
	if _, err := binco.SkipBudget(fixedSlice, fbs, binco.NewBudget(100, 3)); err != nil {
		t.Fatalf("fixed-width slice SkipBudget: %v", err)
	}
	if _, err := binco.DecodeBudget(fixedSlice, fbs, binco.NewBudget(4, 3)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("fixed-width byte budget = %v", err)
	}
}

func TestBudgetCheckedBlobAndListErrors(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	blob := values.NewByteSliceSerializer(&values.BytesConfig{LenValidator: valid})
	bs := binco.Encode(blob, []byte("hello"))
	if _, err := binco.DecodeBudget(blob, bs, binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("checked blob over = %v", err)
	}
	if _, err := binco.DecodeBudget(blob, bs[:1], binco.NewBudget(10, 0)); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked blob truncated = %v", err)
	}
	list := values.NewSliceSerializer(values.String, &values.SliceConfig[string]{ElemValidator: binco.ValidatorFn[string](func(string) error { return nil })})
	lbs := binco.Encode(list, []string{"a", "b"})
	if _, err := binco.DecodeBudget(list, lbs, binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("checked list over = %v", err)
	}
	if _, err := binco.SkipBudget(list, lbs, binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("checked list skip over = %v", err)
	}
}

type zeroCodec struct{}

func (zeroCodec) Marshal(int, []byte) int            { return 0 }
func (zeroCodec) Unmarshal([]byte) (int, int, error) { return 0, 0, nil }
func (zeroCodec) Size(int) int                       { return 0 }
func (zeroCodec) Skip([]byte) (int, error)           { return 0, nil }

type errCodec struct{}

func (errCodec) Marshal(int, []byte) int            { return 0 }
func (errCodec) Unmarshal([]byte) (int, int, error) { return 0, 0, errors.New("elem") }
func (errCodec) Size(int) int                       { return 0 }
func (errCodec) Skip([]byte) (int, error)           { return 0, errors.New("elem") }

type negLengthCodec struct{}

func (negLengthCodec) Marshal(int, []byte) int            { return 1 }
func (negLengthCodec) Unmarshal([]byte) (int, int, error) { return -1, 1, nil }
func (negLengthCodec) Size(int) int                       { return 1 }
func (negLengthCodec) Skip([]byte) (int, error)           { return 1, nil }

func TestBudgetZeroSizeAndErrorBranches(t *testing.T) {
	zero := values.NewSliceSerializer(zeroCodec{}, nil)
	bs := binco.Encode(zero, []int{1, 2, 3})
	if _, err := binco.DecodeBudget(zero, bs, binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero-size DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(zero, bs, binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero-size SkipBudget: %v", err)
	}
	errList := values.NewSliceSerializer(errCodec{}, nil)
	if _, err := binco.DecodeBudget(errList, binco.Encode(errList, []int{1}), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("list element error not returned")
	}
	if _, err := binco.SkipBudget(errList, binco.Encode(errList, []int{1}), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("list skip element error not returned")
	}
	negList := values.NewSliceSerializer(values.String, &values.SliceConfig[string]{LenSerializer: negLengthCodec{}})
	if _, err := binco.DecodeBudget(negList, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative list = %v", err)
	}
	if _, err := binco.SkipBudget(negList, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative list skip = %v", err)
	}
	noProgress := values.NewMapSerializer(zeroCodec{}, zeroCodec{}, nil)
	mbs := binco.Encode(noProgress, map[int]int{1: 2})
	if _, err := binco.DecodeBudget(noProgress, mbs, binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(noProgress, mbs, binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map SkipBudget: %v", err)
	}
	negMap := values.NewMapSerializer(values.String, values.String, &values.MapConfig[string, string]{LenSerializer: negLengthCodec{}})
	if _, err := binco.DecodeBudget(negMap, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map = %v", err)
	}
	if _, err := binco.SkipBudget(negMap, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map skip = %v", err)
	}
}

// TestBlobDecodersReportATruncatedLength checks the error return every
// length-prefixed decoder has for input that ends before its length.
func TestBlobDecodersReportATruncatedLength(t *testing.T) {
	never := binco.ValidatorFn[int](func(int) error { return nil })
	checkedBlobCodec := values.NewByteSliceSerializer(&values.BytesConfig{LenValidator: never})
	checkedTextCodec := values.NewStringSerializer(&values.StringConfig{LenValidator: never})
	tests := []struct {
		name string
		call func() error
	}{
		{"String.Unmarshal", func() error { _, _, err := values.String.Unmarshal(nil); return err }},
		{"String.Unmarshal long", func() error { _, _, err := values.String.Unmarshal([]byte{5, 'a'}); return err }},
		{"ByteSlice.Unmarshal long", func() error { _, _, err := values.ByteSlice.Unmarshal([]byte{5, 1}); return err }},
		{"SkipString", func() error { _, err := values.SkipString(varint.PositiveInt, nil); return err }},
		{"ByteSlice.Unmarshal", func() error { _, _, err := values.ByteSlice.Unmarshal(nil); return err }},
		{"checkedTextCodec.Unmarshal", func() error { _, _, err := checkedTextCodec.Unmarshal(nil); return err }},
		{"checkedBlobCodec.Unmarshal", func() error { _, _, err := checkedBlobCodec.Unmarshal(nil); return err }},
		{"SkipByteSlice", func() error { _, err := values.SkipByteSlice(varint.PositiveInt, nil); return err }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, binco.ErrTruncated) {
				t.Fatalf("%s of an empty input = %v, want ErrTruncated", tc.name, err)
			}
		})
	}
}

// TestSortedMapUnmarshalAndSkip checks that the sorted codec decodes and skips
// through the ordinary map codec, so its payloads are symmetric.
func TestSortedMapUnmarshalAndSkip(t *testing.T) {
	m := map[int]string{1: "a", 2: "b"}
	sorted := values.NewSortedMapSerializer(varint.Int, values.String, nil)
	bs := binco.Encode(sorted, m)

	got, n, err := sorted.Unmarshal(bs)
	if err != nil || n != len(bs) || len(got) != len(m) {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if n, err := sorted.Skip(bs); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}
}

// errorSerializer fails to decode, for the element-error path.
type errorSerializer struct{}

func (errorSerializer) Marshal(v int, bs []byte) (n int) { return 0 }
func (errorSerializer) Unmarshal(bs []byte) (v int, n int, err error) {
	return 0, 0, binco.ErrWrongFormat
}
func (errorSerializer) Size(v int) (size int)             { return 0 }
func (errorSerializer) Skip(bs []byte) (n int, err error) { return 0, binco.ErrWrongFormat }

// TestZeroSizeElementsFillInsteadOfLooping checks the shortcut for elements that
// consume nothing, and the cap that keeps a huge length from spinning.
func TestZeroSizeElementsFillInsteadOfLooping(t *testing.T) {
	slice := values.NewSliceSerializer[struct{}](zeroSerializer{}, nil)
	payload := binco.Encode(varint.PositiveInt, 3)

	v, n, err := slice.Unmarshal(payload)
	if err != nil || len(v) != 3 || n != len(payload) {
		t.Fatalf("Unmarshal = (%v, %d, %v)", v, n, err)
	}
	if n, err := slice.Skip(payload); err != nil || n != len(payload) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	tooMany := binco.Encode(varint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := slice.Unmarshal(tooMany); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Unmarshal above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, err := slice.Skip(tooMany); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Skip above the cap = %v, want ErrTooLargeLength", err)
	}
}

// TestMapStopsWhenNothingIsConsumed checks that a map with zero-size keys and
// values stops after the first pair instead of spinning on the declared length.
func TestMapStopsWhenNothingIsConsumed(t *testing.T) {
	m := values.NewMapSerializer[struct{}, struct{}](zeroSerializer{}, zeroSerializer{}, nil)
	payload := binco.Encode(varint.PositiveInt, 3)

	v, n, err := m.Unmarshal(payload)
	if err != nil || len(v) != 1 || n != len(payload) {
		t.Fatalf("Unmarshal = (%v, %d, %v), want one pair", v, n, err)
	}
	if n, err := m.Skip(payload); err != nil || n != len(payload) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	tooMany := binco.Encode(varint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := m.Unmarshal(tooMany); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Unmarshal above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, err := m.Skip(tooMany); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Skip above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, _, err := binco.UnmarshalBudget(m, tooMany, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("UnmarshalBudget above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, err := binco.SkipBudget(m, tooMany, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("SkipBudget above the cap = %v, want ErrTooLargeLength", err)
	}
}

// TestCheckedMapLengthErrors checks the validating map codec's own length
// handling: a failed length read and a negative length.
func TestCheckedMapLengthErrors(t *testing.T) {
	never := binco.ValidatorFn[int](func(int) error { return nil })
	checked := values.NewMapSerializer(varint.Int, varint.Int, &values.MapConfig[int, int]{LenValidator: never})
	if _, _, err := checked.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal of an empty input = %v, want ErrTruncated", err)
	}

	negative := values.NewMapSerializer(varint.Int, varint.Int, &values.MapConfig[int, int]{LenSerializer: varint.Int, LenValidator: never})
	if _, _, err := negative.Unmarshal(binco.Encode(varint.Int, -1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}
}

// TestSliceLengthErrors checks the slice codec's negative and missing lengths,
// and the fixed-width fast path for an empty slice.
func TestSliceLengthErrors(t *testing.T) {
	if bs := binco.Encode(values.NewSliceSerializer(scalar.Int32, nil), []int32{}); len(bs) != 1 {
		t.Fatalf("empty fixed-width slice = %v, want just the length", bs)
	}

	negative := values.NewSliceSerializer(varint.Int, &values.SliceConfig[int]{LenSerializer: varint.Int})
	if _, _, err := negative.Unmarshal([]byte{0x01}); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}
	if _, err := negative.Skip([]byte{0x01}); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Skip of a negative length = %v, want ErrNegativeLength", err)
	}
	if _, _, err := negative.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal of an empty input = %v, want ErrTruncated", err)
	}
	if _, err := negative.Skip(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Skip of an empty input = %v, want ErrTruncated", err)
	}

	// A fixed-width skip checks the element count before advancing.
	if _, err := values.NewSliceSerializer(scalar.Int32, nil).Skip([]byte{0x02}); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Skip of a short fixed-width slice = %v, want ErrTruncated", err)
	}

	// An empty fixed-width slice decodes without reading anything.
	empty, n, err := values.NewSliceSerializer(scalar.Int32, nil).Unmarshal([]byte{0x00})
	if err != nil || len(empty) != 0 || n != 1 {
		t.Fatalf("Unmarshal of an empty slice = (%v, %d, %v)", empty, n, err)
	}
}

// TestUnmarshalValidSliceErrorPaths covers every early return of the validating
// slice decoder.
func TestUnmarshalValidSliceErrorPaths(t *testing.T) {
	payload := binco.Encode(varint.PositiveInt, 1)
	// One element needs one byte after the length.
	withElement := append(binco.Encode(varint.PositiveInt, 1), 0x02)
	reject := binco.ValidatorFn[int](func(int) error { return binco.ErrWrongFormat })

	if _, _, err := values.UnmarshalSliceValidated[int](nil, varint.Int, varint.PositiveInt, nil, nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("truncated length = %v, want ErrTruncated", err)
	}
	if _, _, err := values.UnmarshalSliceValidated[int](binco.Encode(varint.Int, -1), varint.Int, varint.Int, nil, nil); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative length = %v, want ErrNegativeLength", err)
	}
	if _, _, err := values.UnmarshalSliceValidated[int](payload, varint.Int, varint.PositiveInt, reject, nil); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("length validator = %v, want ErrWrongFormat", err)
	}
	if _, _, err := values.UnmarshalSliceValidated[int](withElement, errorSerializer{}, varint.PositiveInt, nil, nil); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("element decoder = %v, want ErrWrongFormat", err)
	}
	if _, _, err := values.UnmarshalSliceValidated[int](withElement, varint.Int, varint.PositiveInt, nil, reject); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("element validator = %v, want ErrWrongFormat", err)
	}

	// A clean decode reaches the end of the loop.
	valid, _, err := values.UnmarshalSliceValidated[int](withElement, varint.Int, varint.PositiveInt, nil, nil)
	if err != nil || len(valid) != 1 {
		t.Fatalf("valid decode = (%v, %v)", valid, err)
	}

	zeroPayload := binco.Encode(varint.PositiveInt, 3)
	v, n, err := values.UnmarshalSliceValidated[struct{}](zeroPayload, zeroSerializer{}, varint.PositiveInt, nil, nil)
	if err != nil || len(v) != 3 || n != len(zeroPayload) {
		t.Fatalf("zero-size elements = (%v, %d, %v)", v, n, err)
	}
	tooMany := binco.Encode(varint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := values.UnmarshalSliceValidated[struct{}](tooMany, zeroSerializer{}, varint.PositiveInt, nil, nil); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("zero-size elements above the cap = %v, want ErrTooLargeLength", err)
	}
}

// chainNode is a recursive type: its codec delegates the next pointer to the
// same pointer codec, so decoding recurses once per node.
type chainNode struct {
	next *chainNode
}

type chainCodec struct {
	ptr binco.Serializer[*chainNode]
}

func (c *chainCodec) Marshal(v chainNode, bs []byte) (n int) { return c.ptr.Marshal(v.next, bs) }
func (c *chainCodec) Unmarshal(bs []byte) (v chainNode, n int, err error) {
	v.next, n, err = c.ptr.Unmarshal(bs)
	return
}
func (c *chainCodec) Size(v chainNode) (size int)       { return c.ptr.Size(v.next) }
func (c *chainCodec) Skip(bs []byte) (n int, err error) { return c.ptr.Skip(bs) }

func newChainCodec() *chainCodec {
	c := &chainCodec{}
	c.ptr = values.NewPtrSerializer[chainNode](c)
	return c
}

// deepChain returns a list with n nodes.
func deepChain(n int) *chainNode {
	root := &chainNode{}
	cur := root
	for range n - 1 {
		cur.next = &chainNode{}
		cur = cur.next
	}
	return root
}

// TestPointerDepthIsBoundedInEveryMethod checks the recursion limit of the plain
// pointer codec in all four methods, and that hitting it does not poison the
// serializer for later value.
func TestPointerDepthIsBoundedInEveryMethod(t *testing.T) {
	c := newChainCodec()
	depth := binco.MaxPointerDepth + 2
	deep := deepChain(depth)

	t.Run("Marshal", func(t *testing.T) {
		defer func() {
			err, ok := recover().(error)
			if !ok || !errors.Is(err, binco.ErrTooDeep) {
				t.Fatalf("panic value %v, want ErrTooDeep", err)
			}
		}()
		c.Marshal(*deep, make([]byte, depth))
	})
	t.Run("Size", func(t *testing.T) {
		defer func() {
			err, ok := recover().(error)
			if !ok || !errors.Is(err, binco.ErrTooDeep) {
				t.Fatalf("panic value %v, want ErrTooDeep", err)
			}
		}()
		c.Size(*deep)
	})
	t.Run("Unmarshal", func(t *testing.T) {
		if _, _, err := c.Unmarshal(make([]byte, depth)); !errors.Is(err, binco.ErrTooDeep) {
			t.Fatalf("Unmarshal = %v, want ErrTooDeep", err)
		}
	})
	t.Run("Skip", func(t *testing.T) {
		if _, err := c.Skip(make([]byte, depth)); !errors.Is(err, binco.ErrTooDeep) {
			t.Fatalf("Skip = %v, want ErrTooDeep", err)
		}
	})

	// The counter is back at zero, so a shallow value still works.
	shallow := []byte{byte(binco.PointerNil)}
	if _, n, err := c.Unmarshal(shallow); err != nil || n != 1 {
		t.Fatalf("Unmarshal after ErrTooDeep = (%d, %v)", n, err)
	}
	if n, err := c.Skip(shallow); err != nil || n != 1 {
		t.Fatalf("Skip after ErrTooDeep = (%d, %v)", n, err)
	}
	if got := c.Size(chainNode{}); err2safe(got) {
		t.Fatalf("Size after ErrTooDeep = %d, want 1", got)
	}
}

// err2safe reports whether a size is not the one-byte nil encoding.
func err2safe(size int) bool { return size != 1 }

var errTooLong = errors.New("too long")

func TestStringEdgeCases(t *testing.T) {
	// A buffer that cannot hold the value is a caller bug, so it panics.
	checkPanics(t, func() {
		values.MarshalString("hello", varint.PositiveInt, make([]byte, 2))
	})

	// Skip must not read past the payload.
	if _, err := values.SkipString(varint.PositiveInt, []byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("SkipString returned %v, want ErrTruncated", err)
	}

	// The validating codec reports a rejected length and a short payload.
	valid := values.NewStringSerializer(&values.StringConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return errTooLong })})
	if _, _, err := valid.Unmarshal([]byte{3, 'a', 'b', 'c'}); !errors.Is(err, errTooLong) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, errTooLong)
	}

	short := values.NewStringSerializer(&values.StringConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return nil })})
	if _, _, err := short.Unmarshal([]byte{3, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("validated Unmarshal of a short payload returned %v", err)
	}
}

func TestByteSliceEdgeCases(t *testing.T) {
	if _, err := values.SkipByteSlice(varint.PositiveInt, []byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("SkipByteSlice returned %v, want ErrTruncated", err)
	}

	valid := values.NewByteSliceSerializer(&values.BytesConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return errTooLong })})
	if _, _, err := valid.Unmarshal([]byte{3, 1, 2, 3}); !errors.Is(err, errTooLong) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, errTooLong)
	}

	short := values.NewByteSliceSerializer(&values.BytesConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return nil })})
	if _, _, err := short.Unmarshal([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("validated Unmarshal of a short payload returned %v", err)
	}
}

func TestPtrUnmarshalTruncated(t *testing.T) {
	serializer := values.NewPtrSerializer(varint.Int)
	if _, _, err := serializer.Unmarshal([]byte{byte(binco.PointerNotNil)}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated pointer returned %v", err)
	}
}

func TestValidContainersRejectBadData(t *testing.T) {
	reject := binco.ValidatorFn[int](func(int) error { return errTooLong })

	validSlice := values.NewSliceSerializer(varint.Int, &values.SliceConfig[int]{ElemValidator: reject})
	if _, _, err := validSlice.Unmarshal([]byte{2, 2, 4}); !errors.Is(err, errTooLong) {
		t.Fatalf("element validator returned %v, want %v", err, errTooLong)
	}

	validMap := values.NewMapSerializer(varint.Int, varint.Int, &values.MapConfig[int, int]{KeyValidator: reject})
	if _, _, err := validMap.Unmarshal([]byte{1, 2, 4}); !errors.Is(err, errTooLong) {
		t.Fatalf("key validator returned %v, want %v", err, errTooLong)
	}
}

// TestFixedWidthFastPathMatchesTheSlowPath covers P3: the bulk path for slices
// of fixed-width scalars must produce exactly the bytes of the element-by-element
// loop, and decode them back.
func TestFixedWidthFastPathMatchesTheSlowPath(t *testing.T) {
	if _, ok := interface{}(scalar.Int32).(binco.FixedWidth); !ok {
		t.Fatal("scalar.Int32 does not report a fixed width")
	}

	v := []int32{0, 1, -1, 1 << 20, -1 << 20}
	serializer := values.NewSliceSerializer(scalar.Int32, nil)
	bs := binco.Encode(serializer, v)

	// Reference: length prefix followed by the elements written one by one.
	want := binco.Encode(varint.PositiveInt, len(v))
	for _, e := range v {
		want = append(want, binco.Encode(scalar.Int32, e)...)
	}
	if !bytes.Equal(bs, want) {
		t.Fatalf("bulk Marshal = %v, want %v", bs, want)
	}
	if got := serializer.Size(v); got != len(bs) {
		t.Fatalf("Size = %d, Marshal wrote %d", got, len(bs))
	}

	got, n, err := serializer.Unmarshal(bs)
	if err != nil || n != len(bs) || !reflect.DeepEqual(got, v) {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if n, err = serializer.Skip(bs); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	if _, _, err = serializer.Unmarshal(bs[:len(bs)-1]); err == nil {
		t.Fatal("Unmarshal of a truncated fixed-width slice returned no error")
	}
}

// TestFixedWidthPathStillValidates checks that element validators are not
// bypassed by the bulk path.
func TestFixedWidthPathStillValidates(t *testing.T) {
	notNegative := binco.ValidatorFn[int32](func(v int32) error {
		if v < 0 {
			return binco.ErrOverflow
		}
		return nil
	})
	serializer := values.NewSliceSerializer(scalar.Int32, &values.SliceConfig[int32]{ElemValidator: notNegative})
	bs := binco.Encode(values.NewSliceSerializer(scalar.Int32, nil), []int32{1, -1})
	if _, _, err := serializer.Unmarshal(bs); err == nil {
		t.Fatal("the element validator was not called")
	}
}

// TestAppendHelpers covers the P4 append helpers: they grow the caller's buffer
// and write exactly the encoded value into the tail.
func TestAppendHelpers(t *testing.T) {
	dst := []byte{0xAA}
	dst = binco.AppendEncode(dst, varint.Int, 300)
	if want := append([]byte{0xAA}, binco.Encode(varint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendEncode = %v, want %v", dst, want)
	}
	type selfMarshalling struct{}
	_ = selfMarshalling{}
}

// maxInt64Varint is a length prefix that decodes to MaxInt64.
var maxInt64Varint = []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f}

// TestHugeLengthDoesNotPanic covers S1: adding a decoded MaxInt64 length to the
// offset used to wrap and turn the bounds check into a slice panic.
func TestHugeLengthDoesNotPanic(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"String", func() error {
			_, _, err := values.String.Unmarshal(maxInt64Varint)
			return err
		}},
		{"ByteSlice", func() error {
			_, _, err := values.ByteSlice.Unmarshal(maxInt64Varint)
			return err
		}},
		{"Slice", func() error {
			_, _, err := values.NewSliceSerializer(varint.Int, nil).Unmarshal(maxInt64Varint)
			return err
		}},
		{"Map", func() error {
			_, _, err := values.NewMapSerializer(varint.Int, varint.Int, nil).Unmarshal(maxInt64Varint)
			return err
		}},
		{"StringSkip", func() error {
			_, err := values.String.Skip(maxInt64Varint)
			return err
		}},
		{"ByteSliceSkip", func() error {
			_, err := values.ByteSlice.Skip(maxInt64Varint)
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic: %v", r)
				}
			}()
			// On a 32-bit host a MaxInt64 length does not even fit an int, so
			// the length codec reports ErrOverflow. Both are safe rejections;
			// what matters is that nothing panics and nothing is allocated.
			err := tc.fn()
			if !errors.Is(err, binco.ErrTruncated) && !errors.Is(err, binco.ErrOverflow) {
				t.Fatalf("got %v, want ErrTruncated or ErrOverflow", err)
			}
		})
	}
}

// TestHugeLengthAllocatesLittle covers S2: a length prefix must not be turned
// into an allocation before the elements are read.
func TestHugeLengthAllocatesLittle(t *testing.T) {
	// Five bytes that announce 1<<28 elements.
	payload := []byte{0x80, 0x80, 0x80, 0x80, 0x01}

	before := allocBytes()
	for range 3 {
		if _, _, err := values.NewSliceSerializer(varint.Int, nil).Unmarshal(payload); err == nil {
			t.Fatal("Unmarshal of a truncated slice returned no error")
		}
		if _, _, err := values.NewMapSerializer(varint.Int, varint.Int, nil).Unmarshal(payload); err == nil {
			t.Fatal("Unmarshal of a truncated map returned no error")
		}
		if _, _, err := values.ByteSlice.Unmarshal([]byte{0x80, 0x80, 0x80, 0x80, 0x01}); err == nil {
			t.Fatal("Unmarshal of a truncated blob returned no error")
		}
	}
	if grew := allocBytes() - before; grew > 8<<20 {
		t.Fatalf("decoding three truncated values allocated %d bytes", grew)
	}
}

// allocBytes reports how many bytes the process has allocated so far.
func allocBytes() uint64 {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.TotalAlloc
}

// TestValidatorsAreHonoured covers S9: the plain constructors used to discard
// the validators that the option type accepted.
func TestValidatorsAreHonoured(t *testing.T) {
	tooLong := binco.ValidatorFn[int](func(n int) error {
		if n > 2 {
			return errors.New("too long")
		}
		return nil
	})
	long := binco.Encode(values.String, "abcd")

	if _, _, err := values.NewStringSerializer(&values.StringConfig{LenValidator: tooLong}).
		Unmarshal(long); err == nil {
		t.Fatal("NewStringSerializer ignored its length validator")
	}
	if _, _, err := values.NewByteSliceSerializer(&values.BytesConfig{LenValidator: tooLong}).Unmarshal([]byte{4, 1, 2, 3, 4}); err == nil {
		t.Fatal("NewByteSliceSerializer ignored its length validator")
	}
	if _, _, err := values.NewSliceSerializer(varint.Int, &values.SliceConfig[int]{LenValidator: tooLong}).Unmarshal([]byte{4, 1, 2, 3, 4}); err == nil {
		t.Fatal("NewSliceSerializer ignored its length validator")
	}
	if _, _, err := values.NewMapSerializer(varint.Int, varint.Int, &values.MapConfig[int, int]{LenValidator: tooLong}).Unmarshal([]byte{4, 1, 2, 3, 4}); err == nil {
		t.Fatal("NewMapSerializer ignored its length validator")
	}
}

// TestZeroSizeElementsAreBounded covers S10: elements that consume no bytes must
// not make a huge declared length spin.
func TestZeroSizeElementsAreBounded(t *testing.T) {
	huge := binco.MaxZeroSizeElements + 1
	payload := binco.Encode(varint.PositiveInt, huge)

	start := time.Now()
	if _, _, err := values.NewSliceSerializer(zeroSerializer{}, nil).Unmarshal(payload); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Unmarshal returned %v, want ErrTooLargeLength", err)
	}
	if _, err := values.NewSliceSerializer(zeroSerializer{}, nil).Skip(payload); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Skip returned %v, want ErrTooLargeLength", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("decoding a zero-size container took %v", elapsed)
	}
}

// zeroSerializer encodes a value that occupies no bytes at all.
type zeroSerializer struct{}

func (zeroSerializer) Marshal(v struct{}, bs []byte) (n int)      { return 0 }
func (zeroSerializer) Unmarshal(bs []byte) (struct{}, int, error) { return struct{}{}, 0, nil }
func (zeroSerializer) Size(v struct{}) (size int)                 { return 0 }
func (zeroSerializer) Skip(bs []byte) (n int, err error)          { return 0, nil }

// TestSortedMapIsDeterministic checks the reason the sorted codec exists: the
// same map produces the same bytes on every run, and the result still decodes
// with an ordinary map codec.
func TestSortedMapIsDeterministic(t *testing.T) {
	m := map[int]string{3: "c", 1: "a", 2: "b"}
	sorted := values.NewSortedMapSerializer(varint.Int, values.String, nil)

	want := binco.Encode(sorted, m)
	for range 20 {
		if got := binco.Encode(sorted, m); !bytes.Equal(got, want) {
			t.Fatalf("sorted map bytes changed: %v, want %v", got, want)
		}
	}
	if got := sorted.Size(m); got != len(want) {
		t.Fatalf("Size = %d, Marshal wrote %d", got, len(want))
	}
	decoded, err := binco.Decode(values.NewMapSerializer(varint.Int, values.String, nil), want)
	if err != nil {
		t.Fatalf("Decode with the ordinary map codec: %v", err)
	}
	if len(decoded) != len(m) {
		t.Fatalf("Decode returned %d entries, want %d", len(decoded), len(m))
	}
	for k, v := range m {
		if decoded[k] != v {
			t.Fatalf("Decode[%d] = %q, want %q", k, decoded[k], v)
		}
	}
}

// TestSortedMapRejectsShortBuffer checks that a too-small buffer panics with the
// usual sentinel instead of silently writing a truncated entry.
func TestSortedMapRejectsShortBuffer(t *testing.T) {
	m := map[int]int{1: 1, 2: 2}
	sorted := values.NewSortedMapSerializer(varint.Int, varint.Int, nil)
	bs := make([]byte, sorted.Size(m)-1)

	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, binco.ErrBufferTooSmall) {
			t.Fatalf("panic value %v, want ErrBufferTooSmall", err)
		}
	}()
	sorted.Marshal(m, bs)
}

// shortCodec reports two bytes for every value but writes one. It is a broken
// codec, and the sorted map must report it instead of shifting every entry.
type shortCodec struct{}

func (shortCodec) Marshal(v int, bs []byte) (n int) {
	bs[0] = byte(v)
	return 1
}
func (shortCodec) Unmarshal(bs []byte) (v int, n int, err error) { return int(bs[0]), 1, nil }
func (shortCodec) Size(v int) (size int)                         { return 2 }
func (shortCodec) Skip(bs []byte) (n int, err error)             { return 2, nil }

// TestSortedMapRejectsInconsistentSize checks that a codec whose Marshal
// disagrees with its Size is reported rather than corrupting the payload.
func TestSortedMapRejectsInconsistentSize(t *testing.T) {
	sorted := values.NewSortedMapSerializer(varint.Int, shortCodec{}, nil)

	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, binco.ErrWrongSize) {
			t.Fatalf("panic value %v, want ErrWrongSize", err)
		}
	}()
	sorted.Marshal(map[int]int{1: 7}, make([]byte, 16))
}
