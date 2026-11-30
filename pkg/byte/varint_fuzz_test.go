//go:build fuzz

package byte_test

import (
	pkgbyte "github.com/malivvan/binco/pkg/byte"
	"testing"
)

// FuzzUnmarshal covers the buffer varint codecs: canonical form, overflow and
// the consumed count, for arbitrary bytes.
func FuzzUnmarshal(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {0x7f}, {0x80}, {0x80, 0x01}, {0xff, 0xff},
		{0x80, 0x80, 0x80, 0x00},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02},
		// The crasher kept in pkg/varint/testdata/fuzz: nine continuation bytes with
		// the terminator, which the uint64 limit used to wrap.
		{0x80, 0x86, 0x86, 0x86, 0x86, 0x86, 0x86, 0x86, 0x86, 0x01},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		checkVarint(t, "Uint64", pkgbyte.Varint.Uint64, bs)
		checkVarint(t, "Int64", pkgbyte.Varint.Int64, bs)
		checkVarint(t, "PositiveInt", pkgbyte.Varint.PositiveInt, bs)
	})
}

func checkVarint[T any](t *testing.T, name string, ser interface {
	Unmarshal([]byte) (T, int, error)
	Skip([]byte) (int, error)
	Size(T) int
	Marshal(T, []byte) int
}, bs []byte) {
	t.Helper()
	v, n, err := ser.Unmarshal(bs)
	if n < 0 || n > len(bs) {
		t.Fatalf("%s: Unmarshal consumed %d of %d bytes", name, n, len(bs))
	}
	if err != nil {
		if skipN, skipErr := ser.Skip(bs); skipErr != err || skipN != n {
			t.Fatalf("%s: Skip = (%d, %v) after Unmarshal returned (%d, %v)",
				name, skipN, skipErr, n, err)
		}
		return
	}
	size := ser.Size(v)
	out := make([]byte, size)
	if written := ser.Marshal(v, out); written != size {
		t.Fatalf("%s: Marshal wrote %d, Size reported %d", name, written, size)
	}
	if n != size {
		t.Fatalf("%s: Unmarshal consumed %d, Size reported %d", name, n, size)
	}
}
