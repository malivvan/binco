package binco_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"github.com/malivvan/binco"
	bscalar "github.com/malivvan/binco/pkg/byte/scalar"
	bvalues "github.com/malivvan/binco/pkg/byte/values"
	bvarint "github.com/malivvan/binco/pkg/byte/varint"
	"github.com/malivvan/binco/pkg/wire"
	wscalar "github.com/malivvan/binco/pkg/wire/codec/scalar"
	wvalues "github.com/malivvan/binco/pkg/wire/codec/values"
	"os/exec"
	"reflect"
	"testing"
	"unsafe"
)

func BenchmarkAppendEncodeReuse(b *testing.B) {
	dst := make([]byte, 0, 16)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		dst = binco.AppendEncode(dst[:0], bvarint.Int, 42)
	}
}

func TestReuseBufferAllocations(t *testing.T) {
	dst := make([]byte, 0, 16)
	allocs := testing.AllocsPerRun(1000, func() {
		dst = binco.AppendEncode(dst[:0], bvarint.Int, 42)
	})
	if allocs != 0 {
		t.Fatalf("steady-state AppendEncode allocated %v times per run", allocs)
	}
}

type selfEncoded struct{ v int }

func (m selfEncoded) MarshalBinco(bs []byte) (n int) { return bvarint.Int.Marshal(m.v, bs) }
func (m selfEncoded) SizeBinco() (size int)          { return bvarint.Int.Size(m.v) }

// TestAppendMarshal covers the P4 append helpers for self-encoding value.
func TestAppendMarshal(t *testing.T) {
	dst := binco.AppendMarshal([]byte{0xAA}, selfEncoded{v: 300})
	if want := append([]byte{0xAA}, binco.Encode(bvarint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendMarshal = %v, want %v", dst, want)
	}
}

// shortSerializer reports two bytes for every value but writes one. It is a
// broken codec, and the append helpers must refuse to trust it.
type shortSerializer struct{}

func (shortSerializer) Marshal(v int, bs []byte) (n int) {
	bs[0] = byte(v)
	return 1
}
func (shortSerializer) Unmarshal(bs []byte) (v int, n int, err error) { return int(bs[0]), 1, nil }
func (shortSerializer) Size(v int) (size int)                         { return 2 }
func (shortSerializer) Skip(bs []byte) (n int, err error)             { return 2, nil }

// shortMarshaller is the self-encoding counterpart of shortSerializer.
type shortMarshaller struct{}

func (shortMarshaller) MarshalBinco(bs []byte) (n int) { return 1 }
func (shortMarshaller) SizeBinco() (size int)          { return 2 }

// TestAppendEncode checks the serializer flavour of the append helper.
func TestAppendEncode(t *testing.T) {
	dst := binco.AppendEncode([]byte{0xAA}, bvarint.Int, 300)
	if want := append([]byte{0xAA}, binco.Encode(bvarint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendEncode = %v, want %v", dst, want)
	}
}

// TestAppendRejectsInconsistentSize checks that a codec which writes a different
// number of bytes than it reported is reported instead of leaving zero padding.
func TestAppendRejectsInconsistentSize(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"AppendEncode", func() { binco.AppendEncode(nil, shortSerializer{}, 1) }},
		{"AppendMarshal", func() { binco.AppendMarshal(nil, shortMarshaller{}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, binco.ErrWrongSize) {
					t.Fatalf("panic value %v, want ErrWrongSize", err)
				}
			}()
			tc.call()
		})
	}
}

type shortCodec struct{}

func (shortCodec) Marshal(int, []byte) int            { return 1 }
func (shortCodec) Unmarshal([]byte) (int, int, error) { return 0, 1, nil }
func (shortCodec) Size(int) int                       { return 2 }
func (shortCodec) Skip([]byte) (int, error)           { return 1, nil }

type shortMarshallerContract struct{}

func (shortMarshallerContract) MarshalBinco(bs []byte) int { return 1 }
func (shortMarshallerContract) SizeBinco() int             { return 2 }

func TestConvenienceEncodersRejectWrongSize(t *testing.T) {
	cases := []struct {
		name string
		fn   func()
	}{
		{"Encode", func() { binco.Encode(shortCodec{}, 1) }},
		{"Marshal", func() { binco.Marshal(shortMarshallerContract{}) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if err, ok := r.(error); !ok || !errors.Is(err, binco.ErrWrongSize) {
					t.Fatalf("panic = %v, want ErrWrongSize", r)
				}
			}()
			tc.fn()
		})
	}
}

