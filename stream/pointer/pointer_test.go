package pointer_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	wpointer "github.com/malivvan/binco/stream/pointer"
	"github.com/malivvan/binco/stream/values"
	wvarint "github.com/malivvan/binco/stream/varint"
)

func encode[T any](t *testing.T, s stream.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	n, err := s.Marshal(v, stream.NewWriter(&buf))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if n != buf.Len() || n != s.Size(v) {
		t.Fatalf("Marshal reported %d bytes, wrote %d, Size returned %d", n, buf.Len(), s.Size(v))
	}
	return buf.Bytes()
}

func reader(bs ...byte) stream.Reader {
	return stream.NewReader(bytes.NewReader(bs))
}

func TestPointerMapping(t *testing.T) {
	var ptrMap = binco.NewPointerMap()

	var revPointerMap = binco.NewReversePointerMap()

	var ptrCodec = wpointer.NewPtrSerializer(ptrMap, revPointerMap, wvarint.Int)

	var listSerializer = wpointer.Wrap(ptrMap, revPointerMap, values.NewSliceSerializer(ptrCodec))

	a, b := 10, 20
	v := []*int{&a, &a, &b}

	bs := encode(t, listSerializer, v)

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

	nilBS := encode(t, listSerializer, []*int{nil})
	if !bytes.Equal(nilBS, []byte{1, byte(binco.PointerNil)}) {
		t.Fatalf("Marshal of [nil] = %v", nilBS)
	}
	got, _, err = listSerializer.Unmarshal(reader(nilBS...))
	if err != nil || got[0] != nil {
		t.Fatalf("Unmarshal of [nil] = (%v, %v)", got, err)
	}
}

type node struct {
	Value int
	Next  *node
}

type nodeSerializer struct {
	next stream.Serializer[*node]
}

func (s *nodeSerializer) Marshal(v node, w stream.Writer) (n int, err error) {
	n, err = wvarint.Int.Marshal(v.Value, w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.next.Marshal(v.Next, w)
	return n + n1, err
}

func (s *nodeSerializer) Unmarshal(r stream.Reader) (v node, n int, err error) {
	v.Value, n, err = wvarint.Int.Unmarshal(r)
	if err != nil {
		return
	}
	var n1 int
	v.Next, n1, err = s.next.Unmarshal(r)
	n += n1
	return
}

func (s *nodeSerializer) Size(v node) (size int) {
	return wvarint.Int.Size(v.Value) + s.next.Size(v.Next)
}

func (s *nodeSerializer) Skip(r stream.Reader) (n int, err error) {
	n, err = wvarint.Int.Skip(r)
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

	var ns = &nodeSerializer{}

	ns.next = wpointer.NewPtrSerializer(ptrMap, revPointerMap, ns)
	serializer := wpointer.Wrap(ptrMap, revPointerMap, ns.next)

	a := &node{Value: 1}
	b := &node{Value: 2, Next: a}
	a.Next = b

	bs := encode(t, serializer, a)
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
	serializer := wpointer.NewPtrSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), wvarint.Int)
	if _, _, err := serializer.Unmarshal(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream returned %v", err)
	}
	if _, err := serializer.Skip(reader()); !errors.Is(err, io.EOF) {
		t.Fatalf("Skip of an empty stream returned %v", err)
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

func TestWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	serializer := wpointer.Wrap(binco.NewPointerMap(), binco.NewReversePointerMap(),
		wpointer.NewPtrSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), wvarint.Int))
	v := 1
	if _, err := serializer.Marshal(&v, failingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal returned %v, want %v", err, want)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write(p []byte) (int, error)       { return 0, w.err }
func (w failingWriter) WriteByte(c byte) error            { return w.err }
func (w failingWriter) WriteString(s string) (int, error) { return 0, w.err }
