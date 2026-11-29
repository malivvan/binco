package scalar_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco/wire"
	"github.com/malivvan/binco/wire/scalar"
)

func TestComplexWire(t *testing.T) {
	v := complex64(complex(1, 2))
	var buf bytes.Buffer
	if _, err := wire.Encode(scalar.Complex64, &buf, v); err != nil {
		t.Fatal(err)
	}
	got, _, err := wire.Decode(scalar.Complex64, bytes.NewReader(buf.Bytes()))
	if err != nil || got != v {
		t.Fatalf("round trip = (%v, %v)", got, err)
	}
}

func TestComplex128Wire(t *testing.T) {
	v := complex128(complex(3, -4))
	var buf bytes.Buffer
	if _, err := wire.Encode(scalar.Complex128, &buf, v); err != nil {
		t.Fatal(err)
	}
	got, n, err := wire.Decode(scalar.Complex128, bytes.NewReader(buf.Bytes()))
	if err != nil || got != v || n != 16 {
		t.Fatalf("complex128 = (%v, %d, %v)", got, n, err)
	}
	if n, err := scalar.Complex128.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()))); err != nil || n != 16 {
		t.Fatalf("complex128 Skip = (%d, %v)", n, err)
	}
	if _, err := scalar.Complex128.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()[:15]))); err == nil {
		t.Fatal("truncated complex128 Skip accepted")
	}
}

func TestComplex64SkipWire(t *testing.T) {
	var buf bytes.Buffer
	if _, err := wire.Encode(scalar.Complex64, &buf, complex64(complex(1, 2))); err != nil {
		t.Fatal(err)
	}
	if n, err := scalar.Complex64.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()))); err != nil || n != 8 {
		t.Fatalf("complex64 Skip = (%d, %v)", n, err)
	}
	if _, err := scalar.Complex64.Skip(wire.NewReader(bytes.NewReader(buf.Bytes()[:7]))); err == nil {
		t.Fatal("truncated complex64 Skip accepted")
	}
}
