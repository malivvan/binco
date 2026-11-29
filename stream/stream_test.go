package stream_test

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/stream"
	sscalar "github.com/malivvan/binco/stream/scalar"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
)

func encode[T any](t *testing.T, s stream.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	n, err := s.Marshal(v, stream.NewWriter(&buf))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if n != buf.Len() {
		t.Fatalf("Marshal reported %d bytes, wrote %d", n, buf.Len())
	}
	if n != s.Size(v) {
		t.Fatalf("Marshal wrote %d bytes, Size returned %d", n, s.Size(v))
	}
	return buf.Bytes()
}

func roundTrip[T any](t *testing.T, s stream.Serializer[T], v T) T {
	t.Helper()
	bs := encode(t, s, v)

	got, n, err := s.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if n != len(bs) {
		t.Fatalf("Unmarshal read %d bytes, want %d", n, len(bs))
	}

	r := bytes.NewReader(append(append([]byte{}, bs...), 0xAA))
	if n, err = s.Skip(stream.NewReader(r)); err != nil || n != len(bs) {
		t.Fatalf("Skip returned (%d, %v), want (%d, nil)", n, err, len(bs))
	}
	if r.Len() != 1 {
		t.Fatalf("Skip left %d bytes in the stream, want 1", r.Len())
	}
	return got
}

func checkParity(t *testing.T, name string, got, want []byte) {
	t.Helper()
	if !bytes.Equal(got, want) {
		t.Fatalf("%v: stream bytes %v differ from buffer bytes %v", name, got, want)
	}
}

func TestParityWithBuffer(t *testing.T) {
	checkParity(t, "bool", encode(t, svalues.Bool, true), binco.Encode(values.Bool, true))
	checkParity(t, "string", encode(t, svalues.String, "hello"), binco.Encode(values.String, "hello"))
	checkParity(t, "byte slice", encode(t, svalues.ByteSlice, []byte{1, 2}),
		binco.Encode(values.ByteSlice, []byte{1, 2}))
	checkParity(t, "varint int64", encode(t, svarint.Int64, -300), binco.Encode(varint.Int64, -300))
	checkParity(t, "varint uint64", encode(t, svarint.Uint64, 1<<40), binco.Encode(varint.Uint64, uint64(1<<40)))
	checkParity(t, "raw int64", encode(t, sscalar.Int64, -300), binco.Encode(scalar.Int64, -300))
	checkParity(t, "raw float64", encode(t, sscalar.Float64, 1.5), binco.Encode(scalar.Float64, 1.5))

	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	checkParity(t, "time", encode(t, sscalar.TimeUnixUTC, ts), binco.Encode(scalar.TimeUnixUTC, ts))

	ptr := 7
	checkParity(t, "ptr", encode(t, svalues.NewPtrSerializer(svarint.Int), &ptr),
		binco.Encode(values.NewPtrSerializer(varint.Int), &ptr))

	checkParity(t, "slice", encode(t, svalues.NewSliceSerializer(svarint.Int, nil), []int{1, -1, 300}),
		binco.Encode(values.NewSliceSerializer(varint.Int, nil), []int{1, -1, 300}))

	checkParity(t, "map", encode(t, svalues.NewMapSerializer(svalues.String, svarint.Int, nil), map[string]int{"a": 1}),
		binco.Encode(values.NewMapSerializer(values.String, varint.Int, nil), map[string]int{"a": 1}))

	checkParity(t, "typed", encode(t, svalues.NewTypedSerializer(binco.Type{0x07}, svarint.Int), 300),
		binco.Encode(values.NewTypedSerializer(binco.Type{0x07}, varint.Int), 300))
}

func TestRoundTrip(t *testing.T) {
	if got := roundTrip(t, svalues.Bool, false); got != false {
		t.Fatalf("bool round trip returned %v", got)
	}
	if got := roundTrip(t, svalues.String, "héllo"); got != "héllo" {
		t.Fatalf("string round trip returned %q", got)
	}
	if got := roundTrip(t, svalues.ByteSlice, []byte{1, 2, 3}); !reflect.DeepEqual(got, []byte{1, 2, 3}) {
		t.Fatalf("byte slice round trip returned %v", got)
	}
	if got := roundTrip(t, svarint.Int64, -1); got != -1 {
		t.Fatalf("int64 round trip returned %v", got)
	}
	if got := roundTrip(t, svarint.Float32, 1.5); got != 1.5 {
		t.Fatalf("float32 round trip returned %v", got)
	}
	if got := roundTrip(t, svalues.NewSliceSerializer(svarint.Int, nil), []int{1, 2}); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("slice round trip returned %v", got)
	}
	if got := roundTrip(t, svalues.NewMapSerializer(svalues.String, svarint.Int, nil), map[string]int{"a": 1}); !reflect.DeepEqual(got, map[string]int{"a": 1}) {
		t.Fatalf("map round trip returned %v", got)
	}
}

