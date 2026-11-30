package byte_test

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func BenchmarkSliceMarshalFixedWidth(b *testing.B) {
	serializer := pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, nil)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if n := serializer.Marshal(v, bs); n != len(bs) {
			b.Fatalf("wrote %d of %d", n, len(bs))
		}
	}
}

func BenchmarkSliceSkipFixedWidth(b *testing.B) {
	serializer := pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, nil)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	serializer.Marshal(v, bs)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := serializer.Skip(bs); err != nil {
			b.Fatal(err)
		}
	}
}

func TestFixedWidthSliceSkipAllocations(t *testing.T) {
	serializer := pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, nil)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	serializer.Marshal(v, bs)
	allocs := testing.AllocsPerRun(1000, func() {
		if _, err := serializer.Skip(bs); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("fixed-width Skip allocated %v times per run", allocs)
	}
}

func BenchmarkStringViewUnmarshal(b *testing.B) {
	bs := binco.Encode(pkgbyte.Values.StringView, "hello world")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, _, err := pkgbyte.Values.StringView.Unmarshal(bs); err != nil {
			b.Fatal(err)
		}
	}
}

// TestStringViewUnmarshalAllocations pins the point of the view codecs: decoding
// a string that aliases the buffer allocates nothing.
func TestStringViewUnmarshalAllocations(t *testing.T) {
	bs := binco.Encode(pkgbyte.Values.StringView, "hello world")
	allocs := testing.AllocsPerRun(1000, func() {
		if _, _, err := pkgbyte.Values.StringView.Unmarshal(bs); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("string view Unmarshal allocated %v times per run", allocs)
	}
}

// TestBlobDecodersReportATruncatedLength checks the error return every
// length-prefixed decoder has for input that ends before its length.
func TestBlobDecodersReportATruncatedLength(t *testing.T) {
	never := binco.ValidatorFn[int](func(int) error { return nil })
	checkedBlobCodec := pkgbyte.NewByteSliceSerializer(&pkgbyte.BytesConfig{LenValidator: never})
	checkedTextCodec := pkgbyte.NewStringSerializer(&pkgbyte.StringConfig{LenValidator: never})
	tests := []struct {
		name string
		call func() error
	}{
		{"String.Unmarshal", func() error { _, _, err := pkgbyte.Values.String.Unmarshal(nil); return err }},
		{"String.Unmarshal long", func() error { _, _, err := pkgbyte.Values.String.Unmarshal([]byte{5, 'a'}); return err }},
		{"ByteSlice.Unmarshal long", func() error { _, _, err := pkgbyte.Values.ByteSlice.Unmarshal([]byte{5, 1}); return err }},
		{"SkipString", func() error { _, err := pkgbyte.SkipString(pkgbyte.Varint.PositiveInt, nil); return err }},
		{"ByteSlice.Unmarshal", func() error { _, _, err := pkgbyte.Values.ByteSlice.Unmarshal(nil); return err }},
		{"checkedTextCodec.Unmarshal", func() error { _, _, err := checkedTextCodec.Unmarshal(nil); return err }},
		{"checkedBlobCodec.Unmarshal", func() error { _, _, err := checkedBlobCodec.Unmarshal(nil); return err }},
		{"SkipByteSlice", func() error { _, err := pkgbyte.SkipByteSlice(pkgbyte.Varint.PositiveInt, nil); return err }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, binco.ErrTruncated) {
				t.Fatalf("%s of an empty input = %v, want ErrTruncated", tc.name, err)
			}
		})
	}
}

// TestSortedMapUnmarshalAndSkip checks that the sorted codec decodes and skips
// through the ordinary map codec, so its payloads are symmetric.
func TestSortedMapUnmarshalAndSkip(t *testing.T) {
	m := map[int]string{1: "a", 2: "b"}
	sorted := pkgbyte.NewSortedMapSerializer(pkgbyte.Varint.Int, pkgbyte.Values.String, nil)
	bs := binco.Encode(sorted, m)

	got, n, err := sorted.Unmarshal(bs)
	if err != nil || n != len(bs) || len(got) != len(m) {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if n, err := sorted.Skip(bs); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}
}

// errorSerializer fails to decode, for the element-error path.
type errorSerializer struct{}

