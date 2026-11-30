package codec_test

import (
	"errors"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
	"testing"
	"time"

	"github.com/malivvan/binco/pkg/wire"
)

func TestWriterFailsAtEveryByte(t *testing.T) {
	boom := errors.New("write failed")
	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)

	tests := []struct {
		name  string
		bytes int
		fn    func(w wire.Writer) (int, error)
	}{
		{"uint64", 8, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint64.Marshal(1<<40, w) }},
		{"int64", 8, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Int64.Marshal(-1, w) }},
		{"float64", 8, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Float64.Marshal(1.5, w) }},
		{"time", 8, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.TimeUnix.Marshal(ts, w) }},
		{"uint32", 4, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint32.Marshal(1<<20, w) }},
		{"int32", 4, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Int32.Marshal(-1, w) }},
		{"float32", 4, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Float32.Marshal(1.5, w) }},
		{"uint16", 2, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint16.Marshal(300, w) }},
		{"int16", 2, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Int16.Marshal(-1, w) }},
		{"uint8", 1, func(w wire.Writer) (int, error) { return wpkgcodec.Scalar.Uint8.Marshal(1, w) }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for remaining := 0; remaining < tc.bytes; remaining++ {
				w := &scalarFlakyWriter{remaining: remaining, err: boom}
				if _, err := tc.fn(w); !errors.Is(err, boom) {
					t.Fatalf("%d of %d bytes written: got %v, want %v",
						remaining, tc.bytes, err, boom)
				}
			}
		})
	}
}

func TestReaderFailsMidValue(t *testing.T) {
	one := func() wire.Reader {
		return wire.NewReader(&oneByteReader{})
	}
	tests := []struct {
		name string
		fn   func(r wire.Reader) (int, error)
	}{
		{"uint16", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Uint16.Unmarshal(r)
			return n, err
		}},
		{"float32", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Float32.Unmarshal(r)
			return n, err
		}},
		{"float64", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.Float64.Unmarshal(r)
			return n, err
		}},
		{"time", func(r wire.Reader) (int, error) {
			_, n, err := wpkgcodec.Scalar.TimeUnix.Unmarshal(r)
			return n, err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.fn(one()); err == nil {
				t.Fatal("Unmarshal of a short wire returned no error")
			}
		})
	}
}

// oneByteReader returns a single zero byte and then EOF.
type oneByteReader struct{ read bool }

func (r *oneByteReader) Read(p []byte) (int, error) {
	if r.read {
		return 0, errors.New("eof")
	}
	r.read = true
	p[0] = 0
	return 1, nil
}

func (r *oneByteReader) ReadByte() (byte, error) {
	if r.read {
		return 0, errors.New("eof")
	}
	r.read = true
	return 0, nil
}