func TestDepthCounter(t *testing.T) {
	var d binco.Depth
	if err := d.Enter(); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	d.Leave()
	d.Reset()
	for range binco.MaxDepth {
		if err := d.Enter(); err != nil {
			t.Fatalf("Enter: %v", err)
		}
	}
	if err := d.Enter(); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Enter over limit = %v", err)
	}
	d.Leave()
	d.Reset()
	if err := d.Enter(); err != nil {
		t.Fatalf("Enter after Reset: %v", err)
	}
}

func TestDepthCounterType(t *testing.T) {
	var d binco.DepthCounter
	if err := d.Enter(); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	d.Leave()
	for range binco.MaxPointerDepth {
		if err := d.Enter(); err != nil {
			t.Fatalf("Enter: %v", err)
		}
	}
	if err := d.Enter(); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Enter over limit = %v", err)
	}
	d.Leave()
}

func TestToolingCommands(t *testing.T) {
	if testing.Short() {
		t.Skip("tooling commands run the go tool")
	}
	for _, command := range []string{"doc-check", "examples"} {
		cmd := exec.Command("go", "run", "main.go", command)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", command, err, out)
		}
	}
}

// TestDecodeExact covers the D9 note that Decode ignores trailing bytes: a
// protocol that carries exactly one value per message needs the strict variant.
func TestDecodeExact(t *testing.T) {
	bs := binco.Encode(bvalues.String, "hi")
	bs = append(bs, 0xff)

	// Decode keeps ignoring trailing bytes, which is the documented behaviour.
	if v, err := binco.Decode(bvalues.String, bs); err != nil || v != "hi" {
		t.Fatalf("Decode = (%q, %v)", v, err)
	}
	if _, err := binco.DecodeExact(bvalues.String, bs); !errors.Is(err, binco.ErrTrailingBytes) {
		t.Fatalf("DecodeExact returned %v, want ErrTrailingBytes", err)
	}
	exact := binco.Encode(bvarint.Int, 300)
	if v, err := binco.DecodeExact(bvarint.Int, exact); err != nil || v != 300 {
		t.Fatalf("DecodeExact of an exact payload = (%d, %v)", v, err)
	}
}

// TestDecodeExactReportsDecodeErrors checks that a decode failure wins over the
// trailing-bytes check: the caller needs the real cause.
func TestDecodeExactReportsDecodeErrors(t *testing.T) {
	// A string that declares five bytes and carries one.
	if _, err := binco.DecodeExact(bvalues.String, []byte{5, 'a'}); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("DecodeExact of a truncated value = %v, want ErrTruncated", err)
	}
}

// TestHostEndiannessMatchesStdlib pins the flag the bulk fast path depends on to
// the standard library's build-tag-based answer, so the two cannot drift.
func TestHostEndiannessMatchesStdlib(t *testing.T) {
	want := binary.NativeEndian.Uint16([]byte{1, 0}) == 1
	if binco.HostLittleEndian != want {
		t.Fatalf("HostLittleEndian = %v, want %v", binco.HostLittleEndian, want)
	}
}

