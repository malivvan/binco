package values_test

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco"
	bvarint "github.com/malivvan/binco/varint"
	"github.com/malivvan/binco/wire"
	wscalar "github.com/malivvan/binco/wire/scalar"
	wvalues "github.com/malivvan/binco/wire/values"
	wvarint "github.com/malivvan/binco/wire/varint"
	"io"
	"strconv"
	"testing"
)

func TestDecodeBudgetNestedElements(t *testing.T) {
	s := wvalues.NewSliceSerializer(wvalues.NewSliceSerializer(wvalues.String))
	v := [][]string{{"a", "b"}, {"c"}}
	var buf bytes.Buffer
	if _, err := wire.Encode(s, &buf, v); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.DecodeBudget(s, bytes.NewReader(buf.Bytes()), binco.NewBudget(0, 2)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("DecodeBudget = %v, want ErrBudgetExceeded", err)
	}
	got, _, err := wire.DecodeBudget(s, bytes.NewReader(buf.Bytes()), binco.NewBudget(0, 5))
	if err != nil {
		t.Fatalf("DecodeBudget: %v", err)
	}
	if len(got) != len(v) {
		t.Fatalf("got %v, want %v", got, v)
	}
}

func TestWireBudgetBlobs(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	for _, tc := range []struct {
		name       string
		serializer wire.Serializer[string]
	}{
		{"plain", wvalues.String},
		{"checked", wvalues.NewStringSerializer(wvalues.WithStringLenValidator(valid))},
	} {
		var buf bytes.Buffer
		if _, err := wire.Encode(tc.serializer, &buf, "hello"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := wire.UnmarshalBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s UnmarshalBudget: %v", tc.name, err)
		}
		if _, err := wire.SkipBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
			t.Fatalf("%s SkipBudget: %v", tc.name, err)
		}
		if _, err := wire.SkipBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", tc.name, err)
		}
	}
	blob := wvalues.ByteSlice
	var buf bytes.Buffer
	if _, err := wire.Encode(blob, &buf, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("blob SkipBudget: %v", err)
	}
}

