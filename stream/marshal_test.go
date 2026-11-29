package stream_test

import (
	"bytes"
	"testing"

	"github.com/malivvan/binco/stream"
)

type marshaller struct{}

func (marshaller) MarshalBinco(w stream.Writer) (int, error) { return w.WriteString("abc") }
func (marshaller) SizeBinco() int                            { return 3 }

func TestMarshal(t *testing.T) {
	var buf bytes.Buffer
	n, err := stream.Marshal(marshaller{}, &buf)
	if err != nil || n != 3 || buf.String() != "abc" {
		t.Fatalf("Marshal = (%d, %v, %q)", n, err, buf.String())
	}
}
