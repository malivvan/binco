package stream_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
)

type shortStreamCodec struct{}

func (shortStreamCodec) Marshal(int, stream.Writer) (int, error)   { return 1, nil }
func (shortStreamCodec) Unmarshal(stream.Reader) (int, int, error) { return 0, 1, nil }
func (shortStreamCodec) Size(int) int                              { return 2 }
func (shortStreamCodec) Skip(stream.Reader) (int, error)           { return 1, nil }

func TestStreamEncodeRejectsWrongSize(t *testing.T) {
	var buf bytes.Buffer
	if _, err := stream.Encode(shortStreamCodec{}, &buf, 1); !errors.Is(err, binco.ErrWrongSize) {
		t.Fatalf("Encode = %v, want ErrWrongSize", err)
	}
}