func (errorSerializer) Marshal(v int, bs []byte) (n int) { return 0 }
func (errorSerializer) Unmarshal(bs []byte) (v int, n int, err error) {
	return 0, 0, binco.ErrWrongFormat
}
func (errorSerializer) Size(v int) (size int)             { return 0 }
func (errorSerializer) Skip(bs []byte) (n int, err error) { return 0, binco.ErrWrongFormat }

// TestZeroSizeElementsFillInsteadOfLooping checks the shortcut for elements that
// consume nothing, and the cap that keeps a huge length from spinning.
func TestZeroSizeElementsFillInsteadOfLooping(t *testing.T) {
	slice := pkgbyte.NewSliceSerializer[struct{}](zeroSerializer{}, nil)
	payload := binco.Encode(pkgbyte.Varint.PositiveInt, 3)

	v, n, err := slice.Unmarshal(payload)
	if err != nil || len(v) != 3 || n != len(payload) {
		t.Fatalf("Unmarshal = (%v, %d, %v)", v, n, err)
	}
	if n, err := slice.Skip(payload); err != nil || n != len(payload) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	tooMany := binco.Encode(pkgbyte.Varint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := slice.Unmarshal(tooMany); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Unmarshal above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, err := slice.Skip(tooMany); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Skip above the cap = %v, want ErrTooLargeLength", err)
	}
}

// TestMapStopsWhenNothingIsConsumed checks that a map with zero-size keys and
// values stops after the first pair instead of spinning on the declared length.
func TestMapStopsWhenNothingIsConsumed(t *testing.T) {
	m := pkgbyte.NewMapSerializer[struct{}, struct{}](zeroSerializer{}, zeroSerializer{}, nil)
	payload := binco.Encode(pkgbyte.Varint.PositiveInt, 3)

	v, n, err := m.Unmarshal(payload)
	if err != nil || len(v) != 1 || n != len(payload) {
		t.Fatalf("Unmarshal = (%v, %d, %v), want one pair", v, n, err)
	}
	if n, err := m.Skip(payload); err != nil || n != len(payload) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	tooMany := binco.Encode(pkgbyte.Varint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := m.Unmarshal(tooMany); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Unmarshal above the cap = %v, want ErrTooLargeLength", err)
	}
	if _, err := m.Skip(tooMany); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Skip above the cap = %v, want ErrTooLargeLength", err)
	}
}

// TestCheckedMapLengthErrors checks the validating map codec's own length
// handling: a failed length read and a negative length.
func TestCheckedMapLengthErrors(t *testing.T) {
	never := binco.ValidatorFn[int](func(int) error { return nil })
	checked := pkgbyte.NewMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, &pkgbyte.MapConfig[int, int]{LenValidator: never})
	if _, _, err := checked.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal of an empty input = %v, want ErrTruncated", err)
	}

	negative := pkgbyte.NewMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, &pkgbyte.MapConfig[int, int]{LenSerializer: pkgbyte.Varint.Int, LenValidator: never})
	if _, _, err := negative.Unmarshal(binco.Encode(pkgbyte.Varint.Int, -1)); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}
}

// TestSliceLengthErrors checks the slice codec's negative and missing lengths,
// and the fixed-width fast path for an empty slice.
func TestSliceLengthErrors(t *testing.T) {
	if bs := binco.Encode(pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, nil), []int32{}); len(bs) != 1 {
		t.Fatalf("empty fixed-width slice = %v, want just the length", bs)
	}

	negative := pkgbyte.NewSliceSerializer(pkgbyte.Varint.Int, &pkgbyte.SliceConfig[int]{LenSerializer: pkgbyte.Varint.Int})
	if _, _, err := negative.Unmarshal([]byte{0x01}); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}
	if _, err := negative.Skip([]byte{0x01}); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Skip of a negative length = %v, want ErrNegativeLength", err)
	}
	if _, _, err := negative.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Unmarshal of an empty input = %v, want ErrTruncated", err)
	}
	if _, err := negative.Skip(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Skip of an empty input = %v, want ErrTruncated", err)
	}

	// A fixed-width skip checks the element count before advancing.
	if _, err := pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, nil).Skip([]byte{0x02}); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Skip of a short fixed-width slice = %v, want ErrTruncated", err)
	}

	// An empty fixed-width slice decodes without reading anything.
	empty, n, err := pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, nil).Unmarshal([]byte{0x00})
	if err != nil || len(empty) != 0 || n != 1 {
		t.Fatalf("Unmarshal of an empty slice = (%v, %d, %v)", empty, n, err)
	}
}

