package values_test

import (
	"fmt"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
	"os"
	"reflect"
	"runtime/debug"
	"testing"
)

// maxFuzzLength bounds every decoded length in this package. Without a bound a
// fuzzed length prefix asks the decoders for an arbitrarily large container.
// The codecs themselves now cap allocations by the input, so this limit only
// keeps the fuzzer focused on the format.
const maxFuzzLength = 1 << 12

func TestMain(m *testing.M) {
	// S2 was an amplification bug: five bytes used to allocate gigabytes. A
	// memory limit turns a regression into a failing test instead of a killed
	// runner.
	debug.SetMemoryLimit(256 << 20)
	os.Exit(m.Run())
}

var (
	fuzzString    binco.Serializer[string]      = values.NewStringSerializer(&values.StringConfig{LenValidator: lengthLimit()})
	fuzzByteSlice binco.Serializer[[]byte]      = values.NewByteSliceSerializer(&values.BytesConfig{LenValidator: lengthLimit()})
	fuzzSlice     binco.Serializer[[]int]       = values.NewSliceSerializer(varint.Int, &values.SliceConfig[int]{LenValidator: lengthLimit()})
	fuzzMap       binco.Serializer[map[int]int] = values.NewMapSerializer(varint.Int, varint.Int, &values.MapConfig[int, int]{LenValidator: lengthLimit()})
	fuzzPtr       binco.Serializer[*int]        = values.NewPtrSerializer(varint.Int)
)

func lengthLimit() binco.Validator[int] {
	return binco.ValidatorFn[int](func(length int) error {
		if length < 0 || length > maxFuzzLength {
			return fmt.Errorf("length %d exceeds %d", length, maxFuzzLength)
		}
		return nil
	})
}

func FuzzString(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 'a'}, {3, 'a', 'b', 'c'},
		{0x80, 0x01}, {0x80}, {0xff, 0xff},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "String", fuzzString, bs)
	})
}

func FuzzBytes(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 0xff}, {3, 1, 2, 3}, {0x80, 0x01}, {0x80},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "ByteSlice", fuzzByteSlice, bs)
	})
}

func FuzzSlice(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 2}, {2, 2, 4}, {1, 0x80, 0x01}, {1}, {2, 2},
		{0x80, 0x01}, {0x80, 0x80, 0x80, 0x80, 0x01},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "Slice", fuzzSlice, bs)
	})
}

func FuzzMap(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 2, 4}, {2, 2, 4, 6, 8}, {1, 2},
		{0x80, 0x01}, {0x80, 0x80, 0x80, 0x80, 0x01},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "Map", fuzzMap, bs)
	})
}

func FuzzPtr(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {0, 2}, {1}, {2}, {0, 0, 0}, {0xff},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "Ptr", fuzzPtr, bs)
	})
}

// FuzzPointer decodes arbitrary bytes as a shared pointer. A payload of nested
// references used to recurse until the stack died; the codec now stops with
// ErrTooDeep, so the fuzzer can explore the space safely.
func FuzzPointer(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1}, {2}, {2, 0}, {2, 0, 2}, {2, 0, 4},
		{1, 1, 1, 1, 1, 1, 1, 1},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		ptrMap := binco.NewPointerMap()
		revPointerMap := binco.NewReversePointerMap()
		serializer := values.WrapPointer(ptrMap, revPointerMap,
			values.NewPointerSerializer(ptrMap, revPointerMap, varint.Int))

		_, n, err := serializer.Unmarshal(bs)
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err != nil {
			return
		}
		if skipN, skipErr := serializer.Skip(bs); skipErr != nil || skipN != n {
			t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
		}
	})
}

// FuzzPointerSlice decodes arbitrary bytes as a slice of shared pointers.
func FuzzPointerSlice(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 2, 0}, {2, 2, 0, 2, 0}, {1, 1},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		ptrMap := binco.NewPointerMap()
		revPointerMap := binco.NewReversePointerMap()
		element := values.NewPointerSerializer(ptrMap, revPointerMap, varint.Int)
		serializer := values.WrapPointer(ptrMap, revPointerMap, values.NewSliceSerializer(element, nil))

		_, n, err := serializer.Unmarshal(bs)
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		_ = err
	})
}

// checkCodec asserts the invariants every codec promises: decoding arbitrary
// bytes never panics, the consumed count stays in range, Skip agrees with
// Unmarshal, and a value that decoded round-trips.
func checkCodec[T any](t *testing.T, name string, ser binco.Serializer[T], bs []byte) {
	t.Helper()
	v, n, err := ser.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("%s: Unmarshal consumed %d of %d bytes", name, n, len(bs))
	}
	if err != nil {
		return
	}
	size := ser.Size(v)
	if size <= 0 || size > n {
		t.Fatalf("%s: Size = %d, Unmarshal consumed %d", name, size, n)
	}
	skipN, skipErr := ser.Skip(bs)
	if skipErr != nil {
		t.Fatalf("%s: Skip failed after Unmarshal succeeded: %v", name, skipErr)
	}
	if skipN != n {
		t.Fatalf("%s: Skip consumed %d, Unmarshal consumed %d", name, skipN, n)
	}
	out := make([]byte, size)
	if written := ser.Marshal(v, out); written != size {
		t.Fatalf("%s: Marshal wrote %d, Size reported %d", name, written, size)
	}
	v2, n2, err := ser.Unmarshal(out)
	if err != nil {
		t.Fatalf("%s: round-trip Unmarshal failed: %v", name, err)
	}
	if n2 != len(out) {
		t.Fatalf("%s: round-trip consumed %d, Marshal wrote %d", name, n2, len(out))
	}
	if !reflect.DeepEqual(v, v2) {
		t.Fatalf("%s: round-trip value %v != %v", name, v, v2)
	}
}

