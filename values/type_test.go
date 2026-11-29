package values_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
)

var (
	typeidTyp   = binco.Type{0x07}
	typeidOther = binco.Type{0x08}
)

// TestTypeSerializerRejectsEmptyIdentifiers checks the write-side rule: the
// reserved empty identifier is refused instead of being written as a length.
func TestTypeSerializerRejectsEmptyIdentifiers(t *testing.T) {
	calls := []struct {
		name string
		call func()
	}{
		{"Marshal nil", func() { values.TypeID.Marshal(nil, make([]byte, 8)) }},
		{"Size nil", func() { values.TypeID.Size(nil) }},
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

// TestTypeSerializerRejectsBadInput checks the decode-side rules: truncation,
// empty identifiers, non-canonical lengths and oversized identifiers.
func TestTypeSerializerRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want error
	}{
		{"empty", nil, binco.ErrTruncated},
		{"zero length", []byte{0}, binco.ErrOverflow},
		{"oversized", []byte{binco.MaxTypeIDSize + 1}, binco.ErrTooLargeLength},
		{"non-canonical", []byte{0x80, 0x00}, binco.ErrNonCanonical},
		{"truncated body", []byte{0x04, 0x01, 0x02}, binco.ErrTruncated},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := values.TypeID.Unmarshal(tc.in); !errors.Is(err, tc.want) {
				t.Fatalf("Unmarshal(%v) = %v, want %v", tc.in, err, tc.want)
			}
			if _, err := values.TypeID.Skip(tc.in); !errors.Is(err, tc.want) {
				t.Fatalf("Skip(%v) = %v, want %v", tc.in, err, tc.want)
			}
		})
	}
}

// TestTypeSerializerMarshalPanicsOnShortBuffer checks the buffer contract.
func TestTypeSerializerMarshalPanicsOnShortBuffer(t *testing.T) {
	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, binco.ErrBufferTooSmall) {
			t.Fatalf("panic value %v, want ErrBufferTooSmall", err)
		}
	}()
	values.TypeID.Marshal(typeidTyp, make([]byte, values.TypeID.Size(typeidTyp)-1))
}

// TestTypeSerializerRejectsOversizedIdentifier checks the write-side size cap.
func TestTypeSerializerRejectsOversizedIdentifier(t *testing.T) {
	typ := make(binco.Type, binco.MaxTypeIDSize+1)
	for _, call := range []func(){
		func() { values.TypeID.Marshal(typ, make([]byte, 64)) },
		func() { values.TypeID.Size(typ) },
	} {
		func() {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, binco.ErrTooLargeLength) {
					t.Fatalf("panic value %v, want ErrTooLargeLength", err)
				}
			}()
			call()
		}()
	}
}

// TestTypedSkipReportsATruncatedIdentifier checks the typed serializer's skip of
// an input that ends before the identifier.
func TestTypedSkipReportsATruncatedIdentifier(t *testing.T) {
	typed := values.NewTypedSerializer(typeidTyp, varint.Int)
	if _, err := typed.Skip(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Skip(nil) = %v, want ErrTruncated", err)
	}
}

// TestOptionalTypeSerializerNilMarker checks the reserved identifier an interface
// payload writes for a nil value: one zero byte, on the way in and on the way
// out.
func TestOptionalTypeSerializerNilMarker(t *testing.T) {
	bs := binco.Encode(values.OptionalTypeID, nil)
	if len(bs) != 1 || bs[0] != 0 {
		t.Fatalf("Marshal(nil) = %v, want [0]", bs)
	}
	if got := values.OptionalTypeID.Size(nil); got != 1 {
		t.Fatalf("Size(nil) = %d, want 1", got)
	}

	typ, n, err := values.OptionalTypeID.Unmarshal(bs)
	if err != nil || n != 1 || !typ.IsZero() {
		t.Fatalf("Unmarshal([0]) = (%v, %d, %v)", typ, n, err)
	}
	if n, err = values.OptionalTypeID.Skip(bs); err != nil || n != 1 {
		t.Fatalf("Skip([0]) = (%d, %v)", n, err)
	}
}

// TestOptionalTypeSerializerMatchesTypeSerializer checks that every non-empty
// identifier keeps the bytes, size and skip of the plain Type codec.
func TestOptionalTypeSerializerMatchesTypeSerializer(t *testing.T) {
	ids := []binco.Type{
		{0x01},
		{0x07},
		{0x01, 0x2c},
		{0x01, 0x02, 0x03, 0x04},
		binco.MustTypeFromHex("e3759a5bb3baf793"),
		binco.MustTypeFromHex("57f566c50e61b920e7575967224a68ee"),
		binco.MustTypeFromHex("0e8f4f451de831cfee3f9354d8fb932dd4e1d20a952e6d5f2390fc4ee0787aec"),
	}
	for _, v := range ids {
		want := binco.Encode(values.TypeID, v)
		got := binco.Encode(values.OptionalTypeID, v)
		if !bytes.Equal(got, want) {
			t.Fatalf("identifier %v: %v, want %v", v, got, want)
		}
		if values.OptionalTypeID.Size(v) != values.TypeID.Size(v) {
			t.Fatalf("identifier %v: Size differs", v)
		}
		typ, n, err := values.OptionalTypeID.Unmarshal(got)
		if err != nil || n != len(got) || !typ.Equal(v) {
			t.Fatalf("identifier %v: Unmarshal = (%v, %d, %v)", v, typ, n, err)
		}
		if n, err = values.OptionalTypeID.Skip(got); err != nil || n != len(want) {
			t.Fatalf("identifier %v: Skip = (%d, %v)", v, n, err)
		}
	}
}

