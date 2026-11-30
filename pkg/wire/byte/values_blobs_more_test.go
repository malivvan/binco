package byte_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	wpkgbyte "github.com/malivvan/binco/pkg/wire/byte"
)

func TestSkipByteSliceErrors(t *testing.T) {
	data := []byte{3, 'a', 'b', 'c'}
	if n, err := wpkgbyte.SkipByteSlice(wire.NewReader(bytes.NewReader(data)), wpkgbyte.Varint.PositiveInt); err != nil || n != 4 {
		t.Fatalf("SkipByteSlice = %d, %v", n, err)
	}
	if _, err := wpkgbyte.SkipByteSlice(wire.NewReader(bytes.NewReader(data[:2])), wpkgbyte.Varint.PositiveInt); err == nil {
		t.Fatal("truncated byte slice skipped")
	}

	var buf bytes.Buffer
	if _, err := wire.Encode(wpkgbyte.Varint.Int, &buf, -1); err != nil {
		t.Fatal(err)
	}
	if _, err := wpkgbyte.SkipByteSlice(wire.NewReader(&buf), wpkgbyte.Varint.Int); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative length = %v, want ErrNegativeLength", err)
	}
}
