package binco_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/stream"
	sscalar "github.com/malivvan/binco/stream/scalar"
	svalues "github.com/malivvan/binco/stream/values"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
	"os/exec"
	"reflect"
	"testing"
	"unsafe"
)

type selfEncoded struct{ v int }

func (m selfEncoded) MarshalBinco(bs []byte) (n int) { return varint.Int.Marshal(m.v, bs) }
func (m selfEncoded) SizeBinco() (size int)          { return varint.Int.Size(m.v) }

type selfEncodedTyped struct{ v int }

func (m selfEncodedTyped) MarshalTypedBinco(bs []byte) (n int) {
	n = varint.Int.Marshal(m.v, bs)
	return
}
func (m selfEncodedTyped) SizeTypedBinco() (size int) { return varint.Int.Size(m.v) }

// TestAppendMarshal covers the P4 append helpers for self-encoding value.
func TestAppendMarshal(t *testing.T) {
	dst := binco.AppendMarshal([]byte{0xAA}, selfEncoded{v: 300})
	if want := append([]byte{0xAA}, binco.Encode(varint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendMarshal = %v, want %v", dst, want)
	}
	dst = binco.AppendMarshalTyped([]byte{0xAA}, selfEncodedTyped{v: 300})
	if want := append([]byte{0xAA}, binco.Encode(varint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendMarshalTyped = %v, want %v", dst, want)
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

type shortTypedMarshaller struct{}

func (shortTypedMarshaller) MarshalTypedBinco(bs []byte) (n int) { return 1 }
func (shortTypedMarshaller) SizeTypedBinco() (size int)          { return 2 }

// TestAppendEncode checks the serializer flavour of the append helper.
func TestAppendEncode(t *testing.T) {
	dst := binco.AppendEncode([]byte{0xAA}, varint.Int, 300)
	if want := append([]byte{0xAA}, binco.Encode(varint.Int, 300)...); !bytes.Equal(dst, want) {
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
		{"AppendMarshalTyped", func() { binco.AppendMarshalTyped(nil, shortTypedMarshaller{}) }},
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

func TestBudgetAccounting(t *testing.T) {
	b := binco.NewBudget(5, 2)
	if b.Bytes() != 0 || b.Elems() != 0 {
		t.Fatal("a new budget is not empty")
	}
	if err := b.AddBytes(5); err != nil {
		t.Fatalf("AddBytes exact: %v", err)
	}
	if err := b.AddBytes(1); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("AddBytes over = %v", err)
	}
	if err := b.AddElems(2); err != nil {
		t.Fatalf("AddElems exact: %v", err)
	}
	if err := b.AddElems(1); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("AddElems over = %v", err)
	}
	if err := b.AddBytes(-1); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("AddBytes negative = %v", err)
	}
	if err := b.AddElems(-1); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("AddElems negative = %v", err)
	}
	b.Reset()
	if b.Bytes() != 0 || b.Elems() != 0 {
		t.Fatal("Reset did not clear the totals")
	}
	// Unlimited and nil budgets accept every amount.
	unlimited := binco.NewBudget(0, 0)
	if unlimited.AddBytes(1<<20) != nil || unlimited.AddElems(1<<20) != nil {
		t.Fatal("unlimited budget rejected a value")
	}
	var nilBudget *binco.Budget
	if nilBudget.AddBytes(1) != nil || nilBudget.AddElems(1) != nil ||
		nilBudget.Bytes() != 0 || nilBudget.Elems() != 0 {
		t.Fatal("nil budget is not a no-op")
	}
	nilBudget.Reset()
}

func TestBudgetHelpers(t *testing.T) {
	bs := make([]byte, 4)
	b := binco.NewBudget(4, 1)
	if err := binco.CheckLengthBudget(bs, 0, 4, b); err != nil {
		t.Fatalf("CheckLengthBudget: %v", err)
	}
	if err := binco.CheckLengthBudget(bs, 0, 5, b); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("CheckLengthBudget short = %v", err)
	}
	if err := binco.CheckLengthBudget(bs, 0, -1, b); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("CheckLengthBudget negative = %v", err)
	}
	b = binco.NewBudget(0, 2)
	if err := binco.CheckLengthElemBudget(bs, 0, 2, 2, b); err != nil {
		t.Fatalf("CheckLengthElemBudget: %v", err)
	}
	if err := binco.CheckLengthElemBudget(bs, 0, 3, 2, b); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("CheckLengthElemBudget short = %v", err)
	}
	b = binco.NewBudget(0, 1)
	if err := binco.CheckLengthElemBudget(bs, 0, 2, 2, b); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("CheckLengthElemBudget over = %v", err)
	}
}

