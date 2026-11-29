package stream_test

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	values "github.com/malivvan/binco/stream/values"
	wvalues "github.com/malivvan/binco/stream/values"
	wvarint "github.com/malivvan/binco/stream/varint"
)

// TestSliceWriter checks the slice-backed Writer: successful writes, the short
// buffer rule, and that Bytes reports exactly what was written.
func TestSliceWriter(t *testing.T) {
	w := stream.NewSliceWriter(make([]byte, 4))
	if err := w.WriteByte('a'); err != nil {
		t.Fatalf("WriteByte: %v", err)
	}
	if n, err := w.Write([]byte("bc")); err != nil || n != 2 {
		t.Fatalf("Write = (%d, %v)", n, err)
	}
	if n, err := w.WriteString("d"); err != nil || n != 1 {
		t.Fatalf("WriteString = (%d, %v)", n, err)
	}
	if got := string(w.Bytes()); got != "abcd" {
		t.Fatalf("Bytes = %q, want %q", got, "abcd")
	}

	if err := w.WriteByte('e'); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("WriteByte past the end = %v, want io.ErrShortBuffer", err)
	}
	if _, err := w.Write([]byte("e")); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("Write past the end = %v, want io.ErrShortBuffer", err)
	}
	if _, err := w.WriteString("e"); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("WriteString past the end = %v, want io.ErrShortBuffer", err)
	}

	// A negative offset is a short buffer too.
	w.N = -1
	if err := w.WriteByte('x'); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("WriteByte at a negative offset = %v, want io.ErrShortBuffer", err)
	}
	if _, err := w.Write(nil); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("Write at a negative offset = %v, want io.ErrShortBuffer", err)
	}
	if _, err := w.WriteString(""); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("WriteString at a negative offset = %v, want io.ErrShortBuffer", err)
	}
}

// TestEncoderPaths covers every way an Encoder can be built, plus Flush and
// Reset on a buffered and an unbuffered encoder.
func TestEncoderPaths(t *testing.T) {
	payload := streamBytes(t, wvalues.String, "hi")

	// A plain io.Writer is buffered.
	var plain bytes.Buffer
	e := stream.NewEncoder(&plain)
	if _, err := stream.EncodeTo(e, wvalues.String, "hi"); err != nil {
		t.Fatalf("EncodeTo: %v", err)
	}
	if err := e.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if !bytes.Equal(plain.Bytes(), payload) {
		t.Fatalf("buffered encoder wrote %v, want %v", plain.Bytes(), payload)
	}

	// A *bufio.Writer is used directly.
	var buf bytes.Buffer
	bw := bufio.NewWriter(&buf)
	e2 := stream.NewEncoder(bw)
	if e2.Writer() != bw {
		t.Fatal("NewEncoder did not reuse the *bufio.Writer")
	}
	if _, err := stream.EncodeTo(e2, wvalues.String, "hi"); err != nil {
		t.Fatalf("EncodeTo: %v", err)
	}
	if err := e2.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), payload) {
		t.Fatalf("bufio encoder wrote %v, want %v", buf.Bytes(), payload)
	}

	// A Writer (bytes.Buffer) is used directly, so Flush has nothing to do.
	var direct bytes.Buffer
	e3 := stream.NewEncoder(&direct)
	if e3.Writer() != &direct {
		t.Fatal("NewEncoder did not reuse the Writer")
	}
	if _, err := stream.EncodeTo(e3, wvalues.String, "hi"); err != nil {
		t.Fatalf("EncodeTo: %v", err)
	}
	if err := e3.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if !bytes.Equal(direct.Bytes(), payload) {
		t.Fatalf("direct encoder wrote %v, want %v", direct.Bytes(), payload)
	}

	// Reset retargets a buffered encoder.
	var other bytes.Buffer
	e.Reset(&other)
	if _, err := stream.EncodeTo(e, wvalues.String, "hi"); err != nil {
		t.Fatalf("EncodeTo after Reset: %v", err)
	}
	if err := e.Flush(); err != nil {
		t.Fatalf("Flush after Reset: %v", err)
	}
	if !bytes.Equal(other.Bytes(), payload) {
		t.Fatalf("encoder after Reset wrote %v, want %v", other.Bytes(), payload)
	}

	// Reset rebuilds an unbuffered encoder.
	direct.Reset()
	e3.Reset(&direct)
	if e3.Writer() != &direct {
		t.Fatal("Reset did not rebuild the encoder around the Writer")
	}
}

// TestDecoderPaths covers every way a Decoder can be built, plus Reset on a
// buffered and an unbuffered decoder.
func TestDecoderPaths(t *testing.T) {
	payload := streamBytes(t, wvalues.String, "hi")
	decode := func(t *testing.T, d *stream.Decoder) string {
		t.Helper()
		v, _, err := stream.DecodeFrom(d, wvalues.String)
		if err != nil || v != "hi" {
			t.Fatalf("DecodeFrom = (%q, %v)", v, err)
		}
		return v
	}

	// A plain io.Reader is buffered.
	d := stream.NewDecoder(bytes.NewReader(payload))
	decode(t, d)
	d.Reset(bytes.NewReader(payload))
	decode(t, d)

	// A *bufio.Reader is used directly.
	br := bufio.NewReader(bytes.NewReader(payload))
	d2 := stream.NewDecoder(br)
	if d2.Reader() != br {
		t.Fatal("NewDecoder did not reuse the *bufio.Reader")
	}
	decode(t, d2)
	d2.Reset(bufio.NewReader(bytes.NewReader(payload)))
	decode(t, d2)

	// A Reader (bytes.Reader) is used directly, and Reset rebuilds the decoder.
	sr := bytes.NewReader(payload)
	d3 := stream.NewDecoder(sr)
	if d3.Reader() != sr {
		t.Fatal("NewDecoder did not reuse the Reader")
	}
	decode(t, d3)
	d3.Reset(bytes.NewReader(payload))
	decode(t, d3)
}

