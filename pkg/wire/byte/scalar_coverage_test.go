package byte_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	wpkgbyte "github.com/malivvan/binco/pkg/wire/byte"
)

// TestFixedWidth checks the width every wire scalar and timestamp codec
// reports for the bulk slice path.
func TestFixedWidth(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.FixedWidth
		want int
	}{
		{"Byte", wpkgbyte.Scalar.Byte, 1},
		{"Uint8", wpkgbyte.Scalar.Uint8, 1},
		{"Uint16", wpkgbyte.Scalar.Uint16, 2},
		{"Uint32", wpkgbyte.Scalar.Uint32, 4},
		{"Uint64", wpkgbyte.Scalar.Uint64, 8},
		{"Uint", wpkgbyte.Scalar.Uint, 8},
		{"Int8", wpkgbyte.Scalar.Int8, 1},
		{"Int16", wpkgbyte.Scalar.Int16, 2},
		{"Int32", wpkgbyte.Scalar.Int32, 4},
		{"Int64", wpkgbyte.Scalar.Int64, 8},
		{"Int", wpkgbyte.Scalar.Int, 8},
		{"Float32", wpkgbyte.Scalar.Float32, 4},
		{"Float64", wpkgbyte.Scalar.Float64, 8},
		{"TimeUnix", wpkgbyte.Scalar.TimeUnix, 8},
		{"TimeUnixMilli", wpkgbyte.Scalar.TimeUnixMilli, 8},
		{"TimeUnixMicro", wpkgbyte.Scalar.TimeUnixMicro, 8},
		{"TimeUnixNano", wpkgbyte.Scalar.TimeUnixNano, 8},
		{"TimeUnixUTC", wpkgbyte.Scalar.TimeUnixUTC, 8},
		{"TimeUnixMilliUTC", wpkgbyte.Scalar.TimeUnixMilliUTC, 8},
		{"TimeUnixMicroUTC", wpkgbyte.Scalar.TimeUnixMicroUTC, 8},
		{"TimeUnixNanoUTC", wpkgbyte.Scalar.TimeUnixNanoUTC, 8},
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
		{"TimeUnix", wpkgbyte.Scalar.TimeUnix},
		{"TimeUnixMilli", wpkgbyte.Scalar.TimeUnixMilli},
		{"TimeUnixMicro", wpkgbyte.Scalar.TimeUnixMicro},
		{"TimeUnixNano", wpkgbyte.Scalar.TimeUnixNano},
		{"TimeUnixUTC", wpkgbyte.Scalar.TimeUnixUTC},
		{"TimeUnixMilliUTC", wpkgbyte.Scalar.TimeUnixMilliUTC},
		{"TimeUnixMicroUTC", wpkgbyte.Scalar.TimeUnixMicroUTC},
		{"TimeUnixNanoUTC", wpkgbyte.Scalar.TimeUnixNanoUTC},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := tc.s.Unmarshal(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
				t.Fatalf("Unmarshal of an empty wire = %v, want io.EOF", err)
			}
		})
	}
}
