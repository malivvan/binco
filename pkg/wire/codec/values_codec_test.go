package codec_test

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
	"github.com/malivvan/binco/pkg/wire"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
)

func encodeValues[T any](t *testing.T, s wire.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	n, err := s.Marshal(v, wire.NewWriter(&buf))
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

func reader(bs ...byte) wire.Reader {
	return wire.NewReader(bytes.NewReader(bs))
}

type failingLenSerializer struct{}

func (failingLenSerializer) Marshal(v int, w wire.Writer) (n int, err error) { return 0, nil }
func (failingLenSerializer) Unmarshal(r wire.Reader) (int, int, error)       { return -1, 1, nil }
func (failingLenSerializer) Size(v int) (size int)                           { return 1 }
func (failingLenSerializer) Skip(r wire.Reader) (n int, err error)           { return 1, nil }

type failingElemSerializer struct{ err error }

func (s failingElemSerializer) Marshal(v int, w wire.Writer) (n int, err error) { return 0, nil }
func (s failingElemSerializer) Unmarshal(r wire.Reader) (int, int, error)       { return 0, 0, s.err }
func (s failingElemSerializer) Size(v int) (size int)                           { return 1 }
func (s failingElemSerializer) Skip(r wire.Reader) (n int, err error)           { return 0, s.err }

func TestBool(t *testing.T) {
	for _, v := range []bool{true, false} {
		bs := encodeValues(t, wpkgcodec.Values.Bool, v)
		want := byte(0)
		if v {
			want = 1
		}
		if len(bs) != 1 || bs[0] != want {
			t.Fatalf("Marshal(%v) = %v", v, bs)
		}

		got, n, err := wpkgcodec.Values.Bool.Unmarshal(reader(bs...))
		if err != nil || n != 1 || got != v {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}

		r := bytes.NewReader(append(bs, 0xAA))
		if n, err = wpkgcodec.Values.Bool.Skip(wire.NewReader(r)); err != nil || n != 1 || r.Len() != 1 {
			t.Fatalf("Skip = (%d, %v), remaining %d", n, err, r.Len())
		}
	}

	if _, _, err := wpkgcodec.Values.Bool.Unmarshal(reader(2)); err != binco.ErrWrongFormat {
		t.Fatalf("Unmarshal(2) returned %v, want ErrWrongFormat", err)
	}
	if _, err := wpkgcodec.SkipBool(reader(2)); err != binco.ErrWrongFormat {
		t.Fatalf("SkipBool(2) returned %v, want ErrWrongFormat", err)
	}
	if _, _, err := wpkgcodec.Values.Bool.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty wire returned %v", err)
	}
	if _, err := wpkgcodec.Values.Bool.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty wire returned %v", err)
	}
	if got := wpkgcodec.SizeBool(true); got != 1 {
		t.Fatalf("SizeBool = %d", got)
	}
}

func TestString(t *testing.T) {
	for _, v := range []string{"", "a", "hello world", "héllo"} {
		bs := encodeValues(t, wpkgcodec.Values.String, v)

		if want := binco.Encode(pkgbyte.Values.String, v); !bytes.Equal(bs, want) {
			t.Fatalf("Marshal(%q) = %v, want %v", v, bs, want)
		}

		got, n, err := wpkgcodec.Values.String.Unmarshal(reader(bs...))
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%q, %d, %v)", bs, got, n, err)
		}

		r := bytes.NewReader(append(append([]byte{}, bs...), 0xAA))
		if n, err = wpkgcodec.Values.String.Skip(wire.NewReader(r)); err != nil || n != len(bs) || r.Len() != 1 {
			t.Fatalf("Skip(%v) = (%d, %v), remaining %d", bs, n, err, r.Len())
		}
	}

	if bs := encodeValues(t, wpkgcodec.Values.String, "hello world"); bs[0] != 11 {
		t.Fatalf("length prefix = %d, want 11", bs[0])
	}

	if _, _, err := wpkgcodec.Values.String.Unmarshal(reader(5, 'a')); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated string returned %v", err)
	}
	if _, err := wpkgcodec.Values.String.Skip(reader(5, 'a')); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Skip of a truncated string returned %v", err)
	}

	serializer := wpkgcodec.NewStringSerializer(&wpkgcodec.StringConfig{LenSerializer: wpkgcodec.Scalar.Int})
	bs := encodeValues(t, serializer, "abc")
	if len(bs) != 11 || bs[0] != 3 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
	if got, err := decode(t, serializer, bs); err != nil || got != "abc" {
		t.Fatalf("Unmarshal = (%q, %v)", got, err)
	}

	wantErr := errors.New("too long")
	valid := wpkgcodec.NewStringSerializer(&wpkgcodec.StringConfig{LenValidator: binco.ValidatorFn[int](
		func(n int) error {
			if n > 2 {
				return wantErr
			}
			return nil
		})})
	if _, _, err := valid.Unmarshal(reader(encodeValues(t, valid, "abc")...)); !errors.Is(err, wantErr) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, wantErr)
	}
	if got, err := decode(t, valid, encodeValues(t, valid, "ab")); err != nil || got != "ab" {
		t.Fatalf("validated Unmarshal = (%q, %v)", got, err)
	}
}

