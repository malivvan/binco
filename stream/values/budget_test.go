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
	for name, s := range map[string]stream.Serializer[string]{
		"plain":   values.String,
		"checked": values.NewStringSerializer(stropts.WithLenValidator(valid)),
	} {
		var buf bytes.Buffer
		if _, err := stream.Encode(s, &buf, "hello"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := stream.UnmarshalBudget(s, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s UnmarshalBudget: %v", name, err)
		}
		if _, err := stream.SkipBudget(s, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s SkipBudget: %v", name, err)
		}
		if _, err := stream.SkipBudget(s, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", name, err)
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
	maps := map[string]stream.Serializer[map[string]string]{
		"plain": values.NewMapSerializer(values.String, values.String),
		"checked": values.NewMapSerializer(values.String, values.String,
			mapopts.WithLenValidator[string, string](valid),
			mapopts.WithKeyValidator[string, string](validStr),
			mapopts.WithValueValidator[string, string](validStr)),
		"sorted": values.NewSortedMapSerializer(values.String, values.String),
	}
	m := map[string]string{"a": "one", "b": "two"}
	for name, s := range maps {
		var buf bytes.Buffer
		if _, err := stream.Encode(s, &buf, m); err != nil {
			t.Fatal(err)
		}
		if _, _, err := stream.UnmarshalBudget(s, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 10)); err != nil {
			t.Fatalf("%s UnmarshalBudget: %v", name, err)
		}
		if _, err := stream.SkipBudget(s, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
			t.Fatalf("%s SkipBudget: %v", name, err)
		}
		if _, err := stream.SkipBudget(s, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", name, err)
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