func TestWireBudgetMapsAndSlices(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	validStr := binco.ValidatorFn[string](func(string) error { return nil })
	maps := []struct {
		name       string
		serializer wire.Serializer[map[string]string]
	}{
		{"plain", wvalues.NewMapSerializer(wvalues.String, wvalues.String)},
		{"checked", wvalues.NewMapSerializer(wvalues.String, wvalues.String,
			wvalues.WithMapLenValidator[string, string](valid),
			wvalues.WithMapKeyValidator[string, string](validStr),
			wvalues.WithMapValueValidator[string, string](validStr))},
		{"sorted", wvalues.NewSortedMapSerializer(wvalues.String, wvalues.String)},
	}
	m := map[string]string{"a": "one", "b": "two"}
	for _, tc := range maps {
		var buf bytes.Buffer
		if _, err := wire.Encode(tc.serializer, &buf, m); err != nil {
			t.Fatal(err)
		}
		if _, _, err := wire.UnmarshalBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 10)); err != nil {
			t.Fatalf("%s UnmarshalBudget: %v", tc.name, err)
		}
		if _, err := wire.SkipBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
			t.Fatalf("%s SkipBudget: %v", tc.name, err)
		}
		if _, err := wire.SkipBudget(tc.serializer, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 1)); !errors.Is(err, binco.ErrBudgetExceeded) {
			t.Fatalf("%s over budget = %v", tc.name, err)
		}
	}
	checked := wvalues.NewSliceSerializer(wvalues.String, wvalues.WithSliceElemValidator[string](validStr))
	var buf bytes.Buffer
	if _, err := wire.Encode(checked, &buf, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(checked, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(checked, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("checked slice SkipBudget: %v", err)
	}
	fixedSlice := wvalues.NewSliceSerializer(wscalar.Int32)
	var fbuf bytes.Buffer
	if _, err := wire.Encode(fixedSlice, &fbuf, []int32{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(fixedSlice, wire.NewReader(bytes.NewReader(fbuf.Bytes())), binco.NewBudget(100, 3)); err != nil {
		t.Fatalf("fixed-width slice UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(fixedSlice, wire.NewReader(bytes.NewReader(fbuf.Bytes())), binco.NewBudget(100, 3)); err != nil {
		t.Fatalf("fixed-width slice SkipBudget: %v", err)
	}
}

func TestWireBudgetCheckedBlob(t *testing.T) {
	valid := binco.ValidatorFn[int](func(int) error { return nil })
	blob := wvalues.NewByteSliceSerializer(wvalues.WithBytesLenValidator(valid))
	var buf bytes.Buffer
	if _, err := wire.Encode(blob, &buf, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob UnmarshalBudget: %v", err)
	}
	if _, err := wire.SkipBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked blob SkipBudget: %v", err)
	}
	if _, err := wire.SkipBudget(blob, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(4, 0)); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("checked blob over = %v", err)
	}
}

type zeroWireCodec struct{}

func (zeroWireCodec) Marshal(int, wire.Writer) (int, error)   { return 0, nil }
func (zeroWireCodec) Unmarshal(wire.Reader) (int, int, error) { return 0, 0, nil }
func (zeroWireCodec) Size(int) int                            { return 0 }
func (zeroWireCodec) Skip(wire.Reader) (int, error)           { return 0, nil }

type errWireCodec struct{}

func (errWireCodec) Marshal(int, wire.Writer) (int, error)   { return 0, nil }
func (errWireCodec) Unmarshal(wire.Reader) (int, int, error) { return 0, 0, errors.New("elem") }
func (errWireCodec) Size(int) int                            { return 0 }
func (errWireCodec) Skip(wire.Reader) (int, error)           { return 0, errors.New("elem") }

type negWireCodec struct{}

func (negWireCodec) Marshal(int, wire.Writer) (int, error)   { return 1, nil }
func (negWireCodec) Unmarshal(wire.Reader) (int, int, error) { return -1, 1, nil }
func (negWireCodec) Size(int) int                            { return 1 }
func (negWireCodec) Skip(wire.Reader) (int, error)           { return 1, nil }

func TestWireBudgetZeroAndErrorBranches(t *testing.T) {
	zero := wvalues.NewSliceSerializer(zeroWireCodec{})
	var buf bytes.Buffer
	if _, err := wire.Encode(zero, &buf, []int{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(zero, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero slice: %v", err)
	}
	if _, err := wire.SkipBudget(zero, wire.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(0, 3)); err != nil {
		t.Fatalf("zero slice skip: %v", err)
	}
	errList := wvalues.NewSliceSerializer(errWireCodec{})
	var ebuf bytes.Buffer
	if _, err := wire.Encode(errList, &ebuf, []int{1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(errList, wire.NewReader(bytes.NewReader(ebuf.Bytes())), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("element error not returned")
	}
	if _, err := wire.SkipBudget(errList, wire.NewReader(bytes.NewReader(ebuf.Bytes())), binco.NewBudget(0, 1)); err == nil {
		t.Fatal("skip element error not returned")
	}
	negList := wvalues.NewSliceSerializer(wvalues.String, wvalues.WithSliceLenSerializer[string](negWireCodec{}))
	if _, _, err := wire.UnmarshalBudget(negList, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative slice = %v", err)
	}
	if _, err := wire.SkipBudget(negList, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative slice skip = %v", err)
	}
	noProgress := wvalues.NewMapSerializer(zeroWireCodec{}, zeroWireCodec{})
	var mbuf bytes.Buffer
	if _, err := wire.Encode(noProgress, &mbuf, map[int]int{1: 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wire.UnmarshalBudget(noProgress, wire.NewReader(bytes.NewReader(mbuf.Bytes())), binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map: %v", err)
	}
	if _, err := wire.SkipBudget(noProgress, wire.NewReader(bytes.NewReader(mbuf.Bytes())), binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("zero map skip: %v", err)
	}
	negMap := wvalues.NewMapSerializer(wvalues.String, wvalues.String, wvalues.WithMapLenSerializer[string, string](negWireCodec{}))
	if _, _, err := wire.UnmarshalBudget(negMap, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map = %v", err)
	}
	if _, err := wire.SkipBudget(negMap, wire.NewReader(bytes.NewReader([]byte{0})), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative map skip = %v", err)
	}
}

// zeroWire encodes a value that occupies no bytes at all.
type zeroWire struct{}

func (zeroWire) Marshal(v struct{}, w wire.Writer) (n int, err error) { return 0, nil }
func (zeroWire) Unmarshal(r wire.Reader) (struct{}, int, error)       { return struct{}{}, 0, nil }
func (zeroWire) Size(v struct{}) (size int)                           { return 0 }
func (zeroWire) Skip(r wire.Reader) (n int, err error)                { return 0, nil }

// oneByteWriter accepts a single byte and then fails, which reaches the error
// return of the second write in a codec.
type oneByteWriter struct {
	buf bytes.Buffer
	err error
}

func (w *oneByteWriter) WriteByte(c byte) error {
	if w.buf.Len() >= 1 {
		return w.err
	}
	return w.buf.WriteByte(c)
}

func (w *oneByteWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > 1 {
		return 0, w.err
	}
	return w.buf.Write(p)
}

func (w *oneByteWriter) WriteString(s string) (int, error) { return w.Write([]byte(s)) }

// TestBlobDecoderErrors covers the length and body error returns of the
// wire string and byte slice codecs.
func TestBlobDecoderErrors(t *testing.T) {
	never := binco.ValidatorFn[int](func(int) error { return nil })
	checkedTextCodec := wvalues.NewStringSerializer(wvalues.WithStringLenValidator(never))
	checkedBlobCodec := wvalues.NewByteSliceSerializer(wvalues.WithBytesLenValidator(never))

	// An empty wire fails at the length.
	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"String", func() error { _, _, err := wvalues.String.Unmarshal(reader()); return err }},
		{"ByteSlice", func() error { _, _, err := wvalues.ByteSlice.Unmarshal(reader()); return err }},
		{"checked text", func() error { _, _, err := checkedTextCodec.Unmarshal(reader()); return err }},
		{"checked blob", func() error { _, _, err := checkedBlobCodec.Unmarshal(reader()); return err }},
		{"ByteSlice.Skip", func() error { _, err := wvalues.ByteSlice.Skip(reader()); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, io.EOF) {
				t.Fatalf("%s of an empty wire = %v, want io.EOF", tc.name, err)
			}
		})
	}

	// A body that never arrives is unexpected EOF.
	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"String", func() error { _, _, err := wvalues.String.Unmarshal(reader(5)); return err }},
		{"ByteSlice", func() error { _, _, err := wvalues.ByteSlice.Unmarshal(reader(5)); return err }},
		{"checked text", func() error { _, _, err := checkedTextCodec.Unmarshal(reader(5)); return err }},
		{"checked blob", func() error { _, _, err := checkedBlobCodec.Unmarshal(reader(5)); return err }},
		{"ByteSlice.Skip", func() error { _, err := wvalues.ByteSlice.Skip(reader(5)); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("%s of a truncated body = %v, want io.ErrUnexpectedEOF", tc.name, err)
			}
		})
	}

	// A signed length codec lets a negative length through to the codec.
	negativeText := wvalues.NewStringSerializer(wvalues.WithStringLenSerializer(wvarint.Int),
		wvalues.WithStringLenValidator(never))
	if _, _, err := negativeText.Unmarshal(reader(1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("text with a negative length = %v, want ErrNegativeLength", err)
	}
	negativeBlob := wvalues.NewByteSliceSerializer(wvalues.WithBytesLenSerializer(wvarint.Int),
		wvalues.WithBytesLenValidator(never))
	if _, _, err := negativeBlob.Unmarshal(reader(1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("blob with a negative length = %v, want ErrNegativeLength", err)
	}
	if _, err := negativeBlob.Skip(reader(1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("blob Skip with a negative length = %v, want ErrNegativeLength", err)
	}
}

// wireChain is a recursive type: its codec delegates the next pointer to the
// same pointer codec, so decoding recurses once per node.
type wireChain struct {
	next *wireChain
}

type wireChainCodec struct {
	ptr wire.Serializer[*wireChain]
}

func (c *wireChainCodec) Marshal(v wireChain, w wire.Writer) (n int, err error) {
	return c.ptr.Marshal(v.next, w)
}
func (c *wireChainCodec) Unmarshal(r wire.Reader) (v wireChain, n int, err error) {
	v.next, n, err = c.ptr.Unmarshal(r)
	return
}
func (c *wireChainCodec) Size(v wireChain) (size int)           { return c.ptr.Size(v.next) }
func (c *wireChainCodec) Skip(r wire.Reader) (n int, err error) { return c.ptr.Skip(r) }

// TestPointerDepthIsBoundedInEveryWireMethod checks the recursion limit in all
// four methods, and that hitting it does not poison the serializer.
func TestPointerDepthIsBoundedInEveryWireMethod(t *testing.T) {
	c := &wireChainCodec{}
	c.ptr = wvalues.NewPtrSerializer[wireChain](c)
	depth := binco.MaxPointerDepth + 2

	root := &wireChain{}
	cur := root
	for range depth - 1 {
		cur.next = &wireChain{}
		cur = cur.next
	}

	var buf bytes.Buffer
	if _, err := c.Marshal(*root, &buf); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Marshal = %v, want ErrTooDeep", err)
	}
	func() {
		defer func() {
			err, ok := recover().(error)
			if !ok || !errors.Is(err, binco.ErrTooDeep) {
				t.Fatalf("panic value %v, want ErrTooDeep", err)
			}
		}()
		c.Size(*root)
	}()
	if _, _, err := c.Unmarshal(bytes.NewReader(make([]byte, depth))); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Unmarshal = %v, want ErrTooDeep", err)
	}
	if _, err := c.Skip(bytes.NewReader(make([]byte, depth))); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Skip = %v, want ErrTooDeep", err)
	}

	// The counter is back at zero, so a shallow value still works.
	shallow := []byte{byte(binco.PointerNil)}
	if _, _, err := c.Unmarshal(bytes.NewReader(shallow)); err != nil {
		t.Fatalf("Unmarshal after ErrTooDeep = %v", err)
	}
	if _, err := c.Skip(bytes.NewReader(shallow)); err != nil {
		t.Fatalf("Skip after ErrTooDeep = %v", err)
	}
	if got := c.Size(wireChain{}); got != 1 {
		t.Fatalf("Size after ErrTooDeep = %d, want 1", got)
	}
}

// TestPointerCodecPropagatesBaseErrors checks that a failing element codec
// surfaces its own error in every method.
func TestPointerCodecPropagatesBaseErrors(t *testing.T) {
	boom := errors.New("boom")
	value := 1

	// failingCodec fails to write the pointed-to wvalues.
	marshalling := wvalues.NewPtrSerializer(failingCodec{err: boom})
	if _, err := marshalling.Marshal(&value, &bytes.Buffer{}); !errors.Is(err, boom) {
		t.Fatalf("Marshal = %v, want %v", err, boom)
	}

	// failingElemSerializer fails to read and to skip the pointed-to wvalues.
	reading := wvalues.NewPtrSerializer(failingElemSerializer{err: boom})
	if _, _, err := reading.Unmarshal(reader(byte(binco.PointerNotNil))); !errors.Is(err, boom) {
		t.Fatalf("Unmarshal = %v, want %v", err, boom)
	}
	if _, err := reading.Skip(reader(byte(binco.PointerNotNil))); !errors.Is(err, boom) {
		t.Fatalf("Skip = %v, want %v", err, boom)
	}

	// A nil pointer still needs its flag byte, which can fail.
	if _, err := reading.Marshal(nil, failingWriter{err: boom}); !errors.Is(err, boom) {
		t.Fatalf("Marshal(nil) = %v, want %v", err, boom)
	}
}

// TestSortedMapWire covers the wire sorted map in every method.
func TestSortedMapWire(t *testing.T) {
	value := map[int]string{1: "a", 2: "b"}
	sorted := wvalues.NewSortedMapSerializer(wvarint.Int, wvalues.String)

	var buf bytes.Buffer
	n, err := sorted.Marshal(value, &buf)
	if err != nil || n != buf.Len() {
		t.Fatalf("Marshal = (%d, %v), buf has %d bytes", n, err, buf.Len())
	}
	if got := sorted.Size(value); got != buf.Len() {
		t.Fatalf("Size = %d, Marshal wrote %d", got, buf.Len())
	}
	got, n, err := sorted.Unmarshal(bytes.NewReader(buf.Bytes()))
	if err != nil || n != buf.Len() || len(got) != len(value) {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if n, err := sorted.Skip(bytes.NewReader(buf.Bytes())); err != nil || n != buf.Len() {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}
}

// TestMapStopsWhenNothingIsConsumed checks the zero-progress shortcut in the map
// decoder and skipper.
func TestMapStopsWhenNothingIsConsumed(t *testing.T) {
	m := wvalues.NewMapSerializer[struct{}, struct{}](zeroWire{}, zeroWire{})
	v, n, err := m.Unmarshal(reader(3))
	if err != nil || len(v) != 1 || n != 1 {
		t.Fatalf("Unmarshal = (%v, %d, %v), want one pair", v, n, err)
	}
	if n, err := m.Skip(reader(3)); err != nil || n != 1 {
		t.Fatalf("Skip = (%d, %v), want 1", n, err)
	}

	capped := binco.Encode(bvarint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := m.Unmarshal(reader(capped...)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Unmarshal above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, err := m.Skip(reader(capped...)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Skip above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, _, err := wire.UnmarshalBudget(m, reader(capped...), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("UnmarshalBudget above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, err := wire.SkipBudget(m, reader(capped...), binco.NewBudget(0, 0)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("SkipBudget above the cap = %v, want ErrTooLargeLength", err)
	}
}

// TestMapLengthAndValueErrors checks the validating map's length handling and
// the value-skip error path.
func TestMapLengthAndValueErrors(t *testing.T) {
	never := binco.ValidatorFn[int](func(int) error { return nil })
	checked := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int,
		wvalues.WithMapLenValidator[int, int](never))
	if _, _, err := checked.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty wire = %v, want io.EOF", err)
	}

	negative := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int,
		wvalues.WithMapLenSerializer[int, int](wvarint.Int),
		wvalues.WithMapLenValidator[int, int](never))
	if _, _, err := negative.Unmarshal(reader(1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}

	// A map whose value serializer fails to skip reports the error.
	boom := errors.New("boom")
	badValue := wvalues.NewMapSerializer(wvarint.Int, failingElemSerializer{err: boom})
	if _, err := badValue.Skip(reader(1, 0, 0)); !errors.Is(err, boom) {
		t.Fatalf("Skip with a failing value = %v, want %v", err, boom)
	}
}

// TestSliceWireBranches covers the wire slice codec's fast paths and
// every error return.
func TestSliceWireBranches(t *testing.T) {
	boom := errors.New("boom")
	fixedSlice := wvalues.NewSliceSerializer(wscalar.Int32)

	var buf bytes.Buffer
	if n, err := fixedSlice.Marshal([]int32{1, 2}, &buf); err != nil || n != buf.Len() {
		t.Fatalf("fixed-width Marshal = (%d, %v)", n, err)
	}
	if got, want := fixedSlice.Size([]int32{1, 2}), buf.Len(); got != want {
		t.Fatalf("Size = %d, want %d", got, want)
	}
	if v, n, err := fixedSlice.Unmarshal(bytes.NewReader(buf.Bytes())); err != nil || len(v) != 2 || n != buf.Len() {
		t.Fatalf("fixed-width Unmarshal = (%v, %d, %v)", v, n, err)
	}
	if n, err := fixedSlice.Skip(bytes.NewReader(buf.Bytes())); err != nil || n != buf.Len() {
		t.Fatalf("fixed-width Skip = (%d, %v)", n, err)
	}

	// An empty fixed-width slice writes only its length.
	var empty bytes.Buffer
	if _, err := wvalues.MarshalSlice([]int32{}, wscalar.Int32, wvarint.PositiveInt, &empty); err != nil {
		t.Fatalf("MarshalSlice of an empty slice: %v", err)
	}
	if v, _, err := fixedSlice.Unmarshal(reader(0)); err != nil || len(v) != 0 {
		t.Fatalf("Unmarshal of an empty slice = (%v, %v)", v, err)
	}
	if n, err := fixedSlice.Skip(reader(0)); err != nil || n != 1 {
		t.Fatalf("Skip of an empty slice = (%d, %v)", n, err)
	}

	// Truncated fixed-width bodies are unexpected EOF.
	if _, _, err := fixedSlice.Unmarshal(reader(2, 1)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated Unmarshal = %v, want io.ErrUnexpectedEOF", err)
	}
	if _, err := fixedSlice.Skip(reader(2, 1)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated Skip = %v, want io.ErrUnexpectedEOF", err)
	}

	// A length that cannot be multiplied by the element width is refused. The
	// threshold is MaxInt/8, which differs per architecture.
	hugeLen := int64(1) << 61
	if strconv.IntSize == 32 {
		hugeLen = 1 << 29
	}
	huge := binco.Encode(bvarint.PositiveInt, int(hugeLen))
	if _, _, err := wvalues.NewSliceSerializer(wscalar.Int64).Unmarshal(bytes.NewReader(huge)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Unmarshal of a huge fixed-width length = %v, want ErrTooLargeLength", err)
	}
	if _, err := wvalues.NewSliceSerializer(wscalar.Int64).Skip(bytes.NewReader(huge)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Skip of a huge fixed-width length = %v, want ErrTooLargeLength", err)
	}

	// Zero-size elements fill without looping, are capped, and exercise the
	// allocation hint.
	zero := wvalues.NewSliceSerializer(zeroWire{})
	if v, _, err := zero.Unmarshal(reader(3)); err != nil || len(v) != 3 {
		t.Fatalf("zero-size Unmarshal = (%v, %v)", v, err)
	}
	if n, err := zero.Skip(reader(3)); err != nil || n != 1 {
		t.Fatalf("zero-size Skip = (%d, %v)", n, err)
	}
	capped := binco.Encode(bvarint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := zero.Unmarshal(bytes.NewReader(capped)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("zero-size Unmarshal above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, err := zero.Skip(bytes.NewReader(capped)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("zero-size Skip above the cap = %v, want ErrTooLargeLength", err)
	}
	if v, _, err := zero.Unmarshal(bytes.NewReader(binco.Encode(bvarint.PositiveInt, 1025))); err != nil || len(v) != 1025 {
		t.Fatalf("zero-size Unmarshal above the hint = (%v, %v)", len(v), err)
	}

	// A signed length codec reaches the negative-length checks.
	negative := wvalues.NewSliceSerializer(wvarint.Int, wvalues.WithSliceLenSerializer[int](wvarint.Int))
	if _, _, err := negative.Unmarshal(reader(1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}
	if _, err := negative.Skip(reader(1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Skip of a negative length = %v, want ErrNegativeLength", err)
	}
	if _, _, err := negative.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty wire = %v, want io.EOF", err)
	}
	if _, err := negative.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty wire = %v, want io.EOF", err)
	}

	// Element errors surface from Unmarshal and Skip.
	badElem := wvalues.NewSliceSerializer(failingElemSerializer{err: boom})
	if _, _, err := badElem.Unmarshal(reader(1)); !errors.Is(err, boom) {
		t.Fatalf("Unmarshal with a failing element = %v, want %v", err, boom)
	}
	if _, err := badElem.Skip(reader(1)); !errors.Is(err, boom) {
		t.Fatalf("Skip with a failing element = %v, want %v", err, boom)
	}

	// A writer that fails after the length byte reaches the fixed-width write.
	if _, err := wvalues.MarshalSlice([]int32{1}, wscalar.Int32, wvarint.PositiveInt,
		&oneByteWriter{err: boom}); !errors.Is(err, boom) {
		t.Fatalf("MarshalSlice with a failing writer = %v, want %v", err, boom)
	}
}

// TestUnmarshalValidSliceWire covers every early return of the validating
// slice decoder.
func TestUnmarshalValidSliceWire(t *testing.T) {
	boom := errors.New("boom")
	reject := binco.ValidatorFn[int](func(int) error { return binco.ErrWrongFormat })

	// A clean decode.
	v, _, err := wvalues.UnmarshalSliceValidated[int](wvarint.Int, wvarint.PositiveInt, nil, nil, reader(1, 2))
	if err != nil || len(v) != 1 || v[0] != 1 {
		t.Fatalf("valid decode = (%v, %v)", v, err)
	}
	// A fixed-width element takes the bulk path when no element validator is set.
	if v, _, err := wvalues.UnmarshalSliceValidated[int32](wscalar.Int32, wvarint.PositiveInt, nil, nil,
		bytes.NewReader([]byte{1, 4, 0, 0, 0})); err != nil || len(v) != 1 || v[0] != 4 {
		t.Fatalf("fixed-width decode = (%v, %v)", v, err)
	}
	if _, _, err := wvalues.UnmarshalSliceValidated[int](wvarint.Int, wvarint.PositiveInt, reject, nil, reader(1, 2)); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("length validator = %v, want ErrWrongFormat", err)
	}
	if _, _, err := wvalues.UnmarshalSliceValidated[int](wvarint.Int, wvarint.PositiveInt, nil, reject, reader(1, 2)); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("element validator = %v, want ErrWrongFormat", err)
	}
	if _, _, err := wvalues.UnmarshalSliceValidated[int](failingElemSerializer{err: boom}, wvarint.PositiveInt, nil, nil, reader(1)); !errors.Is(err, boom) {
		t.Fatalf("element decoder = %v, want %v", err, boom)
	}
	if _, _, err := wvalues.UnmarshalSliceValidated[int](wvarint.Int, wvarint.Int, nil, nil, reader(1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative length = %v, want ErrNegativeLength", err)
	}
	if _, _, err := wvalues.UnmarshalSliceValidated[int](wvarint.Int, wvarint.PositiveInt, nil, nil, reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("empty wire = %v, want io.EOF", err)
	}

	zeroBytes := binco.Encode(bvarint.PositiveInt, 3)
	if v, _, err := wvalues.UnmarshalSliceValidated[struct{}](zeroWire{}, wvarint.PositiveInt, nil, nil,
		bytes.NewReader(zeroBytes)); err != nil || len(v) != 3 {
		t.Fatalf("zero-size elements = (%v, %v)", v, err)
	}
	capped := binco.Encode(bvarint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := wvalues.UnmarshalSliceValidated[struct{}](zeroWire{}, wvarint.PositiveInt, nil, nil,
		bytes.NewReader(capped)); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("zero-size elements above the cap = %v, want ErrTooLargeLength", err)
	}
}

// failAfterWriter accepts limit bytes and then returns err.
type failAfterWriter struct {
	limit int
	n     int
	err   error
}

func (w *failAfterWriter) WriteByte(c byte) error {
	if w.n >= w.limit {
		return w.err
	}
	w.n++
	return nil
}

func (w *failAfterWriter) Write(p []byte) (int, error) {
	if w.n+len(p) > w.limit {
		return 0, w.err
	}
	w.n += len(p)
	return len(p), nil
}

func (w *failAfterWriter) WriteString(s string) (int, error) { return w.Write([]byte(s)) }

// failingLenWire fails to write a length.
type failingLenWire struct{ err error }

func (s failingLenWire) Marshal(v int, w wire.Writer) (n int, err error) { return 0, s.err }
func (s failingLenWire) Unmarshal(r wire.Reader) (int, int, error)       { return 0, 0, nil }
func (s failingLenWire) Size(v int) (size int)                           { return 1 }
func (s failingLenWire) Skip(r wire.Reader) (n int, err error)           { return 1, nil }

// TestSortedMapWriteErrors covers every write and encode failure of the sorted
// map encoder.
func TestSortedMapWriteErrors(t *testing.T) {
	boom := errors.New("boom")
	value := map[int]string{1: "a"}

	// A failing key codec is reported instead of writing a shifted payload.
	badKey := wvalues.NewSortedMapSerializer(failingCodec{err: boom}, wvalues.String)
	if _, err := badKey.Marshal(value, &bytes.Buffer{}); !errors.Is(err, boom) {
		t.Fatalf("failing key codec = %v, want %v", err, boom)
	}

	// A failing length codec is reported by the first write.
	badLen := wvalues.NewSortedMapSerializer(wvarint.Int, wvalues.String,
		wvalues.WithMapLenSerializer[int, string](failingLenWire{err: boom}))
	if _, err := badLen.Marshal(value, &bytes.Buffer{}); !errors.Is(err, boom) {
		t.Fatalf("failing length codec = %v, want %v", err, boom)
	}

	// The length byte is followed by the key, then the wvalues.
	sorted := wvalues.NewSortedMapSerializer(wvarint.Int, wvalues.String)
	if _, err := sorted.Marshal(value, &failAfterWriter{limit: 1, err: boom}); !errors.Is(err, boom) {
		t.Fatalf("failing key write = %v, want %v", err, boom)
	}
	if _, err := sorted.Marshal(value, &failAfterWriter{limit: 2, err: boom}); !errors.Is(err, boom) {
		t.Fatalf("failing value write = %v, want %v", err, boom)
	}
}

// TestMapSkipNegativeLength checks the skipper's negative-length rule.
func TestMapSkipNegativeLength(t *testing.T) {
	m := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int,
		wvalues.WithMapLenSerializer[int, int](wvarint.Int))
	if _, err := m.Skip(reader(1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Skip of a negative length = %v, want ErrNegativeLength", err)
	}
}

// flakyWriter fails after the given number of successful writes, which lets a
// test fail a marshal at every step of a wvalues.
type flakyWriter struct {
	left int
	err  error
}

func (w *flakyWriter) Write(p []byte) (int, error) {
	if w.left == 0 {
		return 0, w.err
	}
	w.left--
	return len(p), nil
}

func (w *flakyWriter) WriteByte(c byte) error {
	if w.left == 0 {
		return w.err
	}
	w.left--
	return nil
}

func (w *flakyWriter) WriteString(s string) (int, error) {
	if w.left == 0 {
		return 0, w.err
	}
	w.left--
	return len(s), nil
}

// countingWriter records how many writes a marshal performs.
type countingWriter struct{ writes int }

func (w *countingWriter) Write(p []byte) (int, error) { w.writes++; return len(p), nil }
func (w *countingWriter) WriteByte(c byte) error      { w.writes++; return nil }
func (w *countingWriter) WriteString(s string) (int, error) {
	w.writes++
	return len(s), nil
}

func TestWriterErrorsAtEveryStep(t *testing.T) {
	boom := errors.New("write failed")
	ptr := 7

	codecs := []struct {
		name    string
		marshal func(w wire.Writer) error
	}{
		{"bool", func(w wire.Writer) error { _, err := wvalues.Bool.Marshal(true, w); return err }},
		{"string", func(w wire.Writer) error { _, err := wvalues.String.Marshal("hello", w); return err }},
		{"string empty", func(w wire.Writer) error { _, err := wvalues.String.Marshal("", w); return err }},
		{"byte slice", func(w wire.Writer) error {
			_, err := wvalues.ByteSlice.Marshal([]byte{1, 2, 3}, w)
			return err
		}},
		{"slice", func(w wire.Writer) error {
			_, err := wvalues.NewSliceSerializer(wvarint.Int).Marshal([]int{1, 2, 3}, w)
			return err
		}},
		{"map", func(w wire.Writer) error {
			_, err := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int).Marshal(
				map[int]int{1: 2, 3: 4}, w)
			return err
		}},
		{"ptr", func(w wire.Writer) error {
			_, err := wvalues.NewPtrSerializer(wvarint.Int).Marshal(&ptr, w)
			return err
		}},
		{"valid slice", func(w wire.Writer) error {
			_, err := wvalues.NewSliceSerializer(wvarint.Int).Marshal([]int{1, 2}, w)
			return err
		}},
		{"valid map", func(w wire.Writer) error {
			_, err := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int).Marshal(
				map[int]int{1: 2}, w)
			return err
		}},
	}

	for _, tc := range codecs {
		counter := &countingWriter{}
		if err := tc.marshal(counter); err != nil {
			t.Fatalf("%v: unexpected error %v", tc.name, err)
		}
		if counter.writes == 0 {
			t.Fatalf("%v: marshal performed no writes", tc.name)
		}
		for fails := 0; fails < counter.writes; fails++ {
			w := &flakyWriter{left: fails, err: boom}
			if err := tc.marshal(w); !errors.Is(err, boom) {
				t.Fatalf("%v with %d of %d writes allowed: got %v, want %v",
					tc.name, fails, counter.writes, err, boom)
			}
		}
	}
}

func TestUnmarshalTruncatedWires(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"bool", func() error { _, _, err := wvalues.Bool.Unmarshal(reader()); return err }},
		{"string length", func() error { _, _, err := wvalues.String.Unmarshal(reader()); return err }},
		{"string data", func() error { _, _, err := wvalues.String.Unmarshal(reader(3, 'a')); return err }},
		{"byte slice length", func() error {
			_, _, err := wvalues.ByteSlice.Unmarshal(reader())
			return err
		}},
		{"byte slice data", func() error {
			_, _, err := wvalues.ByteSlice.Unmarshal(reader(3, 1))
			return err
		}},
		{"slice length", func() error {
			_, _, err := wvalues.NewSliceSerializer(wvarint.Int).Unmarshal(reader())
			return err
		}},
		{"slice elements", func() error {
			_, _, err := wvalues.NewSliceSerializer(wvarint.Int).Unmarshal(reader(2, 2))
			return err
		}},
		{"map length", func() error {
			_, _, err := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int).Unmarshal(reader())
			return err
		}},
		{"map key", func() error {
			_, _, err := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int).Unmarshal(reader(1))
			return err
		}},
		{"map value", func() error {
			_, _, err := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int).Unmarshal(reader(1, 2))
			return err
		}},
		{"ptr flag", func() error {
			_, _, err := wvalues.NewPtrSerializer(wvarint.Int).Unmarshal(reader())
			return err
		}},
		{"ptr data", func() error {
			_, _, err := wvalues.NewPtrSerializer(wvarint.Int).Unmarshal(reader(0))
			return err
		}},
		{"valid slice", func() error {
			_, _, err := wvalues.NewSliceSerializer(wvarint.Int).Unmarshal(reader(2, 2))
			return err
		}},
		{"valid map", func() error {
			_, _, err := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int).Unmarshal(reader(1, 2))
			return err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err == nil {
				t.Fatal("Unmarshal of a truncated wire returned no error")
			}
		})
	}
}

