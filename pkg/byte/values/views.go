package values

import (
	unsafe_mod "unsafe"

	"github.com/malivvan/binco"

	varint "github.com/malivvan/binco/pkg/byte/varint"
)

// The codecs in this file produce the same bytes as String and ByteSlice, but
// they hand out strings and byte slices that point into the input buffer
// instead of copying it. That makes them the fastest option in this module, at
// one cost: a decoded string or slice is only valid while its buffer is, and
// must not be modified. Reusing the buffer (for example through a sync.Pool of
// read buffers) silently mutates values that were already decoded, and any
// small string keeps the whole buffer alive.

// StringView serializes a string. Decoding returns a string that shares memory with the input buffer.
var StringView = NewStringViewSerializer(nil)

// NewStringViewSerializer returns a string serializer configured by conf.
//
// A StringConfig replaces the length codec and can bound a length; a nil field
// keeps the default. The decoded string aliases the input buffer: it is only
// valid while that buffer is, and the buffer must not be reused or modified.
// Use String when the value outlives the buffer.
func NewStringViewSerializer(conf *StringConfig) binco.Serializer[string] {
	cfg := configOf(conf)
	s := newViewText(cfg)
	if cfg.LenValidator != nil {
		return checkedViewTextCodec{s, cfg.LenValidator}
	}
	return s
}

func newViewText(cfg StringConfig) viewTextCodec {
	var lenSerializer binco.Serializer[int] = varint.PositiveInt
	if cfg.LenSerializer != nil {
		lenSerializer = cfg.LenSerializer
	}
	return viewTextCodec{lenSerializer}
}

type viewTextCodec struct {
	len binco.Serializer[int]
}

func (s viewTextCodec) Marshal(v string, bs []byte) (n int) {
	return MarshalString(v, s.len, bs)
}

func (s viewTextCodec) Unmarshal(bs []byte) (v string, n int, err error) {
	length, n, err := s.len.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := fixedBody(bs, n, length)
	if err != nil {
		return "", n, err
	}
	if len(body) == 0 {
		return "", end, nil
	}
	return unsafe_mod.String(&body[0], len(body)), end, nil
}

func (s viewTextCodec) Size(v string) (size int) {
	return SizeString(v, s.len)
}

func (s viewTextCodec) Skip(bs []byte) (n int, err error) {
	return SkipString(s.len, bs)
}

type checkedViewTextCodec struct {
	viewTextCodec
	lenVl binco.Validator[int]
}

func (s checkedViewTextCodec) Unmarshal(bs []byte) (v string, n int, err error) {
	length, n, err := s.len.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := fixedBody(bs, n, length)
	if err != nil {
		return "", n, err
	}
	if s.lenVl != nil {
		if err := s.lenVl.Validate(length); err != nil {
			return "", n, err
		}
	}
	if len(body) == 0 {
		return "", end, nil
	}
	return unsafe_mod.String(&body[0], len(body)), end, nil
}

// ByteSliceView serializes a byte slice. Decoding returns a slice that shares memory with the input buffer.
var ByteSliceView = NewByteSliceViewSerializer(nil)

// NewByteSliceViewSerializer returns a byte slice serializer whose length codec
// can be replaced and a length can be bounded; a nil field keeps the default.
//
// The decoded slice aliases the input buffer; do not modify it and do not reuse
// the buffer while the slice is alive. Use ByteSlice when the value outlives
// the buffer.
func NewByteSliceViewSerializer(conf *BytesConfig) binco.Serializer[[]byte] {
	cfg := configOf(conf)
	s := newBlobView(cfg)
	if cfg.LenValidator != nil {
		return checkedViewBlobCodec{s, cfg.LenValidator}
	}
	return s
}

func newBlobView(cfg BytesConfig) viewBlobCodec {
	var lenSerializer binco.Serializer[int] = varint.PositiveInt
	if cfg.LenSerializer != nil {
		lenSerializer = cfg.LenSerializer
	}
	return viewBlobCodec{lenSerializer}
}

type viewBlobCodec struct {
	lenSerializer binco.Serializer[int]
}

func (s viewBlobCodec) Marshal(v []byte, bs []byte) (n int) {
	return MarshalByteSlice(v, s.lenSerializer, bs)
}

func (s viewBlobCodec) Unmarshal(bs []byte) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := fixedBody(bs, n, length)
	if err != nil {
		return nil, n, err
	}
	if len(body) == 0 {
		return []byte{}, end, nil
	}
	return body, end, nil
}

func (s viewBlobCodec) Size(v []byte) (size int) {
	return SizeByteSlice(v, s.lenSerializer)
}

func (s viewBlobCodec) Skip(bs []byte) (n int, err error) {
	return SkipByteSlice(s.lenSerializer, bs)
}

type checkedViewBlobCodec struct {
	viewBlobCodec
	lenVl binco.Validator[int]
}

func (s checkedViewBlobCodec) Unmarshal(bs []byte) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := fixedBody(bs, n, length)
	if err != nil {
		return nil, n, err
	}
	if s.lenVl != nil {
		if err := s.lenVl.Validate(length); err != nil {
			return nil, n, err
		}
	}
	if len(body) == 0 {
		return []byte{}, end, nil
	}
	return body, end, nil
}
