package stream_test

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/stream"
	sscalar "github.com/malivvan/binco/stream/scalar"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
)

// The buffer packages and stream implement the same format twice (D3). These
// vectors run one set of values through both sides in both directions: a
// buffer payload must decode with the stream codec, a stream payload must
// decode with the buffer codec, and the bytes must be identical. Any drift
// between the implementations turns into a failure here instead of a corrupted
// stream in production.
func TestGoldenVectorsCrossTheImplementations(t *testing.T) {
	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)

	tests := []struct {
		name string
		// buffer encodes v; stream encodes the same v.
		buffer func() []byte
		stream func() []byte
		// decodeBuffer decodes with the stream codec from buffer bytes.
		decodeStream func(bs []byte) error
		// decodeBuffer decodes with the buffer codec from stream bytes.
		decodeBuffer func(bs []byte) error
	}{
		{
			name:         "int",
			buffer:       func() []byte { return binco.Encode(varint.Int, 300) },
			stream:       func() []byte { return streamBytes(t, svarint.Int, 300) },
			decodeStream: func(bs []byte) error { return decodeStream(t, svarint.Int, bs, 300) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, varint.Int, bs, 300) },
		},
		{
			name:         "uint64",
			buffer:       func() []byte { return binco.Encode(varint.Uint64, 1<<40) },
			stream:       func() []byte { return streamBytes(t, svarint.Uint64, uint64(1<<40)) },
			decodeStream: func(bs []byte) error { return decodeStream(t, svarint.Uint64, bs, uint64(1<<40)) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, varint.Uint64, bs, uint64(1<<40)) },
		},
		{
			name:         "scalar int32",
			buffer:       func() []byte { return binco.Encode(scalar.Int32, -12345) },
			stream:       func() []byte { return streamBytes(t, sscalar.Int32, int32(-12345)) },
			decodeStream: func(bs []byte) error { return decodeStream(t, sscalar.Int32, bs, int32(-12345)) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, scalar.Int32, bs, int32(-12345)) },
		},
		{
			name:         "float64",
			buffer:       func() []byte { return binco.Encode(scalar.Float64, 1.5) },
			stream:       func() []byte { return streamBytes(t, sscalar.Float64, 1.5) },
			decodeStream: func(bs []byte) error { return decodeStream(t, sscalar.Float64, bs, 1.5) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, scalar.Float64, bs, 1.5) },
		},
		{
			name:         "time",
			buffer:       func() []byte { return binco.Encode(scalar.TimeUnixUTC, ts) },
			stream:       func() []byte { return streamBytes(t, sscalar.TimeUnixUTC, ts) },
			decodeStream: func(bs []byte) error { return decodeStream(t, sscalar.TimeUnixUTC, bs, ts) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, scalar.TimeUnixUTC, bs, ts) },
		},
		{
			name:         "bool",
			buffer:       func() []byte { return binco.Encode(values.Bool, true) },
			stream:       func() []byte { return streamBytes(t, svalues.Bool, true) },
			decodeStream: func(bs []byte) error { return decodeStream(t, svalues.Bool, bs, true) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, values.Bool, bs, true) },
		},
		{
			name:         "string",
			buffer:       func() []byte { return binco.Encode(values.String, "hello") },
			stream:       func() []byte { return streamBytes(t, svalues.String, "hello") },
			decodeStream: func(bs []byte) error { return decodeStream(t, svalues.String, bs, "hello") },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, values.String, bs, "hello") },
		},
		{
			name:         "byte slice",
			buffer:       func() []byte { return binco.Encode(values.ByteSlice, []byte{1, 2, 3}) },
			stream:       func() []byte { return streamBytes(t, svalues.ByteSlice, []byte{1, 2, 3}) },
			decodeStream: func(bs []byte) error { return decodeStream(t, svalues.ByteSlice, bs, []byte{1, 2, 3}) },
			decodeBuffer: func(bs []byte) error { return decodeBuffer(t, values.ByteSlice, bs, []byte{1, 2, 3}) },
		},
		{
			name: "slice",
			buffer: func() []byte {
				return binco.Encode(values.NewSliceSerializer(varint.Int, nil), []int{1, -1, 300})
			},
			stream: func() []byte {
				return streamBytes(t, svalues.NewSliceSerializer(svarint.Int, nil), []int{1, -1, 300})
			},
			decodeStream: func(bs []byte) error {
				return decodeStream(t, svalues.NewSliceSerializer(svarint.Int, nil), bs, []int{1, -1, 300})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, values.NewSliceSerializer(varint.Int, nil), bs, []int{1, -1, 300})
			},
		},
		{
			name: "sorted map",
			buffer: func() []byte {
				return binco.Encode(values.NewSortedMapSerializer(varint.Int, varint.Int, nil),
					map[int]int{2: 20, 1: 10, 3: 30})
			},
			stream: func() []byte {
				return streamBytes(t, svalues.NewSortedMapSerializer(svarint.Int, svarint.Int, nil),
					map[int]int{2: 20, 1: 10, 3: 30})
			},
			decodeStream: func(bs []byte) error {
				return decodeStream(t, svalues.NewSortedMapSerializer(svarint.Int, svarint.Int, nil),
					bs, map[int]int{2: 20, 1: 10, 3: 30})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, values.NewSortedMapSerializer(varint.Int, varint.Int, nil),
					bs, map[int]int{2: 20, 1: 10, 3: 30})
			},
		},
		{
			name: "typeid optional nil",
			buffer: func() []byte {
				return binco.Encode(values.OptionalTypeID, nil)
			},
			stream: func() []byte {
				return streamBytes(t, svalues.OptionalTypeID, nil)
			},
			decodeStream: func(bs []byte) error {
				return decodeStream(t, svalues.OptionalTypeID, bs, nil)
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, values.OptionalTypeID, bs, nil)
			},
		},
		{
			name: "typeid optional 64-bit",
			buffer: func() []byte {
				return binco.Encode(values.OptionalTypeID, binco.MustTypeFromHex("e3759a5bb3baf793"))
			},
			stream: func() []byte {
				return streamBytes(t, svalues.OptionalTypeID, binco.MustTypeFromHex("e3759a5bb3baf793"))
			},
			decodeStream: func(bs []byte) error {
				return decodeStream(t, svalues.OptionalTypeID, bs, binco.MustTypeFromHex("e3759a5bb3baf793"))
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, values.OptionalTypeID, bs, binco.MustTypeFromHex("e3759a5bb3baf793"))
			},
		},
		{
			name: "typeid plain 64-bit",
			buffer: func() []byte {
				return binco.Encode(values.TypeID, binco.MustTypeFromHex("e3759a5bb3baf793"))
			},
			stream: func() []byte {
				return streamBytes(t, svalues.TypeID, binco.MustTypeFromHex("e3759a5bb3baf793"))
			},
			decodeStream: func(bs []byte) error {
				return decodeStream(t, svalues.TypeID, bs, binco.MustTypeFromHex("e3759a5bb3baf793"))
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, values.TypeID, bs, binco.MustTypeFromHex("e3759a5bb3baf793"))
			},
		},
		{
			name: "array of int32",
			buffer: func() []byte {
				return binco.Encode(values.NewArraySerializer[[3]int32, int32](scalar.Int32, nil),
					[3]int32{1, -2, 300})
			},
			stream: func() []byte {
				return streamBytes(t, svalues.NewArraySerializer[[3]int32, int32](sscalar.Int32, nil),
					[3]int32{1, -2, 300})
			},
			decodeStream: func(bs []byte) error {
				return decodeStream(t, svalues.NewArraySerializer[[3]int32, int32](sscalar.Int32, nil),
					bs, [3]int32{1, -2, 300})
			},
			decodeBuffer: func(bs []byte) error {
				return decodeBuffer(t, values.NewArraySerializer[[3]int32, int32](scalar.Int32, nil),
					bs, [3]int32{1, -2, 300})
			},
		},
		{
			name: "pointer",
			buffer: func() []byte {
				v := int32(-7)
				return binco.Encode(values.NewPtrSerializer(scalar.Int32), &v)
			},
			stream: func() []byte {
				v := int32(-7)
				return streamBytes(t, svalues.NewPtrSerializer(sscalar.Int32), &v)
			},
			decodeStream: func(bs []byte) error {
				v := int32(-7)
				return decodeStream(t, svalues.NewPtrSerializer(sscalar.Int32), bs, &v)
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
			streamBS := tc.stream()
			if !bytes.Equal(bufferBS, streamBS) {
				t.Fatalf("buffer bytes %v, stream bytes %v", bufferBS, streamBS)
			}
			if err := tc.decodeStream(bufferBS); err != nil {
				t.Fatalf("decoding buffer bytes with the stream codec: %v", err)
			}
			if err := tc.decodeBuffer(streamBS); err != nil {
				t.Fatalf("decoding stream bytes with the buffer codec: %v", err)
			}
		})
	}
}

func streamBytes[T any](t *testing.T, s stream.Serializer[T], v T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if _, err := stream.Encode(s, &buf, v); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return buf.Bytes()
}

func decodeStream[T any](t *testing.T, s stream.Serializer[T], bs []byte, want T) error {
	t.Helper()
	got, n, err := s.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
	if err != nil {
		return err
	}
	if n != len(bs) {
		t.Fatalf("stream Unmarshal read %d of %d bytes", n, len(bs))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("stream Unmarshal = %v, want %v", got, want)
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