type onlyWriter struct{ w io.Writer }

func (w onlyWriter) Write(p []byte) (int, error) { return w.w.Write(p) }

type onlyReader struct{ r io.Reader }

func (r onlyReader) Read(p []byte) (int, error) { return r.r.Read(p) }

func TestAdapters(t *testing.T) {
	var buf bytes.Buffer
	w := stream.NewWriter(onlyWriter{w: &buf})
	s := svalues.NewStringSerializer(nil)
	if _, err := s.Marshal("abc", w); err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), []byte{3, 'a', 'b', 'c'}) {
		t.Fatalf("Marshal wrote %v", buf.Bytes())
	}

	r := onlyReader{r: bytes.NewReader([]byte{3, 'a', 'b', 'c', 0xAA})}
	got, n, err := s.Unmarshal(stream.NewReader(r))
	if err != nil || n != 4 || got != "abc" {
		t.Fatalf("Unmarshal = (%q, %d, %v)", got, n, err)
	}
}

func TestEncodeDecodeHelpers(t *testing.T) {
	var buf bytes.Buffer
	n, err := stream.Encode(svarint.Int64, &buf, 300)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if n != 2 || !bytes.Equal(buf.Bytes(), []byte{216, 4}) {
		t.Fatalf("Encode wrote %v", buf.Bytes())
	}

	if _, err = stream.Encode(svalues.String, &buf, "hi"); err != nil {
		t.Fatalf("Encode: %v", err)
	}

	got, n, err := stream.Decode(svarint.Int64, &buf)
	if err != nil || got != 300 || n != 2 {
		t.Fatalf("Decode = (%d, %d, %v)", got, n, err)
	}
	s, n, err := stream.Decode(svalues.String, &buf)
	if err != nil || s != "hi" || n != 3 {
		t.Fatalf("Decode = (%q, %d, %v)", s, n, err)
	}
}

func TestPointerMapping(t *testing.T) {
	var ptrMap = binco.NewPointerMap()

	var revPointerMap = binco.NewReversePointerMap()

	var ptrSerializer = svalues.NewPointerSerializer(ptrMap, revPointerMap, svarint.Int)

	var listSerializer = svalues.WrapPointer(ptrMap, revPointerMap, svalues.NewSliceSerializer(ptrSerializer, nil))

	a, b := 10, 20
	bs := encode(t, listSerializer, []*int{&a, &a, &b})
	got, n, err := listSerializer.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
	if err != nil || n != len(bs) {
		t.Fatalf("Unmarshal = (_, %d, %v)", n, err)
	}
	if *got[0] != 10 || *got[2] != 20 || got[0] != got[1] || got[0] == got[2] {
		t.Fatalf("unexpected result %v", got)
	}
	var buf bytes.Buffer
	if _, err = listSerializer.Marshal([]*int{&a, &a, &b}, stream.NewWriter(&buf)); err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), []byte{3, byte(binco.PointerMapping), 0, 20,
		byte(binco.PointerMapping), 0, byte(binco.PointerMapping), 1, 40}) {
		t.Fatalf("Marshal = %v", buf.Bytes())
	}
}

func TestTyped(t *testing.T) {
	serializer := svalues.NewTypedSerializer(binco.Type{0x07}, svarint.Int)
	bs := encode(t, serializer, 300)
	if len(bs) != 4 || !bytes.Equal(bs, []byte{1, 7, 216, 4}) {
		t.Fatalf("Marshal = %v", bs)
	}
	got, _, err := serializer.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
	if err != nil || got != 300 {
		t.Fatalf("Unmarshal = (%d, %v)", got, err)
	}

	foreign := encode(t, svalues.NewTypedSerializer(binco.Type{0x08}, svarint.Int), 1)
	_, _, err = serializer.Unmarshal(stream.NewReader(bytes.NewReader(foreign)))
	wrong, ok := errors.AsType[binco.WrongTypeError](err)
	if !ok {
		t.Fatalf("Unmarshal returned %v, want WrongTypeError", err)
	}
	if !wrong.Expected().Equal(binco.Type{0x07}) || !wrong.Actual().Equal(binco.Type{0x08}) {
		t.Fatalf("WrongTypeError carries (%v, %v)", wrong.Expected(), wrong.Actual())
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w failingWriter) WriteByte(c byte) error            { return w.err }
func (w failingWriter) WriteString(s string) (int, error) { return 0, w.err }

func TestWriterErrors(t *testing.T) {
	want := errors.New("boom")
	if _, err := sscalar.Int64.Marshal(1, failingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal returned %v, want %v", err, want)
	}
	if _, err := svalues.Bool.Marshal(true, failingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal returned %v, want %v", err, want)
	}
	if _, err := svalues.String.Marshal("abc", failingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal returned %v, want %v", err, want)
	}
	if _, err := svarint.Uint64.Marshal(300, failingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal returned %v, want %v", err, want)
	}
}

func TestReaderErrors(t *testing.T) {
	empty := func() stream.Reader { return stream.NewReader(bytes.NewReader(nil)) }
	if _, _, err := sscalar.Int64.Unmarshal(empty()); err == nil {
		t.Fatal("Unmarshal of an empty stream returned no error")
	}
	if _, err := svalues.String.Skip(empty()); err == nil {
		t.Fatal("Skip of an empty stream returned no error")
	}
	if _, _, err := svalues.Bool.Unmarshal(empty()); err == nil {
		t.Fatal("Unmarshal of an empty stream returned no error")
	}

	if _, _, err := svalues.Bool.Unmarshal(stream.NewReader(bytes.NewReader([]byte{2}))); err != binco.ErrWrongFormat {
		t.Fatalf("Unmarshal(2) returned %v", err)
	}

	if _, _, err := svalues.String.Unmarshal(stream.NewReader(bytes.NewReader([]byte{5, 'a'}))); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated string returned %v", err)
	}

	if _, _, err := svalues.NewStringSerializer(&svalues.StringConfig{LenSerializer: streamStringLenSerializer{}}).Unmarshal(
		stream.NewReader(bytes.NewReader([]byte{0}))); err != binco.ErrNegativeLength {
		t.Fatalf("Unmarshal returned %v, want ErrNegativeLength", err)
	}
}