// TestWireBytesAreLittleEndianOnEveryHost checks that the encoders do not depend
// on the host byte order: these are the bytes on a little-endian and on a
// big-endian machine alike.
func TestWireBytesAreLittleEndianOnEveryHost(t *testing.T) {
	cases := []struct {
		name string
		got  []byte
		want []byte
	}{
		{"bscalar.Uint16", binco.Encode(bscalar.Uint16, 0x1234), []byte{0x34, 0x12}},
		{"bscalar.Uint32", binco.Encode(bscalar.Uint32, 0x01020304), []byte{0x04, 0x03, 0x02, 0x01}},
		{"bscalar.Uint64", binco.Encode(bscalar.Uint64, 0x0102030405060708), []byte{8, 7, 6, 5, 4, 3, 2, 1}},
		{"bscalar.Float64", binco.Encode(bscalar.Float64, 1.0), []byte{0, 0, 0, 0, 0, 0, 0xF0, 0x3F}},
	}
	for _, tc := range cases {
		if !bytes.Equal(tc.got, tc.want) {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

// littleEndianInt32 returns the wire form of one int32, independent of the host.
func littleEndianInt32(v int32) []byte {
	u := uint32(v)
	return []byte{byte(u), byte(u >> 8), byte(u >> 16), byte(u >> 24)}
}

// TestSliceBulkPathMatchesTheElementLoop checks the two slice paths against each
// other: the bulk copy is only taken on a little-endian host, and it must
// produce exactly what the per-element loop would.
func TestSliceBulkPathMatchesTheElementLoop(t *testing.T) {
	vals := []int32{0, 1, -2, 0x01020304}

	// Reference: length prefix plus each element through the element codec.
	want := []byte{byte(len(vals))}
	for _, v := range vals {
		want = append(want, littleEndianInt32(v)...)
	}

	if got := binco.Encode(bvalues.NewSliceSerializer[int32](bscalar.Int32, nil), vals); !bytes.Equal(got, want) {
		t.Fatalf("buffer slice = %v, want %v", got, want)
	}

	var buf [64]byte
	w := wire.NewSliceWriter(buf[:])
	n, err := wvalues.NewSliceSerializer[int32](wscalar.Int32, nil).Marshal(vals, w)
	if err != nil {
		t.Fatalf("wire Marshal: %v", err)
	}
	if got := buf[:n]; !bytes.Equal(got, want) {
		t.Fatalf("wire slice = %v, want %v", got, want)
	}

	back, err := binco.Decode(bvalues.NewSliceSerializer[int32](bscalar.Int32, nil), want)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	for i := range vals {
		if back[i] != vals[i] {
			t.Fatalf("Unmarshal[%d] = %d, want %d", i, back[i], vals[i])
		}
	}
}

// TestEmptySliceUsesTheSameBytesOnBothPaths checks the zero-length shortcut.
func TestEmptySliceUsesTheSameBytesOnBothPaths(t *testing.T) {
	got := binco.Encode(bvalues.NewSliceSerializer[int32](bscalar.Int32, nil), []int32{})
	if !bytes.Equal(got, []byte{0}) {
		t.Fatalf("empty slice = %v, want [0]", got)
	}
	back, err := binco.Decode(bvalues.NewSliceSerializer[int32](bscalar.Int32, nil), got)
	if err != nil || back == nil || len(back) != 0 {
		t.Fatalf("empty slice round trip = (%v, %v), want an empty non-nil slice", back, err)
	}
}

// TestFixedWidthGuardFollowsTheHost checks the gate on the bulk path: it is open
// exactly on a little-endian host, for a raw little-endian codec whose width
// matches the element type.
func TestFixedWidthGuardFollowsTheHost(t *testing.T) {
	width, ok := binco.FixedWidthOf[int32](bscalar.Int32)
	if ok != binco.HostLittleEndian {
		t.Fatalf("binco.FixedWidthOf(bscalar.Int32) ok = %v, want %v", ok, binco.HostLittleEndian)
	}
	if ok && width != 4 {
		t.Fatalf("binco.FixedWidthOf(bscalar.Int32) width = %d, want 4", width)
	}
	if _, ok := binco.FixedWidthOf[int32](bvarint.Int32); ok {
		t.Fatal("binco.FixedWidthOf accepted a varint codec")
	}
	if _, ok := binco.FixedWidthOf[int64](bscalar.Int32); ok {
		t.Fatal("binco.FixedWidthOf accepted a codec whose width differs from the element type")
	}
}

// TestFixedWidthOfReportsEveryWidth checks the other raw widths the bulk path
// can take: the width it reports is the size of the Go type, on every host.
func TestFixedWidthOfReportsEveryWidth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width int
		ok    func() (int, bool)
	}{
		{"byte", 1, func() (int, bool) { return binco.FixedWidthOf[byte](bscalar.Byte) }},
		{"int32", 4, func() (int, bool) { return binco.FixedWidthOf[int32](bscalar.Int32) }},
		{"uint64", 8, func() (int, bool) { return binco.FixedWidthOf[uint64](bscalar.Uint64) }},
		{"float64", 8, func() (int, bool) { return binco.FixedWidthOf[float64](bscalar.Float64) }},
	} {
		width, ok := tc.ok()
		if ok != binco.HostLittleEndian {
			t.Fatalf("%s: ok = %v, want %v", tc.name, ok, binco.HostLittleEndian)
		}
		if ok && width != tc.width {
			t.Fatalf("%s: width = %d, want %d", tc.name, width, tc.width)
		}
	}
}

// TestArrayCodecIsHostIndependent checks that the array codec inherits the
// element codec's little-endian bytes, on any host.
func TestArrayCodecIsHostIndependent(t *testing.T) {
	elems := [3]int32{1, -2, 3}
	codec := bvalues.NewArraySerializer[[3]int32, int32](bscalar.Int32, nil)

	want := []byte{3}
	for _, v := range elems {
		want = append(want, littleEndianInt32(v)...)
	}
	got := binco.Encode(codec, elems)
	if !bytes.Equal(got, want) {
		t.Fatalf("array = %v, want %v", got, want)
	}
	back, err := binco.Decode(codec, got)
	if err != nil || back != elems {
		t.Fatalf("array round trip = (%v, %v), want %v", back, err, elems)
	}
}

// TestBigEndianHost runs only on a big-endian target (ppc64, s390x, mips,
// mips64). It proves the three things the wire format promises there: the host
// is detected as big-endian, the bulk memory copy is disabled, and every codec
// still writes little-endian bytes.
func TestBigEndianHost(t *testing.T) {
	if binco.HostLittleEndian {
		t.Skip("big-endian only")
	}
	if width, ok := binco.FixedWidthOf[int32](bscalar.Int32); ok {
		t.Fatalf("the bulk path is enabled on a big-endian host (width %d)", width)
	}
	if got, want := binco.Encode(bscalar.Uint32, 0x01020304), []byte{0x04, 0x03, 0x02, 0x01}; !bytes.Equal(got, want) {
		t.Fatalf("bscalar.Uint32 = %v, want %v", got, want)
	}

	vals := []int32{1, -2, 3}
	want := []byte{3}
	for _, v := range vals {
		want = append(want, littleEndianInt32(v)...)
	}
	got := binco.Encode(bvalues.NewSliceSerializer[int32](bscalar.Int32, nil), vals)
	if !bytes.Equal(got, want) {
		t.Fatalf("slice = %v, want %v", got, want)
	}
	back, err := binco.Decode(bvalues.NewSliceSerializer[int32](bscalar.Int32, nil), got)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	for i := range vals {
		if back[i] != vals[i] {
			t.Fatalf("Unmarshal[%d] = %d, want %d", i, back[i], vals[i])
		}
	}
}

// TestMarshalPanicsWithOneSentinel covers the D5 note that Marshal panicked
// sometimes with ErrBufferTooSmall and sometimes with a raw runtime index
// error, so a caller could not write one recover for both.
func TestMarshalPanicsWithOneSentinel(t *testing.T) {
	tests := []struct {
		name string
		fn   func()
	}{
		{"bvarint.Int", func() { bvarint.Int.Marshal(300, nil) }},
		{"bscalar.Int64", func() { bscalar.Int64.Marshal(1, nil) }},
		{"bvalues.Bool", func() { bvalues.Bool.Marshal(true, nil) }},
		{"bvalues.String", func() { bvalues.String.Marshal("abcd", make([]byte, 2)) }},
		{"bvalues.ByteSlice", func() { bvalues.ByteSlice.Marshal([]byte{1, 2}, make([]byte, 1)) }},
		{"bvalues.Slice", func() {
			bvalues.NewSliceSerializer(bvarint.Int, nil).Marshal([]int{1, 2, 3}, make([]byte, 2))
		}},
		{"bvalues.Map", func() {
			bvalues.NewMapSerializer(bvarint.Int, bvarint.Int, nil).Marshal(map[int]int{1: 1}, nil)
		}},
		{"bvalues.Ptr", func() {
			v := 1
			bvalues.NewPtrSerializer(bvarint.Int).Marshal(&v, nil)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatal("Marshal did not panic")
				}
				err, ok := r.(error)
				if !ok || !errors.Is(err, binco.ErrBufferTooSmall) {
					t.Fatalf("panic value %v, want ErrBufferTooSmall", r)
				}
			}()
			tc.fn()
		})
	}
}

