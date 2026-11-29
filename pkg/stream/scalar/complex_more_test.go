package scalar_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco/pkg/stream"
	"github.com/malivvan/binco/pkg/stream/scalar"
)

func TestComplexUnmarshalTruncated(t *testing.T) {
	if _, _, err := scalar.Complex64.Unmarshal(stream.NewReader(bytes.NewReader(nil))); err == nil {
		t.Fatal("empty complex64 stream accepted")
	}
	if _, _, err := scalar.Complex64.Unmarshal(stream.NewReader(bytes.NewReader(make([]byte, 7)))); err == nil {
		t.Fatal("truncated complex64 stream accepted")
	}
	if _, _, err := scalar.Complex128.Unmarshal(stream.NewReader(bytes.NewReader(nil))); err == nil {
		t.Fatal("empty complex128 stream accepted")
	}
	if _, _, err := scalar.Complex128.Unmarshal(stream.NewReader(bytes.NewReader(make([]byte, 15)))); err == nil {
		t.Fatal("truncated complex128 stream accepted")
	}
}