// TestUnmarshalValidSliceErrorPaths covers every early return of the validating
// slice decoder.
func TestUnmarshalValidSliceErrorPaths(t *testing.T) {
	payload := binco.Encode(pkgbyte.Varint.PositiveInt, 1)
	// One element needs one byte after the length.
	withElement := append(binco.Encode(pkgbyte.Varint.PositiveInt, 1), 0x02)
	reject := binco.ValidatorFn[int](func(int) error { return binco.ErrWrongFormat })

	if _, _, err := pkgbyte.UnmarshalSliceValidated[int](nil, pkgbyte.Varint.Int, pkgbyte.Varint.PositiveInt, nil, nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("truncated length = %v, want ErrTruncated", err)
	}
	if _, _, err := pkgbyte.UnmarshalSliceValidated[int](binco.Encode(pkgbyte.Varint.Int, -1), pkgbyte.Varint.Int, pkgbyte.Varint.Int, nil, nil); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative length = %v, want ErrNegativeLength", err)
	}
	if _, _, err := pkgbyte.UnmarshalSliceValidated[int](payload, pkgbyte.Varint.Int, pkgbyte.Varint.PositiveInt, reject, nil); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("length validator = %v, want ErrWrongFormat", err)
	}
	if _, _, err := pkgbyte.UnmarshalSliceValidated[int](withElement, errorSerializer{}, pkgbyte.Varint.PositiveInt, nil, nil); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("element decoder = %v, want ErrWrongFormat", err)
	}
	if _, _, err := pkgbyte.UnmarshalSliceValidated[int](withElement, pkgbyte.Varint.Int, pkgbyte.Varint.PositiveInt, nil, reject); !errors.Is(err, binco.ErrWrongFormat) {
		t.Fatalf("element validator = %v, want ErrWrongFormat", err)
	}

	// A clean decode reaches the end of the loop.
	valid, _, err := pkgbyte.UnmarshalSliceValidated[int](withElement, pkgbyte.Varint.Int, pkgbyte.Varint.PositiveInt, nil, nil)
	if err != nil || len(valid) != 1 {
		t.Fatalf("valid decode = (%v, %v)", valid, err)
	}

	zeroPayload := binco.Encode(pkgbyte.Varint.PositiveInt, 3)
	v, n, err := pkgbyte.UnmarshalSliceValidated[struct{}](zeroPayload, zeroSerializer{}, pkgbyte.Varint.PositiveInt, nil, nil)
	if err != nil || len(v) != 3 || n != len(zeroPayload) {
		t.Fatalf("zero-size elements = (%v, %d, %v)", v, n, err)
	}
	tooMany := binco.Encode(pkgbyte.Varint.PositiveInt, binco.MaxZeroSizeElements+1)
	if _, _, err := pkgbyte.UnmarshalSliceValidated[struct{}](tooMany, zeroSerializer{}, pkgbyte.Varint.PositiveInt, nil, nil); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("zero-size elements above the cap = %v, want ErrTooLargeLength", err)
	}
}

// chainNode is a recursive type: its codec delegates the next pointer to the
// same pointer codec, so decoding recurses once per node.
type chainNode struct {
	next *chainNode
}

type chainCodec struct {
	ptr binco.Serializer[*chainNode]
}

func (c *chainCodec) Marshal(v chainNode, bs []byte) (n int) { return c.ptr.Marshal(v.next, bs) }
func (c *chainCodec) Unmarshal(bs []byte) (v chainNode, n int, err error) {
	v.next, n, err = c.ptr.Unmarshal(bs)
	return
}
func (c *chainCodec) Size(v chainNode) (size int)       { return c.ptr.Size(v.next) }
func (c *chainCodec) Skip(bs []byte) (n int, err error) { return c.ptr.Skip(bs) }

func newChainCodec() *chainCodec {
	c := &chainCodec{}
	c.ptr = pkgbyte.NewPtrSerializer[chainNode](c)
	return c
}

