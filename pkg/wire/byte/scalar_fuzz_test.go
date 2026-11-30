//go:build fuzz

package byte_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	wpkgbyte "github.com/malivvan/binco/pkg/wire/byte"
)

func FuzzFixedWidth(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1, 2, 3}, {1, 2, 3, 4, 5, 6, 7, 8}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkFixed(t, "Uint64", wpkgbyte.Scalar.Uint64, bs, binco.Num64Size)
		checkFixed(t, "Int32", wpkgbyte.Scalar.Int32, bs, binco.Num32Size)
		checkFixed(t, "Float64", wpkgbyte.Scalar.Float64, bs, binco.Num64Size)
	})
}

func FuzzTime(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1, 2, 3, 4, 5, 6, 7, 8}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkFixed(t, "TimeUnix", wpkgbyte.Scalar.TimeUnix, bs, binco.Num64Size)
		checkFixed(t, "TimeUnixNano", wpkgbyte.Scalar.TimeUnixNano, bs, binco.Num64Size)
	})
}

func checkFixed[T any](t *testing.T, name string, ser wire.Serializer[T], bs []byte, width int) {
	t.Helper()
	_, n, err := ser.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
	if n < 0 || n > len(bs) {
		t.Fatalf("%s: Unmarshal consumed %d of %d bytes", name, n, len(bs))
	}
	if err == nil && n != width {
		t.Fatalf("%s: Unmarshal consumed %d, want %d", name, n, width)
	}
	skipN, skipErr := ser.Skip(wire.NewReader(bytes.NewReader(bs)))
	if (err == nil) != (skipErr == nil) {
		t.Fatalf("%s: Unmarshal = %v, Skip = %v", name, err, skipErr)
	}
	if err == nil && skipN != n {
		t.Fatalf("%s: Skip consumed %d, Unmarshal %d", name, skipN, n)
	}
}
