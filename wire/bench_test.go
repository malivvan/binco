package wire_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/malivvan/binco/wire"
	"github.com/malivvan/binco/wire/values"
)

func BenchmarkEncodeTo(b *testing.B) {
	enc := wire.NewEncoder(io.Discard)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := wire.EncodeTo(enc, values.String, "hello world"); err != nil {
			b.Fatal(err)
		}
	}
	_ = enc.Flush()
}

func BenchmarkDecodeFrom(b *testing.B) {
	var buf bytes.Buffer
	if _, err := wire.Encode(values.String, &buf, "hello world"); err != nil {
		b.Fatal(err)
	}
	data := buf.Bytes()
	dec := wire.NewDecoder(bytes.NewReader(data))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		dec.Reset(bytes.NewReader(data))
		if _, _, err := wire.DecodeFrom(dec, values.String); err != nil {
			b.Fatal(err)
		}
	}
}
