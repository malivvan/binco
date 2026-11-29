package stream

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/malivvan/binco"
)

// writerPool recycles the bufio.Writer that Encode needs when the destination
// cannot write single bytes. Allocating one per call cost 4 KiB per message.
var writerPool = sync.Pool{
	New: func() any { return bufio.NewWriterSize(io.Discard, 4096) },
}

// NewWriter turns any io.Writer into a Writer, wrapping it when it cannot write single bytes.
//
// The wrapper writes one byte per call and keeps its scratch byte in the
// adapter, so it does not allocate per byte. It never buffers ahead: bytes it
// does not write are still in the underlying writer, which matters when several
// values share one stream.
func NewWriter(w io.Writer) Writer {
	if bw, ok := w.(Writer); ok {
		return bw
	}
	return &writerAdapter{w: w}
}

// NewReader turns any io.Reader into a Reader, wrapping it when it cannot read single bytes.
//
// The wrapper reads exactly one byte per call and never reads ahead, so a
// reader that is shared between messages does not lose the bytes of the next
// one. Use NewDecoder when the codec is the only consumer of the stream: it
// buffers and is considerably faster.
func NewReader(r io.Reader) Reader {
	if br, ok := r.(Reader); ok {
		return br
	}
	return &readerAdapter{r: r}
}

// writerAdapter adds the byte and string writes that an io.Writer lacks.
type writerAdapter struct {
	w   io.Writer
	buf [1]byte
}

func (w *writerAdapter) WriteByte(c byte) error {
	w.buf[0] = c
	_, err := w.w.Write(w.buf[:])
	return err
}

func (w *writerAdapter) Write(p []byte) (n int, err error) {
	return w.w.Write(p)
}

func (w *writerAdapter) WriteString(s string) (n int, err error) {
	return io.WriteString(w.w, s)
}

// readerAdapter adds the single-byte read that an io.Reader lacks.
type readerAdapter struct {
	r   io.Reader
	buf [1]byte
}

func (r *readerAdapter) ReadByte() (b byte, err error) {
	// ReadFull, not io.ReadFull: a reader that keeps returning (0, nil) must fail
	// with io.ErrNoProgress instead of spinning.
	if _, err = ReadFull(r.r, r.buf[:]); err != nil {
		return
	}
	return r.buf[0], nil
}

func (r *readerAdapter) Read(p []byte) (n int, err error) {
	return r.r.Read(p)
}

// Encoder owns one buffered writer for the lifetime of a stream.
//
// Encode allocates a bufio.Writer per call; an Encoder keeps one, so a loop that
// writes many messages allocates nothing after the first. An Encoder is not safe
// for concurrent use.
type Encoder struct {
	bw *bufio.Writer
	w  Writer
}

// NewEncoder returns an Encoder that writes to w.
//
// A w that already implements Writer (a *bufio.Writer, for example) is used
// directly; anything else is wrapped in one.
func NewEncoder(w io.Writer) *Encoder {
	if bw, ok := w.(*bufio.Writer); ok {
		return &Encoder{bw: bw, w: bw}
	}
	if sw, ok := w.(Writer); ok {
		return &Encoder{w: sw}
	}
	bw := bufio.NewWriter(w)
	return &Encoder{bw: bw, w: bw}
}

// Writer returns the buffered writer the codecs write to.
func (e *Encoder) Writer() Writer {
	return e.w
}

// Flush writes everything that is still buffered.
func (e *Encoder) Flush() error {
	if e.bw == nil {
		return nil
	}
	return e.bw.Flush()
}

// Reset points the Encoder at w. Bytes that are still buffered are dropped
// without being written, so flush first when they matter.
func (e *Encoder) Reset(w io.Writer) {
	if e.bw != nil {
		e.bw.Reset(w)
		return
	}
	*e = *NewEncoder(w)
}

// Decoder owns one buffered reader for the lifetime of a stream.
//
// Decode does not buffer when the reader cannot read single bytes, because it
// cannot know whether the caller still needs the bytes it would read ahead.
// A Decoder is the right choice when the codec reads the stream to its end; it
// buffers once and reuses the buffer for every message.
//
// A Decoder is not safe for concurrent use.
type Decoder struct {
	br *bufio.Reader
	r  Reader
}

// NewDecoder returns a Decoder that reads from r.
func NewDecoder(r io.Reader) *Decoder {
	if br, ok := r.(*bufio.Reader); ok {
		return &Decoder{br: br, r: br}
	}
	if sr, ok := r.(Reader); ok {
		return &Decoder{r: sr}
	}
	br := bufio.NewReader(r)
	return &Decoder{br: br, r: br}
}

// Reader returns the buffered reader the codecs read from.
func (d *Decoder) Reader() Reader {
	return d.r
}

// Reset points the Decoder at r. Bytes that the previous reader had buffered
// but the codec did not consume are dropped, so reset only at a message
// boundary.
func (d *Decoder) Reset(r io.Reader) {
	if d.br != nil {
		d.br.Reset(r)
		return
	}
	*d = *NewDecoder(r)
}