type budgetSerializer struct {
	unmarshalCalls int
	skipCalls      int
}

func (s *budgetSerializer) Marshal(v int, bs []byte) int { return varint.Int.Marshal(v, bs) }
func (s *budgetSerializer) Unmarshal(bs []byte) (int, int, error) {
	return s.UnmarshalBudget(bs, nil)
}
func (s *budgetSerializer) Size(v int) int { return varint.Int.Size(v) }
func (s *budgetSerializer) Skip(bs []byte) (int, error) {
	return s.SkipBudget(bs, nil)
}
func (s *budgetSerializer) UnmarshalBudget(bs []byte, b *binco.Budget) (int, int, error) {
	s.unmarshalCalls++
	if err := b.AddBytes(1); err != nil {
		return 0, 0, err
	}
	return varint.Int.Unmarshal(bs)
}
func (s *budgetSerializer) SkipBudget(bs []byte, b *binco.Budget) (int, error) {
	s.skipCalls++
	if err := b.AddBytes(1); err != nil {
		return 0, err
	}
	return varint.Int.Skip(bs)
}

func TestBudgetHelpersDispatch(t *testing.T) {
	buf := make([]byte, varint.Int.Size(7))
	varint.Int.Marshal(7, buf)
	bs := buf
	s := &budgetSerializer{}
	if v, n, err := binco.UnmarshalBudget(s, bs, binco.NewBudget(1, 0)); err != nil || v != 7 || n != len(bs) {
		t.Fatalf("UnmarshalBudget = (%d, %d, %v)", v, n, err)
	}
	if s.unmarshalCalls != 1 {
		t.Fatalf("UnmarshalBudget calls = %d", s.unmarshalCalls)
	}
	if _, err := binco.SkipBudget(s, bs, binco.NewBudget(1, 0)); err != nil || s.skipCalls != 1 {
		t.Fatalf("SkipBudget = %v, calls %d", err, s.skipCalls)
	}
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("DecodeBudget: %v", err)
	}
	if _, _, err := binco.UnmarshalBudget(varint.Int, bs, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("fallback UnmarshalBudget: %v", err)
	}
	if _, err := binco.SkipBudget(varint.Int, bs, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("fallback SkipBudget: %v", err)
	}
	if _, _, err := binco.UnmarshalBudget(s, bs, binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("budget without byte limit: %v", err)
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
	bs := binco.Encode(values.String, "hi")
	bs = append(bs, 0xff)

	// Decode keeps ignoring trailing bytes, which is the documented behaviour.
	if v, err := binco.Decode(values.String, bs); err != nil || v != "hi" {
		t.Fatalf("Decode = (%q, %v)", v, err)
	}
	if _, err := binco.DecodeExact(values.String, bs); !errors.Is(err, binco.ErrTrailingBytes) {
		t.Fatalf("DecodeExact returned %v, want ErrTrailingBytes", err)
	}
	exact := binco.Encode(varint.Int, 300)
	if v, err := binco.DecodeExact(varint.Int, exact); err != nil || v != 300 {
		t.Fatalf("DecodeExact of an exact payload = (%d, %v)", v, err)
	}
}