// deepChain returns a list with n nodes.
func deepChain(n int) *chainNode {
	root := &chainNode{}
	cur := root
	for range n - 1 {
		cur.next = &chainNode{}
		cur = cur.next
	}
	return root
}

// TestPointerDepthIsBoundedInEveryMethod checks the recursion limit of the plain
// pointer codec in all four methods, and that hitting it does not poison the
// serializer for later value.
func TestPointerDepthIsBoundedInEveryMethod(t *testing.T) {
	c := newChainCodec()
	depth := binco.MaxPointerDepth + 2
	deep := deepChain(depth)

	t.Run("Marshal", func(t *testing.T) {
		defer func() {
			err, ok := recover().(error)
			if !ok || !errors.Is(err, binco.ErrTooDeep) {
				t.Fatalf("panic value %v, want ErrTooDeep", err)
			}
		}()
		c.Marshal(*deep, make([]byte, depth))
	})
	t.Run("Size", func(t *testing.T) {
		defer func() {
			err, ok := recover().(error)
			if !ok || !errors.Is(err, binco.ErrTooDeep) {
				t.Fatalf("panic value %v, want ErrTooDeep", err)
			}
		}()
		c.Size(*deep)
	})
	t.Run("Unmarshal", func(t *testing.T) {
		if _, _, err := c.Unmarshal(make([]byte, depth)); !errors.Is(err, binco.ErrTooDeep) {
			t.Fatalf("Unmarshal = %v, want ErrTooDeep", err)
		}
	})
	t.Run("Skip", func(t *testing.T) {
		if _, err := c.Skip(make([]byte, depth)); !errors.Is(err, binco.ErrTooDeep) {
			t.Fatalf("Skip = %v, want ErrTooDeep", err)
		}
	})

	// The counter is back at zero, so a shallow value still works.
	shallow := []byte{byte(binco.PointerNil)}
	if _, n, err := c.Unmarshal(shallow); err != nil || n != 1 {
		t.Fatalf("Unmarshal after ErrTooDeep = (%d, %v)", n, err)
	}
	if n, err := c.Skip(shallow); err != nil || n != 1 {
		t.Fatalf("Skip after ErrTooDeep = (%d, %v)", n, err)
	}
	if got := c.Size(chainNode{}); err2safe(got) {
		t.Fatalf("Size after ErrTooDeep = %d, want 1", got)
	}
}

// err2safe reports whether a size is not the one-byte nil encoding.
func err2safe(size int) bool { return size != 1 }

var errTooLong = errors.New("too long")

func TestStringEdgeCases(t *testing.T) {
	// A buffer that cannot hold the value is a caller bug, so it panics.
	checkPanics(t, func() {
		pkgbyte.MarshalString("hello", pkgbyte.Varint.PositiveInt, make([]byte, 2))
	})

	// Skip must not read past the payload.
	if _, err := pkgbyte.SkipString(pkgbyte.Varint.PositiveInt, []byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("SkipString returned %v, want ErrTruncated", err)
	}

	// The validating codec reports a rejected length and a short payload.
	valid := pkgbyte.NewStringSerializer(&pkgbyte.StringConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return errTooLong })})
	if _, _, err := valid.Unmarshal([]byte{3, 'a', 'b', 'c'}); !errors.Is(err, errTooLong) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, errTooLong)
	}

	short := pkgbyte.NewStringSerializer(&pkgbyte.StringConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return nil })})
	if _, _, err := short.Unmarshal([]byte{3, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("validated Unmarshal of a short payload returned %v", err)
	}
}

func TestByteSliceEdgeCases(t *testing.T) {
	if _, err := pkgbyte.SkipByteSlice(pkgbyte.Varint.PositiveInt, []byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("SkipByteSlice returned %v, want ErrTruncated", err)
	}

	valid := pkgbyte.NewByteSliceSerializer(&pkgbyte.BytesConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return errTooLong })})
	if _, _, err := valid.Unmarshal([]byte{3, 1, 2, 3}); !errors.Is(err, errTooLong) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, errTooLong)
	}

	short := pkgbyte.NewByteSliceSerializer(&pkgbyte.BytesConfig{LenValidator: binco.ValidatorFn[int](func(int) error { return nil })})
	if _, _, err := short.Unmarshal([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("validated Unmarshal of a short payload returned %v", err)
	}
}