// TestOptionalTypeSerializerRejectsBadInput checks truncation, non-canonical
// lengths, oversized identifiers and truncated bodies.
func TestOptionalTypeSerializerRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want error
	}{
		{"empty", nil, binco.ErrTruncated},
		{"non-canonical", []byte{0x80, 0x00}, binco.ErrNonCanonical},
		{"oversized", []byte{binco.MaxTypeIDSize + 1}, binco.ErrTooLargeLength},
		{"truncated body", []byte{0x04, 0x01, 0x02}, binco.ErrTruncated},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := values.OptionalTypeID.Unmarshal(tc.in); !errors.Is(err, tc.want) {
				t.Fatalf("Unmarshal(%v) = %v, want %v", tc.in, err, tc.want)
			}
			if _, err := values.OptionalTypeID.Skip(tc.in); !errors.Is(err, tc.want) {
				t.Fatalf("Skip(%v) = %v, want %v", tc.in, err, tc.want)
			}
		})
	}
}

// TestTypeSerializerCopiesOnDecode checks that the decoded value does not alias
// the input buffer.
func TestTypeSerializerCopiesOnDecode(t *testing.T) {
	in := []byte{0x04, 0x01, 0x02, 0x03, 0x04}
	got, _, err := values.TypeID.Unmarshal(in)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	in[1] = 0xff
	if !got.Equal(binco.Type{0x01, 0x02, 0x03, 0x04}) {
		t.Fatalf("Unmarshal aliased its input: %v", got)
	}
}

// TestNewTypedSerializerCopies checks the constructor's defensive copy.
func TestNewTypedSerializerCopies(t *testing.T) {
	typ := binco.Type{0x07}
	serializer := values.NewTypedSerializer(typ, varint.Int)
	typ[0] = 0xff
	if !serializer.TypeID().Equal(binco.Type{0x07}) {
		t.Fatalf("NewTypedSerializer aliased its id: %v", serializer.TypeID())
	}
}

// TestTypedSerializerTypeIDReturnsCopy checks the accessor's defensive copy.
func TestTypedSerializerTypeIDReturnsCopy(t *testing.T) {
	serializer := values.NewTypedSerializer(typeidTyp, varint.Int)
	got := serializer.TypeID()
	got[0] = 0xff
	if !serializer.TypeID().Equal(typeidTyp) {
		t.Fatalf("TypeID returned an aliased id: %v", serializer.TypeID())
	}
}

func TestSerializer(t *testing.T) {
	serializer := values.NewTypedSerializer(typeidTyp, varint.Int)
	if !serializer.TypeID().Equal(typeidTyp) {
		t.Fatalf("TypeID returned %v", serializer.TypeID())
	}
	bs := binco.Encode(serializer, 300)
	if want := []byte{1, 7, 216, 4}; !bytes.Equal(bs, want) {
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

	data, n, err := serializer.UnmarshalData(bs[2:])
	if err != nil || n != 2 || data != 300 {
		t.Fatalf("UnmarshalData = (%d, %d, %v)", data, n, err)
	}
	if n, err = serializer.SkipData(bs[2:]); err != nil || n != 2 {
		t.Fatalf("SkipData = (%d, %v)", n, err)
	}
}

func TestWrongType(t *testing.T) {
	serializer := values.NewTypedSerializer(typeidTyp, varint.Int)
	bs := binco.Encode(values.NewTypedSerializer(typeidOther, varint.Int), 1)

	_, n, err := serializer.Unmarshal(bs)
	if err == nil {
		t.Fatal("Unmarshal of a foreign Type returned no error")
	}
	wrong, ok := errors.AsType[binco.WrongTypeError](err)
	if !ok {
		t.Fatalf("Unmarshal returned %v, want WrongTypeError", err)
	}
	if !wrong.Expected().Equal(typeidTyp) || !wrong.Actual().Equal(typeidOther) {
		t.Fatalf("WrongTypeError carries (%v, %v)", wrong.Expected(), wrong.Actual())
	}
	if n != 2 {
		t.Fatalf("Unmarshal read %d bytes, want 2", n)
	}
	if _, err = serializer.Skip(bs); err == nil {
		t.Fatal("Skip of a foreign Type returned no error")
	}

	if _, _, err = serializer.Unmarshal(nil); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal(nil) returned %v", err)
	}
}

func TestTypeSerializer(t *testing.T) {
	ids := []binco.Type{
		{0x01},
		{0x01, 0x2c},
		{0x01, 0x02, 0x03, 0x04},
		binco.MustTypeFromHex("e3759a5bb3baf793"),
		binco.MustTypeFromHex("57f566c50e61b920e7575967224a68ee"),
		binco.MustTypeFromHex("0e8f4f451de831cfee3f9354d8fb932dd4e1d20a952e6d5f2390fc4ee0787aec"),
	}
	for _, v := range ids {
		bs := binco.Encode(values.TypeID, v)
		if len(bs) != values.TypeID.Size(v) {
			t.Fatalf("Size = %d, Marshal wrote %d", values.TypeID.Size(v), len(bs))
		}
		got, n, err := values.TypeID.Unmarshal(bs)
		if err != nil || n != len(bs) || !got.Equal(v) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}
		if n, err = values.TypeID.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}
}
