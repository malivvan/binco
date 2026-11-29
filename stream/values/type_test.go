package values_test

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
	"io"
	"strconv"
	"testing"
)

// TestTypeSerializerRejectsNonPositiveIdentifiers checks the write-side rule: a
// zero or negative identifier is refused instead of being written as a huge
// unsigned number.
func TestTypeSerializerRejectsNonPositiveIdentifiers(t *testing.T) {
	calls := []struct {
		name string
		call func() (int, error)
	}{
		{"Marshal zero", func() (int, error) { return svalues.TypeID.Marshal(0, &bytes.Buffer{}) }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.call(); !errors.Is(err, binco.ErrOverflow) {
				t.Fatalf("%s = %v, want ErrOverflow", tc.name, err)
			}
		})
	}

	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("panic value %v, want ErrOverflow", err)
		}
	}()
	svalues.TypeID.Size(0)
}

// TestTypeSerializerRejectsBadInput checks the decode-side rule: a missing
// identifier is a clean end of stream, and identifier zero is out of range.
func TestTypeSerializerRejectsBadInput(t *testing.T) {
	if _, _, err := svalues.TypeID.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream = %v, want io.EOF", err)
	}
	if _, _, err := svalues.TypeID.Unmarshal(bytes.NewReader([]byte{0})); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Unmarshal of identifier 0 = %v, want ErrOverflow", err)
	}
	if _, err := svalues.TypeID.Skip(bytes.NewReader([]byte{0})); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Skip of identifier 0 = %v, want ErrOverflow", err)
	}
}

// TestTypedSkipReportsAnEmptyStream checks the typed serializer's skip of a
// stream that ends before the identifier.
func TestTypedSkipReportsAnEmptyStream(t *testing.T) {
	typed := svalues.NewTypedSerializer(1, svarint.Int)
	if _, err := typed.Skip(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty stream = %v, want io.EOF", err)
	}
}

// TestOptionalTypeSerializerNilMarker checks the reserved identifier an interface
// payload writes for a nil value: one zero byte, on the way in and on the way
// out.
func TestOptionalTypeSerializerNilMarker(t *testing.T) {
	bs := encode(t, svalues.OptionalTypeID, binco.Type(0))
	if len(bs) != 1 || bs[0] != 0 {
		t.Fatalf("Marshal(0) = %v, want [0]", bs)
	}

	typ, n, err := svalues.OptionalTypeID.Unmarshal(reader(bs...))
	if err != nil || n != 1 || typ != 0 {
		t.Fatalf("Unmarshal([0]) = (%d, %d, %v)", typ, n, err)
	}
	if n, err = svalues.OptionalTypeID.Skip(reader(bs...)); err != nil || n != 1 {
		t.Fatalf("Skip([0]) = (%d, %v)", n, err)
	}
}

// TestOptionalTypeSerializerMatchesTypeSerializer checks that every non-zero
// identifier keeps the bytes and size of the plain Type codec.
func TestOptionalTypeSerializerMatchesTypeSerializer(t *testing.T) {
	for _, v := range []binco.Type{1, 7, 127, 128, 300, 1 << 20} {
		want := encode(t, svalues.TypeID, v)
		got := encode(t, svalues.OptionalTypeID, v)
		if !bytes.Equal(got, want) {
			t.Fatalf("identifier %d: %v, want %v", v, got, want)
		}
		typ, n, err := svalues.OptionalTypeID.Unmarshal(reader(got...))
		if err != nil || n != len(got) || typ != v {
			t.Fatalf("identifier %d: Unmarshal = (%d, %d, %v)", v, typ, n, err)
		}
		if n, err = svalues.OptionalTypeID.Skip(reader(got...)); err != nil || n != len(want) {
			t.Fatalf("identifier %d: Skip = (%d, %v)", v, n, err)
		}
	}
}

// TestOptionalTypeSerializerRejectsBadInput checks the stream rules: an empty
// stream is io.EOF, a non-canonical identifier is rejected, and on a 32-bit host
// Skip agrees with Unmarshal about an identifier that does not fit binco.Type.
func TestOptionalTypeSerializerRejectsBadInput(t *testing.T) {
	if _, _, err := svalues.OptionalTypeID.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream = %v, want io.EOF", err)
	}
	if _, err := svalues.OptionalTypeID.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty stream = %v, want io.EOF", err)
	}
	if _, _, err := svalues.OptionalTypeID.Unmarshal(reader(0x80, 0x00)); !errors.Is(err, binco.ErrNonCanonical) {
		t.Fatalf("Unmarshal of a non-canonical identifier = %v, want ErrNonCanonical", err)
	}
	over := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}
	if _, _, err := svalues.OptionalTypeID.Unmarshal(reader(over...)); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Unmarshal of MaxUint64 = %v, want ErrOverflow", err)
	}
	if _, err := svalues.OptionalTypeID.Skip(reader(over...)); !errors.Is(err, binco.ErrOverflow) {
		t.Fatalf("Skip of MaxUint64 = %v, want ErrOverflow", err)
	}

	if strconv.IntSize == 32 {
		big := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f}
		if _, _, err := svalues.OptionalTypeID.Unmarshal(reader(big...)); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("Unmarshal of MaxInt64 = %v, want ErrOverflow", err)
		}
		if _, err := svalues.OptionalTypeID.Skip(reader(big...)); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("Skip of MaxInt64 = %v, want ErrOverflow", err)
		}
	}
}

const typeidTyp binco.Type = 7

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
	if serializer.TypeID() != typeidTyp {
		t.Fatalf("TypeID returned %d", serializer.TypeID())
	}

	bs := typeidEncode(t, serializer, 300)
	if len(bs) != 3 || bs[0] != byte(typeidTyp) {
		t.Fatalf("Marshal = %v", bs)
	}

	got, n, err := serializer.Unmarshal(typeidReader(bs...))
	if err != nil || n != len(bs) || got != 300 {
		t.Fatalf("Unmarshal = (%d, %d, %v)", got, n, err)
	}

	if n, err = serializer.Skip(typeidReader(bs...)); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	data, n, err := serializer.UnmarshalData(typeidReader(bs[1:]...))
	if err != nil || n != 2 || data != 300 {
		t.Fatalf("UnmarshalData = (%d, %d, %v)", data, n, err)
	}
	if n, err = serializer.SkipData(typeidReader(bs[1:]...)); err != nil || n != 2 {
		t.Fatalf("SkipData = (%d, %v)", n, err)
	}
}

func TestWrongType(t *testing.T) {
	serializer := svalues.NewTypedSerializer(typeidTyp, svarint.Int)
	bs := typeidEncode(t, svalues.NewTypedSerializer(typeidTyp+1, svarint.Int), 1)

	_, n, err := serializer.Unmarshal(typeidReader(bs...))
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
	for _, v := range []binco.Type{1, 300, binco.Type(1 << 20)} {
		bs := typeidEncode(t, svalues.TypeID, v)

		got, n, err := svalues.TypeID.Unmarshal(typeidReader(bs...))
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%d, %d, %v)", bs, got, n, err)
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