func TestPtrUnmarshalTruncated(t *testing.T) {
	serializer := pkgbyte.NewPtrSerializer(pkgbyte.Varint.Int)
	if _, _, err := serializer.Unmarshal([]byte{byte(binco.PointerNotNil)}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated pointer returned %v", err)
	}
}

func TestValidContainersRejectBadData(t *testing.T) {
	reject := binco.ValidatorFn[int](func(int) error { return errTooLong })

	validSlice := pkgbyte.NewSliceSerializer(pkgbyte.Varint.Int, &pkgbyte.SliceConfig[int]{ElemValidator: reject})
	if _, _, err := validSlice.Unmarshal([]byte{2, 2, 4}); !errors.Is(err, errTooLong) {
		t.Fatalf("element validator returned %v, want %v", err, errTooLong)
	}

	validMap := pkgbyte.NewMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, &pkgbyte.MapConfig[int, int]{KeyValidator: reject})
	if _, _, err := validMap.Unmarshal([]byte{1, 2, 4}); !errors.Is(err, errTooLong) {
		t.Fatalf("key validator returned %v, want %v", err, errTooLong)
	}
}

// TestFixedWidthFastPathMatchesTheSlowPath covers P3: the bulk path for slices
// of fixed-width scalars must produce exactly the bytes of the element-by-element
// loop, and decode them back.
func TestFixedWidthFastPathMatchesTheSlowPath(t *testing.T) {
	if _, ok := interface{}(pkgbyte.Scalar.Int32).(binco.FixedWidth); !ok {
		t.Fatal("pkgbyte.Scalar.Int32 does not report a fixed width")
	}

	v := []int32{0, 1, -1, 1 << 20, -1 << 20}
	serializer := pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, nil)
	bs := binco.Encode(serializer, v)

	// Reference: length prefix followed by the elements written one by one.
	want := binco.Encode(pkgbyte.Varint.PositiveInt, len(v))
	for _, e := range v {
		want = append(want, binco.Encode(pkgbyte.Scalar.Int32, e)...)
	}
	if !bytes.Equal(bs, want) {
		t.Fatalf("bulk Marshal = %v, want %v", bs, want)
	}
	if got := serializer.Size(v); got != len(bs) {
		t.Fatalf("Size = %d, Marshal wrote %d", got, len(bs))
	}

	got, n, err := serializer.Unmarshal(bs)
	if err != nil || n != len(bs) || !reflect.DeepEqual(got, v) {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if n, err = serializer.Skip(bs); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	if _, _, err = serializer.Unmarshal(bs[:len(bs)-1]); err == nil {
		t.Fatal("Unmarshal of a truncated fixed-width slice returned no error")
	}
}

// TestFixedWidthPathStillValidates checks that element validators are not
// bypassed by the bulk path.
func TestFixedWidthPathStillValidates(t *testing.T) {
	notNegative := binco.ValidatorFn[int32](func(v int32) error {
		if v < 0 {
			return binco.ErrOverflow
		}
		return nil
	})
	serializer := pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, &pkgbyte.SliceConfig[int32]{ElemValidator: notNegative})
	bs := binco.Encode(pkgbyte.NewSliceSerializer(pkgbyte.Scalar.Int32, nil), []int32{1, -1})
	if _, _, err := serializer.Unmarshal(bs); err == nil {
		t.Fatal("the element validator was not called")
	}
}

// TestAppendHelpers covers the P4 append helpers: they grow the caller's buffer
// and write exactly the encoded value into the tail.
func TestAppendHelpers(t *testing.T) {
	dst := []byte{0xAA}
	dst = binco.AppendEncode(dst, pkgbyte.Varint.Int, 300)
	if want := append([]byte{0xAA}, binco.Encode(pkgbyte.Varint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendEncode = %v, want %v", dst, want)
	}
	type selfMarshalling struct{}
	_ = selfMarshalling{}
}

// maxInt64Varint is a length prefix that decodes to MaxInt64.
var maxInt64Varint = []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f}

