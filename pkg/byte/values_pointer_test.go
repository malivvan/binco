package byte_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
)

func TestPointerMapping(t *testing.T) {
	var ptrMap = binco.NewPointerMap()

	var revPointerMap = binco.NewReversePointerMap()

	var ptrCodec = pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, pkgbyte.Varint.Int)

	var listSerializer = pkgbyte.WrapPointer(ptrMap, revPointerMap, pkgbyte.NewSliceSerializer(ptrCodec, nil))

	a, b := 10, 20
	v := []*int{&a, &a, &b}

	bs := binco.Encode(listSerializer, v)

	want := []byte{3, byte(binco.PointerMapping), 0, 20, byte(binco.PointerMapping), 0,
		byte(binco.PointerMapping), 1, 40}
	if !reflect.DeepEqual(bs, want) {
		t.Fatalf("Marshal = %v, want %v", bs, want)
	}

	got, n, err := listSerializer.Unmarshal(bs)
	if err != nil || n != len(bs) {
		t.Fatalf("Unmarshal = (_, %d, %v)", n, err)
	}
	if len(got) != 3 {
		t.Fatalf("Unmarshal returned %d elements", len(got))
	}
	if *got[0] != 10 || *got[2] != 20 {
		t.Fatalf("unexpected values %d, %d", *got[0], *got[2])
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

	nilBS := binco.Encode(listSerializer, []*int{nil})
	if !reflect.DeepEqual(nilBS, []byte{1, byte(binco.PointerNil)}) {
		t.Fatalf("Marshal of [nil] = %v", nilBS)
	}
	got, _, err = listSerializer.Unmarshal(nilBS)
	if err != nil || got[0] != nil {
		t.Fatalf("Unmarshal of [nil] = (%v, %v)", got, err)
	}
}

type pointerNode struct {
	Value int
	Next  *pointerNode
}

type pointerNodeSerializer struct {
	next binco.Serializer[*pointerNode]
}

func (s *pointerNodeSerializer) Marshal(v pointerNode, bs []byte) (n int) {
	n = pkgbyte.Varint.Int.Marshal(v.Value, bs)
	return n + s.next.Marshal(v.Next, bs[n:])
}

func (s *pointerNodeSerializer) Unmarshal(bs []byte) (v pointerNode, n int, err error) {
	v.Value, n, err = pkgbyte.Varint.Int.Unmarshal(bs)
	if err != nil {
		return
	}
	var n1 int
	v.Next, n1, err = s.next.Unmarshal(bs[n:])
	n += n1
	return
}

func (s *pointerNodeSerializer) Size(v pointerNode) (size int) {
	return pkgbyte.Varint.Int.Size(v.Value) + s.next.Size(v.Next)
}

func (s *pointerNodeSerializer) Skip(bs []byte) (n int, err error) {
	n, err = pkgbyte.Varint.Int.Skip(bs)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.next.Skip(bs[n:])
	return n + n1, err
}

func TestCyclicGraph(t *testing.T) {
	var ptrMap = binco.NewPointerMap()

	var revPointerMap = binco.NewReversePointerMap()

	var ns = &pointerNodeSerializer{}

	ns.next = pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, ns)
	serializer := pkgbyte.WrapPointer(ptrMap, revPointerMap, ns.next)

	a := &pointerNode{Value: 1}
	b := &pointerNode{Value: 2, Next: a}
	a.Next = b

	bs := binco.Encode(serializer, a)
	got, n, err := serializer.Unmarshal(bs)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if n != serializer.Size(a) {
		t.Fatalf("Unmarshal read %d bytes, Size returned %d", n, serializer.Size(a))
	}
	if got == nil || got.Value != 1 || got.Next == nil || got.Next.Value != 2 {
		t.Fatalf("unexpected graph %+v", got)
	}
	if got.Next.Next != got {
		t.Fatal("the cycle was not restored: Next.Next is not the root node")
	}
	if _, err = serializer.Skip(bs); err != nil {
		t.Fatalf("Skip: %v", err)
	}
}

func TestPtrErrors(t *testing.T) {
	serializer := pkgbyte.NewPointerSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), pkgbyte.Varint.Int)
	if _, _, err := serializer.Unmarshal(nil); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal(nil) returned %v", err)
	}
	if _, err := serializer.Skip(nil); err != binco.ErrTruncated {
		t.Fatalf("Skip(nil) returned %v", err)
	}
	for _, bs := range [][]byte{{byte(binco.PointerNotNil), 0}, {3, 0}} {
		if _, _, err := serializer.Unmarshal(bs); err != binco.ErrWrongFormat {
			t.Fatalf("Unmarshal(%v) returned %v, want ErrWrongFormat", bs, err)
		}
		if _, err := serializer.Skip(bs); err != binco.ErrWrongFormat {
			t.Fatalf("Skip(%v) returned %v, want ErrWrongFormat", bs, err)
		}
	}

	if _, _, err := serializer.Unmarshal([]byte{byte(binco.PointerMapping), 0x80}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated id returned %v", err)
	}
}

