package byte_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
)

// TestViewParity checks that the view codecs emit the same bytes as the copying
// ones; the only difference is what decoding does with the buffer.
func TestViewParity(t *testing.T) {
	for _, v := range []string{"", "a", "hello world", "héllo"} {
		got := binco.Encode(pkgbyte.Values.StringView, v)
		if want := binco.Encode(pkgbyte.Values.String, v); !bytes.Equal(got, want) {
			t.Fatalf("StringView.Marshal(%q) = %v, want %v", v, got, want)
		}
	}
	for _, v := range [][]byte{nil, {}, {1, 2, 3}} {
		got := binco.Encode(pkgbyte.Values.ByteSliceView, v)
		if want := binco.Encode(pkgbyte.Values.ByteSlice, v); !bytes.Equal(got, want) {
			t.Fatalf("ByteSliceView.Marshal(%v) = %v, want %v", v, got, want)
		}
	}
}

func TestViewAliasesTheInputBuffer(t *testing.T) {
	bs := binco.Encode(pkgbyte.Values.StringView, "abc")
	s, _, err := pkgbyte.Values.StringView.Unmarshal(bs)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got, want := s, "abc"; got != want {
		t.Fatalf("Unmarshal returned %q, want %q", got, want)
	}

	payload := binco.Encode(pkgbyte.Values.ByteSliceView, []byte{1, 2, 3})
	b, _, err := pkgbyte.Values.ByteSliceView.Unmarshal(payload)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	payload[1] = 9
	if b[0] != 9 {
		t.Fatal("decoded byte slice does not share memory with the payload")
	}
	if got, want := pkgbyte.Values.ByteSliceView.Size([]byte{1, 2, 3}), 4; got != want {
		t.Fatalf("Size returned %d, want %d", got, want)
	}
}

func TestViewEmptyText(t *testing.T) {
	// A zero length decodes to an empty value without touching the buffer.
	if v, n, err := pkgbyte.Values.StringView.Unmarshal([]byte{0}); err != nil || v != "" || n != 1 {
		t.Fatalf("StringView.Unmarshal = (%q, %d, %v)", v, n, err)
	}
	if v, n, err := pkgbyte.Values.ByteSliceView.Unmarshal([]byte{0}); err != nil || len(v) != 0 || n != 1 {
		t.Fatalf("ByteSliceView.Unmarshal = (%v, %d, %v)", v, n, err)
	}

	// The validating codecs take the same path after the validator ran.
	noop := binco.ValidatorFn[int](func(int) error { return nil })
	validText := pkgbyte.NewStringViewSerializer(&pkgbyte.StringConfig{LenValidator: noop})
	if v, n, err := validText.Unmarshal([]byte{0}); err != nil || v != "" || n != 1 {
		t.Fatalf("validated StringView.Unmarshal = (%q, %d, %v)", v, n, err)
	}
	validBlob := pkgbyte.NewByteSliceViewSerializer(&pkgbyte.BytesConfig{LenValidator: noop})
	if v, n, err := validBlob.Unmarshal([]byte{0}); err != nil || len(v) != 0 || n != 1 {
		t.Fatalf("validated ByteSliceView.Unmarshal = (%v, %d, %v)", v, n, err)
	}
}

func TestViewTruncatedText(t *testing.T) {
	noop := binco.ValidatorFn[int](func(int) error { return nil })
	tests := []struct {
		name string
		fn   func() error
	}{
		{"string length", func() error { _, _, err := pkgbyte.Values.StringView.Unmarshal(nil); return err }},
		{"string data", func() error { _, _, err := pkgbyte.Values.StringView.Unmarshal([]byte{3, 'a'}); return err }},
		{"byte slice data", func() error { _, _, err := pkgbyte.Values.ByteSliceView.Unmarshal([]byte{2, 1}); return err }},
		{"validated string data", func() error {
			_, _, err := pkgbyte.NewStringViewSerializer(&pkgbyte.StringConfig{LenValidator: noop}).
				Unmarshal([]byte{3, 'a'})
			return err
		}},
		{"validated byte slice data", func() error {
			_, _, err := pkgbyte.NewByteSliceViewSerializer(&pkgbyte.BytesConfig{LenValidator: noop}).
				Unmarshal([]byte{2, 1})
			return err
		}},
		{"byte slice length", func() error {
			_, _, err := pkgbyte.Values.ByteSliceView.Unmarshal(nil)
			return err
		}},
		{"validated string length", func() error {
			_, _, err := pkgbyte.NewStringViewSerializer(nil).Unmarshal(nil)
			return err
		}},
		{"validated byte slice length", func() error {
			_, _, err := pkgbyte.NewByteSliceViewSerializer(nil).Unmarshal(nil)
			return err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != binco.ErrTruncated {
				t.Fatalf("got %v, want ErrTruncated", err)
			}
		})
	}
}

