package values_test

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	bslopts "github.com/malivvan/binco/stream/config/bytes"
	mapopts "github.com/malivvan/binco/stream/config/map"
	slopts "github.com/malivvan/binco/stream/config/slice"
	stropts "github.com/malivvan/binco/stream/config/string"
	wscalar "github.com/malivvan/binco/stream/scalar"
	"github.com/malivvan/binco/stream/values"
	wvarint "github.com/malivvan/binco/stream/varint"
	bord "github.com/malivvan/binco/values"
	bvarint "github.com/malivvan/binco/varint"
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

func reader(bs ...byte) stream.Reader {
	return stream.NewReader(bytes.NewReader(bs))
}

type failingLenSerializer struct{}

func (failingLenSerializer) Marshal(v int, w stream.Writer) (n int, err error) { return 0, nil }
func (failingLenSerializer) Unmarshal(r stream.Reader) (int, int, error)       { return -1, 1, nil }
func (failingLenSerializer) Size(v int) (size int)                             { return 1 }
func (failingLenSerializer) Skip(r stream.Reader) (n int, err error)           { return 1, nil }

type failingElemSerializer struct{ err error }

func (s failingElemSerializer) Marshal(v int, w stream.Writer) (n int, err error) { return 0, nil }
func (s failingElemSerializer) Unmarshal(r stream.Reader) (int, int, error)       { return 0, 0, s.err }
func (s failingElemSerializer) Size(v int) (size int)                             { return 1 }
func (s failingElemSerializer) Skip(r stream.Reader) (n int, err error)           { return 0, s.err }

func TestBool(t *testing.T) {
	for _, v := range []bool{true, false} {
		bs := encode(t, values.Bool, v)
		want := byte(0)
		if v {
			want = 1
		}
		if len(bs) != 1 || bs[0] != want {
			t.Fatalf("Marshal(%v) = %v", v, bs)
		}

		got, n, err := values.Bool.Unmarshal(reader(bs...))
		if err != nil || n != 1 || got != v {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}

		r := bytes.NewReader(append(bs, 0xAA))
		if n, err = values.Bool.Skip(stream.NewReader(r)); err != nil || n != 1 || r.Len() != 1 {
			t.Fatalf("Skip = (%d, %v), remaining %d", n, err, r.Len())
		}
	}

	if _, _, err := values.Bool.Unmarshal(reader(2)); err != binco.ErrWrongFormat {
		t.Fatalf("Unmarshal(2) returned %v, want ErrWrongFormat", err)
	}
	if _, err := values.SkipBool(reader(2)); err != binco.ErrWrongFormat {
		t.Fatalf("SkipBool(2) returned %v, want ErrWrongFormat", err)
	}
	if _, _, err := values.Bool.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream returned %v", err)
	}
	if _, err := values.Bool.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty stream returned %v", err)
	}
	if got := values.SizeBool(true); got != 1 {
		t.Fatalf("SizeBool = %d", got)
	}
}

func TestString(t *testing.T) {
	for _, v := range []string{"", "a", "hello world", "héllo"} {
		bs := encode(t, values.String, v)

		if want := binco.Encode(bord.String, v); !bytes.Equal(bs, want) {
			t.Fatalf("Marshal(%q) = %v, want %v", v, bs, want)
		}

		got, n, err := values.String.Unmarshal(reader(bs...))
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%q, %d, %v)", bs, got, n, err)
		}

		r := bytes.NewReader(append(append([]byte{}, bs...), 0xAA))
		if n, err = values.String.Skip(stream.NewReader(r)); err != nil || n != len(bs) || r.Len() != 1 {
			t.Fatalf("Skip(%v) = (%d, %v), remaining %d", bs, n, err, r.Len())
		}
	}

	if bs := encode(t, values.String, "hello world"); bs[0] != 11 {
		t.Fatalf("length prefix = %d, want 11", bs[0])
	}

	if _, _, err := values.String.Unmarshal(reader(5, 'a')); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated string returned %v", err)
	}
	if _, err := values.String.Skip(reader(5, 'a')); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Skip of a truncated string returned %v", err)
	}

	serializer := values.NewStringSerializer(stropts.WithLenSerializer(wscalar.Int))
	bs := encode(t, serializer, "abc")
	if len(bs) != 11 || bs[0] != 3 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
	if got, err := decode(t, serializer, bs); err != nil || got != "abc" {
		t.Fatalf("Unmarshal = (%q, %v)", got, err)
	}

	wantErr := errors.New("too long")
	valid := values.NewStringSerializer(stropts.WithLenValidator(binco.ValidatorFn[int](
		func(n int) error {
			if n > 2 {
				return wantErr
			}
			return nil
		})))
	if _, _, err := valid.Unmarshal(reader(encode(t, valid, "abc")...)); !errors.Is(err, wantErr) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, wantErr)
	}
	if got, err := decode(t, valid, encode(t, valid, "ab")); err != nil || got != "ab" {
		t.Fatalf("validated Unmarshal = (%q, %v)", got, err)
	}
}

