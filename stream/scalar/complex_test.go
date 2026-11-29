package scalar_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/scalar"
)

func TestComplexStream(t *testing.T) {
	v := complex64(complex(1, 2))
	var buf bytes.Buffer
	if _, err := stream.Encode(scalar.Complex64, &buf, v); err != nil {
		t.Fatal(err)
	}
	got, _, err := stream.Decode(scalar.Complex64, bytes.NewReader(buf.Bytes()))
	if err != nil || got != v {
		t.Fatalf("round trip = (%v, %v)", got, err)
	}
}
