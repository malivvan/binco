package values_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
	wvalues "github.com/malivvan/binco/wire/values"
	wvarint "github.com/malivvan/binco/wire/varint"
)

const typeidTyp binco.Type = 7

func typeidReader(bs ...byte) wire.Reader {
	return wire.NewReader(bytes.NewReader(bs))
}

func typeidEncode[T any](t *testing.T, s wire.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	n, err := s.Marshal(v, wire.NewWriter(&buf))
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
	serializer := wvalues.NewTypedSerializer(typeidTyp, wvarint.Int)
	if serializer.Type() != typeidTyp {
		t.Fatalf("Type returned %d", serializer.Type())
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
	serializer := wvalues.NewTypedSerializer(typeidTyp, wvarint.Int)
	bs := typeidEncode(t, wvalues.NewTypedSerializer(typeidTyp+1, wvarint.Int), 1)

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
		t.Fatalf("Unmarshal of an empty wire returned %v", err)
	}
	if _, _, err = serializer.Unmarshal(typeidReader(0x80)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated Type returned %v", err)
	}
}

func TestTypeSerializer(t *testing.T) {
	for _, v := range []binco.Type{1, 300, binco.Type(1 << 20)} {
		bs := typeidEncode(t, wvalues.TypeID, v)

		got, n, err := wvalues.TypeID.Unmarshal(typeidReader(bs...))
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%d, %d, %v)", bs, got, n, err)
		}

		if n, err = wvalues.TypeID.Skip(typeidReader(bs...)); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}
	if _, _, err := wvalues.TypeID.Unmarshal(typeidReader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty wire returned %v", err)
	}
}

type typeidFailingWriter struct{ err error }

func (w typeidFailingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w typeidFailingWriter) WriteByte(c byte) error            { return w.err }
func (w typeidFailingWriter) WriteString(s string) (int, error) { return 0, w.err }

func TestTypeIDWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	w := typeidFailingWriter{err: want}

	if _, err := wvalues.TypeID.Marshal(typeidTyp, w); !errors.Is(err, want) {
		t.Fatalf("TypeSerializer.Marshal returned %v, want %v", err, want)
	}
	if _, err := wvalues.NewTypedSerializer(typeidTyp, wvarint.Int).Marshal(1, w); !errors.Is(err, want) {
		t.Fatalf("Serializer.Marshal returned %v, want %v", err, want)
	}
}
