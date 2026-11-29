package values_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
)

var (
	typeidTyp   = binco.Type{0x07}
	typeidOther = binco.Type{0x08}
)

// TestTypeSerializerRejectsEmptyIdentifiers checks the write-side rule: the
// reserved empty identifier is refused instead of being written as a length.
func TestTypeSerializerRejectsEmptyIdentifiers(t *testing.T) {
	if _, err := svalues.TypeID.Marshal(nil, &bytes.Buffer{}); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Marshal(nil) = %v, want ErrOverflow", err)
	}

	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("panic value %v, want ErrOverflow", err)
		}
	}()
	svalues.TypeID.Size(nil)
}

// TestTypeSerializerRejectsBadInput checks the decode-side rules: an empty
// stream is io.EOF, an empty identifier is out of range, and an oversized
// identifier is rejected before its body is read.
func TestTypeSerializerRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want error
	}{
		{"empty stream", nil, io.EOF},
		{"zero length", []byte{0}, binco.ErrOverflow},
		{"oversized", []byte{binco.MaxTypeIDSize + 1}, binco.ErrTooLargeLength},
		{"non-canonical", []byte{0x80, 0x00}, binco.ErrNonCanonical},
		{"truncated body", []byte{0x04, 0x01}, io.ErrUnexpectedEOF},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := svalues.TypeID.Unmarshal(reader(tc.in...)); !errors.Is(err, tc.want) {
				t.Fatalf("Unmarshal(%v) = %v, want %v", tc.in, err, tc.want)
			}
			if _, err := svalues.TypeID.Skip(reader(tc.in...)); !errors.Is(err, tc.want) {
				t.Fatalf("Skip(%v) = %v, want %v", tc.in, err, tc.want)
			}
		})
	}
}

// TestTypedSkipReportsAnEmptyStream checks the typed serializer's skip of a
// stream that ends before the identifier.
func TestTypedSkipReportsAnEmptyStream(t *testing.T) {
	typed := svalues.NewTypedSerializer(typeidTyp, svarint.Int)
	if _, err := typed.Skip(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty stream = %v, want io.EOF", err)
	}
}

// TestOptionalTypeSerializerNilMarker checks the reserved identifier an interface
// payload writes for a nil value: one zero byte, on the way in and on the way
// out.
func TestOptionalTypeSerializerNilMarker(t *testing.T) {
	bs := encode(t, svalues.OptionalTypeID, nil)
	if len(bs) != 1 || bs[0] != 0 {
		t.Fatalf("Marshal(nil) = %v, want [0]", bs)
	}

	typ, n, err := svalues.OptionalTypeID.Unmarshal(reader(bs...))
	if err != nil || n != 1 || !typ.IsZero() {
		t.Fatalf("Unmarshal([0]) = (%v, %d, %v)", typ, n, err)
	}
	if n, err = svalues.OptionalTypeID.Skip(reader(bs...)); err != nil || n != 1 {
		t.Fatalf("Skip([0]) = (%d, %v)", n, err)
	}
}

// TestOptionalTypeSerializerMatchesTypeSerializer checks that every non-empty
// identifier keeps the bytes and size of the plain Type codec.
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
		want := encode(t, svalues.TypeID, v)
		got := encode(t, svalues.OptionalTypeID, v)
		if !bytes.Equal(got, want) {
			t.Fatalf("identifier %v: %v, want %v", v, got, want)
		}
		typ, n, err := svalues.OptionalTypeID.Unmarshal(reader(got...))
		if err != nil || n != len(got) || !typ.Equal(v) {
			t.Fatalf("identifier %v: Unmarshal = (%v, %d, %v)", v, typ, n, err)
		}
		if n, err = svalues.OptionalTypeID.Skip(reader(got...)); err != nil || n != len(want) {
			t.Fatalf("identifier %v: Skip = (%d, %v)", v, n, err)
		}
	}
}

