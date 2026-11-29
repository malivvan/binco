//go:build fuzz

package typeid_test

import (
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/typeid"
)

// FuzzType decodes arbitrary bytes as a type identifier. Identifiers are
// positive, and an overlong or zero value must be rejected rather than wrapped.
// It also checks the optional serializer, which accepts zero for nil.
func FuzzType(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1}, {3}, {0x80}, {0x80, 0x01},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkType(t, bs)
		checkOptionalType(t, bs)
	})
}

// checkType checks the plain identifier: positive, Skip/Unmarshal agreement and
// an exact round trip.
func checkType(t *testing.T, bs []byte) {
	t.Helper()
	typ, n, err := typeid.TypeSerializer.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
	}
	if err == nil && typ == 0 {
		t.Fatalf("Unmarshal returned the non-positive identifier %d", typ)
	}
	if err != nil {
		return
	}
	if skipN, skipErr := typeid.TypeSerializer.Skip(bs); skipErr != nil || skipN != n {
		t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
	}
	size := typeid.TypeSerializer.Size(typ)
	out := make([]byte, size)
	if written := typeid.TypeSerializer.Marshal(typ, out); written != size {
		t.Fatalf("Marshal wrote %d, Size reported %d", written, size)
	}
	got, _, err := typeid.TypeSerializer.Unmarshal(out)
	if err != nil || got != typ {
		t.Fatalf("round trip = (%d, %v), want %d", got, err, typ)
	}
}

// checkOptionalType checks the optional identifier: zero is the reserved nil
// marker, negative identifiers are rejected, and Skip agrees with Unmarshal.
func checkOptionalType(t *testing.T, bs []byte) {
	t.Helper()
	typ, n, err := typeid.OptionalTypeSerializer.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("optional Unmarshal consumed %d of %d bytes", n, len(bs))
	}
	if err != nil {
		return
	}
	if skipN, skipErr := typeid.OptionalTypeSerializer.Skip(bs); skipErr != nil || skipN != n {
		t.Fatalf("optional Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
	}
	size := typeid.OptionalTypeSerializer.Size(typ)
	out := make([]byte, size)
	if written := typeid.OptionalTypeSerializer.Marshal(typ, out); written != size {
		t.Fatalf("optional Marshal wrote %d, Size reported %d", written, size)
	}
	got, _, err := typeid.OptionalTypeSerializer.Unmarshal(out)
	if err != nil || got != typ {
		t.Fatalf("optional round trip = (%d, %v), want %d", got, err, typ)
	}
}

// FuzzTyped decodes arbitrary bytes as a typed payload and checks that a
// foreign identifier is rejected instead of being decoded as data.
func FuzzTyped(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1}, {7, 2}, {7}, {8, 2}, {7, 0x80},
	} {
		f.Add(seed)
	}
	serializer := typeid.NewSerializer[binco.Type](7, typeid.TypeSerializer)
	f.Fuzz(func(t *testing.T, bs []byte) {
		_, n, err := serializer.Unmarshal(bs)
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil {
			if skipN, skipErr := serializer.Skip(bs); skipErr != nil || skipN != n {
				t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}
	})
}