// TestEncoderWrapsAPlainWriter checks the buffering branch of NewEncoder and the
// buffered branch of Reset.
func TestEncoderWrapsAPlainWriter(t *testing.T) {
	want := streamBytes(t, wvalues.String, "hi")

	var buf bytes.Buffer
	e := stream.NewEncoder(onlyWriter{w: &buf})
	if _, err := stream.EncodeTo(e, wvalues.String, "hi"); err != nil {
		t.Fatalf("EncodeTo: %v", err)
	}
	if err := e.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("wrapped encoder wrote %v, want %v", buf.Bytes(), want)
	}

	var other bytes.Buffer
	e.Reset(onlyWriter{w: &other})
	if _, err := stream.EncodeTo(e, wvalues.String, "hi"); err != nil {
		t.Fatalf("EncodeTo after Reset: %v", err)
	}
	if err := e.Flush(); err != nil {
		t.Fatalf("Flush after Reset: %v", err)
	}
	if !bytes.Equal(other.Bytes(), want) {
		t.Fatalf("encoder after Reset wrote %v, want %v", other.Bytes(), want)
	}
}

// TestDecoderWrapsAPlainReader checks the buffering branch of NewDecoder.
func TestDecoderWrapsAPlainReader(t *testing.T) {
	payload := streamBytes(t, wvalues.String, "hi")
	d := stream.NewDecoder(onlyReader{r: bytes.NewReader(payload)})
	if v, _, err := stream.DecodeFrom(d, wvalues.String); err != nil || v != "hi" {
		t.Fatalf("DecodeFrom = (%q, %v)", v, err)
	}
	d.Reset(bytes.NewReader(payload))
	if v, _, err := stream.DecodeFrom(d, wvalues.String); err != nil || v != "hi" {
		t.Fatalf("DecodeFrom after Reset = (%q, %v)", v, err)
	}
}

type budgetSerializer struct{ budgeted bool }

func (s budgetSerializer) Marshal(v int, w stream.Writer) (int, error) {
	return wvarint.Int.Marshal(v, w)
}
func (s budgetSerializer) Unmarshal(r stream.Reader) (int, int, error) {
	return wvarint.Int.Unmarshal(r)
}
func (s budgetSerializer) Size(v int) int                    { return wvarint.Int.Size(v) }
func (s budgetSerializer) Skip(r stream.Reader) (int, error) { return wvarint.Int.Skip(r) }
func (s budgetSerializer) UnmarshalBudget(r stream.Reader, b *binco.Budget) (int, int, error) {
	if err := b.AddBytes(1); err != nil {
		return 0, 0, err
	}
	return wvarint.Int.Unmarshal(r)
}
func (s budgetSerializer) SkipBudget(r stream.Reader, b *binco.Budget) (int, error) {
	if err := b.AddBytes(1); err != nil {
		return 0, err
	}
	return wvarint.Int.Skip(r)
}

func TestStreamBudgetHelpers(t *testing.T) {
	var buf bytes.Buffer
	if _, err := stream.Encode(values.String, &buf, "hello"); err != nil {
		t.Fatal(err)
	}
	bs := buf.Bytes()
	if v, n, err := stream.UnmarshalBudget(values.String, stream.NewReader(bytes.NewReader(bs)), binco.NewBudget(5, 0)); err != nil || v != "hello" || n != len(bs) {
		t.Fatalf("UnmarshalBudget = (%q, %d, %v)", v, n, err)
	}
	if _, _, err := stream.DecodeBudget(values.String, bytes.NewReader(bs), binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget over = %v", err)
	}
	if _, err := stream.SkipBudget(values.String, stream.NewReader(bytes.NewReader(bs)), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("SkipBudget: %v", err)
	}
	var oneBuf bytes.Buffer
	if _, err := stream.Encode(wvarint.Int, &oneBuf, 7); err != nil {
		t.Fatal(err)
	}
	one := oneBuf.Bytes()
	if _, _, err := stream.UnmarshalBudget(budgetSerializer{}, stream.NewReader(bytes.NewReader(one)), binco.NewBudget(1, 0)); err != nil {
		t.Fatalf("budgeted UnmarshalBudget: %v", err)
	}
	if _, err := stream.SkipBudget(budgetSerializer{}, stream.NewReader(bytes.NewReader(one)), binco.NewBudget(1, 0)); err != nil {
		t.Fatalf("budgeted SkipBudget: %v", err)
	}
	if _, _, err := stream.UnmarshalBudget(budgetSerializer{}, stream.NewReader(bytes.NewReader(one)), binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("unlimited budget: %v", err)
	}
}

type shortStreamCodec struct{}

func (shortStreamCodec) Marshal(int, stream.Writer) (int, error)   { return 1, nil }
func (shortStreamCodec) Unmarshal(stream.Reader) (int, int, error) { return 0, 1, nil }
func (shortStreamCodec) Size(int) int                              { return 2 }
func (shortStreamCodec) Skip(stream.Reader) (int, error)           { return 1, nil }

func TestStreamEncodeRejectsWrongSize(t *testing.T) {
	var buf bytes.Buffer
	if _, err := stream.Encode(shortStreamCodec{}, &buf, 1); !errors.Is(err, binco.ErrWrongSize) {
		t.Fatalf("Encode = %v, want ErrWrongSize", err)
	}
}