func TestSkipTruncatedWires(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"bool", func() error { _, err := wvalues.SkipBool(reader()); return err }},
		{"string length", func() error {
			_, err := wvalues.String.Skip(reader())
			return err
		}},
		{"string data", func() error {
			_, err := wvalues.String.Skip(reader(3, 'a'))
			return err
		}},
		{"byte slice data", func() error {
			_, err := wvalues.ByteSlice.Skip(reader(3, 1))
			return err
		}},
		{"slice length", func() error {
			_, err := wvalues.NewSliceSerializer(wvarint.Int).Skip(reader())
			return err
		}},
		{"slice elements", func() error {
			_, err := wvalues.NewSliceSerializer(wvarint.Int).Skip(reader(2, 2))
			return err
		}},
		{"map length", func() error {
			_, err := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int).Skip(reader())
			return err
		}},
		{"map entries", func() error {
			_, err := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int).Skip(reader(1, 2))
			return err
		}},
		{"ptr flag", func() error {
			_, err := wvalues.NewPtrSerializer(wvarint.Int).Skip(reader())
			return err
		}},
		{"ptr data", func() error {
			_, err := wvalues.NewPtrSerializer(wvarint.Int).Skip(reader(0))
			return err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err == nil {
				t.Fatal("Skip of a truncated wire returned no error")
			}
		})
	}
}