type marshaller struct{ v int }

func (m marshaller) MarshalBinco(bs []byte) (n int) { return bvarint.Int.Marshal(m.v, bs) }
func (m marshaller) SizeBinco() (size int)          { return bvarint.Int.Size(m.v) }

func TestEncodeDecode(t *testing.T) {
	v := 300
	bs := binco.Encode(bvarint.Int, v)
	if got, want := len(bs), bvarint.Int.Size(v); got != want {
		t.Fatalf("Encode allocated %d bytes, want %d", got, want)
	}
	got, err := binco.Decode(bvarint.Int, bs)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != v {
		t.Fatalf("Decode returned %d, want %d", got, v)
	}
	if _, err = binco.Decode(bvarint.Int, nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Decode of empty input returned %v, want ErrTruncated", err)
	}
}

func TestMarshal(t *testing.T) {
	bs := binco.Marshal(marshaller{v: 5})
	want := binco.Encode(bvarint.Int, 5)
	if string(bs) != string(want) {
		t.Fatalf("Marshal returned %v, want %v", bs, want)
	}
}

func TestValidatorFn(t *testing.T) {
	want := errors.New("invalid")
	var vl binco.Validator[int] = binco.ValidatorFn[int](func(n int) error {
		if n < 0 {
			return want
		}
		return nil
	})
	if err := vl.Validate(-1); !errors.Is(err, want) {
		t.Fatalf("Validate returned %v, want %v", err, want)
	}
	if err := vl.Validate(1); err != nil {
		t.Fatalf("Validate returned %v", err)
	}
}

