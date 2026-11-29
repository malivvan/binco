package binco_test

import (
	"errors"
	"github.com/malivvan/binco"
	"strings"
	"testing"
)

func TestTypeFromHex(t *testing.T) {
	valid := []struct {
		in   string
		want binco.Type
	}{
		{"01", binco.Type{0x01}},
		{"0x01", binco.Type{0x01}},
		{"0X01", binco.Type{0x01}},
		{"0A0b", binco.Type{0x0a, 0x0b}},
		{strings.Repeat("ab", binco.MaxTypeIDSize), make(binco.Type, binco.MaxTypeIDSize)},
	}
	for _, tc := range valid {
		got, err := binco.TypeFromHex(tc.in)
		if err != nil {
			t.Fatalf("TypeFromHex(%q): %v", tc.in, err)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("TypeFromHex(%q) length = %d, want %d", tc.in, len(got), len(tc.want))
		}
		if tc.in[0] != 'a' && !got.Equal(tc.want) {
			t.Fatalf("TypeFromHex(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}

	invalid := []struct {
		in   string
		want error
	}{
		{"", binco.ErrWrongFormat},
		{"0x", binco.ErrWrongFormat},
		{"123", binco.ErrWrongFormat},
		{"zz", binco.ErrWrongFormat},
		{strings.Repeat("ab", binco.MaxTypeIDSize+1), binco.ErrTooLargeLength},
	}
	for _, tc := range invalid {
		if _, err := binco.TypeFromHex(tc.in); !errors.Is(err, tc.want) {
			t.Fatalf("TypeFromHex(%q) = %v, want %v", tc.in, err, tc.want)
		}
	}
}

func TestNewTypeCopies(t *testing.T) {
	in := []byte{0x01, 0x02}
	got := binco.NewType(in)
	in[0] = 0xff
	if got[0] != 0x01 {
		t.Fatalf("NewType aliased its input: %v", got)
	}
}

func TestTypeCloneCopies(t *testing.T) {
	original := binco.Type{0x01, 0x02}
	clone := original.Clone()
	clone[0] = 0xff
	if original[0] != 0x01 {
		t.Fatalf("Clone mutated the original: %v", original)
	}
	original[1] = 0xff
	if clone[1] != 0x02 {
		t.Fatalf("Clone aliased the original: %v", clone)
	}
}

func TestTypeEqualAndZero(t *testing.T) {
	var nilType binco.Type
	if !nilType.IsZero() {
		t.Fatal("nil Type is not zero")
	}
	if !nilType.Equal(binco.Type{}) {
		t.Fatal("nil Type does not equal an empty Type")
	}
	zeroByte := binco.Type{0}
	if zeroByte.IsZero() {
		t.Fatal("one-byte zero Type is zero")
	}
	one := binco.Type{0x01}
	two := binco.Type{0x02}
	if !one.Equal(binco.Type{0x01}) {
		t.Fatal("equal Types compare unequal")
	}
	if one.Equal(two) {
		t.Fatal("different Types compare equal")
	}
}

func TestTypeStringAndLiteral(t *testing.T) {
	typ := binco.Type{0x01, 0xab}
	if got, want := typ.String(), "0x01ab"; got != want {
		t.Fatalf("String = %q, want %q", got, want)
	}
	if got, want := typ.GoLiteral(), "binco.Type{0x01, 0xab}"; got != want {
		t.Fatalf("GoLiteral = %q, want %q", got, want)
	}
	var nilType binco.Type
	if got, want := nilType.String(), "<nil>"; got != want {
		t.Fatalf("nil String = %q, want %q", got, want)
	}
	if got, want := nilType.GoLiteral(), "binco.Type(nil)"; got != want {
		t.Fatalf("nil GoLiteral = %q, want %q", got, want)
	}
}

func TestMustTypeFromHexPanics(t *testing.T) {
	for _, in := range []string{"", "zz", strings.Repeat("ab", binco.MaxTypeIDSize+1)} {
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatalf("MustTypeFromHex(%q) did not panic", in)
				}
				err, ok := r.(error)
				if !ok || (!errors.Is(err, binco.ErrWrongFormat) && !errors.Is(err, binco.ErrTooLargeLength)) {
					t.Fatalf("MustTypeFromHex(%q) panic = %v", in, r)
				}
			}()
			binco.MustTypeFromHex(in)
		}()
	}
}
