package codec_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
)

func TestPointerMapping(t *testing.T) {
	var ptrMap = binco.NewPointerMap()

	var revPointerMap = binco.NewReversePointerMap()

	var ptrCodec = wpkgcodec.NewPointerSerializer(ptrMap, revPointerMap, wpkgcodec.Varint.Int)

	var listSerializer = wpkgcodec.WrapPointer(ptrMap, revPointerMap, wpkgcodec.NewSliceSerializer(ptrCodec, nil))

	a, b := 10, 20
	v := []*int{&a, &a, &b}

	bs := encodeValues(t, listSerializer, v)

	want := []byte{3, byte(binco.PointerMapping), 0, 20, byte(binco.PointerMapping), 0,
		byte(binco.PointerMapping), 1, 40}
	if !bytes.Equal(bs, want) {
		t.Fatalf("Marshal = %v, want %v", bs, want)
	}
	got, n, err := listSerializer.Unmarshal(reader(bs...))
	if err != nil || n != len(bs) {
		t.Fatalf("Unmarshal = (_, %d, %v)", n, err)
	}
	if len(got) != 3 || *got[0] != 10 || *got[2] != 20 {
		t.Fatalf("unexpected values %v", got)
	}
	if got[0] != got[1] {
		t.Fatal("pointer identity was not preserved")
	}
	if got[0] == got[2] {
		t.Fatal("distinct pointers were merged")
	}

	if ptrMap.Len() != 0 || revPointerMap.Len() != 0 {
		t.Fatalf("maps were not reset: %d, %d", ptrMap.Len(), revPointerMap.Len())
	}

	nilBS := encodeValues(t, listSerializer, []*int{nil})
	if !bytes.Equal(nilBS, []byte{1, byte(binco.PointerNil)}) {
		t.Fatalf("Marshal of [nil] = %v", nilBS)
	}
	got, _, err = listSerializer.Unmarshal(reader(nilBS...))
	if err != nil || got[0] != nil {
		t.Fatalf("Unmarshal of [nil] = (%v, %v)", got, err)
	}
}

type pointerNode struct {
	Value int
	Next  *pointerNode
}

type pointerNodeSerializer struct {
	next wire.Serializer[*pointerNode]
}

func (s *pointerNodeSerializer) Marshal(v pointerNode, w wire.Writer) (n int, err error) {
	n, err = wpkgcodec.Varint.Int.Marshal(v.Value, w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.next.Marshal(v.Next, w)
	return n + n1, err
}

func (s *pointerNodeSerializer) Unmarshal(r wire.Reader) (v pointerNode, n int, err error) {
	v.Value, n, err = wpkgcodec.Varint.Int.Unmarshal(r)
	if err != nil {
		return
	}
	var n1 int
	v.Next, n1, err = s.next.Unmarshal(r)
	n += n1
	return
}

func (s *pointerNodeSerializer) Size(v pointerNode) (size int) {
	return wpkgcodec.Varint.Int.Size(v.Value) + s.next.Size(v.Next)
}

func (s *pointerNodeSerializer) Skip(r wire.Reader) (n int, err error) {
	n, err = wpkgcodec.Varint.Int.Skip(r)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.next.Skip(r)
	return n + n1, err
}

func TestCyclicGraph(t *testing.T) {
	var ptrMap = binco.NewPointerMap()

	var revPointerMap = binco.NewReversePointerMap()

	var ns = &pointerNodeSerializer{}

	ns.next = wpkgcodec.NewPointerSerializer(ptrMap, revPointerMap, ns)
	serializer := wpkgcodec.WrapPointer(ptrMap, revPointerMap, ns.next)

	a := &pointerNode{Value: 1}
	b := &pointerNode{Value: 2, Next: a}
	a.Next = b

	bs := encodeValues(t, serializer, a)
	got, n, err := serializer.Unmarshal(reader(bs...))
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if n != len(bs) {
		t.Fatalf("Unmarshal read %d bytes, want %d", n, len(bs))
	}
	if got == nil || got.Value != 1 || got.Next == nil || got.Next.Value != 2 {
		t.Fatalf("unexpected graph %+v", got)
	}
	if got.Next.Next != got {
		t.Fatal("the cycle was not restored")
	}
	if _, err = serializer.Skip(reader(bs...)); err != nil {
		t.Fatalf("Skip: %v", err)
	}
}

func TestPtrErrors(t *testing.T) {
	serializer := wpkgcodec.NewPointerSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), wpkgcodec.Varint.Int)
	if _, _, err := serializer.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty wire returned %v", err)
	}
	if _, err := serializer.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty wire returned %v", err)
	}
	for _, bs := range [][]byte{{byte(binco.PointerNotNil), 0}, {3, 0}} {
		if _, _, err := serializer.Unmarshal(reader(bs...)); err != binco.ErrWrongFormat {
			t.Fatalf("Unmarshal(%v) returned %v, want ErrWrongFormat", bs, err)
		}
		if _, err := serializer.Skip(reader(bs...)); err != binco.ErrWrongFormat {
			t.Fatalf("Skip(%v) returned %v, want ErrWrongFormat", bs, err)
		}
	}

	if _, _, err := serializer.Unmarshal(reader(byte(binco.PointerMapping), 0x80)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unmarshal of a truncated id returned %v", err)
	}
}

func TestPointerWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	ptrMap, revPointerMap := binco.NewPointerMap(), binco.NewReversePointerMap()
	serializer := wpkgcodec.WrapPointer(ptrMap, revPointerMap,
		wpkgcodec.NewPointerSerializer(ptrMap, revPointerMap, wpkgcodec.Varint.Int))
	v := 1
	if _, err := serializer.Marshal(&v, valuesFailingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal returned %v, want %v", err, want)
	}
}

// TestSkipNilAndWriteErrors checks the nil skip and an identifier write that the
// writer refuses.
func TestSkipNilAndWriteErrors(t *testing.T) {
	pm, revPointerMap := binco.NewPointerMap(), binco.NewReversePointerMap()
	ints := wpkgcodec.NewPointerSerializer(pm, revPointerMap, wpkgcodec.Varint.Int)
	boom := errors.New("boom")

	// Skipping a nil pointer consumes just the flag byte.
	if n, err := ints.Skip(bytes.NewReader([]byte{byte(binco.PointerNil)})); err != nil || n != 1 {
		t.Fatalf("Skip(nil) = (%d, %v), want (1, nil)", n, err)
	}

	// The flag byte is written first, then the identifier.
	value := 1
	if _, err := ints.Marshal(&value, &failAfterWriter{limit: 1, err: boom}); !errors.Is(err, boom) {
		t.Fatalf("Marshal with a failing writer = %v, want %v", err, boom)
	}
}

