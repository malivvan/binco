//go:build fuzz

package pointer_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/pointer"
	"github.com/malivvan/binco/stream/values"
	"github.com/malivvan/binco/stream/varint"
)

func FuzzPointer(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {2}, {2, 0}, {2, 0, 2}, {1, 1, 1, 1}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		pm, rpm := binco.NewPointerMap(), binco.NewReversePointerMap()
		ser := pointer.Wrap(pm, rpm, pointer.NewPtrSerializer(pm, rpm, varint.Int))
		_, n, err := ser.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		if err != nil {
			return
		}
		if skipN, skipErr := ser.Skip(stream.NewReader(bytes.NewReader(bs))); skipErr != nil || skipN != n {
			t.Fatalf("Skip = (%d, %v), Unmarshal consumed %d", skipN, skipErr, n)
		}
	})
}

func FuzzPointerSlice(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1, 2, 0}, {2, 2, 0, 2, 0}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bs []byte) {
		pm, rpm := binco.NewPointerMap(), binco.NewReversePointerMap()
		el := pointer.NewPtrSerializer(pm, rpm, varint.Int)
		ser := pointer.Wrap(pm, rpm, values.NewSliceSerializer(el))
		_, n, err := ser.Unmarshal(stream.NewReader(bytes.NewReader(bs)))
		if n < 0 || n > len(bs) {
			t.Fatalf("Unmarshal consumed %d of %d bytes", n, len(bs))
		}
		_ = err
	})
}

var _ = stream.Reader(nil)
