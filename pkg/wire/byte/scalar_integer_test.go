package byte_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	wpkgbyte "github.com/malivvan/binco/pkg/wire/byte"
)

func TestSkipInteger(t *testing.T) {
	cases := []struct {
		name string
		fn   func(wire.Reader) (int, error)
		size int
	}{
		{"8", wpkgbyte.SkipInteger8, 1},
		{"16", wpkgbyte.SkipInteger16, 2},
		{"32", wpkgbyte.SkipInteger32, 4},
		{"64", wpkgbyte.SkipInteger64, 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := bytes.NewReader(append(make([]byte, tc.size), 0xaa))
			n, err := tc.fn(r)
			if err != nil || n != tc.size {
				t.Fatalf("skip = (%d, %v), want (%d, nil)", n, err, tc.size)
			}
			b, _ := r.ReadByte()
			if b != 0xaa {
				t.Fatalf("next byte = %#x, want 0xaa", b)
			}
		})
	}
}

func TestSkipIntegerTruncated(t *testing.T) {
	r := bytes.NewReader([]byte{1})
	if _, err := wpkgbyte.SkipInteger16(r); !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("skip = %v, want a truncation error", err)
	}
}
