//go:build fuzz

package byte_test

import (
	"testing"

	"github.com/malivvan/binco"
	pkgbyte "github.com/malivvan/binco/pkg/byte"
)

// FuzzFixedWidth decodes arbitrary bytes with the fixed-width codecs. None of
// them may panic, read past the input or report a consumed count outside it.
func FuzzFixedWidth(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 2, 3}, {1, 2, 3, 4, 5, 6, 7, 8},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkScalar(t, "Uint64", pkgbyte.Scalar.Uint64, bs, binco.Num64Size)
		checkScalar(t, "Int32", pkgbyte.Scalar.Int32, bs, binco.Num32Size)
		checkScalar(t, "Float64", pkgbyte.Scalar.Float64, bs, binco.Num64Size)
	})
}

func checkScalar[T any](t *testing.T, name string, ser binco.Serializer[T], bs []byte, width int) {
	t.Helper()
	_, n, err := ser.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("%s: Unmarshal consumed %d of %d bytes", name, n, len(bs))
	}
	if err == nil && n != width {
		t.Fatalf("%s: Unmarshal consumed %d, want %d", name, n, width)
	}
	if err != nil && len(bs) >= width {
		t.Fatalf("%s: Unmarshal of %d bytes returned %v", name, len(bs), err)
	}
	if skipN, skipErr := ser.Skip(bs); skipN < 0 || skipN > len(bs) || (err == nil) != (skipErr == nil) {
		t.Fatalf("%s: Skip = (%d, %v) after Unmarshal returned %v", name, skipN, skipErr, err)
	}
}

// FuzzTime decodes arbitrary bytes as a time.Time.
func FuzzTime(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1, 2, 3, 4, 5, 6, 7, 8}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkScalar(t, "TimeUnix", pkgbyte.Scalar.TimeUnix, bs, binco.Num64Size)
		checkScalar(t, "TimeUnixNano", pkgbyte.Scalar.TimeUnixNano, bs, binco.Num64Size)
	})
}
