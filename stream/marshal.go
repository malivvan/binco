package stream

import (
	"bufio"
	"fmt"
	"io"

	"github.com/malivvan/binco"
)

// Marshal writes a self-marshalling value to w.
//
// Unlike binco.Marshal it cannot return a byte slice; the destination is
// explicit. When w cannot write single bytes the writes are buffered for the
// duration of the call and flushed before Marshal returns.
func Marshal(v Marshaller, w io.Writer) (n int, err error) {
	n, err = writeThrough(w, v.MarshalBinco)
	if err == nil && n != v.SizeBinco() {
		err = fmt.Errorf("%w: marshaller wrote %d of %d bytes", binco.ErrWrongSize, n, v.SizeBinco())
	}
	return
}

// MarshalTyped is Marshal with the type identifier included.
func MarshalTyped(v MarshallerTyped, w io.Writer) (n int, err error) {
	n, err = writeThrough(w, v.MarshalTypedBinco)
	if err == nil && n != v.SizeTypedBinco() {
		err = fmt.Errorf("%w: typed marshaller wrote %d of %d bytes", binco.ErrWrongSize, n, v.SizeTypedBinco())
	}
	return
}

// writeThrough runs fn with a Writer for w, buffering only when w is not
// already a Writer.
func writeThrough(w io.Writer, fn func(Writer) (int, error)) (n int, err error) {
	if sw, ok := w.(Writer); ok {
		return fn(sw)
	}
	bw := writerPool.Get().(*bufio.Writer)
	bw.Reset(w)
	n, err = fn(bw)
	if ferr := bw.Flush(); err == nil {
		err = ferr
	}
	bw.Reset(io.Discard)
	writerPool.Put(bw)
	return
}
