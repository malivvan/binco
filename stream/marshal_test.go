package stream_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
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

type typedMarshaller struct{}

func (typedMarshaller) MarshalTypedBinco(w stream.Writer) (int, error) {
	return w.WriteString("xy")
}
func (typedMarshaller) SizeTypedBinco() int { return 2 }

type wrongMarshaller struct{}

func (wrongMarshaller) MarshalBinco(w stream.Writer) (int, error) { return w.WriteString("a") }
func (wrongMarshaller) SizeBinco() int                            { return 2 }

func TestMarshalTypedAndBufferedDestination(t *testing.T) {
	if n, err := stream.Marshal(marshaller{}, io.Discard); err != nil || n != 3 {
		t.Fatalf("buffered Marshal = (%d, %v)", n, err)
	}
	var buf bytes.Buffer
	if n, err := stream.MarshalTyped(typedMarshaller{}, &buf); err != nil || n != 2 || buf.String() != "xy" {
		t.Fatalf("MarshalTyped = (%d, %v, %q)", n, err, buf.String())
	}
	if n, err := stream.MarshalTyped(typedMarshaller{}, io.Discard); err != nil || n != 2 {
		t.Fatalf("buffered MarshalTyped = (%d, %v)", n, err)
	}
	if _, err := stream.Marshal(wrongMarshaller{}, io.Discard); !errors.Is(err, binco.ErrWrongSize) {
		t.Fatalf("wrong size = %v, want ErrWrongSize", err)
	}
}
