package binco_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
)

const fingerprint = "d36b2f28fcf4f7a73be3a18964b84d190205fe57d41e1203788fc330875a874c"

func TestSchemaSerializer(t *testing.T) {
	s := binco.NewSchemaSerializer(fingerprint, varint.Int)
	bs := binco.Encode(s, 300)
	if len(bs) != binco.SchemaFingerprintSize+varint.Int.Size(300) {
		t.Fatalf("size = %d", len(bs))
	}
	if !strings.HasPrefix(string(bs), fingerprint) {
		t.Fatalf("prefix = %q", bs[:binco.SchemaFingerprintSize])
	}
	got, n, err := s.Unmarshal(bs)
	if err != nil || got != 300 || n != len(bs) {
		t.Fatalf("round trip = (%d, %d, %v)", got, n, err)
	}
	if n, err := s.Skip(bs); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}
}

func TestSchemaSerializerMismatch(t *testing.T) {
	s := binco.NewSchemaSerializer(fingerprint, varint.Int)
	bs := binco.Encode(s, 1)
	bs[0] ^= 1
	if _, _, err := s.Unmarshal(bs); !errors.Is(err, binco.ErrSchemaMismatch) {
		t.Fatalf("Unmarshal = %v, want ErrSchemaMismatch", err)
	}
	if _, _, err := s.Unmarshal(bs[:binco.SchemaFingerprintSize-1]); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("truncated Unmarshal = %v, want ErrTruncated", err)
	}
	if _, err := s.Skip(bs); !errors.Is(err, binco.ErrSchemaMismatch) {
		t.Fatalf("Skip mismatch = %v, want ErrSchemaMismatch", err)
	}
	if _, err := s.Skip(bs[:binco.SchemaFingerprintSize-1]); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("truncated Skip = %v, want ErrTruncated", err)
	}
	if err := binco.ValidateSchemaFingerprint("zz"); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("invalid fingerprint = %v, want ErrWrongFormat", err)
	}
	if err := binco.ValidateSchemaFingerprint(strings.Repeat("z", binco.SchemaFingerprintSize)); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("invalid hex fingerprint = %v, want ErrWrongFormat", err)
	}
}

func TestSchemaSerializerInvalidFingerprint(t *testing.T) {
	defer func() {
		r := recover()
		if err, ok := r.(error); !ok || !errors.Is(err, binco.ErrWrongFormat) {
			t.Fatalf("panic = %v, want ErrWrongFormat", r)
		}
	}()
	binco.NewSchemaSerializer("short", varint.Int)
}

func TestSchemaSerializerBudget(t *testing.T) {
	s := binco.NewSchemaSerializer(fingerprint, values.String)
	bs := binco.Encode(s, "hello")

	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(68, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget below total = %v, want ErrBudgetExceeded", err)
	}
	budget := binco.NewBudget(69, 0)
	if got, n, err := binco.UnmarshalBudget(s, bs, budget); err != nil || got != "hello" || n != len(bs) {
		t.Fatalf("UnmarshalBudget = (%q, %d, %v)", got, n, err)
	}
	if budget.Bytes() != 69 {
		t.Fatalf("UnmarshalBudget charged %d bytes, want 69", budget.Bytes())
	}

	if _, err := binco.SkipBudget(s, bs, binco.NewBudget(68, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("SkipBudget below total = %v, want ErrBudgetExceeded", err)
	}
	budget = binco.NewBudget(69, 0)
	if n, err := binco.SkipBudget(s, bs, budget); err != nil || n != len(bs) {
		t.Fatalf("SkipBudget = (%d, %v)", n, err)
	}
	if budget.Bytes() != 69 {
		t.Fatalf("SkipBudget charged %d bytes, want 69", budget.Bytes())
	}
}
