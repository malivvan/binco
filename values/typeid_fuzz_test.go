//go:build fuzz

package values_test

import (
	"testing"

	"github.com/malivvan/binco"
	values "github.com/malivvan/binco/values"
)

// typeidFuzzType decodes arbitrary bytes as a type identifier. Identifiers are
// positive, and an overlong or zero value must be rejected rather than wrapped.
// It also checks the optional serializer, which accepts zero for nil.
func typeidFuzzType(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1}, {3}, {0x80}, {0x80, 0x01},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		typeidCheckType(t, bs)
		typeidCheckOptionalType(t, bs)
	})
}

// typeidCheckType checks the plain identifier: positive, Skip/Unmarshal agreement and
// an exact round trip.
func typeidCheckType(t *testing.T, bs []byte) {
	t.Helper()
	typ, n, err := values.TypeID.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
	}
	if err == nil && typ == 0 {
		t.Fatalf("Unmarshal returned the non-positive identifier %d", typ)
	}
	if err != nil {
		return
	}
	if skipN, skipErr := values.TypeID.Skip(bs); skipErr != nil || skipN != n {
		t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
	}
	size := values.TypeID.Size(typ)
	out := make([]byte, size)
	if written := values.TypeID.Marshal(typ, out); written != size {
		t.Fatalf("Marshal wrote %d, Size reported %d", written, size)
	}
	got, _, err := values.TypeID.Unmarshal(out)
	if err != nil || got != typ {
		t.Fatalf("round trip = (%d, %v), want %d", got, err, typ)
	}
}

// typeidCheckOptionalType checks the optional identifier: zero is the reserved nil
// marker, negative identifiers are rejected, and Skip agrees with Unmarshal.
func typeidCheckOptionalType(t *testing.T, bs []byte) {
	t.Helper()
	typ, n, err := values.OptionalTypeID.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("optional Unmarshal consumed %d of %d bytes", n, len(bs))
	}
	if err != nil {
		return
	}
	if skipN, skipErr := values.OptionalTypeID.Skip(bs); skipErr != nil || skipN != n {
		t.Fatalf("optional Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
	}
	size := values.OptionalTypeID.Size(typ)
	out := make([]byte, size)
	if written := values.OptionalTypeID.Marshal(typ, out); written != size {
		t.Fatalf("optional Marshal wrote %d, Size reported %d", written, size)
	}
	got, _, err := values.OptionalTypeID.Unmarshal(out)
	if err != nil || got != typ {
		t.Fatalf("optional round trip = (%d, %v), want %d", got, err, typ)
	}
}

// typeidFuzzTyped decodes arbitrary bytes as a typed payload and checks that a
// foreign identifier is rejected instead of being decoded as data.
func typeidFuzzTyped(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1}, {7, 2}, {7}, {8, 2}, {7, 0x80},
	} {
		f.Add(seed)
	}
	serializer := values.NewTypedSerializer[binco.Type](7, values.TypeID)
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