// Encode writes v to w.
//
// When w cannot write single bytes the writes are buffered for the duration of
// the call and flushed before Encode returns. The buffer is allocated per call;
// use an Encoder in a loop.
func Encode[T any](s Serializer[T], w io.Writer, v T) (n int, err error) {
	size := s.Size(v)
	if sw, ok := w.(Writer); ok {
		n, err = s.Marshal(v, sw)
		return checkStreamSize(n, size, err)
	}
	bw := writerPool.Get().(*bufio.Writer)
	bw.Reset(w)
	n, err = s.Marshal(v, bw)
	if ferr := bw.Flush(); err == nil {
		err = ferr
	}
	bw.Reset(io.Discard)
	writerPool.Put(bw)
	return checkStreamSize(n, size, err)
}

// checkStreamSize reports a codec that wrote a different number of bytes than
// its Size method promised. A stream cannot roll back, so the error is returned
// after the bytes were written.
func checkStreamSize(n, size int, err error) (int, error) {
	if err != nil {
		return n, err
	}
	if n != size {
		return n, fmt.Errorf("%w: serializer wrote %d of %d bytes", binco.ErrWrongSize, n, size)
	}
	return n, nil
}

// EncodeTo writes v through an Encoder that the caller reuses.
func EncodeTo[T any](e *Encoder, s Serializer[T], v T) (n int, err error) {
	n, err = s.Marshal(v, e.Writer())
	return checkStreamSize(n, s.Size(v), err)
}

// Decode reads a value from r.
//
// A reader that cannot read single bytes is wrapped in an adapter that reads
// exactly one byte per call. That is slower than buffering, but it never
// consumes bytes that belong to the next value: buffering per call used to
// swallow the next message of a shared stream. Use a Decoder when the codec owns
// the stream.
func Decode[T any](s Serializer[T], r io.Reader) (v T, n int, err error) {
	return s.Unmarshal(NewReader(r))
}

// DecodeFrom reads one value through a Decoder that the caller reuses.
func DecodeFrom[T any](d *Decoder, s Serializer[T]) (v T, n int, err error) {
	return s.Unmarshal(d.Reader())
}

// maxEmptyReads is the number of consecutive (0, nil) reads a stream may make
// before it is considered stalled. It is the bound io.ReadAll uses.
const maxEmptyReads = 100

// errNegativeRead reports a reader that returned a negative count.
var errNegativeRead = errors.New("stream: reader returned a negative count")

// CopyN copies exactly n bytes from src to dst.
//
// written is the number of bytes copied, which is smaller than n when the stream
// ends early (io.ErrUnexpectedEOF) or stalls (io.ErrNoProgress).
func CopyN(dst io.Writer, src io.Reader, n int64) (written int64, err error) {
	var buf [4096]byte
	empty := 0
	for written < n {
		if empty >= maxEmptyReads {
			return written, io.ErrNoProgress
		}
		want := int64(len(buf))
		if remaining := n - written; remaining < want {
			want = remaining
		}
		m, rerr := src.Read(buf[:want])
		if m < 0 {
			return written, errNegativeRead
		}
		if m > 0 {
			empty = 0
			w, werr := dst.Write(buf[:m])
			written += int64(w)
			if werr != nil {
				return written, werr
			}
			if w != m {
				return written, io.ErrShortWrite
			}
		} else if rerr == nil {
			empty++
		}
		if rerr != nil {
			if rerr == io.EOF {
				// The same distinction as io.ReadFull: nothing read is a clean
				// end of stream, a partial value is a truncation. Callers that
				// have already consumed part of the value (the blob decoders,
				// which read a length first) map io.EOF themselves.
				if written > 0 && written < n {
					return written, io.ErrUnexpectedEOF
				}
				if written >= n {
					return written, nil
				}
				return written, io.EOF
			}
			return written, rerr
		}
	}
	return written, nil
}

// ReadFull reads exactly len(buf) bytes, with the same stall guard as CopyN.
//
// A stream that ends before the first byte returns io.EOF; a value that starts and
// does not finish returns io.ErrUnexpectedEOF.
func ReadFull(r io.Reader, buf []byte) (n int, err error) {
	if len(buf) == 0 {
		return 0, nil
	}
	var n1 int64
	n1, err = CopyN(&sliceWriter{buf: buf}, r, int64(len(buf)))
	return int(n1), err
}

// sliceWriter writes into a fixed buffer without allocating.
type sliceWriter struct {
	buf []byte
	n   int
}

func (w *sliceWriter) Write(p []byte) (int, error) {
	n := copy(w.buf[w.n:], p)
	w.n += n
	return n, nil
}

// ReadFixed reads exactly length bytes. It returns the bytes plus the number
// read, which is smaller than length on a truncated stream.
//
// The length has already been read when this is called, so a stream that ends
// inside the body is io.ErrUnexpectedEOF even if no body byte arrived.
func ReadFixed(r io.Reader, length int) (body []byte, n int, err error) {
	if length == 0 {
		return []byte{}, 0, nil
	}
	var buf bytes.Buffer
	n1, err := CopyN(&buf, r, int64(length))
	if err != nil {
		if err == io.EOF {
			// The length was already read, so the stream ends inside the value.
			err = io.ErrUnexpectedEOF
		}
		return nil, int(n1), err
	}
	return buf.Bytes(), int(n1), nil
}

// DiscardFixed skips exactly length bytes.
func DiscardFixed(r io.Reader, length int) (n int, err error) {
	if length == 0 {
		return 0, nil
	}
	n1, err := CopyN(io.Discard, r, int64(length))
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return int(n1), err
}
