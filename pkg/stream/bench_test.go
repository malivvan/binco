package stream_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/malivvan/binco/pkg/stream"
	"github.com/malivvan/binco/pkg/stream/values"
)

func BenchmarkEncodeTo(b *testing.B) {
	enc := stream.NewEncoder(io.Discard)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := stream.EncodeTo(enc, values.String, "hello world"); err != nil {
			b.Fatal(err)
		}
	}
	_ = enc.Flush()
}

func BenchmarkDecodeFrom(b *testing.B) {
	var buf bytes.Buffer
	if _, err := stream.Encode(values.String, &buf, "hello world"); err != nil {
		b.Fatal(err)
	}
	data := buf.Bytes()
	dec := stream.NewDecoder(bytes.NewReader(data))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		dec.Reset(bytes.NewReader(data))
		if _, _, err := stream.DecodeFrom(dec, values.String); err != nil {
			b.Fatal(err)
		}
	}
}
