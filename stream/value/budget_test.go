package value_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/value"
)

func TestDecodeBudgetNestedElements(t *testing.T) {
	s := value.NewSliceSerializer(value.NewSliceSerializer(value.String))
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