// TestHugeLengthDoesNotPanic covers S1: adding a decoded MaxInt64 length to the
// offset used to wrap and turn the bounds checkValues into a slice panic.
func TestHugeLengthDoesNotPanic(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"String", func() error {
			_, _, err := pkgbyte.Values.String.Unmarshal(maxInt64Varint)
			return err
		}},
		{"ByteSlice", func() error {
			_, _, err := pkgbyte.Values.ByteSlice.Unmarshal(maxInt64Varint)
			return err
		}},
		{"Slice", func() error {
			_, _, err := pkgbyte.NewSliceSerializer(pkgbyte.Varint.Int, nil).Unmarshal(maxInt64Varint)
			return err
		}},
		{"Map", func() error {
			_, _, err := pkgbyte.NewMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, nil).Unmarshal(maxInt64Varint)
			return err
		}},
		{"StringSkip", func() error {
			_, err := pkgbyte.Values.String.Skip(maxInt64Varint)
			return err
		}},
		{"ByteSliceSkip", func() error {
			_, err := pkgbyte.Values.ByteSlice.Skip(maxInt64Varint)
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic: %v", r)
				}
			}()
			// On a 32-bit host a MaxInt64 length does not even fit an int, so
			// the length codec reports ErrOverflow. Both are safe rejections;
			// what matters is that nothing panics and nothing is allocated.
			err := tc.fn()
			if !errors.Is(err, binco.ErrTruncated) && !errors.Is(err, binco.ErrOverflow) {
				t.Fatalf("got %v, want ErrTruncated or ErrOverflow", err)
			}
		})
	}
}

// TestHugeLengthAllocatesLittle covers S2: a length prefix must not be turned
// into an allocation before the elements are read.
func TestHugeLengthAllocatesLittle(t *testing.T) {
	// Five bytes that announce 1<<28 elements.
	payload := []byte{0x80, 0x80, 0x80, 0x80, 0x01}

	before := allocBytes()
	for range 3 {
		if _, _, err := pkgbyte.NewSliceSerializer(pkgbyte.Varint.Int, nil).Unmarshal(payload); err == nil {
			t.Fatal("Unmarshal of a truncated slice returned no error")
		}
		if _, _, err := pkgbyte.NewMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, nil).Unmarshal(payload); err == nil {
			t.Fatal("Unmarshal of a truncated map returned no error")
		}
		if _, _, err := pkgbyte.Values.ByteSlice.Unmarshal([]byte{0x80, 0x80, 0x80, 0x80, 0x01}); err == nil {
			t.Fatal("Unmarshal of a truncated blob returned no error")
		}
	}
	if grew := allocBytes() - before; grew > 8<<20 {
		t.Fatalf("decoding three truncated values allocated %d bytes", grew)
	}
}

// allocBytes reports how many bytes the process has allocated so far.
func allocBytes() uint64 {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.TotalAlloc
}

// TestValidatorsAreHonoured covers S9: the plain constructors used to discard
// the validators that the option type accepted.
func TestValidatorsAreHonoured(t *testing.T) {
	tooLong := binco.ValidatorFn[int](func(n int) error {
		if n > 2 {
			return errors.New("too long")
		}
		return nil
	})
	long := binco.Encode(pkgbyte.Values.String, "abcd")

	if _, _, err := pkgbyte.NewStringSerializer(&pkgbyte.StringConfig{LenValidator: tooLong}).
		Unmarshal(long); err == nil {
		t.Fatal("NewStringSerializer ignored its length validator")
	}
	if _, _, err := pkgbyte.NewByteSliceSerializer(&pkgbyte.BytesConfig{LenValidator: tooLong}).Unmarshal([]byte{4, 1, 2, 3, 4}); err == nil {
		t.Fatal("NewByteSliceSerializer ignored its length validator")
	}
	if _, _, err := pkgbyte.NewSliceSerializer(pkgbyte.Varint.Int, &pkgbyte.SliceConfig[int]{LenValidator: tooLong}).Unmarshal([]byte{4, 1, 2, 3, 4}); err == nil {
		t.Fatal("NewSliceSerializer ignored its length validator")
	}
	if _, _, err := pkgbyte.NewMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, &pkgbyte.MapConfig[int, int]{LenValidator: tooLong}).Unmarshal([]byte{4, 1, 2, 3, 4}); err == nil {
		t.Fatal("NewMapSerializer ignored its length validator")
	}
}

