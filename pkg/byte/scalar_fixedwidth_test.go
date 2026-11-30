package byte_test

import (
	"errors"
	"testing"
	"time"

	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
)

// TestFixedWidth checks the value that lets a slice of fixed-width elements be
// copied in one go. Every scalar and timestamp codec reports its stream width.
func TestFixedWidth(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.FixedWidth
		want int
	}{
		{"Byte", pkgbyte.Scalar.Byte, 1},
		{"Uint8", pkgbyte.Scalar.Uint8, 1},
		{"Uint16", pkgbyte.Scalar.Uint16, 2},
		{"Uint32", pkgbyte.Scalar.Uint32, 4},
		{"Uint64", pkgbyte.Scalar.Uint64, 8},
		{"Uint", pkgbyte.Scalar.Uint, 8},
		{"Int8", pkgbyte.Scalar.Int8, 1},
		{"Int16", pkgbyte.Scalar.Int16, 2},
		{"Int32", pkgbyte.Scalar.Int32, 4},
		{"Int64", pkgbyte.Scalar.Int64, 8},
		{"Int", pkgbyte.Scalar.Int, 8},
		{"Float32", pkgbyte.Scalar.Float32, 4},
		{"Float64", pkgbyte.Scalar.Float64, 8},
		{"TimeUnix", pkgbyte.Scalar.TimeUnix, 8},
		{"TimeUnixMilli", pkgbyte.Scalar.TimeUnixMilli, 8},
		{"TimeUnixMicro", pkgbyte.Scalar.TimeUnixMicro, 8},
		{"TimeUnixNano", pkgbyte.Scalar.TimeUnixNano, 8},
		{"TimeUnixUTC", pkgbyte.Scalar.TimeUnixUTC, 8},
		{"TimeUnixMilliUTC", pkgbyte.Scalar.TimeUnixMilliUTC, 8},
		{"TimeUnixMicroUTC", pkgbyte.Scalar.TimeUnixMicroUTC, 8},
		{"TimeUnixNanoUTC", pkgbyte.Scalar.TimeUnixNanoUTC, 8},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.s.FixedWidth(); got != tc.want {
				t.Fatalf("FixedWidth() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestTimeUnmarshalRejectsTruncatedInput checks the error every time codec
// returns before converting the timestamp.
func TestTimeUnmarshalRejectsTruncatedInput(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.Serializer[time.Time]
	}{
		{"TimeUnix", pkgbyte.Scalar.TimeUnix},
		{"TimeUnixMilli", pkgbyte.Scalar.TimeUnixMilli},
		{"TimeUnixMicro", pkgbyte.Scalar.TimeUnixMicro},
		{"TimeUnixNano", pkgbyte.Scalar.TimeUnixNano},
		{"TimeUnixUTC", pkgbyte.Scalar.TimeUnixUTC},
		{"TimeUnixMilliUTC", pkgbyte.Scalar.TimeUnixMilliUTC},
		{"TimeUnixMicroUTC", pkgbyte.Scalar.TimeUnixMicroUTC},
		{"TimeUnixNanoUTC", pkgbyte.Scalar.TimeUnixNanoUTC},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := tc.s.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
				t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
			}
		})
	}
}