// pointerChain is a recursive type: its codec delegates the next pointer to the
// same pointer codec, so skipping one value recurses once per node.
type pointerChain struct {
	next *pointerChain
}

type pointerChainCodec struct {
	ptr binco.Serializer[*pointerChain]
}

func (c *pointerChainCodec) Marshal(v pointerChain, bs []byte) (n int) {
	return c.ptr.Marshal(v.next, bs)
}

func (c *pointerChainCodec) Unmarshal(bs []byte) (v pointerChain, n int, err error) {
	v.next, n, err = c.ptr.Unmarshal(bs)
	return
}

func (c *pointerChainCodec) Size(v pointerChain) (size int)    { return c.ptr.Size(v.next) }
func (c *pointerChainCodec) Skip(bs []byte) (n int, err error) { return c.ptr.Skip(bs) }

// TestSkipBoundsTheReferenceDepth checks the nesting limit on the skip path:
// Skip enters the shared depth counter just like Unmarshal, so hostile input
// cannot recurse without bound.
func TestSkipBoundsTheReferenceDepth(t *testing.T) {
	ptrMap, revPointerMap := binco.NewPointerMap(), binco.NewReversePointerMap()
	c := &pointerChainCodec{}
	c.ptr = pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, c)

	// Each level is a mapping reference with a fresh identifier, which makes the
	// base serializer decode (and therefore recurse) at every level.
	var payload []byte
	for id := range binco.MaxDepth + 2 {
		payload = append(payload, byte(binco.PointerMapping))
		payload = append(payload, binco.Encode(pkgbyte.Varint.PositiveInt, id)...)
	}
	if _, err := c.Skip(payload); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Skip returned %v, want ErrTooDeep", err)
	}

	// The counter is not left behind: a shallow value still skips.
	revPointerMap.Clear()
	if _, err := c.Skip([]byte{byte(binco.PointerNil)}); err != nil {
		t.Fatalf("Skip after ErrTooDeep = %v", err)
	}
}

func TestPointerSerializerErrors(t *testing.T) {
	newSerializer := func() binco.Serializer[*int] {
		return pkgbyte.NewPointerSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), pkgbyte.Varint.Int)
	}

	tests := []struct {
		name string
		fn   func() error
		want error
	}{
		{"unmarshal empty", func() error {
			_, _, err := newSerializer().Unmarshal(nil)
			return err
		}, binco.ErrTruncated},
		{"unmarshal unknown flag", func() error {
			_, _, err := newSerializer().Unmarshal([]byte{0xFF})
			return err
		}, binco.ErrWrongFormat},
		{"unmarshal truncated id", func() error {
			_, _, err := newSerializer().Unmarshal([]byte{byte(binco.PointerMapping)})
			return err
		}, binco.ErrTruncated},
		{"unmarshal truncated data", func() error {
			_, _, err := newSerializer().Unmarshal([]byte{byte(binco.PointerMapping), 0})
			return err
		}, binco.ErrTruncated},
		{"skip empty", func() error {
			_, err := newSerializer().Skip(nil)
			return err
		}, binco.ErrTruncated},
		{"skip unknown flag", func() error {
			_, err := newSerializer().Skip([]byte{0xFF})
			return err
		}, binco.ErrWrongFormat},
		{"skip truncated id", func() error {
			_, err := newSerializer().Skip([]byte{byte(binco.PointerMapping)})
			return err
		}, binco.ErrTruncated},
		{"skip truncated data", func() error {
			_, err := newSerializer().Skip([]byte{byte(binco.PointerMapping), 0})
			return err
		}, binco.ErrTruncated},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPointerSerializerNil(t *testing.T) {
	serializer := pkgbyte.NewPointerSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), pkgbyte.Varint.Int)

	bs := binco.Encode(serializer, (*int)(nil))
	if len(bs) != 1 || bs[0] != byte(binco.PointerNil) {
		t.Fatalf("Marshal(nil) = %v", bs)
	}
	got, n, err := serializer.Unmarshal(bs)
	if err != nil || got != nil || n != 1 {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if size := serializer.Size(nil); size != 1 {
		t.Fatalf("Size(nil) = %d, want 1", size)
	}
	if n, err := serializer.Skip(bs); err != nil || n != 1 {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}
}