func TestByteSlice(t *testing.T) {
	for _, v := range [][]byte{nil, {}, {1}, {1, 2, 3}} {
		bs := encode(t, values.ByteSlice, v)
		if want := binco.Encode(bord.ByteSlice, v); !bytes.Equal(bs, want) {
			t.Fatalf("Marshal(%v) = %v, want %v", v, bs, want)
		}

		got, n, err := values.ByteSlice.Unmarshal(reader(bs...))
		if err != nil || n != len(bs) || !reflect.DeepEqual(got, append([]byte{}, v...)) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}

		if n, err = values.ByteSlice.Skip(reader(bs...)); err != nil || n != len(bs) {
			t.Fatalf("Skip(%v) = (%d, %v)", bs, n, err)
		}
	}

	if _, _, err := values.ByteSlice.Unmarshal(reader(3, 1)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated slice returned %v", err)
	}
	if _, err := values.ByteSlice.Skip(reader(3, 1)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Skip of a truncated slice returned %v", err)
	}

	wantErr := errors.New("too long")
	valid := values.NewByteSliceSerializer(bslopts.WithLenValidator(binco.ValidatorFn[int](
		func(n int) error {
			if n > 2 {
				return wantErr
			}
			return nil
		})))
	if _, _, err := valid.Unmarshal(reader(encode(t, valid, []byte{1, 2, 3})...)); !errors.Is(err, wantErr) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, wantErr)
	}
	if got, err := decode(t, valid, encode(t, valid, []byte{1})); err != nil || !bytes.Equal(got, []byte{1}) {
		t.Fatalf("validated Unmarshal = (%v, %v)", got, err)
	}
}

func TestPtr(t *testing.T) {
	serializer := values.NewPtrSerializer(wvarint.Int)

	var nilPtr *int
	if bs := encode(t, serializer, nilPtr); !bytes.Equal(bs, []byte{byte(binco.PointerNil)}) {
		t.Fatalf("Marshal(nil) = %v", bs)
	}
	if got, err := decode(t, serializer, []byte{byte(binco.PointerNil)}); err != nil || got != nil {
		t.Fatalf("Unmarshal(nil) = (%v, %v)", got, err)
	}

	v := 5
	bs := encode(t, serializer, &v)
	if want := binco.Encode(bord.NewPtrSerializer(bvarint.Int), &v); !bytes.Equal(bs, want) {
		t.Fatalf("Marshal(&5) = %v, want %v", bs, want)
	}
	got, n, err := serializer.Unmarshal(reader(bs...))
	if err != nil || n != len(bs) || got == nil || *got != v {
		t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
	}
	if n, err = serializer.Skip(reader(bs...)); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	if _, _, err = serializer.Unmarshal(reader(byte(binco.PointerMapping))); err != binco.ErrWrongFormat {
		t.Fatalf("Unmarshal of a mapping flag returned %v", err)
	}
	if _, err = serializer.Skip(reader(byte(binco.PointerMapping))); err != binco.ErrWrongFormat {
		t.Fatalf("Skip of a mapping flag returned %v", err)
	}
	if _, _, err = serializer.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream returned %v", err)
	}
	if _, err = serializer.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty stream returned %v", err)
	}

	if _, _, err = serializer.Unmarshal(reader(byte(binco.PointerNotNil), 0x80)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated value returned %v", err)
	}
}