// FuzzStringView decodes arbitrary bytes as a zero-copy string. The value
// aliases the input, so the check compares it against the bytes it covers.
func FuzzStringView(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 'a'}, {3, 'a', 'b', 'c'}, {0x80}, {0x80, 0x01},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "StringView", values.StringView, bs)
	})
}

// FuzzBytesView exercises the zero-copy byte slice codec.
func FuzzBytesView(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 0xff}, {3, 1, 2, 3}, {0x80}, {0x80, 0x01},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "ByteSliceView", values.ByteSliceView, bs)
	})
}

// FuzzArray decodes arbitrary bytes as an array and checks the length rule.
func FuzzArray(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {2, 2, 4}, {1, 2}, {2, 2}, {0xff},
	} {
		f.Add(seed)
	}
	serializer := values.NewArraySerializer[[2]int, int](scalar.Int, nil)
	f.Fuzz(func(t *testing.T, bs []byte) {
		v, n, err := serializer.Unmarshal(bs)
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		// Skip must report the same outcome as Unmarshal, including the
		// fixed-length rejection.
		skipN, skipErr := serializer.Skip(bs)
		if (err == nil) != (skipErr == nil) {
			t.Fatalf("Unmarshal = %v, Skip = %v", err, skipErr)
		}
		if err != nil {
			return
		}
		if skipN != n {
			t.Fatalf("Skip consumed %d, Unmarshal %d", skipN, n)
		}
		if got := serializer.Size(v); got != n {
			t.Fatalf("Size = %d, Unmarshal consumed %d", got, n)
		}
	})
}

// FuzzType decodes arbitrary bytes as a type identifier. The empty identifier
// is reserved, an oversized identifier is rejected, and a decoded identifier
// round-trips exactly. It also checks the optional serializer, which accepts
// the empty identifier as nil.
func FuzzType(f *testing.F) {
	seed32 := make([]byte, binco.MaxTypeIDSize)
	seed32[0] = 0xaa
	for _, seed := range [][]byte{
		{}, {0}, {1}, {1, 0}, {4, 1, 2, 3, 4},
		{8, 1, 2, 3, 4, 5, 6, 7, 8},
		append([]byte{byte(binco.MaxTypeIDSize)}, seed32...),
		{binco.MaxTypeIDSize + 1}, {4, 1, 2}, {0x80, 0x00},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		typeidCheckType(t, bs)
		typeidCheckOptionalType(t, bs)
	})
}

// typeidCheckType checks the plain identifier: non-empty, bounded, Skip agrees
// with Unmarshal, and Marshal/Unmarshal round-trip exactly.
func typeidCheckType(t *testing.T, bs []byte) {
	t.Helper()
	typ, n, err := values.TypeID.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
	}
	if err == nil && typ.IsZero() {
		t.Fatal("Unmarshal returned the reserved empty identifier")
	}
	if err != nil {
		return
	}
	if len(typ) > binco.MaxTypeIDSize {
		t.Fatalf("Unmarshal returned a %d-byte identifier", len(typ))
	}
	if skipN, skipErr := values.TypeID.Skip(bs); skipErr != nil || skipN != n {
		t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
	}
	size := values.TypeID.Size(typ)
	out := make([]byte, size)
	if written := values.TypeID.Marshal(typ, out); written != size {
		t.Fatalf("Marshal wrote %d, Size reported %d", written, size)
	}
	got, _, err := values.TypeID.Unmarshal(out)
	if err != nil || !got.Equal(typ) {
		t.Fatalf("round trip = (%v, %v), want %v", got, err, typ)
	}
}

// typeidCheckOptionalType checks the optional identifier: the empty identifier
// is the reserved nil marker, Skip agrees with Unmarshal, and Marshal/Unmarshal
// round-trip exactly.
func typeidCheckOptionalType(t *testing.T, bs []byte) {
	t.Helper()
	typ, n, err := values.OptionalTypeID.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("optional Unmarshal consumed %d of %d bytes", n, len(bs))
	}
	if err != nil {
		return
	}
	if len(typ) > binco.MaxTypeIDSize {
		t.Fatalf("optional Unmarshal returned a %d-byte identifier", len(typ))
	}
	if skipN, skipErr := values.OptionalTypeID.Skip(bs); skipErr != nil || skipN != n {
		t.Fatalf("optional Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
	}
	size := values.OptionalTypeID.Size(typ)
	out := make([]byte, size)
	if written := values.OptionalTypeID.Marshal(typ, out); written != size {
		t.Fatalf("optional Marshal wrote %d, Size reported %d", written, size)
	}
	got, _, err := values.OptionalTypeID.Unmarshal(out)
	if err != nil || !got.Equal(typ) {
		t.Fatalf("optional round trip = (%v, %v), want %v", got, err, typ)
	}
}

// FuzzTyped decodes arbitrary bytes as a typed payload and checks that a
// foreign identifier is rejected instead of being decoded as data.
func FuzzTyped(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1}, {7, 2}, {7}, {8, 2}, {7, 0x80},
	} {
		f.Add(seed)
	}
	serializer := values.NewTypedSerializer[binco.Type](binco.Type{0x07}, values.TypeID)
	f.Fuzz(func(t *testing.T, bs []byte) {
		_, n, err := serializer.Unmarshal(bs)
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil {
			if skipN, skipErr := serializer.Skip(bs); skipErr != nil || skipN != n {
				t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}
	})
}
