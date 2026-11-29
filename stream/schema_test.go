package stream_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/varnum"
	bincoVarnum "github.com/malivvan/binco/varnum"
)

const fingerprint = "d36b2f28fcf4f7a73be3a18964b84d190205fe57d41e1203788fc330875a874c"

func TestSchemaSerializerStream(t *testing.T) {
	s := stream.NewSchemaSerializer(fingerprint, varnum.Int)
	bs := binco.Encode(binco.NewSchemaSerializer(fingerprint, bincoVarnum.Int), 300)
	got, n, err := s.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
	if err != nil || got != 300 || n != len(bs) {
		t.Fatalf("round trip = (%d, %d, %v)", got, n, err)
	}
	bs[0] ^= 1
	if _, _, err := s.Unmarshal(stream.NewReader(bytes.NewReader(bs))); !errors.Is(err, binco.ErrSchemaMismatch) {
		t.Fatalf("mismatch = %v, want ErrSchemaMismatch", err)
	}
}
