package values_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/values"
)

// TestViewParity checks that the view codecs emit the same bytes as the copying
// ones; the only difference is what decoding does with the buffer.
func TestViewParity(t *testing.T) {
	for _, v := range []string{"", "a", "hello world", "héllo"} {
		got := binco.Encode(values.StringView, v)
		if want := binco.Encode(values.String, v); !bytes.Equal(got, want) {
			t.Fatalf("StringView.Marshal(%q) = %v, want %v", v, got, want)
		}
	}
	for _, v := range [][]byte{nil, {}, {1, 2, 3}} {
		got := binco.Encode(values.ByteSliceView, v)
		if want := binco.Encode(values.ByteSlice, v); !bytes.Equal(got, want) {
			t.Fatalf("ByteSliceView.Marshal(%v) = %v, want %v", v, got, want)
		}
	}
}

func TestViewAliasesTheInputBuffer(t *testing.T) {
	bs := binco.Encode(values.StringView, "abc")
	s, _, err := values.StringView.Unmarshal(bs)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got, want := s, "abc"; got != want {
		t.Fatalf("Unmarshal returned %q, want %q", got, want)
	}

	payload := binco.Encode(values.ByteSliceView, []byte{1, 2, 3})
	b, _, err := values.ByteSliceView.Unmarshal(payload)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	payload[1] = 9
	if b[0] != 9 {
		t.Fatal("decoded byte slice does not share memory with the payload")
	}
	if got, want := values.ByteSliceView.Size([]byte{1, 2, 3}), 4; got != want {
		t.Fatalf("Size returned %d, want %d", got, want)
	}
}

func TestViewEmptyText(t *testing.T) {
	// A zero length decodes to an empty value without touching the buffer.
	if v, n, err := values.StringView.Unmarshal([]byte{0}); err != nil || v != "" || n != 1 {
		t.Fatalf("StringView.Unmarshal = (%q, %d, %v)", v, n, err)
	}
	if v, n, err := values.ByteSliceView.Unmarshal([]byte{0}); err != nil || len(v) != 0 || n != 1 {
		t.Fatalf("ByteSliceView.Unmarshal = (%v, %d, %v)", v, n, err)
	}

	// The validating codecs take the same path after the validator ran.
	noop := binco.ValidatorFn[int](func(int) error { return nil })
	validText := values.NewStringViewSerializer(&values.StringConfig{LenValidator: noop})
	if v, n, err := validText.Unmarshal([]byte{0}); err != nil || v != "" || n != 1 {
		t.Fatalf("validated StringView.Unmarshal = (%q, %d, %v)", v, n, err)
	}
	validBlob := values.NewByteSliceViewSerializer(&values.BytesConfig{LenValidator: noop})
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
		{"string length", func() error { _, _, err := values.StringView.Unmarshal(nil); return err }},
		{"string data", func() error { _, _, err := values.StringView.Unmarshal([]byte{3, 'a'}); return err }},
		{"byte slice data", func() error { _, _, err := values.ByteSliceView.Unmarshal([]byte{2, 1}); return err }},
		{"validated string data", func() error {
			_, _, err := values.NewStringViewSerializer(&values.StringConfig{LenValidator: noop}).
				Unmarshal([]byte{3, 'a'})
			return err
		}},
		{"validated byte slice data", func() error {
			_, _, err := values.NewByteSliceViewSerializer(&values.BytesConfig{LenValidator: noop}).
				Unmarshal([]byte{2, 1})
			return err
		}},
		{"byte slice length", func() error {
			_, _, err := values.ByteSliceView.Unmarshal(nil)
			return err
		}},
		{"validated string length", func() error {
			_, _, err := values.NewStringViewSerializer(nil).Unmarshal(nil)
			return err
		}},
		{"validated byte slice length", func() error {
			_, _, err := values.NewByteSliceViewSerializer(nil).Unmarshal(nil)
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
		bs := binco.Encode(values.StringView, v)
		if len(bs) != values.StringView.Size(v) {
			t.Fatalf("Size(%q) = %d, Marshal wrote %d", v, values.StringView.Size(v), len(bs))
		}
		got, n, err := values.StringView.Unmarshal(bs)
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%q, %d, %v)", bs, got, n, err)
		}
		if n, err = values.StringView.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip(%v) = (%d, %v)", bs, n, err)
		}
	}

	rawLen := values.NewStringViewSerializer(&values.StringConfig{LenSerializer: scalar.Int})
	bs := binco.Encode(rawLen, "abc")
	if len(bs) != 11 || bs[0] != 3 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}
	if got, err := binco.Decode(rawLen, bs); err != nil || got != "abc" {
		t.Fatalf("Unmarshal = (%q, %v)", got, err)
	}

	wantErr := errors.New("too long")
	valid := values.NewStringViewSerializer(&values.StringConfig{LenValidator: binco.ValidatorFn[int](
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

	if _, _, err := values.StringView.Unmarshal([]byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated string returned %v", err)
	}
	if _, err := values.StringView.Skip([]byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("Skip of a truncated string returned %v", err)
	}
	neg := values.NewStringViewSerializer(&values.StringConfig{LenSerializer: negativeLenSerializer{}})
	if _, _, err := neg.Unmarshal([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Unmarshal returned %v, want ErrNegativeLength", err)
	}
	if _, err := neg.Skip([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Skip returned %v, want ErrNegativeLength", err)
	}
}

func TestByteSliceViewSerializers(t *testing.T) {
	for _, v := range [][]byte{nil, {}, {1, 2, 3}} {
		bs := binco.Encode(values.ByteSliceView, v)
		got, n, err := values.ByteSliceView.Unmarshal(bs)
		if err != nil || n != len(bs) || !bytes.Equal(got, v) {
			t.Fatalf("Unmarshal(%v) = (%v, %d, %v)", bs, got, n, err)
		}
		if n, err = values.ByteSliceView.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip(%v) = (%d, %v)", bs, n, err)
		}
	}

	rawLen := values.NewByteSliceViewSerializer(&values.BytesConfig{LenSerializer: scalar.Int})
	bs := binco.Encode(rawLen, []byte{1, 2})
	if len(bs) != 10 || bs[0] != 2 {
		t.Fatalf("Marshal with a scalar.Int length = %v", bs)
	}

	wantErr := errors.New("too long")
	valid := values.NewByteSliceViewSerializer(&values.BytesConfig{LenValidator: binco.ValidatorFn[int](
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

	if _, _, err := values.ByteSliceView.Unmarshal([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated slice returned %v", err)
	}
	if _, err := values.ByteSliceView.Skip([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("Skip of a truncated slice returned %v", err)
	}
	neg := values.NewByteSliceViewSerializer(&values.BytesConfig{LenSerializer: negativeLenSerializer{}})
	if _, _, err := neg.Unmarshal([]byte{0}); err != binco.ErrNegativeLength {
		t.Fatalf("Unmarshal returned %v, want ErrNegativeLength", err)
	}
}

func TestViewErrors(t *testing.T) {
	noop := binco.ValidatorFn[int](func(int) error { return nil })
	text := values.NewStringViewSerializer(&values.StringConfig{LenValidator: noop})
	blob := values.NewByteSliceViewSerializer(&values.BytesConfig{LenValidator: noop})
	if _, _, err := text.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked string Unmarshal(nil) = %v, want ErrTruncated", err)
	}
	if _, _, err := blob.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("checked blob Unmarshal(nil) = %v, want ErrTruncated", err)
	}
}

func TestViewBudget(t *testing.T) {
	bs := binco.Encode(values.StringView, "hello")
	if _, err := binco.DecodeBudget(values.StringView, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("string DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(values.StringView, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("string SkipBudget: %v", err)
	}
	checked := values.NewStringViewSerializer(&values.StringConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return nil })})
	if _, err := binco.DecodeBudget(checked, bs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked string DecodeBudget: %v", err)
	}
	bbs := binco.Encode(values.ByteSliceView, []byte("hello"))
	if _, err := binco.DecodeBudget(values.ByteSliceView, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob DecodeBudget: %v", err)
	}
	if _, err := binco.SkipBudget(values.ByteSliceView, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob SkipBudget: %v", err)
	}
	checkedBlobCodec := values.NewByteSliceViewSerializer(&values.BytesConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return nil })})
	if _, err := binco.DecodeBudget(checkedBlobCodec, bbs, binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob DecodeBudget: %v", err)
	}
}

func TestViewBudgetErrors(t *testing.T) {
	bs := binco.Encode(values.StringView, "hello")
	if _, err := binco.DecodeBudget(values.StringView, bs, binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("string over = %v", err)
	}
	if _, err := binco.DecodeBudget(values.StringView, bs[:1], binco.NewBudget(10, 0)); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("string truncated = %v", err)
	}
}

