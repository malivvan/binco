package wire_test

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/direct"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/typeid"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
	"github.com/malivvan/binco/wire"
	wdirect "github.com/malivvan/binco/wire/direct"
	wscalar "github.com/malivvan/binco/wire/scalar"
	wtypeid "github.com/malivvan/binco/wire/typeid"
	wvalues "github.com/malivvan/binco/wire/values"
	wvarint "github.com/malivvan/binco/wire/varint"
)

// The buffer packages and wire implement the same format twice (D3). These
// vectors run one set of values through both sides in both directions: a
// buffer payload must decode with the wire codec, a wire payload must
// decode with the buffer codec, and the bytes must be identical. Any drift
// between the implementations turns into a failure here instead of a corrupted
// wire in production.
func TestGoldenVectorsCrossTheImplementations(t *testing.T) {
	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)

	tests := []struct {
		name string
		// buffer encodes v; wire encodes the same v.
		buffer func() []byte
		wire   func() []byte
		// decodeBuffer decodes with the wire codec from buffer bytes.
		decodeWire func(bs []byte) error
		// decodeBuffer decodes with the buffer codec from wire bytes.
		decodeBuffer func(bs []byte) error
	}{
		{
			name:         "int",
			buffer:       func() []byte { return binco.Encode(varint.Int, 300) },
			wire:         func() []byte { return wireBytes(t, wvarint.Int, 300) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wvarint.Int, bs, 300) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, varint.Int, bs, 300) },
		},
		{
			name:         "uint64",
			buffer:       func() []byte { return binco.Encode(varint.Uint64, 1<<40) },
			wire:         func() []byte { return wireBytes(t, wvarint.Uint64, uint64(1<<40)) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wvarint.Uint64, bs, uint64(1<<40)) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, varint.Uint64, bs, uint64(1<<40)) },
		},
		{
			name:         "scalar int32",
			buffer:       func() []byte { return binco.Encode(scalar.Int32, -12345) },
			wire:         func() []byte { return wireBytes(t, wscalar.Int32, int32(-12345)) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wscalar.Int32, bs, int32(-12345)) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, scalar.Int32, bs, int32(-12345)) },
		},
		{
			name:         "float64",
			buffer:       func() []byte { return binco.Encode(scalar.Float64, 1.5) },
			wire:         func() []byte { return wireBytes(t, wscalar.Float64, 1.5) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wscalar.Float64, bs, 1.5) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, scalar.Float64, bs, 1.5) },
		},
		{
			name:         "time",
			buffer:       func() []byte { return binco.Encode(scalar.TimeUnixUTC, ts) },
			wire:         func() []byte { return wireBytes(t, wscalar.TimeUnixUTC, ts) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wscalar.TimeUnixUTC, bs, ts) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, scalar.TimeUnixUTC, bs, ts) },
		},
		{
			name:         "bool",
			buffer:       func() []byte { return binco.Encode(values.Bool, true) },
			wire:         func() []byte { return wireBytes(t, wvalues.Bool, true) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wvalues.Bool, bs, true) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, values.Bool, bs, true) },
		},
		{
			name:         "string",
			buffer:       func() []byte { return binco.Encode(values.String, "hello") },
			wire:         func() []byte { return wireBytes(t, wvalues.String, "hello") },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wvalues.String, bs, "hello") },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, values.String, bs, "hello") },
		},
		{
			name:         "byte slice",
			buffer:       func() []byte { return binco.Encode(values.ByteSlice, []byte{1, 2, 3}) },
			wire:         func() []byte { return wireBytes(t, wvalues.ByteSlice, []byte{1, 2, 3}) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wvalues.ByteSlice, bs, []byte{1, 2, 3}) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, values.ByteSlice, bs, []byte{1, 2, 3}) },
		},
		{
			name: "slice",
			buffer: func() []byte {
				return binco.Encode(values.NewSliceSerializer(varint.Int), []int{1, -1, 300})
			},
			wire: func() []byte {
				return wireBytes(t, wvalues.NewSliceSerializer(wvarint.Int), []int{1, -1, 300})
			},
			decodeWire: func(bs []byte) error {
				return decodeWire(t, wvalues.NewSliceSerializer(wvarint.Int), bs, []int{1, -1, 300})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, values.NewSliceSerializer(varint.Int), bs, []int{1, -1, 300})
			},
		},
		{
			name: "sorted map",
			buffer: func() []byte {
				return binco.Encode(values.NewSortedMapSerializer(varint.Int, varint.Int),
					map[int]int{2: 20, 1: 10, 3: 30})
			},
			wire: func() []byte {
				return wireBytes(t, wvalues.NewSortedMapSerializer(wvarint.Int, wvarint.Int),
					map[int]int{2: 20, 1: 10, 3: 30})
			},
			decodeWire: func(bs []byte) error {
				return decodeWire(t, wvalues.NewSortedMapSerializer(wvarint.Int, wvarint.Int),
					bs, map[int]int{2: 20, 1: 10, 3: 30})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, values.NewSortedMapSerializer(varint.Int, varint.Int),
					bs, map[int]int{2: 20, 1: 10, 3: 30})
			},
		},
		{
			name: "typeid optional typ nil",
			buffer: func() []byte {
				return binco.Encode(typeid.OptionalTypeSerializer, binco.Type(0))
			},
			wire: func() []byte {
				return wireBytes(t, wtypeid.OptionalTypeSerializer, binco.Type(0))
			},
			decodeWire: func(bs []byte) error {
				return decodeWire(t, wtypeid.OptionalTypeSerializer, bs, binco.Type(0))
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, typeid.OptionalTypeSerializer, bs, binco.Type(0))
			},
		},
		{
			name: "typeid optional typ 300",
			buffer: func() []byte {
				return binco.Encode(typeid.OptionalTypeSerializer, binco.Type(300))
			},
			wire: func() []byte {
				return wireBytes(t, wtypeid.OptionalTypeSerializer, binco.Type(300))
			},
			decodeWire: func(bs []byte) error {
				return decodeWire(t, wtypeid.OptionalTypeSerializer, bs, binco.Type(300))
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, typeid.OptionalTypeSerializer, bs, binco.Type(300))
			},
		},
		{
			name: "array of int32",
			buffer: func() []byte {
				return binco.Encode(direct.NewArraySerializer[[3]int32, int32](scalar.Int32),
					[3]int32{1, -2, 300})
			},
			wire: func() []byte {
				return wireBytes(t, wdirect.NewArraySerializer[[3]int32, int32](wscalar.Int32),
					[3]int32{1, -2, 300})
			},
			decodeWire: func(bs []byte) error {
				return decodeWire(t, wdirect.NewArraySerializer[[3]int32, int32](wscalar.Int32),
					bs, [3]int32{1, -2, 300})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, direct.NewArraySerializer[[3]int32, int32](scalar.Int32),
					bs, [3]int32{1, -2, 300})
			},
		},
		{
			name: "pointer",
			buffer: func() []byte {
				v := int32(-7)
				return binco.Encode(values.NewPtrSerializer(scalar.Int32), &v)
			},
			wire: func() []byte {
				v := int32(-7)
				return wireBytes(t, wvalues.NewPtrSerializer(wscalar.Int32), &v)
			},
			decodeWire: func(bs []byte) error {
				v := int32(-7)
				return decodeWire(t, wvalues.NewPtrSerializer(wscalar.Int32), bs, &v)
			},
			decodeBuffer: func(bs []byte) error {
				v := int32(-7)
				return decodeBuffer(t, values.NewPtrSerializer(scalar.Int32), bs, &v)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bufferBS := tc.buffer()
			wireBS := tc.wire()
			if !bytes.Equal(bufferBS, wireBS) {
				t.Fatalf("buffer bytes %v, wire bytes %v", bufferBS, wireBS)
			}
			if err := tc.decodeWire(bufferBS); err != nil {
				t.Fatalf("decoding buffer bytes with the wire codec: %v", err)
			}
			if err := tc.decodeBuffer(wireBS); err != nil {
				t.Fatalf("decoding wire bytes with the buffer codec: %v", err)
			}
		})
	}
}

func wireBytes[T any](t *testing.T, s wire.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if _, err := wire.Encode(s, &buf, v); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return buf.Bytes()
}

func decodeWire[T any](t *testing.T, s wire.Serializer[T], bs []byte, want T) error {
	t.Helper()
	got, n, err := s.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
	if err != nil {
		return err
	}
	if n != len(bs) {
		t.Fatalf("wire Unmarshal read %d of %d bytes", n, len(bs))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("wire Unmarshal = %v, want %v", got, want)
	}
	return nil
}

func decodeBuffer[T any](t *testing.T, s binco.Serializer[T], bs []byte, want T) error {
	t.Helper()
	got, n, err := s.Unmarshal(bs)
	if err != nil {
		return err
	}
	if n != len(bs) {
		t.Fatalf("buffer Unmarshal read %d of %d bytes", n, len(bs))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("buffer Unmarshal = %v, want %v", got, want)
	}
	return nil
}
