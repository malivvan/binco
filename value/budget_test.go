package value_test

import (
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/fixed"
	"github.com/malivvan/binco/value"
)

func TestDecodeBudgetNestedElements(t *testing.T) {
	s := value.NewSliceSerializer(value.NewSliceSerializer(value.String))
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
	s := value.NewSliceSerializer(value.String)
	bs := binco.Encode(s, []string{"abc", "def"})
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(5, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget = %v, want ErrBudgetExceeded", err)
	}
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(6, 0)); err != nil {
		t.Fatalf("DecodeBudget with exact bytes: %v", err)
	}
}

func TestDecodeBudgetNilIsNoOp(t *testing.T) {
	s := value.NewSliceSerializer(value.String)
	bs := binco.Encode(s, []string{"abc"})
	if _, err := binco.DecodeBudget(s, bs, nil); err != nil {
		t.Fatalf("nil budget: %v", err)
	}
}

func TestBudgetCheckedBlobsAndMaps(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	text := value.NewStringSerializer(value.WithStringLenValidator(valid))
	blob := value.NewByteSliceSerializer(value.WithBytesLenValidator(valid))
	for _, tc := range []struct {
		name       string
		serializer binco.Serializer[string]
	}{
		{"text", text},
		{"plain", value.String},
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
	key := value.String
	val := value.String
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	pathValid := binco.ValidatorFn[string](func(string) error { return nil })
	plain := value.NewMapSerializer(key, val)
	checked := value.NewMapSerializer(key, val,
		value.WithMapLenValidator[string, string](valid),
		value.WithMapKeyValidator[string, string](pathValid),
		value.WithMapValueValidator[string, string](pathValid))
	sorted := value.NewSortedMapSerializer(key, val)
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
	s := value.NewSliceSerializer(value.String, value.WithSliceElemValidator[string](valid))
	bs := binco.Encode(s, []string{"a", "b"})
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice budget: %v", err)
	}
	if _, err := binco.SkipBudget(s, bs, binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice SkipBudget: %v", err)
	}
	fixedSlice := value.NewSliceSerializer(fixed.Int32)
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
	blob := value.NewByteSliceSerializer(value.WithBytesLenValidator(valid))
	bs := binco.Encode(blob, []byte("hello"))
	if _, err := binco.DecodeBudget(blob, bs, binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("checked blob over = %v", err)
	}
	if _, err := binco.DecodeBudget(blob, bs[:1], binco.NewBudget(10, 0)); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked blob truncated = %v", err)
	}
	list := value.NewSliceSerializer(value.String, value.WithSliceElemValidator[string](
		binco.ValidatorFn[string](func(string) error { return nil })))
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
	zero := value.NewSliceSerializer(zeroCodec{})
	bs := binco.Encode(zero, []int{1, 2, 3})
	if _, err := binco.DecodeBudget(zero, bs, binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero-size DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(zero, bs, binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero-size SkipBudget: %v", err)
	}
	errList := value.NewSliceSerializer(errCodec{})
	if _, err := binco.DecodeBudget(errList, binco.Encode(errList, []int{1}), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("list element error not returned")
	}
	if _, err := binco.SkipBudget(errList, binco.Encode(errList, []int{1}), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("list skip element error not returned")
	}
	negList := value.NewSliceSerializer(value.String, value.WithSliceLenSerializer[string](negLengthCodec{}))
	if _, err := binco.DecodeBudget(negList, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative list = %v", err)
	}
	if _, err := binco.SkipBudget(negList, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative list skip = %v", err)
	}
	noProgress := value.NewMapSerializer(zeroCodec{}, zeroCodec{})
	mbs := binco.Encode(noProgress, map[int]int{1: 2})
	if _, err := binco.DecodeBudget(noProgress, mbs, binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(noProgress, mbs, binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map SkipBudget: %v", err)
	}
	negMap := value.NewMapSerializer(value.String, value.String, value.WithMapLenSerializer[string, string](negLengthCodec{}))
	if _, err := binco.DecodeBudget(negMap, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map = %v", err)
	}
	if _, err := binco.SkipBudget(negMap, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map skip = %v", err)
	}
}
