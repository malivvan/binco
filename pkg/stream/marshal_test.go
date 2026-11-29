package stream_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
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

type wrongMarshaller struct{}

func (wrongMarshaller) MarshalBinco(w stream.Writer) (int, error) { return w.WriteString("a") }
func (wrongMarshaller) SizeBinco() int                            { return 2 }

func TestMarshalAndBufferedDestination(t *testing.T) {
	if n, err := stream.Marshal(marshaller{}, io.Discard); err != nil || n != 3 {
		t.Fatalf("buffered Marshal = (%d, %v)", n, err)
	}
	if _, err := stream.Marshal(wrongMarshaller{}, io.Discard); !errors.Is(err, binco.ErrWrongSize) {
		t.Fatalf("wrong size = %v, want ErrWrongSize", err)
	}
}