func TestStringViewSerializers(t *testing.T) {
	for _, v := range []string{"", "a", "hello world", "héllo"} {
		bs := binco.Encode(pkgbyte.Values.StringView, v)
		if len(bs) != pkgbyte.Values.StringView.Size(v) {
			t.Fatalf("Size(%q) = %d, Marshal wrote %d", v, pkgbyte.Values.StringView.Size(v), len(bs))
		}
		got, n, err := pkgbyte.Values.StringView.Unmarshal(bs)
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%q, %d, %v)", bs, got, n, err)
		}
		if n, err = pkgbyte.Values.StringView.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip(%v) = (%d, %v)", bs, n, err)
		}
	}

	rawLen := pkgbyte.NewStringViewSerializer(&pkgbyte.StringConfig{LenSerializer: pkgbyte.Scalar.Int})
	bs := binco.Encode(rawLen, "abc")
	if len(bs) != 11 || bs[0] != 3 {
		t.Fatalf("Marshal with a pkgbyte.Scalar.Int length = %v", bs)
	}
	if got, err := binco.Decode(rawLen, bs); err != nil || got != "abc" {
		t.Fatalf("Unmarshal = (%q, %v)", got, err)
	}

	wantErr := errors.New("too long")
	valid := pkgbyte.NewStringViewSerializer(&pkgbyte.StringConfig{LenValidator: binco.ValidatorFn[int](
		func(n int) error {
			if n > 2 {
				return wantErr
			}
			return nil
		})})
	if _, _, err := valid.Unmarshal(binco.Encode(valid, "abc")); !errors.Is(err, wantErr) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, wantErr)
	}
	if got, err := binco.Decode(valid, binco.Encode(valid, "ab")); err != nil || got != "ab" {
		t.Fatalf("validated Unmarshal = (%q, %v)", got, err)
	}

	if _, _, err := pkgbyte.Values.StringView.Unmarshal([]byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated string returned %v", err)
	}
	if _, err := pkgbyte.Values.StringView.Skip([]byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("Skip of a truncated string returned %v", err)
	}
	neg := pkgbyte.NewStringViewSerializer(&pkgbyte.StringConfig{LenSerializer: negativeLenSerializer{}})
	if _, _, err := neg.Unmarshal([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Unmarshal returned %v, want ErrNegativeLength", err)
	}
	if _, err := neg.Skip([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Skip returned %v, want ErrNegativeLength", err)
	}
}

func TestByteSliceViewSerializers(t *testing.T) {
	for _, v := range [][]byte{nil, {}, {1, 2, 3}} {
		bs := binco.Encode(pkgbyte.Values.ByteSliceView, v)
		got, n, err := pkgbyte.Values.ByteSliceView.Unmarshal(bs)
		if err != nil || n != len(bs) || !bytes.Equal(got, v) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}
		if n, err = pkgbyte.Values.ByteSliceView.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip(%v) = (%d, %v)", bs, n, err)
		}
	}

	rawLen := pkgbyte.NewByteSliceViewSerializer(&pkgbyte.BytesConfig{LenSerializer: pkgbyte.Scalar.Int})
	bs := binco.Encode(rawLen, []byte{1, 2})
	if len(bs) != 10 || bs[0] != 2 {
		t.Fatalf("Marshal with a pkgbyte.Scalar.Int length = %v", bs)
	}

	wantErr := errors.New("too long")
	valid := pkgbyte.NewByteSliceViewSerializer(&pkgbyte.BytesConfig{LenValidator: binco.ValidatorFn[int](
		func(n int) error {
			if n > 2 {
				return wantErr
			}
			return nil
		})})
	if _, _, err := valid.Unmarshal(binco.Encode(valid, []byte{1, 2, 3})); !errors.Is(err, wantErr) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, wantErr)
	}
	if got, err := binco.Decode(valid, binco.Encode(valid, []byte{1})); err != nil || !bytes.Equal(got, []byte{1}) {
		t.Fatalf("validated Unmarshal = (%v, %v)", got, err)
	}
	if got, err := binco.Decode(valid, binco.Encode(valid, nil)); err != nil || len(got) != 0 {
		t.Fatalf("validated Unmarshal of an empty slice = (%v, %v)", got, err)
	}

	if _, _, err := pkgbyte.Values.ByteSliceView.Unmarshal([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated slice returned %v", err)
	}
	if _, err := pkgbyte.Values.ByteSliceView.Skip([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("Skip of a truncated slice returned %v", err)
	}
	neg := pkgbyte.NewByteSliceViewSerializer(&pkgbyte.BytesConfig{LenSerializer: negativeLenSerializer{}})
	if _, _, err := neg.Unmarshal([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Unmarshal returned %v, want ErrNegativeLength", err)
	}
}

func TestViewErrors(t *testing.T) {
	noop := binco.ValidatorFn[int](func(int) error { return nil })
	text := pkgbyte.NewStringViewSerializer(&pkgbyte.StringConfig{LenValidator: noop})
	blob := pkgbyte.NewByteSliceViewSerializer(&pkgbyte.BytesConfig{LenValidator: noop})
	if _, _, err := text.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked string Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := blob.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked blob Unmarshal(nil) = %v, want ErrTruncated", err)
	}
}
