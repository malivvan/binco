package values_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	bslopts "github.com/malivvan/binco/stream/config/bytes"
	mapopts "github.com/malivvan/binco/stream/config/map"
	slopts "github.com/malivvan/binco/stream/config/slice"
	stropts "github.com/malivvan/binco/stream/config/string"
	wscalar "github.com/malivvan/binco/stream/scalar"
	"github.com/malivvan/binco/stream/values"
)

func TestDecodeBudgetNestedElements(t *testing.T) {
	s := values.NewSliceSerializer(values.NewSliceSerializer(values.String))
	v := [][]string{{"a", "b"}, {"c"}}
	var buf bytes.Buffer
	if _, err := stream.Encode(s, &buf, v); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.DecodeBudget(s, bytes.NewReader(buf.Bytes()), binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget = %v, want ErrBudgetExceeded", err)
	}
	got, _, err := stream.DecodeBudget(s, bytes.NewReader(buf.Bytes()), binco.NewBudget(0, 5))
	if err != nil {
		t.Fatalf("DecodeBudget: %v", err)
	}
	if len(got) != len(v) {
		t.Fatalf("got %v, want %v", got, v)
	}
}

func TestStreamBudgetBlobs(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	for _, tc := range []struct {
		name       string
		serializer stream.Serializer[string]
	}{
		{"plain", values.String},
		{"checked", values.NewStringSerializer(stropts.WithLenValidator(valid))},
	} {
		var buf bytes.Buffer
		if _, err := stream.Encode(tc.serializer, &buf, "hello"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := stream.UnmarshalBudget(tc.serializer, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s UnmarshalBudget: %v", tc.name, err)
		}
		if _, err := stream.SkipBudget(tc.serializer, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s SkipBudget: %v", tc.name, err)
		}
		if _, err := stream.SkipBudget(tc.serializer, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", tc.name, err)
		}
	}
	blob := values.ByteSlice
	var buf bytes.Buffer
	if _, err := stream.Encode(blob, &buf, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(blob, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob UnmarshalBudget: %v", err)
	}
	if _, err := stream.SkipBudget(blob, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob SkipBudget: %v", err)
	}
}

func TestStreamBudgetMapsAndSlices(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	validStr := binco.ValidatorFn[string](func(string) error { return nil })
	maps := []struct {
		name       string
		serializer stream.Serializer[map[string]string]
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
		if _, err := stream.Encode(tc.serializer, &buf, m); err != nil {
			t.Fatal(err)
		}
		if _, _, err := stream.UnmarshalBudget(tc.serializer, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 10)); err != nil {
			t.Fatalf("%s UnmarshalBudget: %v", tc.name, err)
		}
		if _, err := stream.SkipBudget(tc.serializer, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
			t.Fatalf("%s SkipBudget: %v", tc.name, err)
		}
		if _, err := stream.SkipBudget(tc.serializer, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", tc.name, err)
		}
	}
	checked := values.NewSliceSerializer(values.String, slopts.WithElemValidator[string](validStr))
	var buf bytes.Buffer
	if _, err := stream.Encode(checked, &buf, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(checked, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice UnmarshalBudget: %v", err)
	}
	if _, err := stream.SkipBudget(checked, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice SkipBudget: %v", err)
	}
	fixed := values.NewSliceSerializer(wscalar.Int32)
	var fbuf bytes.Buffer
	if _, err := stream.Encode(fixed, &fbuf, []int32{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(fixed, stream.NewReader(bytes.NewReader(fbuf.Bytes())), binco.NewBudget(100, 3)); err != nil {
		t.Fatalf("fixed slice UnmarshalBudget: %v", err)
	}
	if _, err := stream.SkipBudget(fixed, stream.NewReader(bytes.NewReader(fbuf.Bytes())), binco.NewBudget(100, 3)); err != nil {
		t.Fatalf("fixed slice SkipBudget: %v", err)
	}
}

func TestStreamBudgetCheckedBlob(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	blob := values.NewByteSliceSerializer(bslopts.WithLenValidator(valid))
	var buf bytes.Buffer
	if _, err := stream.Encode(blob, &buf, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(blob, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob UnmarshalBudget: %v", err)
	}
	if _, err := stream.SkipBudget(blob, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob SkipBudget: %v", err)
	}
	if _, err := stream.SkipBudget(blob, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("checked blob over = %v", err)
	}
}

type zeroStreamCodec struct{}

func (zeroStreamCodec) Marshal(int, stream.Writer) (int, error)   { return 0, nil }
func (zeroStreamCodec) Unmarshal(stream.Reader) (int, int, error) { return 0, 0, nil }
func (zeroStreamCodec) Size(int) int                              { return 0 }
func (zeroStreamCodec) Skip(stream.Reader) (int, error)           { return 0, nil }

type errStreamCodec struct{}

func (errStreamCodec) Marshal(int, stream.Writer) (int, error)   { return 0, nil }
func (errStreamCodec) Unmarshal(stream.Reader) (int, int, error) { return 0, 0, errors.New("elem") }
func (errStreamCodec) Size(int) int                              { return 0 }
func (errStreamCodec) Skip(stream.Reader) (int, error)           { return 0, errors.New("elem") }

type negStreamCodec struct{}

func (negStreamCodec) Marshal(int, stream.Writer) (int, error)   { return 1, nil }
func (negStreamCodec) Unmarshal(stream.Reader) (int, int, error) { return -1, 1, nil }
func (negStreamCodec) Size(int) int                              { return 1 }
func (negStreamCodec) Skip(stream.Reader) (int, error)           { return 1, nil }

func TestStreamBudgetZeroAndErrorBranches(t *testing.T) {
	zero := values.NewSliceSerializer(zeroStreamCodec{})
	var buf bytes.Buffer
	if _, err := stream.Encode(zero, &buf, []int{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(zero, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero slice: %v", err)
	}
	if _, err := stream.SkipBudget(zero, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero slice skip: %v", err)
	}
	errList := values.NewSliceSerializer(errStreamCodec{})
	var ebuf bytes.Buffer
	if _, err := stream.Encode(errList, &ebuf, []int{1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(errList, stream.NewReader(bytes.NewReader(ebuf.Bytes())), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("element error not returned")
	}
	if _, err := stream.SkipBudget(errList, stream.NewReader(bytes.NewReader(ebuf.Bytes())), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("skip element error not returned")
	}
	negList := values.NewSliceSerializer(values.String, slopts.WithLenSerializer[string](negStreamCodec{}))
	if _, _, err := stream.UnmarshalBudget(negList, stream.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative slice = %v", err)
	}
	if _, err := stream.SkipBudget(negList, stream.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative slice skip = %v", err)
	}
	noProgress := values.NewMapSerializer(zeroStreamCodec{}, zeroStreamCodec{})
	var mbuf bytes.Buffer
	if _, err := stream.Encode(noProgress, &mbuf, map[int]int{1: 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(noProgress, stream.NewReader(bytes.NewReader(mbuf.Bytes())), binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map: %v", err)
	}
	if _, err := stream.SkipBudget(noProgress, stream.NewReader(bytes.NewReader(mbuf.Bytes())), binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map skip: %v", err)
	}
	negMap := values.NewMapSerializer(values.String, values.String, mapopts.WithLenSerializer[string, string](negStreamCodec{}))
	if _, _, err := stream.UnmarshalBudget(negMap, stream.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map = %v", err)
	}
	if _, err := stream.SkipBudget(negMap, stream.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map skip = %v", err)
	}
}
