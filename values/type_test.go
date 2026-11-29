package values_test

import (
	"errors"
	"github.com/malivvan/binco"
	values "github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
	"strconv"
	"testing"
)

// TestTypeSerializerRejectsZeroIdentifiers checks the write-side rule: a
// zero or negative identifier would be written as a huge unsigned number, so it
// is refused instead.
func TestTypeSerializerRejectsZeroIdentifiers(t *testing.T) {
	calls := []struct {
		name string
		call func()
	}{
		{"Marshal zero", func() { values.TypeID.Marshal(0, make([]byte, 8)) }},
		{"Size zero", func() { values.TypeID.Size(0) }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, binco.ErrOverflow) {
					t.Fatalf("panic value %v, want ErrOverflow", err)
				}
			}()
			tc.call()
		})
	}
}

// TestTypeSerializerRejectsBadInput checks the decode-side rule: missing input is
// a truncation, and a zero identifier is out of range.
func TestTypeSerializerRejectsBadInput(t *testing.T) {
	if _, _, err := values.TypeID.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := values.TypeID.Unmarshal([]byte{0}); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Unmarshal of identifier 0 = %v, want ErrOverflow", err)
	}
	if _, err := values.TypeID.Skip([]byte{0}); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Skip of identifier 0 = %v, want ErrOverflow", err)
	}
}

// TestTypedSkipReportsATruncatedIdentifier checks the typed serializer's skip of
// an input that ends before the identifier.
func TestTypedSkipReportsATruncatedIdentifier(t *testing.T) {
	typed := values.NewTypedSerializer(1, varint.Int)
	if _, err := typed.Skip(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Skip(nil) = %v, want ErrTruncated", err)
	}
}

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

const typeidTyp binco.Type = 7

func TestSerializer(t *testing.T) {
	serializer := values.NewTypedSerializer(typeidTyp, varint.Int)
	if serializer.TypeID() != typeidTyp {
		t.Fatalf("TypeID returned %d", serializer.TypeID())
	}
	bs := binco.Encode(serializer, 300)
	if want := []byte{7, 216, 4}; len(bs) != len(want) || bs[0] != 7 {
		t.Fatalf("Marshal = %v, want %v", bs, want)
	}
	if len(bs) != serializer.Size(300) {
		t.Fatalf("Size = %d, Marshal wrote %d", serializer.Size(300), len(bs))
	}
	got, n, err := serializer.Unmarshal(bs)
	if err != nil || n != len(bs) || got != 300 {
		t.Fatalf("Unmarshal = (%d, %d, %v)", got, n, err)
	}
	if n, err = serializer.Skip(bs); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	data, n, err := serializer.UnmarshalData(bs[1:])
	if err != nil || n != 2 || data != 300 {
		t.Fatalf("UnmarshalData = (%d, %d, %v)", data, n, err)
	}
	if n, err = serializer.SkipData(bs[1:]); err != nil || n != 2 {
		t.Fatalf("SkipData = (%d, %v)", n, err)
	}
}

func TestWrongType(t *testing.T) {
	serializer := values.NewTypedSerializer(typeidTyp, varint.Int)
	bs := binco.Encode(values.NewTypedSerializer(typeidTyp+1, varint.Int), 1)

	_, n, err := serializer.Unmarshal(bs)
	if err == nil {
		t.Fatal("Unmarshal of a foreign Type returned no error")
	}
	wrong, ok := errors.AsType[binco.WrongTypeError](err)
	if !ok {
		t.Fatalf("Unmarshal returned %v, want WrongTypeError", err)
	}
	if wrong.Expected() != typeidTyp || wrong.Actual() != typeidTyp+1 {
		t.Fatalf("WrongTypeError carries (%d, %d)", wrong.Expected(), wrong.Actual())
	}
	if n != 1 {
		t.Fatalf("Unmarshal read %d bytes, want 1", n)
	}
	if _, err = serializer.Skip(bs); err == nil {
		t.Fatal("Skip of a foreign Type returned no error")
	}

	if _, _, err = serializer.Unmarshal(nil); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal(nil) returned %v", err)
	}
}

func TestTypeSerializer(t *testing.T) {
	for _, v := range []binco.Type{1, 300, binco.Type(1 << 20)} {
		bs := binco.Encode(values.TypeID, v)
		if len(bs) != values.TypeID.Size(v) {
			t.Fatalf("Size = %d, Marshal wrote %d", values.TypeID.Size(v), len(bs))
		}
		got, n, err := values.TypeID.Unmarshal(bs)
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%d, %d, %v)", bs, got, n, err)
		}
		if n, err = values.TypeID.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}
}
