package typeid_test

import (
	"bytes"
	"errors"
	"io"
	"strconv"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream/typeid"
)

// TestOptionalTypeSerializerNilMarker checks the reserved identifier an interface
// payload writes for a nil value: one zero byte, on the way in and on the way
// out.
func TestOptionalTypeSerializerNilMarker(t *testing.T) {
	bs := encode(t, typeid.OptionalTypeSerializer, binco.Type(0))
	if len(bs) != 1 || bs[0] != 0 {
		t.Fatalf("Marshal(0) = %v, want [0]", bs)
	}

	typ, n, err := typeid.OptionalTypeSerializer.Unmarshal(reader(bs...))
	if err != nil || n != 1 || typ != 0 {
		t.Fatalf("Unmarshal([0]) = (%d, %d, %v)", typ, n, err)
	}
	if n, err = typeid.OptionalTypeSerializer.Skip(reader(bs...)); err != nil || n != 1 {
		t.Fatalf("Skip([0]) = (%d, %v)", n, err)
	}
}

// TestOptionalTypeSerializerMatchesTypeSerializer checks that every non-zero
// identifier keeps the bytes and size of the plain Type codec.
func TestOptionalTypeSerializerMatchesTypeSerializer(t *testing.T) {
	for _, v := range []binco.Type{1, 7, 127, 128, 300, 1 << 20} {
		want := encode(t, typeid.TypeSerializer, v)
		got := encode(t, typeid.OptionalTypeSerializer, v)
		if !bytes.Equal(got, want) {
			t.Fatalf("identifier %d: %v, want %v", v, got, want)
		}
		typ, n, err := typeid.OptionalTypeSerializer.Unmarshal(reader(got...))
		if err != nil || n != len(got) || typ != v {
			t.Fatalf("identifier %d: Unmarshal = (%d, %d, %v)", v, typ, n, err)
		}
		if n, err = typeid.OptionalTypeSerializer.Skip(reader(got...)); err != nil || n != len(want) {
			t.Fatalf("identifier %d: Skip = (%d, %v)", v, n, err)
		}
	}
}

// TestOptionalTypeSerializerRejectsBadInput checks the stream rules: an empty
// stream is io.EOF, a non-canonical identifier is rejected, and on a 32-bit host
// Skip agrees with Unmarshal about an identifier that does not fit binco.Type.
func TestOptionalTypeSerializerRejectsBadInput(t *testing.T) {
	if _, _, err := typeid.OptionalTypeSerializer.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream = %v, want io.EOF", err)
	}
	if _, err := typeid.OptionalTypeSerializer.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty stream = %v, want io.EOF", err)
	}
	if _, _, err := typeid.OptionalTypeSerializer.Unmarshal(reader(0x80, 0x00)); !errors.Is(err, binco.ErrNonCanonical) {
		t.Fatalf("Unmarshal of a non-canonical identifier = %v, want ErrNonCanonical", err)
	}
	over := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}
	if _, _, err := typeid.OptionalTypeSerializer.Unmarshal(reader(over...)); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Unmarshal of MaxUint64 = %v, want ErrOverflow", err)
	}
	if _, err := typeid.OptionalTypeSerializer.Skip(reader(over...)); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Skip of MaxUint64 = %v, want ErrOverflow", err)
	}

	if strconv.IntSize == 32 {
		big := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f}
		if _, _, err := typeid.OptionalTypeSerializer.Unmarshal(reader(big...)); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("Unmarshal of MaxInt64 = %v, want ErrOverflow", err)
		}
		if _, err := typeid.OptionalTypeSerializer.Skip(reader(big...)); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("Skip of MaxInt64 = %v, want ErrOverflow", err)
		}
	}
}
