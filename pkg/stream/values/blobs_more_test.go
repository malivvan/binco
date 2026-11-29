package values_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
	svalues "github.com/malivvan/binco/pkg/stream/values"
	svarint "github.com/malivvan/binco/pkg/stream/varint"
)

func TestSkipByteSliceErrors(t *testing.T) {
	data := []byte{3, 'a', 'b', 'c'}
	if n, err := svalues.SkipByteSlice(stream.NewReader(bytes.NewReader(data)), svarint.PositiveInt); err != nil || n != 4 {
		t.Fatalf("SkipByteSlice = %d, %v", n, err)
	}
	if _, err := svalues.SkipByteSlice(stream.NewReader(bytes.NewReader(data[:2])), svarint.PositiveInt); err == nil {
		t.Fatal("truncated byte slice skipped")
	}

	var buf bytes.Buffer
	if _, err := stream.Encode(svarint.Int, &buf, -1); err != nil {
		t.Fatal(err)
	}
	if _, err := svalues.SkipByteSlice(stream.NewReader(&buf), svarint.Int); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("negative length = %v, want ErrNegativeLength", err)
	}
}