func TestByteSlice(t *testing.T) {
	for _, v := range [][]byte{nil, {}, {1}, {1, 2, 3}} {
		bs := encodeValues(t, wpkgcodec.Values.ByteSlice, v)
		if want := binco.Encode(pkgbyte.Values.ByteSlice, v); !bytes.Equal(bs, want) {
			t.Fatalf("Marshal(%v) = %v, want %v", v, bs, want)
		}

		got, n, err := wpkgcodec.Values.ByteSlice.Unmarshal(reader(bs...))
		if err != nil || n != len(bs) || !reflect.DeepEqual(got, append([]byte{}, v...)) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}

		if n, err = wpkgcodec.Values.ByteSlice.Skip(reader(bs...)); err != nil || n != len(bs) {
			t.Fatalf("Skip(%v) = (%d, %v)", bs, n, err)
		}
	}

	if _, _, err := wpkgcodec.Values.ByteSlice.Unmarshal(reader(3, 1)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated slice returned %v", err)
	}
	if _, err := wpkgcodec.Values.ByteSlice.Skip(reader(3, 1)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Skip of a truncated slice returned %v", err)
	}

	wantErr := errors.New("too long")
	valid := wpkgcodec.NewByteSliceSerializer(&wpkgcodec.BytesConfig{LenValidator: binco.ValidatorFn[int](
		func(n int) error {
			if n > 2 {
				return wantErr
			}
			return nil
		})})
	if _, _, err := valid.Unmarshal(reader(encodeValues(t, valid, []byte{1, 2, 3})...)); !errors.Is(err, wantErr) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, wantErr)
	}
	if got, err := decode(t, valid, encodeValues(t, valid, []byte{1})); err != nil || !bytes.Equal(got, []byte{1}) {
		t.Fatalf("validated Unmarshal = (%v, %v)", got, err)
	}
}

func TestPtr(t *testing.T) {
	serializer := wpkgcodec.NewPtrSerializer(wpkgcodec.Varint.Int)

	var nilPtr *int
	if bs := encodeValues(t, serializer, nilPtr); !bytes.Equal(bs, []byte{byte(binco.PointerNil)}) {
		t.Fatalf("Marshal(nil) = %v", bs)
	}
	if got, err := decode(t, serializer, []byte{byte(binco.PointerNil)}); err != nil || got != nil {
		t.Fatalf("Unmarshal(nil) = (%v, %v)", got, err)
	}

	v := 5
	bs := encodeValues(t, serializer, &v)
	if want := binco.Encode(pkgbyte.NewPtrSerializer(pkgbyte.Varint.Int), &v); !bytes.Equal(bs, want) {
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
		t.Fatalf("Unmarshal of an empty wire returned %v", err)
	}
	if _, err = serializer.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty wire returned %v", err)
	}

	if _, _, err = serializer.Unmarshal(reader(byte(binco.PointerNotNil), 0x80)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated value returned %v", err)
	}
}