// TestOptionalTypeSerializerRejectsBadInput checks the stream rules: an empty
// stream is io.EOF, non-canonical lengths and oversized identifiers are
// rejected, and a truncated body is io.ErrUnexpectedEOF.
func TestOptionalTypeSerializerRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want error
	}{
		{"empty stream", nil, io.EOF},
		{"non-canonical", []byte{0x80, 0x00}, binco.ErrNonCanonical},
		{"oversized", []byte{binco.MaxTypeIDSize + 1}, binco.ErrTooLargeLength},
		{"truncated body", []byte{0x04, 0x01}, io.ErrUnexpectedEOF},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := svalues.OptionalTypeID.Unmarshal(reader(tc.in...)); !errors.Is(err, tc.want) {
				t.Fatalf("Unmarshal(%v) = %v, want %v", tc.in, err, tc.want)
			}
			if _, err := svalues.OptionalTypeID.Skip(reader(tc.in...)); !errors.Is(err, tc.want) {
				t.Fatalf("Skip(%v) = %v, want %v", tc.in, err, tc.want)
			}
		})
	}
}

func typeidReader(bs ...byte) stream.Reader {
	return stream.NewReader(bytes.NewReader(bs))
}

func typeidEncode[T any](t *testing.T, s stream.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	n, err := s.Marshal(v, stream.NewWriter(&buf))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if n != buf.Len() || n != s.Size(v) {
		t.Fatalf("Marshal reported %d bytes, wrote %d, Size returned %d",
			n, buf.Len(), s.Size(v))
	}
	return buf.Bytes()
}

func TestSerializer(t *testing.T) {
	serializer := svalues.NewTypedSerializer(typeidTyp, svarint.Int)
	if !serializer.TypeID().Equal(typeidTyp) {
		t.Fatalf("TypeID returned %v", serializer.TypeID())
	}

	bs := typeidEncode(t, serializer, 300)
	if want := []byte{1, 7, 216, 4}; !bytes.Equal(bs, want) {
		t.Fatalf("Marshal = %v, want %v", bs, want)
	}

	got, n, err := serializer.Unmarshal(typeidReader(bs...))
	if err != nil || n != len(bs) || got != 300 {
		t.Fatalf("Unmarshal = (%d, %d, %v)", got, n, err)
	}

	if n, err = serializer.Skip(typeidReader(bs...)); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	data, n, err := serializer.UnmarshalData(typeidReader(bs[2:]...))
	if err != nil || n != 2 || data != 300 {
		t.Fatalf("UnmarshalData = (%d, %d, %v)", data, n, err)
	}
	if n, err = serializer.SkipData(typeidReader(bs[2:]...)); err != nil || n != 2 {
		t.Fatalf("SkipData = (%d, %v)", n, err)
	}
}

func TestWrongType(t *testing.T) {
	serializer := svalues.NewTypedSerializer(typeidTyp, svarint.Int)
	bs := typeidEncode(t, svalues.NewTypedSerializer(typeidOther, svarint.Int), 1)

	_, n, err := serializer.Unmarshal(typeidReader(bs...))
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
	if _, err = serializer.Skip(typeidReader(bs...)); err == nil {
		t.Fatal("Skip of a foreign Type returned no error")
	}

	if _, _, err = serializer.Unmarshal(typeidReader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream returned %v", err)
	}
	if _, _, err = serializer.Unmarshal(typeidReader(0x80)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated Type returned %v", err)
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
		bs := typeidEncode(t, svalues.TypeID, v)

		got, n, err := svalues.TypeID.Unmarshal(typeidReader(bs...))
		if err != nil || n != len(bs) || !got.Equal(v) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}

		if n, err = svalues.TypeID.Skip(typeidReader(bs...)); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}
	if _, _, err := svalues.TypeID.Unmarshal(typeidReader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream returned %v", err)
	}
}

type typeidFailingWriter struct{ err error }

func (w typeidFailingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w typeidFailingWriter) WriteByte(c byte) error            { return w.err }
func (w typeidFailingWriter) WriteString(s string) (int, error) { return 0, w.err }

func TestTypeIDWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	w := typeidFailingWriter{err: want}

	if _, err := svalues.TypeID.Marshal(typeidTyp, w); !errors.Is(err, want) {
		t.Fatalf("TypeSerializer.Marshal returned %v, want %v", err, want)
	}
	if _, err := svalues.NewTypedSerializer(typeidTyp, svarint.Int).Marshal(1, w); !errors.Is(err, want) {
		t.Fatalf("Serializer.Marshal returned %v, want %v", err, want)
	}
}
