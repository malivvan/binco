package scalar_test

import (
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
)

func TestComplex(t *testing.T) {
	c64 := complex64(complex(1, 2))
	bs := binco.Encode(scalar.Complex64, c64)
	if got, want := len(bs), 8; got != want {
		t.Fatalf("complex64 bytes = %d, want %d", got, want)
	}
	back, err := binco.Decode(scalar.Complex64, bs)
	if err != nil || back != c64 {
		t.Fatalf("complex64 round trip = (%v, %v)", back, err)
	}
	if n, err := scalar.Complex64.Skip(bs); err != nil || n != 8 {
		t.Fatalf("skip = (%d, %v)", n, err)
	}

	c128 := complex128(complex(3.5, -4.25))
	bs = binco.Encode(scalar.Complex128, c128)
	if got, want := len(bs), 16; got != want {
		t.Fatalf("complex128 bytes = %d, want %d", got, want)
	}
	back128, err := binco.Decode(scalar.Complex128, bs)
	if err != nil || back128 != c128 {
		t.Fatalf("complex128 round trip = (%v, %v)", back128, err)
	}
}

func TestComplexTruncated(t *testing.T) {
	if _, _, err := scalar.Complex64.Unmarshal(make([]byte, 7)); err == nil {
		t.Fatal("truncated complex64 accepted")
	}
	if _, _, err := scalar.Complex128.Unmarshal(make([]byte, 15)); err == nil {
		t.Fatal("truncated complex128 accepted")
	}
}
