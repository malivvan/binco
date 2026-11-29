package values_test

import (
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/values"
)

func TestDecodeBudgetNestedElements(t *testing.T) {
	s := values.NewSliceSerializer(values.NewSliceSerializer(values.String))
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
	s := values.NewSliceSerializer(values.String)
	bs := binco.Encode(s, []string{"abc", "def"})
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(5, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget = %v, want ErrBudgetExceeded", err)
	}
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(6, 0)); err != nil {
		t.Fatalf("DecodeBudget with exact bytes: %v", err)
	}
}

func TestDecodeBudgetNilIsNoOp(t *testing.T) {
	s := values.NewSliceSerializer(values.String)
	bs := binco.Encode(s, []string{"abc"})
	if _, err := binco.DecodeBudget(s, bs, nil); err != nil {
		t.Fatalf("nil budget: %v", err)
	}
}
