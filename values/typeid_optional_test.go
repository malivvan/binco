package values_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/malivvan/binco"
	values "github.com/malivvan/binco/values"
)

// TestOptionalTypeSerializerNilMarker checks the reserved identifier an interface
// payload writes for a nil value: one zero byte, on the way in and on the way
// out.
func TestOptionalTypeSerializerNilMarker(t *testing.T) {
	bs := binco.Encode(values.OptionalTypeID, binco.Type(0))
	if len(bs) != 1 || bs[0] != 0 {
		t.Fatalf("Marshal(0) = %v, want [0]", bs)
	}
	if got := values.OptionalTypeID.Size(0); got != 1 {
		t.Fatalf("Size(0) = %d, want 1", got)
	}

	typ, n, err := values.OptionalTypeID.Unmarshal(bs)
	if err != nil || n != 1 || typ != 0 {
		t.Fatalf("Unmarshal([0]) = (%d, %d, %v)", typ, n, err)
	}
	if n, err = values.OptionalTypeID.Skip(bs); err != nil || n != 1 {
		t.Fatalf("Skip([0]) = (%d, %v)", n, err)
	}
}

// TestOptionalTypeSerializerMatchesTypeSerializer checks that every non-zero
// identifier keeps the bytes, size and skip of the plain Type codec.
func TestOptionalTypeSerializerMatchesTypeSerializer(t *testing.T) {
	for _, v := range []binco.Type{1, 7, 127, 128, 300, 1 << 20} {
		want := binco.Encode(values.TypeID, v)
		got := binco.Encode(values.OptionalTypeID, v)
		if len(got) != len(want) {
			t.Fatalf("identifier %d: %v, want %v", v, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("identifier %d: %v, want %v", v, got, want)
			}
		}
		if values.OptionalTypeID.Size(v) != values.TypeID.Size(v) {
			t.Fatalf("identifier %d: Size differs", v)
		}
		typ, n, err := values.OptionalTypeID.Unmarshal(got)
		if err != nil || n != len(got) || typ != v {
			t.Fatalf("identifier %d: Unmarshal = (%d, %d, %v)", v, typ, n, err)
		}
		if n, err = values.OptionalTypeID.Skip(got); err != nil || n != len(want) {
			t.Fatalf("identifier %d: Skip = (%d, %v)", v, n, err)
		}
	}
}

// TestOptionalTypeSerializerRejectsBadInput checks truncation, non-canonical
// encodings and the identifier width: an identifier above the host's int cannot
// be held by binco.Type, and Skip must agree with Unmarshal about it.
func TestOptionalTypeSerializerRejectsBadInput(t *testing.T) {
	if _, _, err := values.OptionalTypeID.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := values.OptionalTypeID.Unmarshal([]byte{0x80, 0x00}); !errors.Is(err, binco.ErrNonCanonical) {
		t.Fatalf("Unmarshal of a non-canonical identifier = %v, want ErrNonCanonical", err)
	}
	// MaxUint64 is not an identifier: the range stops at MaxInt64.
	over := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}
	if _, _, err := values.OptionalTypeID.Unmarshal(over); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Unmarshal of MaxUint64 = %v, want ErrOverflow", err)
	}
	if _, err := values.OptionalTypeID.Skip(over); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Skip of MaxUint64 = %v, want ErrOverflow", err)
	}

	if strconv.IntSize == 32 {
		// MaxInt64 fits PositiveInt64 but not binco.Type on a 32-bit host.
		big := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f}
		if _, _, err := values.OptionalTypeID.Unmarshal(big); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("Unmarshal of MaxInt64 = %v, want ErrOverflow", err)
		}
		if _, err := values.OptionalTypeID.Skip(big); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("Skip of MaxInt64 = %v, want ErrOverflow", err)
		}
	}
}
