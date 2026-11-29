package fixed_test

import (
	"errors"
	"testing"
	"time"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/fixed"
)

// TestFixedWidth checks the value that lets a slice of fixed-width elements be
// copied in one go. Every scalar and timestamp codec reports its wire width.
func TestFixedWidth(t *testing.T) {
	codecs := []struct {
		name string
		s    binco.FixedWidth
		want int
	}{
		{"Byte", fixed.Byte, 1},
		{"Uint8", fixed.Uint8, 1},
		{"Uint16", fixed.Uint16, 2},
		{"Uint32", fixed.Uint32, 4},
		{"Uint64", fixed.Uint64, 8},
		{"Uint", fixed.Uint, 8},
		{"Int8", fixed.Int8, 1},
		{"Int16", fixed.Int16, 2},
		{"Int32", fixed.Int32, 4},
		{"Int64", fixed.Int64, 8},
		{"Int", fixed.Int, 8},
		{"Float32", fixed.Float32, 4},
		{"Float64", fixed.Float64, 8},
		{"TimeUnix", fixed.TimeUnix, 8},
		{"TimeUnixMilli", fixed.TimeUnixMilli, 8},
		{"TimeUnixMicro", fixed.TimeUnixMicro, 8},
		{"TimeUnixNano", fixed.TimeUnixNano, 8},
		{"TimeUnixUTC", fixed.TimeUnixUTC, 8},
		{"TimeUnixMilliUTC", fixed.TimeUnixMilliUTC, 8},
		{"TimeUnixMicroUTC", fixed.TimeUnixMicroUTC, 8},
		{"TimeUnixNanoUTC", fixed.TimeUnixNanoUTC, 8},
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
		{"TimeUnix", fixed.TimeUnix},
		{"TimeUnixMilli", fixed.TimeUnixMilli},
		{"TimeUnixMicro", fixed.TimeUnixMicro},
		{"TimeUnixNano", fixed.TimeUnixNano},
		{"TimeUnixUTC", fixed.TimeUnixUTC},
		{"TimeUnixMilliUTC", fixed.TimeUnixMilliUTC},
		{"TimeUnixMicroUTC", fixed.TimeUnixMicroUTC},
		{"TimeUnixNanoUTC", fixed.TimeUnixNanoUTC},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := tc.s.Unmarshal(nil); !errors.Is(err, binco.ErrTruncated) {
				t.Fatalf("Unmarshal(nil) = %v, want ErrTruncated", err)
			}
		})
	}
}
