//go:build fuzz

package values_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
	wvalues "github.com/malivvan/binco/wire/values"
)

func typeidFuzzType(f *testing.F) {
	for typeid_, seed := range [][]byte{{}, {0}, {1}, {3}, {0x80}, {0x80, 0x01}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		typ, n, err := wvalues.TypeID.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil && typ == 0 {
			t.Fatalf("non-positive identifier %d", typ)
		}
		if err == nil {
			if skipN, skipErr := wvalues.TypeID.Skip(wire.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
				t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}
	})
}

func typeidFuzzTyped(f *testing.F) {
	for typeid_, seed := range [][]byte{{}, {0}, {1}, {7, 2}, {7}, {8, 2}, {7, 0x80}} {
		f.Add(seed)
	}
	ser := wvalues.NewTypedSerializer[binco.Type](7, wvalues.TypeID)
	f.Fuzz(func(t *testing.T, bs []byte) {
		typeid_, n, err := ser.Unmarshal(wire.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err == nil {
			if skipN, skipErr := ser.Skip(wire.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
				t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
			}
		}
	})
}

var typeid_ = wire.Reader(nil)