func TestSlice(t *testing.T) {
	serializer := values.NewSliceSerializer(wvarint.Int)
	for _, v := range [][]int{nil, {}, {0}, {1, -1, 300}} {
		bs := encode(t, serializer, v)
		if want := binco.Encode(bord.NewSliceSerializer(bvarint.Int), v); !bytes.Equal(bs, want) {
			t.Fatalf("Marshal(%v) = %v, want %v", v, bs, want)
		}
		got, n, err := serializer.Unmarshal(reader(bs...))
		if err != nil || n != len(bs) || !reflect.DeepEqual(got, append([]int{}, v...)) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}
		if n, err = serializer.Skip(reader(bs...)); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}

	wantErr := errors.New("elem")
	failing := values.NewSliceSerializer(failingElemSerializer{err: wantErr})
	if _, _, err := failing.Unmarshal(reader(1, 0)); !errors.Is(err, wantErr) {
		t.Fatalf("Unmarshal returned %v, want %v", err, wantErr)
	}
	if _, err := failing.Skip(reader(1, 0)); !errors.Is(err, wantErr) {
		t.Fatalf("Skip returned %v, want %v", err, wantErr)
	}

	lenErr, elemErr := errors.New("len"), errors.New("elem")
	valid := values.NewSliceSerializer(wvarint.Int,
		slopts.WithLenValidator[int](binco.ValidatorFn[int](func(n int) error {
			if n > 1 {
				return lenErr
			}
			return nil
		})),
		slopts.WithElemValidator[int](binco.ValidatorFn[int](func(v int) error {
			if v < 0 {
				return elemErr
			}
			return nil
		})))
	if _, _, err := valid.Unmarshal(reader(encode(t, serializer, []int{1, 2})...)); !errors.Is(err, lenErr) {
		t.Fatalf("length validator returned %v", err)
	}
	if _, _, err := valid.Unmarshal(reader(encode(t, serializer, []int{-1})...)); !errors.Is(err, elemErr) {
		t.Fatalf("element validator returned %v", err)
	}

	rawLen := values.NewSliceSerializer(wvarint.Int, slopts.WithLenSerializer[int](wscalar.Int))
	if bs := encode(t, rawLen, []int{7}); len(bs) != 9 || bs[0] != 1 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
}

func TestMap(t *testing.T) {
	serializer := values.NewMapSerializer(values.String, wvarint.Int)
	for _, v := range []map[string]int{{}, {"a": 1}, {"a": 1, "b": -2}} {
		bs := encode(t, serializer, v)
		got, n, err := serializer.Unmarshal(reader(bs...))
		if err != nil || n != len(bs) || !reflect.DeepEqual(got, v) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}
		if n, err = serializer.Skip(reader(bs...)); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}

	single := map[string]int{"a": 1}
	if got, want := encode(t, serializer, single),
		binco.Encode(bord.NewMapSerializer(bord.String, bvarint.Int), single); !bytes.Equal(got, want) {
		t.Fatalf("Marshal = %v, want %v", got, want)
	}

	keyErr, valErr := errors.New("key"), errors.New("value")
	failingKey := values.NewMapSerializer(failingElemSerializer{err: keyErr}, wvarint.Int)
	if _, _, err := failingKey.Unmarshal(reader(1, 0)); !errors.Is(err, keyErr) {
		t.Fatalf("Unmarshal returned %v, want %v", err, keyErr)
	}
	if _, err := failingKey.Skip(reader(1, 0)); !errors.Is(err, keyErr) {
		t.Fatalf("Skip returned %v, want %v", err, keyErr)
	}
	failingValue := values.NewMapSerializer(wvarint.Int, failingElemSerializer{err: valErr})
	if _, _, err := failingValue.Unmarshal(reader(1, 0)); !errors.Is(err, valErr) {
		t.Fatalf("Unmarshal returned %v, want %v", err, valErr)
	}

	lenErr := errors.New("len")
	valid := values.NewMapSerializer(wvarint.Int, wvarint.Int,
		mapopts.WithLenValidator[int, int](binco.ValidatorFn[int](func(n int) error {
			if n > 1 {
				return lenErr
			}
			return nil
		})),
		mapopts.WithKeyValidator[int, int](binco.ValidatorFn[int](func(k int) error {
			if k < 0 {
				return keyErr
			}
			return nil
		})),
		mapopts.WithValueValidator[int, int](binco.ValidatorFn[int](func(v int) error {
			if v < 0 {
				return valErr
			}
			return nil
		})))

	intMap := values.NewMapSerializer(wvarint.Int, wvarint.Int)
	if _, _, err := valid.Unmarshal(reader(encode(t, intMap, map[int]int{1: 1, 2: 2})...)); !errors.Is(err, lenErr) {
		t.Fatalf("length validator returned %v", err)
	}
	if _, _, err := valid.Unmarshal(reader(encode(t, intMap, map[int]int{-1: 1})...)); !errors.Is(err, keyErr) {
		t.Fatalf("key validator returned %v", err)
	}
	if _, _, err := valid.Unmarshal(reader(encode(t, intMap, map[int]int{1: -1})...)); !errors.Is(err, valErr) {
		t.Fatalf("value validator returned %v", err)
	}

	rawLen := values.NewMapSerializer(wvarint.Int, wvarint.Int, mapopts.WithLenSerializer[int, int](wscalar.Int))
	if bs := encode(t, rawLen, map[int]int{1: 2}); len(bs) < 9 || bs[0] != 1 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
}

