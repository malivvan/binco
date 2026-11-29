//go:build fuzz

package direct_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/direct"
	"github.com/malivvan/binco/stream/scalar"
)

func FuzzString(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1, 'a'}, {3, 'a', 'b', 'c'}, {0x80}, {0x80, 0x01}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		v, n, err := direct.String.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err != nil {
			return
		}
		if got := direct.String.Size(v); got != n {
			t.Fatalf("Size = %d, Unmarshal consumed %d", got, n)
		}
		if skipN, skipErr := direct.String.Skip(stream.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
			t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
		}
	})
}

func FuzzArray(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {2, 2, 4}, {1, 2}, {2, 2}, {0xff}} {
		f.Add(seed)
	}
	ser := direct.NewArraySerializer[[2]int, int](scalar.Int)
	f.Fuzz(func(t *testing.T, bs []byte) {
		v, n, err := ser.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		skipN, skipErr := ser.Skip(stream.NewReader(bytes.NewReader(bs)))
		if (err == nil) != (skipErr == nil) {
			t.Fatalf("Unmarshal = %v, Skip = %v", err, skipErr)
		}
		if err == nil && (skipN != n || ser.Size(v) != n) {
			t.Fatalf("Skip %d, Size %d, Unmarshal %d", skipN, ser.Size(v), n)
		}
	})
}

func FuzzScalars(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1, 2, 3}, {1, 2, 3, 4, 5, 6, 7, 8}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		if _, n, err := direct.Int64.Unmarshal(stream.NewReader(bytes.NewReader(bs))); err == nil && n != binco.Num64RawSize {
			t.Fatalf("Int64 consumed %d", n)
		}
		if _, n, err := direct.Float32.Unmarshal(stream.NewReader(bytes.NewReader(bs))); err == nil && n != binco.Num32RawSize {
			t.Fatalf("Float32 consumed %d", n)
		}
		if _, n, err := direct.Uint16.Unmarshal(stream.NewReader(bytes.NewReader(bs))); err == nil && n != binco.Num16RawSize {
			t.Fatalf("Uint16 consumed %d", n)
		}
	})
}

var _ = stream.Serializer[int](nil)
