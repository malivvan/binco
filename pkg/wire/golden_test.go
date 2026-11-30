package wire_test

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
	"github.com/malivvan/binco/pkg/wire"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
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
			buffer:       func() []byte { return binco.Encode(pkgbyte.Varint.Int, 300) },
			wire:         func() []byte { return wireBytes(t, wpkgcodec.Varint.Int, 300) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wpkgcodec.Varint.Int, bs, 300) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, pkgbyte.Varint.Int, bs, 300) },
		},
		{
			name:         "uint64",
			buffer:       func() []byte { return binco.Encode(pkgbyte.Varint.Uint64, 1<<40) },
			wire:         func() []byte { return wireBytes(t, wpkgcodec.Varint.Uint64, uint64(1<<40)) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wpkgcodec.Varint.Uint64, bs, uint64(1<<40)) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, pkgbyte.Varint.Uint64, bs, uint64(1<<40)) },
		},
		{
			name:         "scalar int32",
			buffer:       func() []byte { return binco.Encode(pkgbyte.Scalar.Int32, -12345) },
			wire:         func() []byte { return wireBytes(t, wpkgcodec.Scalar.Int32, int32(-12345)) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wpkgcodec.Scalar.Int32, bs, int32(-12345)) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, pkgbyte.Scalar.Int32, bs, int32(-12345)) },
		},
		{
			name:         "float64",
			buffer:       func() []byte { return binco.Encode(pkgbyte.Scalar.Float64, 1.5) },
			wire:         func() []byte { return wireBytes(t, wpkgcodec.Scalar.Float64, 1.5) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wpkgcodec.Scalar.Float64, bs, 1.5) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, pkgbyte.Scalar.Float64, bs, 1.5) },
		},
		{
			name:         "time",
			buffer:       func() []byte { return binco.Encode(pkgbyte.Scalar.TimeUnixUTC, ts) },
			wire:         func() []byte { return wireBytes(t, wpkgcodec.Scalar.TimeUnixUTC, ts) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wpkgcodec.Scalar.TimeUnixUTC, bs, ts) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, pkgbyte.Scalar.TimeUnixUTC, bs, ts) },
		},
		{
			name:         "bool",
			buffer:       func() []byte { return binco.Encode(pkgbyte.Values.Bool, true) },
			wire:         func() []byte { return wireBytes(t, wpkgcodec.Values.Bool, true) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wpkgcodec.Values.Bool, bs, true) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, pkgbyte.Values.Bool, bs, true) },
		},
		{
			name:         "string",
			buffer:       func() []byte { return binco.Encode(pkgbyte.Values.String, "hello") },
			wire:         func() []byte { return wireBytes(t, wpkgcodec.Values.String, "hello") },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wpkgcodec.Values.String, bs, "hello") },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, pkgbyte.Values.String, bs, "hello") },
		},
		{
			name:         "byte slice",
			buffer:       func() []byte { return binco.Encode(pkgbyte.Values.ByteSlice, []byte{1, 2, 3}) },
			wire:         func() []byte { return wireBytes(t, wpkgcodec.Values.ByteSlice, []byte{1, 2, 3}) },
			decodeWire:   func(bs []byte) error { return decodeWire(t, wpkgcodec.Values.ByteSlice, bs, []byte{1, 2, 3}) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, pkgbyte.Values.ByteSlice, bs, []byte{1, 2, 3}) },
		},
		{
			name: "slice",
			buffer: func() []byte {
				return binco.Encode(pkgbyte.NewSliceSerializer(pkgbyte.Varint.Int, nil), []int{1, -1, 300})
			},
			wire: func() []byte {
				return wireBytes(t, wpkgcodec.NewSliceSerializer(wpkgcodec.Varint.Int, nil), []int{1, -1, 300})
			},
			decodeWire: func(bs []byte) error {
				return decodeWire(t, wpkgcodec.NewSliceSerializer(wpkgcodec.Varint.Int, nil), bs, []int{1, -1, 300})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, pkgbyte.NewSliceSerializer(pkgbyte.Varint.Int, nil), bs, []int{1, -1, 300})
			},
		},
		{
			name: "sorted map",
			buffer: func() []byte {
				return binco.Encode(pkgbyte.NewSortedMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, nil),
					map[int]int{2: 20, 1: 10, 3: 30})
			},
			wire: func() []byte {
				return wireBytes(t, wpkgcodec.NewSortedMapSerializer(wpkgcodec.Varint.Int, wpkgcodec.Varint.Int, nil),
					map[int]int{2: 20, 1: 10, 3: 30})
			},
			decodeWire: func(bs []byte) error {
				return decodeWire(t, wpkgcodec.NewSortedMapSerializer(wpkgcodec.Varint.Int, wpkgcodec.Varint.Int, nil),
					bs, map[int]int{2: 20, 1: 10, 3: 30})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, pkgbyte.NewSortedMapSerializer(pkgbyte.Varint.Int, pkgbyte.Varint.Int, nil),
					bs, map[int]int{2: 20, 1: 10, 3: 30})
			},
		},
		{
			name: "array of int32",
			buffer: func() []byte {
				return binco.Encode(pkgbyte.NewArraySerializer[[3]int32, int32](pkgbyte.Scalar.Int32, nil),
					[3]int32{1, -2, 300})
			},
			wire: func() []byte {
				return wireBytes(t, wpkgcodec.NewArraySerializer[[3]int32, int32](wpkgcodec.Scalar.Int32, nil),
					[3]int32{1, -2, 300})
			},
			decodeWire: func(bs []byte) error {
				return decodeWire(t, wpkgcodec.NewArraySerializer[[3]int32, int32](wpkgcodec.Scalar.Int32, nil),
					bs, [3]int32{1, -2, 300})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, pkgbyte.NewArraySerializer[[3]int32, int32](pkgbyte.Scalar.Int32, nil),
					bs, [3]int32{1, -2, 300})
			},
		},
		{
			name: "pointer",
			buffer: func() []byte {
				v := int32(-7)
				return binco.Encode(pkgbyte.NewPtrSerializer(pkgbyte.Scalar.Int32), &v)
			},
			wire: func() []byte {
				v := int32(-7)
				return wireBytes(t, wpkgcodec.NewPtrSerializer(wpkgcodec.Scalar.Int32), &v)
			},
			decodeWire: func(bs []byte) error {
				v := int32(-7)
				return decodeWire(t, wpkgcodec.NewPtrSerializer(wpkgcodec.Scalar.Int32), bs, &v)
			},
			decodeBuffer: func(bs []byte) error {
				v := int32(-7)
				return decodeBuffer(t, pkgbyte.NewPtrSerializer(pkgbyte.Scalar.Int32), bs, &v)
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
