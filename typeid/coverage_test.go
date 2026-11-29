package typeid_test

import (
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/typeid"
	"github.com/malivvan/binco/varint"
)

// TestTypeSerializerRejectsZeroIdentifiers checks the write-side rule: a
// zero or negative identifier would be written as a huge unsigned number, so it
// is refused instead.
func TestTypeSerializerRejectsZeroIdentifiers(t *testing.T) {
	calls := []struct {
		name string
		call func()
	}{
		{"Marshal zero", func() { typeid.TypeSerializer.Marshal(0, make([]byte, 8)) }},
		{"Size zero", func() { typeid.TypeSerializer.Size(0) }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, binco.ErrOverflow) {
					t.Fatalf("panic value %v, want ErrOverflow", err)
				}
			}()
			tc.call()
		})
	}
}

// TestTypeSerializerRejectsBadInput checks the decode-side rule: missing input is
// a truncation, and a zero identifier is out of range.
func TestTypeSerializerRejectsBadInput(t *testing.T) {
	if _, _, err := typeid.TypeSerializer.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := typeid.TypeSerializer.Unmarshal([]byte{0}); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Unmarshal of identifier 0 = %v, want ErrOverflow", err)
	}
	if _, err := typeid.TypeSerializer.Skip([]byte{0}); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Skip of identifier 0 = %v, want ErrOverflow", err)
	}
}

// TestTypedSkipReportsATruncatedIdentifier checks the typed serializer's skip of
// an input that ends before the identifier.
func TestTypedSkipReportsATruncatedIdentifier(t *testing.T) {
	typed := typeid.NewSerializer(1, varint.Int)
	if _, err := typed.Skip(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Skip(nil) = %v, want ErrTruncated", err)
	}
}
