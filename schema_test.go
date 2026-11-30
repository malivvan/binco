package binco_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
)

const hash = "d36b2f28fcf4f7a73be3a18964b84d190205fe57d41e1203788fc330875a874c"

func TestSchemaSerializer(t *testing.T) {
	s := binco.NewSchemaSerializer(hash, pkgbyte.Varint.Int)
	bs := binco.Encode(s, 300)
	if len(bs) != binco.SchemaHashSize+pkgbyte.Varint.Int.Size(300) {
		t.Fatalf("size = %d", len(bs))
	}
	if !strings.HasPrefix(string(bs), hash) {
		t.Fatalf("prefix = %q", bs[:binco.SchemaHashSize])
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
	s := binco.NewSchemaSerializer(hash, pkgbyte.Varint.Int)
	bs := binco.Encode(s, 1)
	bs[0] ^= 1
	if _, _, err := s.Unmarshal(bs); !errors.Is(err, binco.ErrSchemaMismatch) {
		t.Fatalf("Unmarshal = %v, want ErrSchemaMismatch", err)
	}
	if _, _, err := s.Unmarshal(bs[:binco.SchemaHashSize-1]); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("truncated Unmarshal = %v, want ErrTruncated", err)
	}
	if _, err := s.Skip(bs); !errors.Is(err, binco.ErrSchemaMismatch) {
		t.Fatalf("Skip mismatch = %v, want ErrSchemaMismatch", err)
	}
	if _, err := s.Skip(bs[:binco.SchemaHashSize-1]); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("truncated Skip = %v, want ErrTruncated", err)
	}
	if err := binco.ValidateSchemaHash("zz"); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("invalid hash = %v, want ErrWrongFormat", err)
	}
	if err := binco.ValidateSchemaHash(strings.Repeat("z", binco.SchemaHashSize)); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("invalid hex hash = %v, want ErrWrongFormat", err)
	}
}

func TestSchemaSerializerInvalidHash(t *testing.T) {
	defer func() {
		r := recover()
		if err, ok := r.(error); !ok || !errors.Is(err, binco.ErrWrongFormat) {
			t.Fatalf("panic = %v, want ErrWrongFormat", r)
		}
	}()
	binco.NewSchemaSerializer("short", pkgbyte.Varint.Int)
}