func TestViewBudgetBranches(t *testing.T) {
	bad := binco.ValidatorFn[int](func(int) error { return errors.New("bad") })
	negText := values.NewStringViewSerializer(&values.StringConfig{LenSerializer: negativeLenSerializer{}})
	if _, err := binco.DecodeBudget(negText, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative text = %v", err)
	}
	if _, err := binco.SkipBudget(negText, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative text skip = %v", err)
	}
	checkedTextCodec := values.NewStringViewSerializer(&values.StringConfig{LenValidator: bad})
	textBS := binco.Encode(values.StringView, "x")
	if _, err := binco.DecodeBudget(checkedTextCodec, textBS, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("validator error not returned")
	}
	emptyText := binco.Encode(values.StringView, "")
	if _, err := binco.DecodeBudget(values.StringView, emptyText, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty text: %v", err)
	}
	negBlob := values.NewByteSliceViewSerializer(&values.BytesConfig{LenSerializer: negativeLenSerializer{}})
	if _, err := binco.DecodeBudget(negBlob, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative blob = %v", err)
	}
	if _, err := binco.SkipBudget(negBlob, []byte{0}, binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative blob skip = %v", err)
	}
	checkedBlobCodec := values.NewByteSliceViewSerializer(&values.BytesConfig{LenValidator: bad})
	if _, err := binco.DecodeBudget(checkedBlobCodec, binco.Encode(values.ByteSliceView, []byte("x")), binco.NewBudget(0, 0)); err == nil {
		t.Fatal("blob validator error not returned")
	}
	if _, err := binco.DecodeBudget(values.ByteSliceView, binco.Encode(values.ByteSliceView, nil), binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("empty blob: %v", err)
	}
}

func TestViewBudgetLengthErrors(t *testing.T) {
	text := values.NewStringViewSerializer(&values.StringConfig{LenSerializer: lengthErrorSerializer{}})
	if _, err := binco.DecodeBudget(text, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("text length error not returned")
	}
	if _, err := binco.SkipBudget(text, []byte{0}, binco.NewBudget(0, 0)); err == nil {
		t.Fatal("text skip length error not returned")
	}
	blob := values.NewByteSliceViewSerializer(&values.BytesConfig{LenSerializer: lengthErrorSerializer{}})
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
