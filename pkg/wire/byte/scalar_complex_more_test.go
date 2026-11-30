package byte_test

import (
	"bytes"
	wpkgbyte "github.com/malivvan/binco/pkg/wire/byte"
	"testing"

	"github.com/malivvan/binco/pkg/wire"
)

func TestComplexUnmarshalTruncated(t *testing.T) {
	if _, _, err := wpkgbyte.Scalar.Complex64.Unmarshal(wire.NewReader(bytes.NewReader(nil))); err == nil {
		t.Fatal("empty complex64 wire accepted")
	}
	if _, _, err := wpkgbyte.Scalar.Complex64.Unmarshal(wire.NewReader(bytes.NewReader(make([]byte, 7)))); err == nil {
		t.Fatal("truncated complex64 wire accepted")
	}
	if _, _, err := wpkgbyte.Scalar.Complex128.Unmarshal(wire.NewReader(bytes.NewReader(nil))); err == nil {
		t.Fatal("empty complex128 wire accepted")
	}
	if _, _, err := wpkgbyte.Scalar.Complex128.Unmarshal(wire.NewReader(bytes.NewReader(make([]byte, 15)))); err == nil {
		t.Fatal("truncated complex128 wire accepted")
	}
}