func TestSlice(t *testing.T) {
	serializer := wpkgcodec.NewSliceSerializer(wpkgcodec.Varint.Int, nil)
	for _, v := range [][]int{nil, {}, {0}, {1, -1, 300}} {
		bs := encodeValues(t, serializer, v)
		if want := binco.Encode(pkgbyte.NewSliceSerializer(pkgbyte.Varint.Int, nil), v); !bytes.Equal(bs, want) {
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
	failing := wpkgcodec.NewSliceSerializer(failingElemSerializer{err: wantErr}, nil)
	if _, _, err := failing.Unmarshal(reader(1, 0)); !errors.Is(err, wantErr) {
		t.Fatalf("Unmarshal returned %v, want %v", err, wantErr)
	}
	if _, err := failing.Skip(reader(1, 0)); !errors.Is(err, wantErr) {
		t.Fatalf("Skip returned %v, want %v", err, wantErr)
	}

	lenErr, elemErr := errors.New("len"), errors.New("elem")
	valid := wpkgcodec.NewSliceSerializer(wpkgcodec.Varint.Int, &wpkgcodec.SliceConfig[int]{LenValidator: binco.ValidatorFn[int](func(n int) error {
		if n > 1 {
			return lenErr
		}
		return nil
	}), ElemValidator: binco.ValidatorFn[int](func(v int) error {
		if v < 0 {
			return elemErr
		}
		return nil
	})})
	if _, _, err := valid.Unmarshal(reader(encodeValues(t, serializer, []int{1, 2})...)); !errors.Is(err, lenErr) {
		t.Fatalf("length validator returned %v", err)
	}
	if _, _, err := valid.Unmarshal(reader(encodeValues(t, serializer, []int{-1})...)); !errors.Is(err, elemErr) {
		t.Fatalf("element validator returned %v", err)
	}

	rawLen := wpkgcodec.NewSliceSerializer(wpkgcodec.Varint.Int, &wpkgcodec.SliceConfig[int]{LenSerializer: wpkgcodec.Scalar.Int})
	if bs := encodeValues(t, rawLen, []int{7}); len(bs) != 9 || bs[0] != 1 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
}

func TestMap(t *testing.T) {
	serializer := wpkgcodec.NewMapSerializer(wpkgcodec.Values.String, wpkgcodec.Varint.Int, nil)
	for _, v := range []map[string]int{{}, {"a": 1}, {"a": 1, "b": -2}} {
		bs := encodeValues(t, serializer, v)
		got, n, err := serializer.Unmarshal(reader(bs...))
		if err != nil || n != len(bs) || !reflect.DeepEqual(got, v) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}
		if n, err = serializer.Skip(reader(bs...)); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}

	single := map[string]int{"a": 1}
	if got, want := encodeValues(t, serializer, single),
		binco.Encode(pkgbyte.NewMapSerializer(pkgbyte.Values.String, pkgbyte.Varint.Int, nil), single); !bytes.Equal(got, want) {
		t.Fatalf("Marshal = %v, want %v", got, want)
	}

	keyErr, valErr := errors.New("key"), errors.New("value")
	failingKey := wpkgcodec.NewMapSerializer(failingElemSerializer{err: keyErr}, wpkgcodec.Varint.Int, nil)
	if _, _, err := failingKey.Unmarshal(reader(1, 0)); !errors.Is(err, keyErr) {
		t.Fatalf("Unmarshal returned %v, want %v", err, keyErr)
	}
	if _, err := failingKey.Skip(reader(1, 0)); !errors.Is(err, keyErr) {
		t.Fatalf("Skip returned %v, want %v", err, keyErr)
	}
	failingValue := wpkgcodec.NewMapSerializer(wpkgcodec.Varint.Int, failingElemSerializer{err: valErr}, nil)
	if _, _, err := failingValue.Unmarshal(reader(1, 0)); !errors.Is(err, valErr) {
		t.Fatalf("Unmarshal returned %v, want %v", err, valErr)
	}

	lenErr := errors.New("len")
	valid := wpkgcodec.NewMapSerializer(wpkgcodec.Varint.Int, wpkgcodec.Varint.Int, &wpkgcodec.MapConfig[int, int]{LenValidator: binco.ValidatorFn[int](func(n int) error {
		if n > 1 {
			return lenErr
		}
		return nil
	}), KeyValidator: binco.ValidatorFn[int](func(k int) error {
		if k < 0 {
			return keyErr
		}
		return nil
	}), ValueValidator: binco.ValidatorFn[int](func(v int) error {
		if v < 0 {
			return valErr
		}
		return nil
	})})

	intMap := wpkgcodec.NewMapSerializer(wpkgcodec.Varint.Int, wpkgcodec.Varint.Int, nil)
	if _, _, err := valid.Unmarshal(reader(encodeValues(t, intMap, map[int]int{1: 1, 2: 2})...)); !errors.Is(err, lenErr) {
		t.Fatalf("length validator returned %v", err)
	}
	if _, _, err := valid.Unmarshal(reader(encodeValues(t, intMap, map[int]int{-1: 1})...)); !errors.Is(err, keyErr) {
		t.Fatalf("key validator returned %v", err)
	}
	if _, _, err := valid.Unmarshal(reader(encodeValues(t, intMap, map[int]int{1: -1})...)); !errors.Is(err, valErr) {
		t.Fatalf("value validator returned %v", err)
	}

	rawLen := wpkgcodec.NewMapSerializer(wpkgcodec.Varint.Int, wpkgcodec.Varint.Int, &wpkgcodec.MapConfig[int, int]{LenSerializer: wpkgcodec.Scalar.Int})
	if bs := encodeValues(t, rawLen, map[int]int{1: 2}); len(bs) < 9 || bs[0] != 1 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
}

func TestNegativeLength(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"string", func() error {
			_, _, err := wpkgcodec.NewStringSerializer(&wpkgcodec.StringConfig{LenSerializer: failingLenSerializer{}}).Unmarshal(reader(0))
			return err
		}},
		{"byte slice", func() error {
			_, _, err := wpkgcodec.NewByteSliceSerializer(&wpkgcodec.BytesConfig{LenSerializer: failingLenSerializer{}}).Unmarshal(reader(0))
			return err
		}},
		{"slice", func() error {
			_, _, err := wpkgcodec.NewSliceSerializer(wpkgcodec.Varint.Int, &wpkgcodec.SliceConfig[int]{LenSerializer: failingLenSerializer{}}).Unmarshal(reader(0))
			return err
		}},
		{"map", func() error {
			_, _, err := wpkgcodec.NewMapSerializer(wpkgcodec.Varint.Int, wpkgcodec.Varint.Int, &wpkgcodec.MapConfig[int, int]{LenSerializer: failingLenSerializer{}}).Unmarshal(reader(0))
			return err
		}},
		{"skip string", func() error {
			_, err := wpkgcodec.NewStringSerializer(&wpkgcodec.StringConfig{LenSerializer: failingLenSerializer{}}).Skip(reader(0))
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

type valuesFailingWriter struct{ err error }

func (w valuesFailingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w valuesFailingWriter) WriteByte(c byte) error            { return w.err }
func (w valuesFailingWriter) WriteString(s string) (int, error) { return 0, w.err }

func TestValuesWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	w := valuesFailingWriter{err: want}
	tests := []struct {
		name string
		fn   func(w wire.Writer) error
	}{
		{"bool", func(w wire.Writer) error { _, err := wpkgcodec.Values.Bool.Marshal(true, w); return err }},
		{"string", func(w wire.Writer) error { _, err := wpkgcodec.Values.String.Marshal("abc", w); return err }},
		{"byte slice", func(w wire.Writer) error {
			_, err := wpkgcodec.Values.ByteSlice.Marshal([]byte{1, 2}, w)
			return err
		}},
		{"ptr", func(w wire.Writer) error {
			v := 5
			_, err := wpkgcodec.NewPtrSerializer(wpkgcodec.Varint.Int).Marshal(&v, w)
			return err
		}},
		{"slice", func(w wire.Writer) error {
			_, err := wpkgcodec.NewSliceSerializer(wpkgcodec.Varint.Int, nil).Marshal([]int{1}, w)
			return err
		}},
		{"map", func(w wire.Writer) error {
			_, err := wpkgcodec.NewMapSerializer(wpkgcodec.Varint.Int, wpkgcodec.Varint.Int, nil).Marshal(map[int]int{1: 2}, w)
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

func decode[T any](t *testing.T, s wire.Serializer[T], bs []byte) (T, error) {
	t.Helper()
	got, n, err := s.Unmarshal(reader(bs...))
	if err == nil && n != len(bs) {
		t.Fatalf("Unmarshal read %d bytes, want %d", n, len(bs))
	}
	return got, err
}

func TestByteSliceHelpers(t *testing.T) {
	var buf bytes.Buffer
	n, err := wpkgcodec.MarshalByteSlice([]byte("abc"), wpkgcodec.Varint.PositiveInt, &buf)
	if err != nil || n != wpkgcodec.SizeByteSlice([]byte("abc"), wpkgcodec.Varint.PositiveInt) {
		t.Fatalf("MarshalByteSlice = (%d, %v)", n, err)
	}
	if n, err := wpkgcodec.SkipByteSlice(wire.NewReader(bytes.NewReader(buf.Bytes())), wpkgcodec.Varint.PositiveInt); err != nil || n != len(buf.Bytes()) {
		t.Fatalf("SkipByteSlice = (%d, %v)", n, err)
	}
	if _, err := wpkgcodec.SkipByteSlice(wire.NewReader(bytes.NewReader(buf.Bytes()[:1])), wpkgcodec.Varint.PositiveInt); err == nil {
		t.Fatal("truncated SkipByteSlice accepted")
	}
}

func TestSkipByteSliceErrors(t *testing.T) {
	data := []byte{3, 'a', 'b', 'c'}
	if n, err := wpkgcodec.SkipByteSlice(wire.NewReader(bytes.NewReader(data)), wpkgcodec.Varint.PositiveInt); err != nil || n != 4 {
		t.Fatalf("SkipByteSlice = %d, %v", n, err)
	}
	if _, err := wpkgcodec.SkipByteSlice(wire.NewReader(bytes.NewReader(data[:2])), wpkgcodec.Varint.PositiveInt); err == nil {
		t.Fatal("truncated byte slice skipped")
	}

	var buf bytes.Buffer
	if _, err := wire.Encode(wpkgcodec.Varint.Int, &buf, -1); err != nil {
		t.Fatal(err)
	}
	if _, err := wpkgcodec.SkipByteSlice(wire.NewReader(&buf), wpkgcodec.Varint.Int); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative length = %v, want ErrNegativeLength", err)
	}
}