// TestDecodeExactReportsDecodeErrors checks that a decode failure wins over the
// trailing-bytes check: the caller needs the real cause.
func TestDecodeExactReportsDecodeErrors(t *testing.T) {
	// A string that declares five bytes and carries one.
	if _, err := binco.DecodeExact(values.String, []byte{5, 'a'}); !errors.Is(err, binco.ErrTruncated) {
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

// TestStreamBytesAreLittleEndianOnEveryHost checks that the encoders do not depend
// on the host byte order: these are the bytes on a little-endian and on a
// big-endian machine alike.
func TestStreamBytesAreLittleEndianOnEveryHost(t *testing.T) {
	cases := []struct {
		name string
		got  []byte
		want []byte
	}{
		{"scalar.Uint16", binco.Encode(scalar.Uint16, 0x1234), []byte{0x34, 0x12}},
		{"scalar.Uint32", binco.Encode(scalar.Uint32, 0x01020304), []byte{0x04, 0x03, 0x02, 0x01}},
		{"scalar.Uint64", binco.Encode(scalar.Uint64, 0x0102030405060708), []byte{8, 7, 6, 5, 4, 3, 2, 1}},
		{"scalar.Float64", binco.Encode(scalar.Float64, 1.0), []byte{0, 0, 0, 0, 0, 0, 0xF0, 0x3F}},
	}
	for _, tc := range cases {
		if !bytes.Equal(tc.got, tc.want) {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

// littleEndianInt32 returns the stream form of one int32, independent of the host.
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

	if got := binco.Encode(values.NewSliceSerializer[int32](scalar.Int32, nil), vals); !bytes.Equal(got, want) {
		t.Fatalf("buffer slice = %v, want %v", got, want)
	}

	var buf [64]byte
	w := stream.NewSliceWriter(buf[:])
	n, err := svalues.NewSliceSerializer[int32](sscalar.Int32, nil).Marshal(vals, w)
	if err != nil {
		t.Fatalf("stream Marshal: %v", err)
	}
	if got := buf[:n]; !bytes.Equal(got, want) {
		t.Fatalf("stream slice = %v, want %v", got, want)
	}

	back, err := binco.Decode(values.NewSliceSerializer[int32](scalar.Int32, nil), want)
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
	got := binco.Encode(values.NewSliceSerializer[int32](scalar.Int32, nil), []int32{})
	if !bytes.Equal(got, []byte{0}) {
		t.Fatalf("empty slice = %v, want [0]", got)
	}
	back, err := binco.Decode(values.NewSliceSerializer[int32](scalar.Int32, nil), got)
	if err != nil || back == nil || len(back) != 0 {
		t.Fatalf("empty slice round trip = (%v, %v), want an empty non-nil slice", back, err)
	}
}

// TestFixedWidthGuardFollowsTheHost checks the gate on the bulk path: it is open
// exactly on a little-endian host, for a raw little-endian codec whose width
// matches the element type.
func TestFixedWidthGuardFollowsTheHost(t *testing.T) {
	width, ok := binco.FixedWidthOf[int32](scalar.Int32)
	if ok != binco.HostLittleEndian {
		t.Fatalf("binco.FixedWidthOf(scalar.Int32) ok = %v, want %v", ok, binco.HostLittleEndian)
	}
	if ok && width != 4 {
		t.Fatalf("binco.FixedWidthOf(scalar.Int32) width = %d, want 4", width)
	}
	if _, ok := binco.FixedWidthOf[int32](varint.Int32); ok {
		t.Fatal("binco.FixedWidthOf accepted a varint codec")
	}
	if _, ok := binco.FixedWidthOf[int64](scalar.Int32); ok {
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
		{"byte", 1, func() (int, bool) { return binco.FixedWidthOf[byte](scalar.Byte) }},
		{"int32", 4, func() (int, bool) { return binco.FixedWidthOf[int32](scalar.Int32) }},
		{"uint64", 8, func() (int, bool) { return binco.FixedWidthOf[uint64](scalar.Uint64) }},
		{"float64", 8, func() (int, bool) { return binco.FixedWidthOf[float64](scalar.Float64) }},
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
	codec := values.NewArraySerializer[[3]int32, int32](scalar.Int32, nil)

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
// mips64). It proves the three things the stream format promises there: the host
// is detected as big-endian, the bulk memory copy is disabled, and every codec
// still writes little-endian bytes.
func TestBigEndianHost(t *testing.T) {
	if binco.HostLittleEndian {
		t.Skip("big-endian only")
	}
	if width, ok := binco.FixedWidthOf[int32](scalar.Int32); ok {
		t.Fatalf("the bulk path is enabled on a big-endian host (width %d)", width)
	}
	if got, want := binco.Encode(scalar.Uint32, 0x01020304), []byte{0x04, 0x03, 0x02, 0x01}; !bytes.Equal(got, want) {
		t.Fatalf("scalar.Uint32 = %v, want %v", got, want)
	}

	vals := []int32{1, -2, 3}
	want := []byte{3}
	for _, v := range vals {
		want = append(want, littleEndianInt32(v)...)
	}
	got := binco.Encode(values.NewSliceSerializer[int32](scalar.Int32, nil), vals)
	if !bytes.Equal(got, want) {
		t.Fatalf("slice = %v, want %v", got, want)
	}
	back, err := binco.Decode(values.NewSliceSerializer[int32](scalar.Int32, nil), got)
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
		{"varint.Int", func() { varint.Int.Marshal(300, nil) }},
		{"scalar.Int64", func() { scalar.Int64.Marshal(1, nil) }},
		{"values.Bool", func() { values.Bool.Marshal(true, nil) }},
		{"values.String", func() { values.String.Marshal("abcd", make([]byte, 2)) }},
		{"values.ByteSlice", func() { values.ByteSlice.Marshal([]byte{1, 2}, make([]byte, 1)) }},
		{"values.Slice", func() {
			values.NewSliceSerializer(varint.Int, nil).Marshal([]int{1, 2, 3}, make([]byte, 2))
		}},
		{"values.Map", func() {
			values.NewMapSerializer(varint.Int, varint.Int, nil).Marshal(map[int]int{1: 1}, nil)
		}},
		{"values.Ptr", func() {
			v := 1
			values.NewPtrSerializer(varint.Int).Marshal(&v, nil)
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

func (m marshaller) MarshalBinco(bs []byte) (n int) { return varint.Int.Marshal(m.v, bs) }
func (m marshaller) SizeBinco() (size int)          { return varint.Int.Size(m.v) }

type marshallerTyped struct{ typ binco.Type }

func (m marshallerTyped) MarshalTypedBinco(bs []byte) (n int) {
	n = varint.PositiveInt.Marshal(len(m.typ), bs)
	return n + copy(bs[n:], m.typ)
}
func (m marshallerTyped) SizeTypedBinco() (size int) {
	return varint.PositiveInt.Size(len(m.typ)) + len(m.typ)
}

func TestEncodeDecode(t *testing.T) {
	v := 300
	bs := binco.Encode(varint.Int, v)
	if got, want := len(bs), varint.Int.Size(v); got != want {
		t.Fatalf("Encode allocated %d bytes, want %d", got, want)
	}
	got, err := binco.Decode(varint.Int, bs)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != v {
		t.Fatalf("Decode returned %d, want %d", got, v)
	}
	if _, err = binco.Decode(varint.Int, nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Decode of empty input returned %v, want ErrTruncated", err)
	}
}

func TestMarshal(t *testing.T) {
	bs := binco.Marshal(marshaller{v: 5})
	want := binco.Encode(varint.Int, 5)
	if string(bs) != string(want) {
		t.Fatalf("Marshal returned %v, want %v", bs, want)
	}
	bs = binco.MarshalTyped(marshallerTyped{typ: binco.Type{0x03}})
	if len(bs) != 2 || bs[0] != 1 || bs[1] != 3 {
		t.Fatalf("MarshalTyped returned %v", bs)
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
	unexpected := binco.NewUnexpectedTypeError(binco.Type{0x07})
	if !unexpected.TypeID().Equal(binco.Type{0x07}) {
		t.Fatalf("unexpected type %v", unexpected.TypeID())
	}
	if got, want := unexpected.Error(), "binco: unexpected type 0x07"; got != want {
		t.Fatalf("unexpected error text %q, want %q", got, want)
	}
	wrong := binco.NewWrongTypeError(binco.Type{0x01}, binco.Type{0x02})
	if !wrong.Expected().Equal(binco.Type{0x01}) || !wrong.Actual().Equal(binco.Type{0x02}) {
		t.Fatalf("wrong type expected/actual %v/%v", wrong.Expected(), wrong.Actual())
	}
	if got, want := wrong.Error(), "binco: wrong type, expected 0x01, got 0x02"; got != want {
		t.Fatalf("unexpected error text %q, want %q", got, want)
	}
}

// TestGoldenVectors pins the bytes of the primitive codecs. The format is a
// compatibility surface, so a change to any of these vectors is a stream-format
// change and must be deliberate.
func TestGoldenVectors(t *testing.T) {
	vectors := []struct {
		name string
		fn   func() []byte
		want []byte
	}{
		{"varint 0", func() []byte { return binco.Encode(varint.Uint64, 0) }, []byte{0x00}},
		{"varint 1", func() []byte { return binco.Encode(varint.Uint64, 1) }, []byte{0x01}},
		{"varint 127", func() []byte { return binco.Encode(varint.Uint64, 127) }, []byte{0x7f}},
		{"varint 128", func() []byte { return binco.Encode(varint.Uint64, 128) }, []byte{0x80, 0x01}},
		{"varint 300", func() []byte { return binco.Encode(varint.Uint64, 300) }, []byte{0xac, 0x02}},
		{"varint max", func() []byte {
			return binco.Encode(varint.Uint64, ^uint64(0))
		}, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
		{"zigzag -1", func() []byte { return binco.Encode(varint.Int64, -1) }, []byte{0x01}},
		{"zigzag -2", func() []byte { return binco.Encode(varint.Int64, -2) }, []byte{0x03}},
		{"zigzag 1", func() []byte { return binco.Encode(varint.Int64, 1) }, []byte{0x02}},
		{"scalar uint32", func() []byte { return binco.Encode(scalar.Uint32, 0x01020304) },
			[]byte{0x04, 0x03, 0x02, 0x01}},
		{"scalar int32 -1", func() []byte { return binco.Encode(scalar.Int32, -1) },
			[]byte{0xff, 0xff, 0xff, 0xff}},
		{"scalar uint16", func() []byte { return binco.Encode(scalar.Uint16, 0x0102) },
			[]byte{0x02, 0x01}},
	}
	for _, tc := range vectors {
		if got := tc.fn(); !bytes.Equal(got, tc.want) {
			t.Fatalf("%s = %x, want %x", tc.name, got, tc.want)
		}
	}
}
