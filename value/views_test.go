package value_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/value"
)

// TestViewParity checks that the view codecs emit the same bytes as the copying
// ones; the only difference is what decoding does with the buffer.
func TestViewParity(t *testing.T) {
	for _, v := range []string{"", "a", "hello world", "héllo"} {
		got := binco.Encode(value.StringView, v)
		if want := binco.Encode(value.String, v); !bytes.Equal(got, want) {
			t.Fatalf("StringView.Marshal(%q) = %v, want %v", v, got, want)
		}
	}
	for _, v := range [][]byte{nil, {}, {1, 2, 3}} {
		got := binco.Encode(value.ByteSliceView, v)
		if want := binco.Encode(value.ByteSlice, v); !bytes.Equal(got, want) {
			t.Fatalf("ByteSliceView.Marshal(%v) = %v, want %v", v, got, want)
		}
	}
}

func TestViewAliasesTheInputBuffer(t *testing.T) {
	bs := binco.Encode(value.StringView, "abc")
	s, _, err := value.StringView.Unmarshal(bs)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got, want := s, "abc"; got != want {
		t.Fatalf("Unmarshal returned %q, want %q", got, want)
	}

	payload := binco.Encode(value.ByteSliceView, []byte{1, 2, 3})
	b, _, err := value.ByteSliceView.Unmarshal(payload)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	payload[1] = 9
	if b[0] != 9 {
		t.Fatal("decoded byte slice does not share memory with the payload")
	}
	if got, want := value.ByteSliceView.Size([]byte{1, 2, 3}), 4; got != want {
		t.Fatalf("Size returned %d, want %d", got, want)
	}
}