// TestZeroSizeElementsAreBounded covers S10: elements that consume no bytes must
// not make a huge declared length spin.
func TestZeroSizeElementsAreBounded(t *testing.T) {
	huge := binco.MaxZeroSizeElements + 1
	payload := binco.Encode(pkgbyte.Varint.PositiveInt, huge)

	start := time.Now()
	if _, _, err := pkgbyte.NewSliceSerializer(zeroSerializer{}, nil).Unmarshal(payload); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Unmarshal returned %v, want ErrTooLargeLength", err)
	}
	if _, err := pkgbyte.NewSliceSerializer(zeroSerializer{}, nil).Skip(payload); !errors.Is(err, binco.ErrTooLargeLength) {
		t.Fatalf("Skip returned %v, want ErrTooLargeLength", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("decoding a zero-size container took %v", elapsed)
	}
}

// zeroSerializer encodes a value that occupies no bytes at all.
type zeroSerializer struct{}

func (zeroSerializer) Marshal(v struct{}, bs []byte) (n int)      { return 0 }
func (zeroSerializer) Unmarshal(bs []byte) (struct{}, int, error) { return struct{}{}, 0, nil }
func (zeroSerializer) Size(v struct{}) (size int)                 { return 0 }
func (zeroSerializer) Skip(bs []byte) (n int, err error)          { return 0, nil }

// TestSortedMapIsDeterministic checks the reason the sorted codec exists: the
// same map produces the same bytes on every run, and the result still decodes
// with an ordinary map codec.
func TestSortedMapIsDeterministic(t *testing.T) {
	m := map[int]string{3: "c", 1: "a", 2: "b"}
	sorted := pkgbyte.NewSortedMapSerializer(pkgbyte.Varint.Int, pkgbyte.Values.String, nil)

	want := binco.Encode(sorted, m)
	for range 20 {
		if got := binco.Encode(sorted, m); !bytes.Equal(got, want) {
			t.Fatalf("sorted map bytes changed: %v, want %v", got, want)
		}
	}
	if got := sorted.Size(m); got != len(want) {
		t.Fatalf("Size = %d, Marshal wrote %d", got, len(want))
	}
	decoded, err := binco.Decode(pkgbyte.NewMapSerializer(pkgbyte.Varint.Int, pkgbyte.Values.String, nil), want)
	if err != nil {
		t.Fatalf("Decode with the ordinary map codec: %v", err)
	}
	if len(decoded) != len(m) {
		t.Fatalf("Decode returned %d entries, want %d", len(decoded), len(m))
	}
	for k, v := range m {
		if decoded[k] != v {
			t.Fatalf("Decode[%d] = %q, want %q", k, decoded[k], v)
		}
	}
}

// TestSortedMapRejectsShortBuffer checks that a too-small buffer panics with the
// usual sentinel instead of silently writing a truncated entry.
func TestSortedMapRejectsShortBuffer(t *testing.T) {
	m := map[int]int{1: 1, 2: 2}
	sorted := pkgbyte.NewSortedMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, nil)
	bs := make([]byte, sorted.Size(m)-1)

	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, binco.ErrBufferTooSmall) {
			t.Fatalf("panic value %v, want ErrBufferTooSmall", err)
		}
	}()
	sorted.Marshal(m, bs)
}

// shortCodec reports two bytes for every value but writes one. It is a broken
// codec, and the sorted map must report it instead of shifting every entry.
type shortCodec struct{}

func (shortCodec) Marshal(v int, bs []byte) (n int) {
	bs[0] = byte(v)
	return 1
}
func (shortCodec) Unmarshal(bs []byte) (v int, n int, err error) { return int(bs[0]), 1, nil }
func (shortCodec) Size(v int) (size int)                         { return 2 }
func (shortCodec) Skip(bs []byte) (n int, err error)             { return 2, nil }

// TestSortedMapRejectsInconsistentSize checks that a codec whose Marshal
// disagrees with its Size is reported rather than corrupting the payload.
func TestSortedMapRejectsInconsistentSize(t *testing.T) {
	sorted := pkgbyte.NewSortedMapSerializer(pkgbyte.Varint.Int, shortCodec{}, nil)

	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, binco.ErrWrongSize) {
			t.Fatalf("panic value %v, want ErrWrongSize", err)
		}
	}()
	sorted.Marshal(map[int]int{1: 7}, make([]byte, 16))
}