type streamStringLenSerializer struct{}

func (s streamStringLenSerializer) Marshal(v int, w stream.Writer) (n int, err error) { return 0, nil }
func (s streamStringLenSerializer) Unmarshal(r stream.Reader) (int, int, error)       { return -1, 1, nil }
func (s streamStringLenSerializer) Size(v int) (size int)                             { return 1 }
func (s streamStringLenSerializer) Skip(r stream.Reader) (n int, err error)           { return 1, nil }

type onlyFailingWriter struct{ err error }

func (w onlyFailingWriter) Write(p []byte) (int, error) { return 0, w.err }

func TestWriterAdapterWrite(t *testing.T) {

	var buf bytes.Buffer
	n, err := sscalar.Uint64.Marshal(1, stream.NewWriter(onlyWriter{w: &buf}))
	if err != nil || n != 8 {
		t.Fatalf("Marshal = (%d, %v)", n, err)
	}
	if buf.Len() != 8 {
		t.Fatalf("wrote %d bytes, want 8", buf.Len())
	}
}

func TestReaderAdapter(t *testing.T) {

	r := stream.NewReader(onlyReader{r: bytes.NewReader(nil)})
	if _, err := r.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("ReadByte returned %v, want io.EOF", err)
	}
	if n, err := r.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("Read returned (%d, %v), want (0, io.EOF)", n, err)
	}

	bs := encode(t, svalues.String, "abc")
	r = stream.NewReader(onlyReader{r: bytes.NewReader(append(append([]byte{}, bs...), 0xAA))})
	got, n, err := svalues.String.Unmarshal(r)
	if err != nil || n != len(bs) || got != "abc" {
		t.Fatalf("Unmarshal = (%q, %d, %v)", got, n, err)
	}
}

func TestEncodePaths(t *testing.T) {

	var plain bytes.Buffer
	n, err := stream.Encode(svalues.String, onlyWriter{w: &plain}, "hi")
	if err != nil || n != 3 || !bytes.Equal(plain.Bytes(), []byte{2, 'h', 'i'}) {
		t.Fatalf("Encode = (%d, %v), buffer %v", n, err, plain.Bytes())
	}

	buffered := bufio.NewWriter(&plain)
	if _, err = stream.Encode(svalues.String, buffered, "ho"); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if err = buffered.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	want := errors.New("boom")
	if _, err = stream.Encode(svalues.String, failingWriter{err: want}, "hi"); !errors.Is(err, want) {
		t.Fatalf("Encode returned %v, want %v", err, want)
	}

	if _, err = stream.Encode(svalues.String, onlyFailingWriter{err: want}, "hi"); !errors.Is(err, want) {
		t.Fatalf("Encode returned %v, want %v", err, want)
	}
}

func TestDecodePaths(t *testing.T) {
	bs := encode(t, svalues.String, "hi")

	got, n, err := stream.Decode(svalues.String, onlyReader{r: bytes.NewReader(bs)})
	if err != nil || n != len(bs) || got != "hi" {
		t.Fatalf("Decode = (%q, %d, %v)", got, n, err)
	}

	got, n, err = stream.Decode(svalues.String, bytes.NewReader(bs))
	if err != nil || n != len(bs) || got != "hi" {
		t.Fatalf("Decode = (%q, %d, %v)", got, n, err)
	}

	_, _, err = stream.Decode(svalues.String, onlyReader{r: bytes.NewReader(nil)})
	if !errors.Is(err, io.EOF) {
		t.Fatalf("Decode returned %v, want io.EOF", err)
	}
}
