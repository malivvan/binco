//go:build fuzz

package typeid_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/typeid"
)

func FuzzType(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {3}, {0x80}, {0x80, 0x01}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		dtm, n, err := typeid.DTMSerializer.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil && dtm == 0 {
			t.Fatalf("non-positive identifier %d", dtm)
		}
		if err == nil {
			if skipN, skipErr := typeid.DTMSerializer.Skip(stream.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
				t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}
	})
}

func FuzzTyped(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {7, 2}, {7}, {8, 2}, {7, 0x80}} {
		f.Add(seed)
	}
	ser := typeid.NewSerializer[binco.Type](7, typeid.DTMSerializer)
	f.Fuzz(func(t *testing.T, bs []byte) {
		_, n, err := ser.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil {
			if skipN, skipErr := ser.Skip(stream.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
				t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}
	})
}

var _ = stream.Reader(nil)