func TestPointerMaps(t *testing.T) {
	a := new(int)
	b := new(int)
	m := binco.NewPointerMap()
	rev := binco.NewReversePointerMap()

	intType := reflect.TypeFor[int]()
	if _, ok := m.Get(unsafe.Pointer(a), intType); ok {
		t.Fatal("Get of an unknown pointer returned ok")
	}
	if id := m.Put(unsafe.Pointer(a), intType); id != 0 {
		t.Fatalf("first Put returned %d, want 0", id)
	}
	if id := m.Put(unsafe.Pointer(b), intType); id != 1 {
		t.Fatalf("second Put returned %d, want 1", id)
	}
	if id, ok := m.Get(unsafe.Pointer(a), intType); !ok || id != 0 {
		t.Fatalf("Get returned (%d, %v), want (0, true)", id, ok)
	}
	// The type is part of the key: the same address with another type is a
	// different pointer, which is what stops type confusion in pointer.
	if _, ok := m.Get(unsafe.Pointer(a), reflect.TypeFor[string]()); ok {
		t.Fatal("Get of the same address with another type returned ok")
	}
	if m.Len() != 2 {
		t.Fatalf("Len returned %d, want 2", m.Len())
	}
	m.Clear()
	if m.Len() != 0 || m.Next() != 0 {
		t.Fatalf("Clear left %d entries and next id %d", m.Len(), m.Next())
	}

	rev.Put(1, unsafe.Pointer(b), intType)
	if p, typ, ok := rev.Get(1); !ok || p != unsafe.Pointer(b) || typ != intType {
		t.Fatalf("reverse Get returned (%v, %v, %v)", p, typ, ok)
	}
	if rev.Len() != 1 {
		t.Fatalf("reverse Len returned %d, want 1", rev.Len())
	}
	rev.Clear()
	if rev.Len() != 0 {
		t.Fatalf("reverse Clear left %d entries", rev.Len())
	}
}

func TestErrors(t *testing.T) {
	if binco.ErrorPrefix != "binco: " {
		t.Fatalf("unexpected ErrorPrefix %q", binco.ErrorPrefix)
	}
	if got, want := binco.ErrOverflow.Error(), "binco: overflow"; got != want {
		t.Fatalf("unexpected error text %q, want %q", got, want)
	}
}

// TestGoldenVectors pins the bytes of the primitive codecs. The format is a
// compatibility surface, so a change to any of these vectors is a wire-format
// change and must be deliberate.
func TestGoldenVectors(t *testing.T) {
	vectors := []struct {
		name string
		fn   func() []byte
		want []byte
	}{
		{"varint 0", func() []byte { return binco.Encode(bvarint.Uint64, 0) }, []byte{0x00}},
		{"varint 1", func() []byte { return binco.Encode(bvarint.Uint64, 1) }, []byte{0x01}},
		{"varint 127", func() []byte { return binco.Encode(bvarint.Uint64, 127) }, []byte{0x7f}},
		{"varint 128", func() []byte { return binco.Encode(bvarint.Uint64, 128) }, []byte{0x80, 0x01}},
		{"varint 300", func() []byte { return binco.Encode(bvarint.Uint64, 300) }, []byte{0xac, 0x02}},
		{"varint max", func() []byte {
			return binco.Encode(bvarint.Uint64, ^uint64(0))
		}, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
		{"zigzag -1", func() []byte { return binco.Encode(bvarint.Int64, -1) }, []byte{0x01}},
		{"zigzag -2", func() []byte { return binco.Encode(bvarint.Int64, -2) }, []byte{0x03}},
		{"zigzag 1", func() []byte { return binco.Encode(bvarint.Int64, 1) }, []byte{0x02}},
		{"scalar uint32", func() []byte { return binco.Encode(bscalar.Uint32, 0x01020304) },
			[]byte{0x04, 0x03, 0x02, 0x01}},
		{"scalar int32 -1", func() []byte { return binco.Encode(bscalar.Int32, -1) },
			[]byte{0xff, 0xff, 0xff, 0xff}},
		{"scalar uint16", func() []byte { return binco.Encode(bscalar.Uint16, 0x0102) },
			[]byte{0x02, 0x01}},
	}
	for _, tc := range vectors {
		if got := tc.fn(); !bytes.Equal(got, tc.want) {
			t.Fatalf("%s = %x, want %x", tc.name, got, tc.want)
		}
	}
}