var errOverLimit = errors.New("length over limit")

func TestValidatedLengthsRejectBeforeReading(t *testing.T) {
	const limit = 8

	validator := binco.ValidatorFn[int](func(length int) error {
		if length > limit {
			return errOverLimit
		}
		return nil
	})
	lengthPrefix := func(t *testing.T, length int) []byte {
		t.Helper()
		var buf bytes.Buffer
		if _, err := wvarint.PositiveInt.Marshal(length, &buf); err != nil {
			t.Fatalf("Marshal length: %v", err)
		}
		return buf.Bytes()
	}

	t.Run("string", func(t *testing.T) {
		ser := wvalues.NewStringSerializer(
			wvalues.WithStringLenValidator(validator))
		assertRejected(t, ser, lengthPrefix(t, limit+1))
	})

	t.Run("byte slice", func(t *testing.T) {
		ser := wvalues.NewByteSliceSerializer(
			wvalues.WithBytesLenValidator(validator))
		assertRejected(t, ser, lengthPrefix(t, limit+1))
	})

	t.Run("slice", func(t *testing.T) {
		ser := wvalues.NewSliceSerializer(wvarint.Int,
			wvalues.WithSliceLenValidator[int](validator))
		assertRejected(t, ser, lengthPrefix(t, limit+1))
	})

	t.Run("map", func(t *testing.T) {
		ser := wvalues.NewMapSerializer(wvarint.Int, wvarint.Int,
			wvalues.WithMapLenValidator[int, int](validator))
		assertRejected(t, ser, lengthPrefix(t, limit+1))
	})
}

