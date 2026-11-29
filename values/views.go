package values

import (
	unsafe_mod "unsafe"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/varint"
)

// The codecs in this file produce the same bytes as String and ByteSlice, but
// they hand out strings and byte slices that point into the input buffer
// instead of copying it. That makes them the fastest option in this module, at
// one cost: a decoded string or slice is only valid while its buffer is, and
// must not be modified. Reusing the buffer (for example through a sync.Pool of
// read buffers) silently mutates values that were already decoded, and any
// small string keeps the whole buffer alive.

// StringView serializes a string. Decoding returns a string that shares memory with the input buffer.
var StringView = NewStringViewSerializer()

// NewStringViewSerializer returns a string serializer whose length codec can be replaced through opts.
//
// A WithStringLenValidator option is honoured. The decoded string aliases the
// input buffer: it is only valid while that buffer is, and the buffer must not
// be reused or modified. Use String when the value outlives the buffer.
func NewStringViewSerializer(opts ...StringSetOption) binco.Serializer[string] {
	o := StringOptions{}
	ApplyStringOptions(opts, &o)

	s := newViewText(o)
	if o.LenValidator != nil {
		return checkedViewText{s, o.LenValidator}
	}
	return s
}

func newViewText(o StringOptions) viewText {
	var lenSerializer binco.Serializer[int] = varint.PositiveInt
	if o.LenSerializer != nil {
		lenSerializer = o.LenSerializer
	}
	return viewText{lenSerializer}
}

type viewText struct {
	len binco.Serializer[int]
}

func (s viewText) Marshal(v string, bs []byte) (n int) {
	return MarshalString(v, s.len, bs)
}

func (s viewText) Unmarshal(bs []byte) (v string, n int, err error) {
	length, n, err := s.len.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := viewBody(bs, n, length)
	if err != nil {
		return "", n, err
	}
	if len(body) == 0 {
		return "", end, nil
	}
	return unsafe_mod.String(&body[0], len(body)), end, nil
}

func (s viewText) Size(v string) (size int) {
	return SizeString(v, s.len)
}

func (s viewText) Skip(bs []byte) (n int, err error) {
	return SkipString(s.len, bs)
}

type checkedViewText struct {
	viewText
	lenVl binco.Validator[int]
}

func (s checkedViewText) Unmarshal(bs []byte) (v string, n int, err error) {
	length, n, err := s.len.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := viewBody(bs, n, length)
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

// viewBody returns the length bytes that follow the decoded length and the
// offset of the first byte after them. binco.CheckLength keeps the arithmetic
// overflow-safe, so a hostile length cannot wrap into a slice panic.
func viewBody(bs []byte, n, length int) (body []byte, end int, err error) {
	if err = binco.CheckLength(bs, n, length); err != nil {
		return nil, n, err
	}
	return bs[n : n+length], n + length, nil
}

// ByteSliceView serializes a byte slice. Decoding returns a slice that shares memory with the input buffer.
var ByteSliceView = NewByteSliceViewSerializer()

// NewByteSliceViewSerializer returns a byte slice serializer whose length codec
// can be replaced. A WithBytesLenValidator option is honoured.
//
// The decoded slice aliases the input buffer; do not modify it and do not reuse
// the buffer while the slice is alive. Use ByteSlice when the value outlives
// the buffer.
func NewByteSliceViewSerializer(opts ...BytesSetOption) binco.Serializer[[]byte] {
	o := BytesOptions{}
	ApplyBytesOptions(opts, &o)

	s := newBlobView(o)
	if o.LenValidator != nil {
		return checkedViewBlob{s, o.LenValidator}
	}
	return s
}

func newBlobView(o BytesOptions) blobView {
	var lenSerializer binco.Serializer[int] = varint.PositiveInt
	if o.LenSerializer != nil {
		lenSerializer = o.LenSerializer
	}
	return blobView{lenSerializer}
}

type blobView struct {
	lenSerializer binco.Serializer[int]
}

func (s blobView) Marshal(v []byte, bs []byte) (n int) {
	return MarshalByteSlice(v, s.lenSerializer, bs)
}

func (s blobView) Unmarshal(bs []byte) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := viewBody(bs, n, length)
	if err != nil {
		return nil, n, err
	}
	if len(body) == 0 {
		return []byte{}, end, nil
	}
	return body, end, nil
}

func (s blobView) Size(v []byte) (size int) {
	return SizeByteSlice(v, s.lenSerializer)
}

func (s blobView) Skip(bs []byte) (n int, err error) {
	return SkipByteSlice(s.lenSerializer, bs)
}

type checkedViewBlob struct {
	blobView
	lenVl binco.Validator[int]
}

func (s checkedViewBlob) Unmarshal(bs []byte) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := viewBody(bs, n, length)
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

// UnmarshalBudget decodes a string view, charging its body against budget.
func (s viewText) UnmarshalBudget(bs []byte, budget *binco.Budget) (v string, n int, err error) {
	length, n, err := s.len.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLengthBudget(bs, n, length, budget); err != nil {
		return "", n, err
	}
	body := bs[n : n+length]
	if len(body) == 0 {
		return "", n + length, nil
	}
	return unsafe_mod.String(&body[0], len(body)), n + length, nil
}

// SkipBudget advances over a string view, charging its body.
func (s viewText) SkipBudget(bs []byte, budget *binco.Budget) (n int, err error) {
	length, n, err := s.len.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLengthBudget(bs, n, length, budget); err != nil {
		return n, err
	}
	return n + length, nil
}

// UnmarshalBudget decodes a validated string view, charging its body.
func (s checkedViewText) UnmarshalBudget(bs []byte, budget *binco.Budget) (v string, n int, err error) {
	v, n, err = s.viewText.UnmarshalBudget(bs, budget)
	if err != nil {
		return
	}
	if s.lenVl != nil {
		err = s.lenVl.Validate(len(v))
	}
	return
}

// UnmarshalBudget decodes a byte-slice view, charging its body.
func (s blobView) UnmarshalBudget(bs []byte, budget *binco.Budget) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLengthBudget(bs, n, length, budget); err != nil {
		return nil, n, err
	}
	if length == 0 {
		return []byte{}, n, nil
	}
	return bs[n : n+length], n + length, nil
}

// SkipBudget advances over a byte-slice view, charging its body.
func (s blobView) SkipBudget(bs []byte, budget *binco.Budget) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLengthBudget(bs, n, length, budget); err != nil {
		return n, err
	}
	return n + length, nil
}

// UnmarshalBudget decodes a validated byte-slice view, charging its body.
func (s checkedViewBlob) UnmarshalBudget(bs []byte, budget *binco.Budget) (v []byte, n int, err error) {
	v, n, err = s.blobView.UnmarshalBudget(bs, budget)
	if err != nil {
		return
	}
	if s.lenVl != nil {
		err = s.lenVl.Validate(len(v))
	}
	return
}
