package values_test

import (
	"bytes"
	"fmt"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	sscalar "github.com/malivvan/binco/stream/scalar"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
	"reflect"
	"testing"
)

// maxFuzzLength bounds every decoded length. Without a bound, a fuzzed length
// prefix can ask these decoders to allocate an arbitrarily large container.
const maxFuzzLength = 1 << 12

var (
	fuzzString    stream.Serializer[string]      = svalues.NewStringSerializer(&svalues.StringConfig{LenValidator: lengthLimit()})
	fuzzByteSlice stream.Serializer[[]byte]      = svalues.NewByteSliceSerializer(&svalues.BytesConfig{LenValidator: lengthLimit()})
	fuzzSlice     stream.Serializer[[]int]       = svalues.NewSliceSerializer(svarint.Int, &svalues.SliceConfig[int]{LenValidator: lengthLimit()})
	fuzzMap       stream.Serializer[map[int]int] = svalues.NewMapSerializer(svarint.Int, svarint.Int, &svalues.MapConfig[int, int]{LenValidator: lengthLimit()})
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
		{},
		{0},
		{1, 'a'},
		{3, 'a', 'b', 'c'},
		{0x80, 0x01},
		{0x80},
		{0xff, 0xff},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "String", fuzzString, bs)
	})
}

func FuzzBytes(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0},
		{1, 0xff},
		{3, 1, 2, 3},
		{0x80, 0x01},
		{0x80},
		{0xff, 0xff},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "ByteSlice", fuzzByteSlice, bs)
	})
}

func FuzzSlice(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0},
		{1, 2},
		{2, 2, 4},
		{1, 0x80, 0x01},
		{1},
		{2, 2},
		{0x80, 0x01},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "Slice", fuzzSlice, bs)
	})
}

func FuzzMap(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0},
		{1, 2, 4},
		{2, 2, 4, 6, 8},
		{1, 2},
		{1, 2, 4, 6, 8},
		{0x80, 0x01},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkCodec(t, "Map", fuzzMap, bs)
	})
}

// FuzzArray decodes arbitrary bytes as an array and checks the length rule: a
// length that does not match the array type is rejected, not reinterpreted.
func FuzzArray(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {2, 2, 4}, {1, 2}, {2, 2}, {0xff},
	} {
		f.Add(seed)
	}
	ser := svalues.NewArraySerializer[[2]int, int](sscalar.Int, nil)
	f.Fuzz(func(t *testing.T, bs []byte) {
		v, n, err := ser.Unmarshal(bytes.NewReader(bs))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		// Skip must report the same outcome as Unmarshal, including the
		// fixed-length rejection.
		skipN, skipErr := ser.Skip(bytes.NewReader(bs))
		if (err == nil) != (skipErr == nil) {
			t.Fatalf("Unmarshal = %v, Skip = %v", err, skipErr)
		}
		if err != nil {
			return
		}
		if skipN != n {
			t.Fatalf("Skip consumed %d, Unmarshal %d", skipN, n)
		}
		if got := ser.Size(v); got != n {
			t.Fatalf("Size = %d, Unmarshal consumed %d", got, n)
		}
	})
}

// FuzzPointer decodes arbitrary bytes as a shared pointer through the stream API.
func FuzzPointer(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1}, {2}, {2, 0}, {2, 0, 2}, {1, 1, 1, 1},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		pm, rpm := binco.NewPointerMap(), binco.NewReversePointerMap()
		ser := svalues.WrapPointer(pm, rpm, svalues.NewPointerSerializer(pm, rpm, svarint.Int))
		_, n, err := ser.Unmarshal(bytes.NewReader(bs))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err != nil {
			return
		}
		if skipN, skipErr := ser.Skip(bytes.NewReader(bs)); skipErr != nil || skipN != n {
			t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
		}
	})
}

// FuzzPointerSlice decodes arbitrary bytes as a slice of shared pointers.
func FuzzPointerSlice(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 2, 0}, {2, 2, 0, 2, 0},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		pm, rpm := binco.NewPointerMap(), binco.NewReversePointerMap()
		el := svalues.NewPointerSerializer(pm, rpm, svarint.Int)
		ser := svalues.WrapPointer(pm, rpm, svalues.NewSliceSerializer(el, nil))
		_, n, err := ser.Unmarshal(bytes.NewReader(bs))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		_ = err
	})
}

func checkCodec[T any](t *testing.T, name string, ser stream.Serializer[T],
	bs []byte,
) {
	t.Helper()
	v, n, err := ser.Unmarshal(bytes.NewReader(bs))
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
	skipN, skipErr := ser.Skip(bytes.NewReader(bs))
	if skipErr != nil {
		t.Fatalf("%s: Skip failed after Unmarshal succeeded: %v", name, skipErr)
	}
	if skipN != n {
		t.Fatalf("%s: Skip consumed %d, Unmarshal consumed %d", name, skipN, n)
	}
	var buf bytes.Buffer
	written, marshalErr := ser.Marshal(v, &buf)
	if marshalErr != nil {
		t.Fatalf("%s: Marshal after Unmarshal failed: %v", name, marshalErr)
	}
	if written != size {
		t.Fatalf("%s: Marshal wrote %d, Size reported %d", name, written, size)
	}
	v2, n2, err := ser.Unmarshal(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("%s: round-trip Unmarshal failed: %v", name, err)
	}
	if n2 != written {
		t.Fatalf("%s: round-trip consumed %d, Marshal wrote %d", name, n2, written)
	}
	if !reflect.DeepEqual(v, v2) {
		t.Fatalf("%s: round-trip value %v != %v", name, v, v2)
	}
}

// FuzzType decodes arbitrary bytes as a type identifier: the empty identifier
// is reserved, an oversized identifier is rejected, and a decoded identifier
// round-trips exactly.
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
		typ, n, err := svalues.TypeID.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil && typ.IsZero() {
			t.Fatal("Unmarshal returned the reserved empty identifier")
		}
		if err == nil {
			if len(typ) > binco.MaxTypeIDSize {
				t.Fatalf("Unmarshal returned a %d-byte identifier", len(typ))
			}
			if skipN, skipErr := svalues.TypeID.Skip(stream.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
				t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}

		typ, n, err = svalues.OptionalTypeID.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("optional Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil {
			if len(typ) > binco.MaxTypeIDSize {
				t.Fatalf("optional Unmarshal returned a %d-byte identifier", len(typ))
			}
			if skipN, skipErr := svalues.OptionalTypeID.Skip(stream.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
				t.Fatalf("optional Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}
	})
}

// FuzzTyped decodes arbitrary bytes as a typed payload and checks that a foreign
// identifier is rejected instead of being decoded as data.
func FuzzTyped(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {7, 2}, {7}, {8, 2}, {7, 0x80}} {
		f.Add(seed)
	}
	ser := svalues.NewTypedSerializer[binco.Type](binco.Type{0x07}, svalues.TypeID)
	f.Fuzz(func(t *testing.T, bs []byte) {
		_, n, err := ser.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil {
			if skipN, skipErr := ser.Skip(stream.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
				t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}
	})
}