func TestNegativeLength(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"string", func() error {
			_, _, err := values.NewStringSerializer(stropts.WithLenSerializer(failingLenSerializer{})).Unmarshal(reader(0))
			return err
		}},
		{"byte slice", func() error {
			_, _, err := values.NewByteSliceSerializer(bslopts.WithLenSerializer(failingLenSerializer{})).Unmarshal(reader(0))
			return err
		}},
		{"slice", func() error {
			_, _, err := values.NewSliceSerializer(wvarint.Int, slopts.WithLenSerializer[int](failingLenSerializer{})).Unmarshal(reader(0))
			return err
		}},
		{"map", func() error {
			_, _, err := values.NewMapSerializer(wvarint.Int, wvarint.Int,
				mapopts.WithLenSerializer[int, int](failingLenSerializer{})).Unmarshal(reader(0))
			return err
		}},
		{"skip string", func() error {
			_, err := values.NewStringSerializer(stropts.WithLenSerializer(failingLenSerializer{})).Skip(reader(0))
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != binco.ErrNegativeLength {
				t.Fatalf("got %v, want ErrNegativeLength", err)
			}
		})
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w failingWriter) WriteByte(c byte) error            { return w.err }
func (w failingWriter) WriteString(s string) (int, error) { return 0, w.err }

func TestWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	w := failingWriter{err: want}
	tests := []struct {
		name string
		fn   func(w stream.Writer) error
	}{
		{"bool", func(w stream.Writer) error { _, err := values.Bool.Marshal(true, w); return err }},
		{"string", func(w stream.Writer) error { _, err := values.String.Marshal("abc", w); return err }},
		{"byte slice", func(w stream.Writer) error {
			_, err := values.ByteSlice.Marshal([]byte{1, 2}, w)
			return err
		}},
		{"ptr", func(w stream.Writer) error {
			v := 5
			_, err := values.NewPtrSerializer(wvarint.Int).Marshal(&v, w)
			return err
		}},
		{"slice", func(w stream.Writer) error {
			_, err := values.NewSliceSerializer(wvarint.Int).Marshal([]int{1}, w)
			return err
		}},
		{"map", func(w stream.Writer) error {
			_, err := values.NewMapSerializer(wvarint.Int, wvarint.Int).Marshal(map[int]int{1: 2}, w)
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(w); !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
		})
	}
}

func decode[T any](t *testing.T, s stream.Serializer[T], bs []byte) (T, error) {
	t.Helper()
	got, n, err := s.Unmarshal(reader(bs...))
	if err == nil && n != len(bs) {
		t.Fatalf("Unmarshal read %d bytes, want %d", n, len(bs))
	}
	return got, err
}

func TestByteSliceHelpers(t *testing.T) {
	var buf bytes.Buffer
	n, err := values.MarshalByteSlice([]byte("abc"), wvarint.PositiveInt, &buf)
	if err != nil || n != values.SizeByteSlice([]byte("abc"), wvarint.PositiveInt) {
		t.Fatalf("MarshalByteSlice = (%d, %v)", n, err)
	}
	if n, err := values.SkipByteSlice(stream.NewReader(bytes.NewReader(buf.Bytes())), wvarint.PositiveInt); err != nil || n != len(buf.Bytes()) {
		t.Fatalf("SkipByteSlice = (%d, %v)", n, err)
	}
	if _, err := values.SkipByteSlice(stream.NewReader(bytes.NewReader(buf.Bytes()[:1])), wvarint.PositiveInt); err == nil {
		t.Fatal("truncated SkipByteSlice accepted")
	}
}