func TestViewEmptyText(t *testing.T) {
	// A zero length decodes to an empty value without touching the buffer.
	if v, n, err := value.StringView.Unmarshal([]byte{0}); err != nil || v != "" || n != 1 {
		t.Fatalf("StringView.Unmarshal = (%q, %d, %v)", v, n, err)
	}
	if v, n, err := value.ByteSliceView.Unmarshal([]byte{0}); err != nil || len(v) != 0 || n != 1 {
		t.Fatalf("ByteSliceView.Unmarshal = (%v, %d, %v)", v, n, err)
	}

	// The validating codecs take the same path after the validator ran.
	noop := binco.ValidatorFn[int](func(int) error { return nil })
	validText := value.NewStringViewSerializer(value.WithStringLenValidator(noop))
	if v, n, err := validText.Unmarshal([]byte{0}); err != nil || v != "" || n != 1 {
		t.Fatalf("validated StringView.Unmarshal = (%q, %d, %v)", v, n, err)
	}
	validBlob := value.NewByteSliceViewSerializer(value.WithBytesLenValidator(noop))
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
		{"string length", func() error { _, _, err := value.StringView.Unmarshal(nil); return err }},
		{"string data", func() error { _, _, err := value.StringView.Unmarshal([]byte{3, 'a'}); return err }},
		{"byte slice data", func() error { _, _, err := value.ByteSliceView.Unmarshal([]byte{2, 1}); return err }},
		{"validated string data", func() error {
			_, _, err := value.NewStringViewSerializer(value.WithStringLenValidator(noop)).
				Unmarshal([]byte{3, 'a'})
			return err
		}},
		{"validated byte slice data", func() error {
			_, _, err := value.NewByteSliceViewSerializer(value.WithBytesLenValidator(noop)).
				Unmarshal([]byte{2, 1})
			return err
		}},
		{"byte slice length", func() error {
			_, _, err := value.ByteSliceView.Unmarshal(nil)
			return err
		}},
		{"validated string length", func() error {
			_, _, err := value.NewStringViewSerializer().Unmarshal(nil)
			return err
		}},
		{"validated byte slice length", func() error {
			_, _, err := value.NewByteSliceViewSerializer().Unmarshal(nil)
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
		bs := binco.Encode(value.StringView, v)
		if len(bs) != value.StringView.Size(v) {
			t.Fatalf("Size(%q) = %d, Marshal wrote %d", v, value.StringView.Size(v), len(bs))
		}
		got, n, err := value.StringView.Unmarshal(bs)
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%q, %d, %v)", bs, got, n, err)
		}
		if n, err = value.StringView.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip(%v) = (%d, %v)", bs, n, err)
		}
	}

	rawLen := value.NewStringViewSerializer(value.WithStringLenSerializer(scalar.Int))
	bs := binco.Encode(rawLen, "abc")
	if len(bs) != 11 || bs[0] != 3 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
	if got, err := binco.Decode(rawLen, bs); err != nil || got != "abc" {
		t.Fatalf("Unmarshal = (%q, %v)", got, err)
	}

	wantErr := errors.New("too long")
	valid := value.NewStringViewSerializer(value.WithStringLenValidator(binco.ValidatorFn[int](
		func(n int) error {
			if n > 2 {
				return wantErr
			}
			return nil
		})))
	if _, _, err := valid.Unmarshal(binco.Encode(valid, "abc")); !errors.Is(err, wantErr) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, wantErr)
	}
	if got, err := binco.Decode(valid, binco.Encode(valid, "ab")); err != nil || got != "ab" {
		t.Fatalf("validated Unmarshal = (%q, %v)", got, err)
	}

	if _, _, err := value.StringView.Unmarshal([]byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated string returned %v", err)
	}
	if _, err := value.StringView.Skip([]byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("Skip of a truncated string returned %v", err)
	}
	neg := value.NewStringViewSerializer(value.WithStringLenSerializer(negativeLenSerializer{}))
	if _, _, err := neg.Unmarshal([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Unmarshal returned %v, want ErrNegativeLength", err)
	}
	if _, err := neg.Skip([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Skip returned %v, want ErrNegativeLength", err)
	}
}

func TestByteSliceViewSerializers(t *testing.T) {
	for _, v := range [][]byte{nil, {}, {1, 2, 3}} {
		bs := binco.Encode(value.ByteSliceView, v)
		got, n, err := value.ByteSliceView.Unmarshal(bs)
		if err != nil || n != len(bs) || !bytes.Equal(got, v) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}
		if n, err = value.ByteSliceView.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip(%v) = (%d, %v)", bs, n, err)
		}
	}

	rawLen := value.NewByteSliceViewSerializer(value.WithBytesLenSerializer(scalar.Int))
	bs := binco.Encode(rawLen, []byte{1, 2})
	if len(bs) != 10 || bs[0] != 2 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}

	wantErr := errors.New("too long")
	valid := value.NewByteSliceViewSerializer(value.WithBytesLenValidator(binco.ValidatorFn[int](
		func(n int) error {
			if n > 2 {
				return wantErr
			}
			return nil
		})))
	if _, _, err := valid.Unmarshal(binco.Encode(valid, []byte{1, 2, 3})); !errors.Is(err, wantErr) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, wantErr)
	}
	if got, err := binco.Decode(valid, binco.Encode(valid, []byte{1})); err != nil || !bytes.Equal(got, []byte{1}) {
		t.Fatalf("validated Unmarshal = (%v, %v)", got, err)
	}
	if got, err := binco.Decode(valid, binco.Encode(valid, nil)); err != nil || len(got) != 0 {
		t.Fatalf("validated Unmarshal of an empty slice = (%v, %v)", got, err)
	}

	if _, _, err := value.ByteSliceView.Unmarshal([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated slice returned %v", err)
	}
	if _, err := value.ByteSliceView.Skip([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("Skip of a truncated slice returned %v", err)
	}
	neg := value.NewByteSliceViewSerializer(value.WithBytesLenSerializer(negativeLenSerializer{}))
	if _, _, err := neg.Unmarshal([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Unmarshal returned %v, want ErrNegativeLength", err)
	}
}

func TestViewErrors(t *testing.T) {
	noop := binco.ValidatorFn[int](func(int) error { return nil })
	text := value.NewStringViewSerializer(value.WithStringLenValidator(noop))
	blob := value.NewByteSliceViewSerializer(value.WithBytesLenValidator(noop))
	if _, _, err := text.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked string Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := blob.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked blob Unmarshal(nil) = %v, want ErrTruncated", err)
	}
}

func TestViewBudget(t *testing.T) {
	bs := binco.Encode(value.StringView, "hello")
	if _, err := binco.DecodeBudget(value.StringView, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("string DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(value.StringView, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("string SkipBudget: %v", err)
	}
	checked := value.NewStringViewSerializer(value.WithStringLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, err := binco.DecodeBudget(checked, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked string DecodeBudget: %v", err)
	}
	bbs := binco.Encode(value.ByteSliceView, []byte("hello"))
	if _, err := binco.DecodeBudget(value.ByteSliceView, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(value.ByteSliceView, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob SkipBudget: %v", err)
	}
	checkedBlob := value.NewByteSliceViewSerializer(value.WithBytesLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, err := binco.DecodeBudget(checkedBlob, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob DecodeBudget: %v", err)
	}
}

func TestViewBudgetErrors(t *testing.T) {
	bs := binco.Encode(value.StringView, "hello")
	if _, err := binco.DecodeBudget(value.StringView, bs, binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("string over = %v", err)
	}
	if _, err := binco.DecodeBudget(value.StringView, bs[:1], binco.NewBudget(10, 0)); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("string truncated = %v", err)
	}
}

func TestViewBudgetBranches(t *testing.T) {
	bad := binco.ValidatorFn[int](func(int) error { return errors.New("bad") })
	negText := value.NewStringViewSerializer(value.WithStringLenSerializer(negativeLenSerializer{}))
	if _, err := binco.DecodeBudget(negText, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative text = %v", err)
	}
	if _, err := binco.SkipBudget(negText, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative text skip = %v", err)
	}
	checkedText := value.NewStringViewSerializer(value.WithStringLenValidator(bad))
	textBS := binco.Encode(value.StringView, "x")
	if _, err := binco.DecodeBudget(checkedText, textBS, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("validator error not returned")
	}
	emptyText := binco.Encode(value.StringView, "")
	if _, err := binco.DecodeBudget(value.StringView, emptyText, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty text: %v", err)
	}
	negBlob := value.NewByteSliceViewSerializer(value.WithBytesLenSerializer(negativeLenSerializer{}))
	if _, err := binco.DecodeBudget(negBlob, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative blob = %v", err)
	}
	if _, err := binco.SkipBudget(negBlob, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative blob skip = %v", err)
	}
	checkedBlob := value.NewByteSliceViewSerializer(value.WithBytesLenValidator(bad))
	if _, err := binco.DecodeBudget(checkedBlob, binco.Encode(value.ByteSliceView, []byte("x")), binco.NewBudget(0, 0)); err == nil {
		t.Fatal("blob validator error not returned")
	}
	if _, err := binco.DecodeBudget(value.ByteSliceView, binco.Encode(value.ByteSliceView, nil), binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty blob: %v", err)
	}
}

func TestViewBudgetLengthErrors(t *testing.T) {
	text := value.NewStringViewSerializer(value.WithStringLenSerializer(lengthErrorSerializer{}))
	if _, err := binco.DecodeBudget(text, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("text length error not returned")
	}
	if _, err := binco.SkipBudget(text, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("text skip length error not returned")
	}
	blob := value.NewByteSliceViewSerializer(value.WithBytesLenSerializer(lengthErrorSerializer{}))
	if _, err := binco.DecodeBudget(blob, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("blob length error not returned")
	}
	if _, err := binco.SkipBudget(blob, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("blob skip length error not returned")
	}
}

// lengthErrorSerializer decodes a length with an error, for the early returns
// of the budget-aware paths.
type lengthErrorSerializer struct{}

func (lengthErrorSerializer) Marshal(int, []byte) int { return 1 }
func (lengthErrorSerializer) Unmarshal([]byte) (int, int, error) {
	return 0, 0, errors.New("len")
}
func (lengthErrorSerializer) Size(int) int             { return 1 }
func (lengthErrorSerializer) Skip([]byte) (int, error) { return 0, errors.New("len") }