// TestTypeConfusionIsRejected covers S3: an identifier defined by one type used
// to be handed to a codec of another type and cast with unsafe.Pointer.
func TestTypeConfusionIsRejected(t *testing.T) {
	ptrMap := binco.NewPointerMap()
	revPointerMap := binco.NewReversePointerMap()

	intSerializer := pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, pkgbyte.Varint.Int)
	stringSerializer := pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, pkgbyte.Values.String)

	// Define identifier 0 as an *int.
	v, _, err := intSerializer.Unmarshal([]byte{byte(binco.PointerMapping), 0, 10})
	if err != nil {
		t.Fatalf("Unmarshal of the definition returned %v", err)
	}
	if *v != 5 {
		t.Fatalf("Unmarshal returned %d, want 5", *v)
	}

	// Read the same identifier back as a *string.
	if _, _, err = stringSerializer.Unmarshal([]byte{byte(binco.PointerMapping), 0}); !errors.Is(err, binco.ErrPointerTypeMismatch) {
		t.Fatalf("Unmarshal of a cross-typed reference returned %v, want ErrPointerTypeMismatch", err)
	}
}

// pointerInner is a struct whose first field shares the struct's address.
type pointerInner struct{ Value int64 }

type pointerInnerValueSer struct{}

func (pointerInnerValueSer) Marshal(v pointerInner, bs []byte) (n int) {
	return pkgbyte.Varint.Int64.Marshal(v.Value, bs)
}

func (pointerInnerValueSer) Unmarshal(bs []byte) (v pointerInner, n int, err error) {
	v.Value, n, err = pkgbyte.Varint.Int64.Unmarshal(bs)
	return
}

func (pointerInnerValueSer) Size(v pointerInner) (size int) {
	return pkgbyte.Varint.Int64.Size(v.Value)
}

func (pointerInnerValueSer) Skip(bs []byte) (n int, err error) {
	return pkgbyte.Varint.Int64.Skip(bs)
}

// TestSameAddressDifferentTypes covers the encode side of S3: a struct and its
// first field share an address and used to receive the same identifier, so the
// second value was written as a reference to the wrong type.
func TestSameAddressDifferentTypes(t *testing.T) {
	ptrMap := binco.NewPointerMap()
	revPointerMap := binco.NewReversePointerMap()

	innerSerializer := pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, pointerInnerValueSer{})
	intSerializer := pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, pkgbyte.Varint.Int64)

	o := &pointerInner{Value: 7}
	bs := make([]byte, innerSerializer.Size(o))
	innerSerializer.Marshal(o, bs)
	bs = make([]byte, intSerializer.Size(&o.Value))
	intSerializer.Marshal(&o.Value, bs)

	if ptrMap.Len() != 2 {
		t.Fatalf("the pointer map holds %d entries, want 2 (address and type are both part of the key)",
			ptrMap.Len())
	}
}

// TestPlainPointerDepthIsBounded covers S4 for the plain pointer codec: a
// payload of nested PointerNotNil values used to recurse until the goroutine stack
// died.
func TestPlainPointerDepthIsBounded(t *testing.T) {
	ns := &pointerNodeSerializer{}
	ns.next = pkgbyte.NewPtrSerializer[pointerNode](ns)

	// Each node costs one PointerNotNil byte and one value byte.
	deep := make([]byte, 2*(binco.MaxPointerDepth+2))
	if _, _, err := ns.next.Unmarshal(deep); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Unmarshal of a deeply nested value returned %v, want ErrTooDeep", err)
	}
	if _, err := ns.next.Skip(deep); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Skip of a deeply nested value returned %v, want ErrTooDeep", err)
	}
}

// TestReferenceDepthIsBounded covers S4 for the shared-pointer codec, whose
// depth is counted per decoded value on the reverse map.
func TestReferenceDepthIsBounded(t *testing.T) {
	ptrMap := binco.NewPointerMap()
	revPointerMap := binco.NewReversePointerMap()

	ns := &pointerNodeSerializer{}
	ns.next = pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, ns)

	// Each level is a PointerMapping flag, a fresh identifier and a value byte.
	depth := binco.MaxDepth + 2
	bs := make([]byte, 0, depth*4)
	for i := range depth {
		bs = append(bs, byte(binco.PointerMapping))
		bs = append(bs, binco.Encode(pkgbyte.Varint.PositiveInt, i)...)
		bs = append(bs, 0)
	}
	if _, _, err := ns.next.Unmarshal(bs); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Unmarshal of %d nested references returned %v, want ErrTooDeep", depth, err)
	}
}
