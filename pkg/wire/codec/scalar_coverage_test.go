package codec_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
)

// TestFixedWidth checks the width every wire scalar and timestamp codec
// reports for the bulk slice path.
func TestFixedWidth(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.FixedWidth
		want int
	}{
		{"Byte", wpkgcodec.Scalar.Byte, 1},
		{"Uint8", wpkgcodec.Scalar.Uint8, 1},
		{"Uint16", wpkgcodec.Scalar.Uint16, 2},
		{"Uint32", wpkgcodec.Scalar.Uint32, 4},
		{"Uint64", wpkgcodec.Scalar.Uint64, 8},
		{"Uint", wpkgcodec.Scalar.Uint, 8},
		{"Int8", wpkgcodec.Scalar.Int8, 1},
		{"Int16", wpkgcodec.Scalar.Int16, 2},
		{"Int32", wpkgcodec.Scalar.Int32, 4},
		{"Int64", wpkgcodec.Scalar.Int64, 8},
		{"Int", wpkgcodec.Scalar.Int, 8},
		{"Float32", wpkgcodec.Scalar.Float32, 4},
		{"Float64", wpkgcodec.Scalar.Float64, 8},
		{"TimeUnix", wpkgcodec.Scalar.TimeUnix, 8},
		{"TimeUnixMilli", wpkgcodec.Scalar.TimeUnixMilli, 8},
		{"TimeUnixMicro", wpkgcodec.Scalar.TimeUnixMicro, 8},
		{"TimeUnixNano", wpkgcodec.Scalar.TimeUnixNano, 8},
		{"TimeUnixUTC", wpkgcodec.Scalar.TimeUnixUTC, 8},
		{"TimeUnixMilliUTC", wpkgcodec.Scalar.TimeUnixMilliUTC, 8},
		{"TimeUnixMicroUTC", wpkgcodec.Scalar.TimeUnixMicroUTC, 8},
		{"TimeUnixNanoUTC", wpkgcodec.Scalar.TimeUnixNanoUTC, 8},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.s.FixedWidth(); got != tc.want {
				t.Fatalf("FixedWidth() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestTimeUnmarshalRejectsAnEmptyWire checks the error every timestamp codec
// returns before converting anything.
func TestTimeUnmarshalRejectsAnEmptyWire(t *testing.T) {
	codecs := []struct {
		name string
		s    wire.Serializer[time.Time]
	}{
		{"TimeUnix", wpkgcodec.Scalar.TimeUnix},
		{"TimeUnixMilli", wpkgcodec.Scalar.TimeUnixMilli},
		{"TimeUnixMicro", wpkgcodec.Scalar.TimeUnixMicro},
		{"TimeUnixNano", wpkgcodec.Scalar.TimeUnixNano},
		{"TimeUnixUTC", wpkgcodec.Scalar.TimeUnixUTC},
		{"TimeUnixMilliUTC", wpkgcodec.Scalar.TimeUnixMilliUTC},
		{"TimeUnixMicroUTC", wpkgcodec.Scalar.TimeUnixMicroUTC},
		{"TimeUnixNanoUTC", wpkgcodec.Scalar.TimeUnixNanoUTC},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := tc.s.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
				t.Fatalf("Unmarshal of an empty wire = %v, want io.EOF", err)
			}
		})
	}
}