// TestTypeConfusionOnTheWire checks that a reference is only resolved with the
// type it was defined with.
func TestTypeConfusionOnTheWire(t *testing.T) {
	pm, revPointerMap := binco.NewPointerMap(), binco.NewReversePointerMap()
	ints := wpkgcodec.NewPointerSerializer(pm, revPointerMap, wpkgcodec.Varint.Int)
	strs := wpkgcodec.NewPointerSerializer(pm, revPointerMap, wpkgcodec.Values.String)

	value := 1
	var buf bytes.Buffer
	if _, err := ints.Marshal(&value, &buf); err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if _, _, err := ints.Unmarshal(bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	// Identifier 0 was defined as *int; reading it as *string is a mismatch.
	if _, _, err := strs.Unmarshal(bytes.NewReader([]byte{byte(binco.PointerMapping), 0})); !errors.Is(err, binco.ErrPointerTypeMismatch) {
		t.Fatalf("type confusion = %v, want ErrPointerTypeMismatch", err)
	}
}

// pointerDeepLink is a recursive type: its codec delegates the next pointer to
// the same pointer codec, so decoding recurses once per node.
type pointerDeepLink struct {
	next *pointerDeepLink
}

type pointerDeepLinkCodec struct {
	ptr wire.Serializer[*pointerDeepLink]
}

func (c *pointerDeepLinkCodec) Marshal(v pointerDeepLink, w wire.Writer) (n int, err error) {
	return c.ptr.Marshal(v.next, w)
}

func (c *pointerDeepLinkCodec) Unmarshal(r wire.Reader) (v pointerDeepLink, n int, err error) {
	v.next, n, err = c.ptr.Unmarshal(r)
	return
}

func (c *pointerDeepLinkCodec) Size(v pointerDeepLink) (size int)     { return c.ptr.Size(v.next) }
func (c *pointerDeepLinkCodec) Skip(r wire.Reader) (n int, err error) { return c.ptr.Skip(r) }

// TestReferenceDepthIsBounded checks the shared depth counter on the read and
// skip paths.
func TestReferenceDepthIsBounded(t *testing.T) {
	pm, revPointerMap := binco.NewPointerMap(), binco.NewReversePointerMap()
	c := &pointerDeepLinkCodec{}
	c.ptr = wpkgcodec.NewPointerSerializer(pm, revPointerMap, c)

	// Each level is a mapping reference with a fresh identifier, so the base
	// serializer decodes (and recurses) at every level.
	var payload []byte
	for id := range binco.MaxDepth + 2 {
		payload = append(payload, byte(binco.PointerMapping))
		var idBytes bytes.Buffer
		if _, err := wpkgcodec.Varint.PositiveInt.Marshal(id, &idBytes); err != nil {
			t.Fatalf("Marshal id %d: %v", id, err)
		}
		payload = append(payload, idBytes.Bytes()...)
	}

	if _, _, err := c.Unmarshal(bytes.NewReader(payload)); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Unmarshal = %v, want ErrTooDeep", err)
	}
	revPointerMap.Clear()
	if _, err := c.Skip(bytes.NewReader(payload)); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Skip = %v, want ErrTooDeep", err)
	}

	// The counter is not left behind: a shallow value still skips.
	revPointerMap.Clear()
	if _, err := c.Skip(bytes.NewReader([]byte{byte(binco.PointerNil)})); err != nil {
		t.Fatalf("Skip after ErrTooDeep = %v", err)
	}
}

func TestPointerCodecWireErrors(t *testing.T) {
	newSerializer := func() wire.Serializer[*int] {
		return wpkgcodec.NewPointerSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), wpkgcodec.Varint.Int)
	}

	tests := []struct {
		name string
		fn   func() error
		want error
	}{
		{"unmarshal empty", func() error {
			_, _, err := newSerializer().Unmarshal(reader())
			return err
		}, io.EOF},
		{"unmarshal unknown flag", func() error {
			_, _, err := newSerializer().Unmarshal(reader(0xFF))
			return err
		}, binco.ErrWrongFormat},
		{"unmarshal truncated id", func() error {
			_, _, err := newSerializer().Unmarshal(reader(byte(binco.PointerMapping)))
			return err
		}, io.EOF},
		{"unmarshal truncated data", func() error {
			_, _, err := newSerializer().Unmarshal(reader(byte(binco.PointerMapping), 0))
			return err
		}, io.EOF},
		{"skip empty", func() error {
			_, err := newSerializer().Skip(reader())
			return err
		}, io.EOF},
		{"skip unknown flag", func() error {
			_, err := newSerializer().Skip(reader(0xFF))
			return err
		}, binco.ErrWrongFormat},
		{"skip truncated id", func() error {
			_, err := newSerializer().Skip(reader(byte(binco.PointerMapping)))
			return err
		}, io.EOF},
		{"skip truncated data", func() error {
			_, err := newSerializer().Skip(reader(byte(binco.PointerMapping), 0))
			return err
		}, io.EOF},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPointerCodecWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	serializer := wpkgcodec.NewPointerSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), wpkgcodec.Varint.Int)
	v := 5

	if _, err := serializer.Marshal(nil, valuesFailingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal(nil) returned %v, want %v", err, want)
	}
	if _, err := serializer.Marshal(&v, valuesFailingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal(&v) returned %v, want %v", err, want)
	}
}
