package typeid_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/typeid"
	wvarint "github.com/malivvan/binco/stream/varint"
)

const typ binco.Type = 7

func reader(bs ...byte) stream.Reader {
	return stream.NewReader(bytes.NewReader(bs))
}

func encode[T any](t *testing.T, s stream.Serializer[T], v T) []byte {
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
	serializer := typeid.NewSerializer(typ, wvarint.Int)
	if serializer.Type() != typ {
		t.Fatalf("Type returned %d", serializer.Type())
	}

	bs := encode(t, serializer, 300)
	if len(bs) != 3 || bs[0] != byte(typ) {
		t.Fatalf("Marshal = %v", bs)
	}

	got, n, err := serializer.Unmarshal(reader(bs...))
	if err != nil || n != len(bs) || got != 300 {
		t.Fatalf("Unmarshal = (%d, %d, %v)", got, n, err)
	}

	if n, err = serializer.Skip(reader(bs...)); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	data, n, err := serializer.UnmarshalData(reader(bs[1:]...))
	if err != nil || n != 2 || data != 300 {
		t.Fatalf("UnmarshalData = (%d, %d, %v)", data, n, err)
	}
	if n, err = serializer.SkipData(reader(bs[1:]...)); err != nil || n != 2 {
		t.Fatalf("SkipData = (%d, %v)", n, err)
	}
}

func TestWrongType(t *testing.T) {
	serializer := typeid.NewSerializer(typ, wvarint.Int)
	bs := encode(t, typeid.NewSerializer(typ+1, wvarint.Int), 1)

	_, n, err := serializer.Unmarshal(reader(bs...))
	if err == nil {
		t.Fatal("Unmarshal of a foreign Type returned no error")
	}
	wrong, ok := errors.AsType[binco.WrongTypeError](err)
	if !ok {
		t.Fatalf("Unmarshal returned %v, want WrongTypeError", err)
	}
	if wrong.Expected() != typ || wrong.Actual() != typ+1 {
		t.Fatalf("WrongTypeError carries (%d, %d)", wrong.Expected(), wrong.Actual())
	}
	if n != 1 {
		t.Fatalf("Unmarshal read %d bytes, want 1", n)
	}
	if _, err = serializer.Skip(reader(bs...)); err == nil {
		t.Fatal("Skip of a foreign Type returned no error")
	}

	if _, _, err = serializer.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream returned %v", err)
	}
	if _, _, err = serializer.Unmarshal(reader(0x80)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated Type returned %v", err)
	}
}

func TestTypeSerializer(t *testing.T) {
	for _, v := range []binco.Type{1, 300, binco.Type(1 << 20)} {
		bs := encode(t, typeid.TypeSerializer, v)

		got, n, err := typeid.TypeSerializer.Unmarshal(reader(bs...))
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%d, %d, %v)", bs, got, n, err)
		}

		if n, err = typeid.TypeSerializer.Skip(reader(bs...)); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}
	if _, _, err := typeid.TypeSerializer.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream returned %v", err)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w failingWriter) WriteByte(c byte) error            { return w.err }
func (w failingWriter) WriteString(s string) (int, error) { return 0, w.err }

func TestWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	w := failingWriter{err: want}

	if _, err := typeid.TypeSerializer.Marshal(typ, w); !errors.Is(err, want) {
		t.Fatalf("TypeSerializer.Marshal returned %v, want %v", err, want)
	}
	if _, err := typeid.NewSerializer(typ, wvarint.Int).Marshal(1, w); !errors.Is(err, want) {
		t.Fatalf("Serializer.Marshal returned %v, want %v", err, want)
	}
}
