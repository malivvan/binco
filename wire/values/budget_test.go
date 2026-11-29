package values_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
	bslopts "github.com/malivvan/binco/wire/config/bytes"
	mapopts "github.com/malivvan/binco/wire/config/map"
	slopts "github.com/malivvan/binco/wire/config/slice"
	stropts "github.com/malivvan/binco/wire/config/string"
	wscalar "github.com/malivvan/binco/wire/scalar"
	"github.com/malivvan/binco/wire/values"
)

func TestDecodeBudgetNestedElements(t *testing.T) {
	s := values.NewSliceSerializer(values.NewSliceSerializer(values.String))
	v := [][]string{{"a", "b"}, {"c"}}
	var buf bytes.Buffer
	if _, err := wire.Encode(s, &buf, v); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.DecodeBudget(s, bytes.NewReader(buf.Bytes()), binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget = %v, want ErrBudgetExceeded", err)
	}
	got, _, err := wire.DecodeBudget(s, bytes.NewReader(buf.Bytes()), binco.NewBudget(0, 5))
	if err != nil {
		t.Fatalf("DecodeBudget: %v", err)
	}
	if len(got) != len(v) {
		t.Fatalf("got %v, want %v", got, v)
	}
}

func TestWireBudgetBlobs(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	for _, tc := range []struct {
		name       string
		serializer wire.Serializer[string]
	}{
		{"plain", values.String},
		{"checked", values.NewStringSerializer(stropts.WithLenValidator(valid))},
	} {
		var buf bytes.Buffer
		if _, err := wire.Encode(tc.serializer, &buf, "hello"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := wire.UnmarshalBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s UnmarshalBudget: %v", tc.name, err)
		}
		if _, err := wire.SkipBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s SkipBudget: %v", tc.name, err)
		}
		if _, err := wire.SkipBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", tc.name, err)
		}
	}
	blob := values.ByteSlice
	var buf bytes.Buffer
	if _, err := wire.Encode(blob, &buf, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob SkipBudget: %v", err)
	}
}

func TestWireBudgetMapsAndSlices(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	validStr := binco.ValidatorFn[string](func(string) error { return nil })
	maps := []struct {
		name       string
		serializer wire.Serializer[map[string]string]
	}{
		{"plain", values.NewMapSerializer(values.String, values.String)},
		{"checked", values.NewMapSerializer(values.String, values.String,
			mapopts.WithLenValidator[string, string](valid),
			mapopts.WithKeyValidator[string, string](validStr),
			mapopts.WithValueValidator[string, string](validStr))},
		{"sorted", values.NewSortedMapSerializer(values.String, values.String)},
	}
	m := map[string]string{"a": "one", "b": "two"}
	for _, tc := range maps {
		var buf bytes.Buffer
		if _, err := wire.Encode(tc.serializer, &buf, m); err != nil {
			t.Fatal(err)
		}
		if _, _, err := wire.UnmarshalBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 10)); err != nil {
			t.Fatalf("%s UnmarshalBudget: %v", tc.name, err)
		}
		if _, err := wire.SkipBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
			t.Fatalf("%s SkipBudget: %v", tc.name, err)
		}
		if _, err := wire.SkipBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", tc.name, err)
		}
	}
	checked := values.NewSliceSerializer(values.String, slopts.WithElemValidator[string](validStr))
	var buf bytes.Buffer
	if _, err := wire.Encode(checked, &buf, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(checked, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(checked, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice SkipBudget: %v", err)
	}
	fixed := values.NewSliceSerializer(wscalar.Int32)
	var fbuf bytes.Buffer
	if _, err := wire.Encode(fixed, &fbuf, []int32{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(fixed, wire.NewReader(bytes.NewReader(fbuf.Bytes())), binco.NewBudget(100, 3)); err != nil {
		t.Fatalf("fixed slice UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(fixed, wire.NewReader(bytes.NewReader(fbuf.Bytes())), binco.NewBudget(100, 3)); err != nil {
		t.Fatalf("fixed slice SkipBudget: %v", err)
	}
}

func TestWireBudgetCheckedBlob(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	blob := values.NewByteSliceSerializer(bslopts.WithLenValidator(valid))
	var buf bytes.Buffer
	if _, err := wire.Encode(blob, &buf, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob SkipBudget: %v", err)
	}
	if _, err := wire.SkipBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("checked blob over = %v", err)
	}
}

type zeroWireCodec struct{}

func (zeroWireCodec) Marshal(int, wire.Writer) (int, error)   { return 0, nil }
func (zeroWireCodec) Unmarshal(wire.Reader) (int, int, error) { return 0, 0, nil }
func (zeroWireCodec) Size(int) int                            { return 0 }
func (zeroWireCodec) Skip(wire.Reader) (int, error)           { return 0, nil }

type errWireCodec struct{}

func (errWireCodec) Marshal(int, wire.Writer) (int, error)   { return 0, nil }
func (errWireCodec) Unmarshal(wire.Reader) (int, int, error) { return 0, 0, errors.New("elem") }
func (errWireCodec) Size(int) int                            { return 0 }
func (errWireCodec) Skip(wire.Reader) (int, error)           { return 0, errors.New("elem") }

type negWireCodec struct{}

func (negWireCodec) Marshal(int, wire.Writer) (int, error)   { return 1, nil }
func (negWireCodec) Unmarshal(wire.Reader) (int, int, error) { return -1, 1, nil }
func (negWireCodec) Size(int) int                            { return 1 }
func (negWireCodec) Skip(wire.Reader) (int, error)           { return 1, nil }

func TestWireBudgetZeroAndErrorBranches(t *testing.T) {
	zero := values.NewSliceSerializer(zeroWireCodec{})
	var buf bytes.Buffer
	if _, err := wire.Encode(zero, &buf, []int{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(zero, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero slice: %v", err)
	}
	if _, err := wire.SkipBudget(zero, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero slice skip: %v", err)
	}
	errList := values.NewSliceSerializer(errWireCodec{})
	var ebuf bytes.Buffer
	if _, err := wire.Encode(errList, &ebuf, []int{1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(errList, wire.NewReader(bytes.NewReader(ebuf.Bytes())), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("element error not returned")
	}
	if _, err := wire.SkipBudget(errList, wire.NewReader(bytes.NewReader(ebuf.Bytes())), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("skip element error not returned")
	}
	negList := values.NewSliceSerializer(values.String, slopts.WithLenSerializer[string](negWireCodec{}))
	if _, _, err := wire.UnmarshalBudget(negList, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative slice = %v", err)
	}
	if _, err := wire.SkipBudget(negList, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative slice skip = %v", err)
	}
	noProgress := values.NewMapSerializer(zeroWireCodec{}, zeroWireCodec{})
	var mbuf bytes.Buffer
	if _, err := wire.Encode(noProgress, &mbuf, map[int]int{1: 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(noProgress, wire.NewReader(bytes.NewReader(mbuf.Bytes())), binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map: %v", err)
	}
	if _, err := wire.SkipBudget(noProgress, wire.NewReader(bytes.NewReader(mbuf.Bytes())), binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map skip: %v", err)
	}
	negMap := values.NewMapSerializer(values.String, values.String, mapopts.WithLenSerializer[string, string](negWireCodec{}))
	if _, _, err := wire.UnmarshalBudget(negMap, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map = %v", err)
	}
	if _, err := wire.SkipBudget(negMap, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map skip = %v", err)
	}
}
