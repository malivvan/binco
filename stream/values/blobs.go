package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal/streamio"
	"github.com/malivvan/binco/stream"
	bslopts "github.com/malivvan/binco/stream/config/byte_slice"
	stropts "github.com/malivvan/binco/stream/config/string"
	"github.com/malivvan/binco/stream/varint"
)

// String serializes a string as a length-prefixed byte sequence.
var String = NewStringSerializer()

// NewStringSerializer returns a string serializer whose length codec can be replaced through opts.
//
// A WithLenValidator option is honoured, so a length can be bounded before it
// is used.
func NewStringSerializer(opts ...stropts.SetOption) stream.Serializer[string] {
	o := stropts.Options{}
	stropts.Apply(opts, &o)

	s := newTextCodec(o)
	if o.LenVl != nil {
		return checkedText{s, o.LenVl}
	}
	return s
}

func newTextCodec(o stropts.Options) textCodec {
	var lenSerializer stream.Serializer[int] = varint.PositiveInt
	if o.LenSerializer != nil {
		lenSerializer = o.LenSerializer
	}
	return textCodec{lenSerializer}
}

type textCodec struct {
	lenSerializer stream.Serializer[int]
}

func (s textCodec) Marshal(v string, w stream.Writer) (n int, err error) {
	return MarshalString(v, s.lenSerializer, w)
}

func (s textCodec) Unmarshal(r stream.Reader) (v string, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return "", n, binco.ErrNegativeLength
	}
	var n1 int
	var body []byte
	body, n1, err = streamio.ReadFixed(r, length)
	n += n1
	if err != nil {
		return
	}
	return string(body), n, nil
}

func (s textCodec) Size(v string) (n int) {
	return SizeString(v, s.lenSerializer)
}

func (s textCodec) Skip(r stream.Reader) (n int, err error) {
	return SkipString(r, s.lenSerializer)
}

type checkedText struct {
	textCodec
	lenVl binco.Validator[int]
}

func (s checkedText) Unmarshal(r stream.Reader) (v string, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return "", n, binco.ErrNegativeLength
	}
	if s.lenVl != nil {
		if err := s.lenVl.Validate(length); err != nil {
			return "", n, err
		}
	}
	var n1 int
	var body []byte
	body, n1, err = streamio.ReadFixed(r, length)
	n += n1
	if err != nil {
		return
	}
	return string(body), n, nil
}

// MarshalString writes v, prefixed by its length, to w.
func MarshalString(v string, lenSerializer stream.Serializer[int], w stream.Writer) (n int, err error) {
	n, err = lenSerializer.Marshal(len(v), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = w.WriteString(v)
	n += n1
	return
}

// SizeString reports the encoded size of v.
func SizeString(v string, lenSerializer stream.Serializer[int]) (n int) {
	length := len(v)
	return lenSerializer.Size(length) + length
}

// SkipString advances over an encoded string.
func SkipString(r stream.Reader, lenSerializer stream.Serializer[int]) (n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	var n1 int
	n1, err = streamio.DiscardFixed(r, length)
	n += n1
	return
}

// ByteSlice serializes a byte slice as a length-prefixed byte sequence.
var ByteSlice = NewByteSliceSerializer()

// NewByteSliceSerializer returns a byte slice serializer whose length codec can be replaced.
func NewByteSliceSerializer(opts ...bslopts.SetOption) stream.Serializer[[]byte] {
	o := bslopts.Options{}
	bslopts.Apply(opts, &o)

	s := newBlobCodec(o)
	if o.LenVl != nil {
		return checkedBlob{s, o.LenVl}
	}
	return s
}

func newBlobCodec(o bslopts.Options) blobCodec {
	var lenSerializer stream.Serializer[int] = varint.PositiveInt
	if o.LenSerializer != nil {
		lenSerializer = o.LenSerializer
	}
	return blobCodec{lenSerializer}
}

type blobCodec struct {
	lenSerializer stream.Serializer[int]
}

func (s blobCodec) Marshal(v []byte, w stream.Writer) (n int, err error) {
	return MarshalByteSlice(v, s.lenSerializer, w)
}

// MarshalByteSlice writes v, prefixed by its length, to w.
func MarshalByteSlice(v []byte, lenSerializer stream.Serializer[int], w stream.Writer) (n int, err error) {
	n, err = lenSerializer.Marshal(len(v), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = w.Write(v)
	n += n1
	return
}

// SizeByteSlice reports the encoded size of v.
func SizeByteSlice(v []byte, lenSerializer stream.Serializer[int]) (n int) {
	return lenSerializer.Size(len(v)) + len(v)
}

// SkipByteSlice advances over an encoded byte slice.
func SkipByteSlice(r stream.Reader, lenSerializer stream.Serializer[int]) (n int, err error) {
	length, n, err := lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	var n1 int
	n1, err = streamio.DiscardFixed(r, length)
	n += n1
	return
}

func (s blobCodec) Unmarshal(r stream.Reader) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	var n1 int
	v, n1, err = streamio.ReadFixed(r, length)
	n += n1
	return
}

func (s blobCodec) Size(v []byte) (size int) {
	return SizeByteSlice(v, s.lenSerializer)
}

func (s blobCodec) Skip(r stream.Reader) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	var n1 int
	n1, err = streamio.DiscardFixed(r, length)
	n += n1
	return
}

type checkedBlob struct {
	blobCodec
	lenVl binco.Validator[int]
}

func (s checkedBlob) Unmarshal(r stream.Reader) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	if s.lenVl != nil {
		if err := s.lenVl.Validate(length); err != nil {
			return nil, n, err
		}
	}
	var n1 int
	v, n1, err = streamio.ReadFixed(r, length)
	n += n1
	return
}

// UnmarshalBudget decodes a string, charging its body against budget.
func (s textCodec) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v string, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return "", n, binco.ErrNegativeLength
	}
	if err = budget.AddBytes(length); err != nil {
		return "", n, err
	}
	var n1 int
	var body []byte
	body, n1, err = streamio.ReadFixed(r, length)
	n += n1
	if err != nil {
		return
	}
	return string(body), n, nil
}

// SkipBudget advances over a string, charging its body.
func (s textCodec) SkipBudget(r stream.Reader, budget *binco.Budget) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	if err = budget.AddBytes(length); err != nil {
		return n, err
	}
	var n1 int
	n1, err = streamio.DiscardFixed(r, length)
	n += n1
	return
}

// UnmarshalBudget decodes a validated string, charging its body.
func (s checkedText) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v string, n int, err error) {
	v, n, err = s.textCodec.UnmarshalBudget(r, budget)
	if err != nil {
		return
	}
	if s.lenVl != nil {
		err = s.lenVl.Validate(len(v))
	}
	return
}

// UnmarshalBudget decodes a byte slice, charging its body.
func (s blobCodec) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	if err = budget.AddBytes(length); err != nil {
		return nil, n, err
	}
	var n1 int
	v, n1, err = streamio.ReadFixed(r, length)
	n += n1
	return
}

// SkipBudget advances over a byte slice, charging its body.
func (s blobCodec) SkipBudget(r stream.Reader, budget *binco.Budget) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	if err = budget.AddBytes(length); err != nil {
		return n, err
	}
	var n1 int
	n1, err = streamio.DiscardFixed(r, length)
	n += n1
	return
}

// UnmarshalBudget decodes a validated byte slice, charging its body.
func (s checkedBlob) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v []byte, n int, err error) {
	v, n, err = s.blobCodec.UnmarshalBudget(r, budget)
	if err != nil {
		return
	}
	if s.lenVl != nil {
		err = s.lenVl.Validate(len(v))
	}
	return
}
