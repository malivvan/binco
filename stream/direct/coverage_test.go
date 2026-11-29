package direct_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	arropts "github.com/malivvan/binco/stream/config/array"
	stropts "github.com/malivvan/binco/stream/config/string"
	"github.com/malivvan/binco/stream/direct"
	"github.com/malivvan/binco/stream/varint"
)

// TestFixedWidth checks the bulk-path width every streaming scalar and timestamp
// codec reports.
func TestFixedWidth(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.FixedWidth
		want int
	}{
		{"Byte", direct.Byte, 1},
		{"Uint8", direct.Uint8, 1},
		{"Uint16", direct.Uint16, 2},
		{"Uint32", direct.Uint32, 4},
		{"Uint64", direct.Uint64, 8},
		{"Uint", direct.Uint, 8},
		{"Int8", direct.Int8, 1},
		{"Int16", direct.Int16, 2},
		{"Int32", direct.Int32, 4},
		{"Int64", direct.Int64, 8},
		{"Int", direct.Int, 8},
		{"TimeUnix", direct.TimeUnix, 8},
		{"TimeUnixMilli", direct.TimeUnixMilli, 8},
		{"TimeUnixMicro", direct.TimeUnixMicro, 8},
		{"TimeUnixNano", direct.TimeUnixNano, 8},
		{"TimeUnixUTC", direct.TimeUnixUTC, 8},
		{"TimeUnixMilliUTC", direct.TimeUnixMilliUTC, 8},
		{"TimeUnixMicroUTC", direct.TimeUnixMicroUTC, 8},
		{"TimeUnixNanoUTC", direct.TimeUnixNanoUTC, 8},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.s.FixedWidth(); got != tc.want {
				t.Fatalf("FixedWidth() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestArraySerializerRejectsMismatchedTypes checks the construction-time type
// check: a non-array and an array of the wrong element type both panic.
func TestArraySerializerRejectsMismatchedTypes(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"not an array", func() { direct.NewArraySerializer[int, int](varint.Int) }},
		{"wrong element", func() { direct.NewArraySerializer[[2]int, string](direct.String) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, binco.ErrWrongArrayType) {
					t.Fatalf("panic value %v, want ErrWrongArrayType", err)
				}
			}()
			tc.call()
		})
	}
}

// TestArrayUnmarshalErrors covers the array decoder's early returns.
func TestArrayUnmarshalErrors(t *testing.T) {
	arrays := direct.NewArraySerializer[[2]int, int](varint.Int)
	if _, _, err := arrays.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("Unmarshal of an empty stream = %v, want io.EOF", err)
	}

	// A signed length codec can produce a negative length.
	signed := direct.NewArraySerializer[[2]int, int](varint.Int,
		arropts.WithLenSerializer[int](varint.Int))
	if _, _, err := signed.Unmarshal(bytes.NewReader([]byte{1})); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}

	// The built-in validator rejects a length that does not match the type.
	if _, _, err := arrays.Unmarshal(bytes.NewReader([]byte{1})); !errors.Is(err, binco.ErrWrongLength) {
		t.Fatalf("Unmarshal of a shorter array = %v, want ErrWrongLength", err)
	}

	// A matching length with no element bytes reports the element error.
	if _, _, err := arrays.Unmarshal(bytes.NewReader([]byte{2})); err == nil {
		t.Fatal("Unmarshal of a length without elements returned nil")
	}
}

// TestCheckedTextReportsAnEmptyStream checks the validating string codec's error
// return for an empty input and for a negative length.
//
// The streaming tree has no zero-copy byte slice codec: a stream cannot hand out
// a view of bytes it has not read yet.
func TestCheckedTextReportsAnEmptyStream(t *testing.T) {
	never := binco.ValidatorFn[int](func(int) error { return nil })
	text := direct.NewStringSerializer(stropts.WithLenValidator(never))
	if _, _, err := text.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("checked string Unmarshal of an empty stream = %v, want io.EOF", err)
	}

	negativeText := direct.NewStringSerializer(stropts.WithLenSerializer(varint.Int),
		stropts.WithLenValidator(never))
	if _, _, err := negativeText.Unmarshal(bytes.NewReader([]byte{1})); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("checked string Unmarshal of a negative length = %v, want ErrNegativeLength", err)
	}

	// A body that never arrives is unexpected EOF.
	if _, _, err := text.Unmarshal(bytes.NewReader([]byte{5})); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("checked string Unmarshal of a truncated body = %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestDirectStreamBudget(t *testing.T) {
	var buf bytes.Buffer
	if _, err := stream.Encode(direct.String, &buf, "hello"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(direct.String, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("string UnmarshalBudget: %v", err)
	}
	if _, err := stream.SkipBudget(direct.String, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("string SkipBudget: %v", err)
	}
	checked := direct.NewStringSerializer(stropts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, _, err := stream.UnmarshalBudget(checked, stream.NewReader(bytes.NewReader(buf.Bytes())), binco.NewBudget(5, 0)); err != nil {
		t.Fatalf("checked string UnmarshalBudget: %v", err)
	}
	var abuf bytes.Buffer
	arr := direct.NewArraySerializer[[2]int, int](varint.Int)
	if _, err := stream.Encode(arr, &abuf, [2]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stream.UnmarshalBudget(arr, stream.NewReader(bytes.NewReader(abuf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array UnmarshalBudget: %v", err)
	}
	if _, err := stream.SkipBudget(arr, stream.NewReader(bytes.NewReader(abuf.Bytes())), binco.NewBudget(0, 2)); err != nil {
		t.Fatalf("array SkipBudget: %v", err)
	}
}
