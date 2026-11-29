package stream_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	wvalues "github.com/malivvan/binco/stream/values"
	"github.com/malivvan/binco/stream/varint"
	bincoVarnum "github.com/malivvan/binco/varint"
)

const fingerprint = "d36b2f28fcf4f7a73be3a18964b84d190205fe57d41e1203788fc330875a874c"

func TestSchemaSerializerStream(t *testing.T) {
	s := stream.NewSchemaSerializer(fingerprint, varint.Int)
	bs := binco.Encode(binco.NewSchemaSerializer(fingerprint, bincoVarnum.Int), 300)
	got, n, err := s.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
	if err != nil || got != 300 || n != len(bs) {
		t.Fatalf("round trip = (%d, %d, %v)", got, n, err)
	}
	if got := s.Size(300); got != len(bs) {
		t.Fatalf("Size = %d, want %d", got, len(bs))
	}
	if n, err := s.Skip(stream.NewReader(bytes.NewReader(bs))); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}
	bs[0] ^= 1
	if _, _, err := s.Unmarshal(stream.NewReader(bytes.NewReader(bs))); !errors.Is(err, binco.ErrSchemaMismatch) {
		t.Fatalf("mismatch = %v, want ErrSchemaMismatch", err)
	}
	if _, err := s.Skip(stream.NewReader(bytes.NewReader(bs))); !errors.Is(err, binco.ErrSchemaMismatch) {
		t.Fatalf("Skip mismatch = %v, want ErrSchemaMismatch", err)
	}
	if _, _, err := s.Unmarshal(stream.NewReader(bytes.NewReader(bs[:63]))); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated = %v, want io.ErrUnexpectedEOF", err)
	}
	defer func() {
		r := recover()
		if err, ok := r.(error); !ok || !errors.Is(err, binco.ErrWrongFormat) {
			t.Fatalf("invalid fingerprint panic = %v", r)
		}
	}()
	stream.NewSchemaSerializer("short", varint.Int)
}

func TestSchemaSerializerMarshalStream(t *testing.T) {
	s := stream.NewSchemaSerializer(fingerprint, varint.Int)
	var buf bytes.Buffer
	n, err := s.Marshal(300, &buf)
	if err != nil || n != s.Size(300) || buf.Len() != n {
		t.Fatalf("Marshal = (%d, %v, len %d)", n, err, buf.Len())
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte(fingerprint)) {
		t.Fatalf("payload does not start with the fingerprint")
	}
	got, _, err := s.Unmarshal(stream.NewReader(bytes.NewReader(buf.Bytes())))
	if err != nil || got != 300 {
		t.Fatalf("round trip = (%d, %v)", got, err)
	}
}

func TestSchemaSerializerBudget(t *testing.T) {
	s := stream.NewSchemaSerializer(fingerprint, wvalues.String)
	var buf bytes.Buffer
	if _, err := stream.Encode(s, &buf, "hello"); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	bs := buf.Bytes()

	if _, _, err := stream.UnmarshalBudget(s, stream.NewReader(bytes.NewReader(bs)), binco.NewBudget(68, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("UnmarshalBudget below total = %v, want ErrBudgetExceeded", err)
	}
	budget := binco.NewBudget(69, 0)
	if got, n, err := stream.UnmarshalBudget(s, stream.NewReader(bytes.NewReader(bs)), budget); err != nil || got != "hello" || n != len(bs) {
		t.Fatalf("UnmarshalBudget = (%q, %d, %v)", got, n, err)
	}
	if budget.Bytes() != 69 {
		t.Fatalf("UnmarshalBudget charged %d bytes, want 69", budget.Bytes())
	}

	if _, err := stream.SkipBudget(s, stream.NewReader(bytes.NewReader(bs)), binco.NewBudget(68, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("SkipBudget below total = %v, want ErrBudgetExceeded", err)
	}
	budget = binco.NewBudget(69, 0)
	if n, err := stream.SkipBudget(s, stream.NewReader(bytes.NewReader(bs)), budget); err != nil || n != len(bs) {
		t.Fatalf("SkipBudget = (%d, %v)", n, err)
	}
	if budget.Bytes() != 69 {
		t.Fatalf("SkipBudget charged %d bytes, want 69", budget.Bytes())
	}
}
