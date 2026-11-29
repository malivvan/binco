package binco_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/varnum"
)

const fingerprint = "d36b2f28fcf4f7a73be3a18964b84d190205fe57d41e1203788fc330875a874c"

func TestSchemaSerializer(t *testing.T) {
	s := binco.NewSchemaSerializer(fingerprint, varnum.Int)
	bs := binco.Encode(s, 300)
	if len(bs) != binco.SchemaFingerprintSize+varnum.Int.Size(300) {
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
	s := binco.NewSchemaSerializer(fingerprint, varnum.Int)
	bs := binco.Encode(s, 1)
	bs[0] ^= 1
	if _, _, err := s.Unmarshal(bs); !errors.Is(err, binco.ErrSchemaMismatch) {
		t.Fatalf("Unmarshal = %v, want ErrSchemaMismatch", err)
	}
	if _, _, err := s.Unmarshal(bs[:binco.SchemaFingerprintSize-1]); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("truncated Unmarshal = %v, want ErrTruncated", err)
	}
}

func TestSchemaSerializerInvalidFingerprint(t *testing.T) {
	defer func() {
		if err, ok := recover().(error); !ok || !errors.Is(err, binco.ErrWrongFormat) {
			t.Fatalf("panic = %v, want ErrWrongFormat", recover())
		}
	}()
	binco.NewSchemaSerializer("short", varnum.Int)
}