func assertRejected[T any](t *testing.T, ser wire.Serializer[T], bs []byte) {
	t.Helper()
	_, _, err := ser.Unmarshal(bytes.NewReader(bs))
	if !errors.Is(err, errOverLimit) {
		t.Fatalf("Unmarshal error = %v, want %v", err, errOverLimit)
	}
}

// failingCodec reports one byte per value and always fails to write. The sorted
// map collects entries before writing them, so it must not lose that error.
type failingCodec struct{ err error }

func (c failingCodec) Marshal(v int, w wire.Writer) (n int, err error) { return 0, c.err }
func (failingCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	return 0, 0, nil
}
func (failingCodec) Size(v int) (size int) { return 1 }
func (failingCodec) Skip(r wire.Reader) (n int, err error) {
	return 0, nil
}

// TestSortedMapPropagatesElementError covers the error the sorting buffer used
// to swallow: a failing key or value codec must fail the whole Marshal.
func TestSortedMapPropagatesElementError(t *testing.T) {
	want := errors.New("encode failed")
	sorted := wvalues.NewSortedMapSerializer(wvarint.Int, failingCodec{err: want})

	var buf bytes.Buffer
	if _, err := sorted.Marshal(map[int]int{1: 2}, wire.NewWriter(&buf)); !errors.Is(err, want) {
		t.Fatalf("Marshal returned %v, want %v", err, want)
	}
}

// shortCodec reports two bytes and writes one; the mismatch must be reported.
type shortCodec struct{}

func (shortCodec) Marshal(v int, w wire.Writer) (n int, err error) {
	if err := w.WriteByte(byte(v)); err != nil {
		return 0, err
	}
	return 1, nil
}
func (shortCodec) Unmarshal(r wire.Reader) (v int, n int, err error) {
	b, err := r.ReadByte()
	return int(b), 1, err
}
func (shortCodec) Size(v int) (size int)                 { return 2 }
func (shortCodec) Skip(r wire.Reader) (n int, err error) { return 2, nil }

func TestSortedMapRejectsInconsistentSize(t *testing.T) {
	sorted := wvalues.NewSortedMapSerializer(wvarint.Int, shortCodec{})

	var buf bytes.Buffer
	_, err := sorted.Marshal(map[int]int{1: 7}, wire.NewWriter(&buf))
	if !errors.Is(err, binco.ErrWrongSize) {
		t.Fatalf("Marshal returned %v, want ErrWrongSize", err)
	}
}
