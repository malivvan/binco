package direct_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
	sarropts "github.com/malivvan/binco/wire/config/array"
	sstropts "github.com/malivvan/binco/wire/config/string"
	snative "github.com/malivvan/binco/wire/direct"
	wscalar "github.com/malivvan/binco/wire/scalar"
	wvarint "github.com/malivvan/binco/wire/varint"
)

func TestArrayEdgeCases(t *testing.T) {
	// A custom length codec replaces the default positive varint.
	rawLen := snative.NewArraySerializer[[2]int, int](wvarint.Int, sarropts.WithLenSerializer[int](wscalar.Int))
	bs := encodeWire(t, rawLen, [2]int{1, 2})
	if len(bs) != wscalar.Int.Size(0)+2 || bs[0] != 2 {
		t.Fatalf("Marshal with a length codec = %v", bs)
	}
	got, n, err := rawLen.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
	if err != nil || n != len(bs) || got != [2]int{1, 2} {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}

	// A zero-length array has no elements to decode.
	zero := snative.NewArraySerializer[[0]int, int](wvarint.Int)
	zbs := encodeWire(t, zero, [0]int{})
	if len(zbs) != 1 || zbs[0] != 0 {
		t.Fatalf("Marshal of a zero-length array = %v", zbs)
	}
	if got, n, err := zero.Unmarshal(wire.NewReader(bytes.NewReader(zbs))); err != nil ||
		n != 1 || got != [0]int{} {
		t.Fatalf("Unmarshal of a zero-length array = (%v, %d, %v)", got, n, err)
	}

	// Skip advances over the whole array, and applies the same length rule as
	// Unmarshal: an array of another length is rejected, not silently skipped.
	arr := snative.NewArraySerializer[[3]int, int](wvarint.Int)
	abs := encodeWire(t, arr, [3]int{1, 2, 3})
	if n, err := arr.Skip(wire.NewReader(bytes.NewReader(abs))); err != nil || n != len(abs) {
		t.Fatalf("Skip = (%d, %v), want %d bytes", n, err, len(abs))
	}
	for _, n2 := range []int{2, 4} {
		other := encodeWire(t, snative.NewArraySerializer[[2]int, int](wvarint.Int),
			[2]int{1, 2})
		if n2 == 4 {
			other = encodeWire(t, snative.NewArraySerializer[[4]int, int](wvarint.Int),
				[4]int{1, 2, 3, 4})
		}
		if _, err := arr.Skip(wire.NewReader(bytes.NewReader(other))); !errors.Is(err, binco.ErrWrongLength) {
			t.Fatalf("Skip of a %d-element array = %v, want ErrWrongLength", n2, err)
		}
	}
}

func TestEmptyWireText(t *testing.T) {
	if v, n, err := snative.String.Unmarshal(wire.NewReader(bytes.NewReader([]byte{0}))); err != nil || v != "" || n != 1 {
		t.Fatalf("String.Unmarshal = (%q, %d, %v)", v, n, err)
	}

	noop := binco.ValidatorFn[int](func(int) error { return nil })
	valid := snative.NewStringSerializer(sstropts.WithLenValidator(noop))
	if v, n, err := valid.Unmarshal(wire.NewReader(bytes.NewReader([]byte{0}))); err != nil || v != "" || n != 1 {
		t.Fatalf("validated String.Unmarshal = (%q, %d, %v)", v, n, err)
	}

	// A wire that ends before the length is complete.
	empty := func() wire.Reader { return wire.NewReader(bytes.NewReader(nil)) }
	if _, _, err := snative.String.Unmarshal(empty()); !errors.Is(err, io.EOF) {
		t.Fatalf("String.Unmarshal of an empty wire = %v, want io.EOF", err)
	}
	if _, _, err := valid.Unmarshal(empty()); !errors.Is(err, io.EOF) {
		t.Fatalf("validated String.Unmarshal of an empty wire = %v, want io.EOF", err)
	}
}
