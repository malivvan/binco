package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/varint"
)

// String serializes a string as a length-prefixed byte sequence.
var String = NewStringSerializer(nil)

// NewStringSerializer returns a string serializer configured by conf.
//
// A StringConfig replaces the length codec and can bound a length before it is
// used; a nil field keeps the default and a nil conf selects every default.
func NewStringSerializer(conf *StringConfig) binco.Serializer[string] {
	cfg := configOf(conf)
	s := newTextCodec(cfg)
	if cfg.LenValidator != nil {
		return checkedTextCodec{s, cfg.LenValidator}
	}
	return s
}

func newTextCodec(cfg StringConfig) textCodec {
	var lenSerializer binco.Serializer[int] = varint.PositiveInt
	if cfg.LenSerializer != nil {
		lenSerializer = cfg.LenSerializer
	}
	return textCodec{lenSerializer}
}

type textCodec struct {
	lenSerializer binco.Serializer[int]
}

func (s textCodec) Marshal(v string, bs []byte) (n int) {
	return MarshalString(v, s.lenSerializer, bs)
}

func (s textCodec) Unmarshal(bs []byte) (v string, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	body, end, err := fixedBody(bs, n, length)
	if err != nil {
		return "", n, err
	}
	return string(body), end, nil
}

func (s textCodec) Size(v string) (size int) {
	return SizeString(v, s.lenSerializer)
}

func (s textCodec) Skip(bs []byte) (n int, err error) {
	return SkipString(s.lenSerializer, bs)
}

type checkedTextCodec struct {
	textCodec
	lenVl binco.Validator[int]
}

func (s checkedTextCodec) Unmarshal(bs []byte) (v string, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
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
	return string(body), end, nil
}

// fixedBody returns the length bytes that follow the decoded length and the
// offset of the first byte after them.
//
// The bounds check is centralised in binco.CheckLength, which never adds n and
// length before comparing, so a length of MaxInt64 is rejected instead of
// wrapping into a slice panic.
func fixedBody(bs []byte, n, length int) (body []byte, end int, err error) {
	if err = binco.CheckLength(bs, n, length); err != nil {
		return nil, n, err
	}
	return bs[n : n+length], n + length, nil
}

// MarshalString writes v, prefixed by its length, into bs.
func MarshalString(v string, lenSerializer binco.Serializer[int], bs []byte) (n int) {
	length := len(v)
	n = lenSerializer.Marshal(length, bs)
	if len(bs)-n < length {
		panic(binco.ErrBufferTooSmall)
	}
	return n + copy(bs[n:], v)
}

// SizeString reports the encoded size of v.
func SizeString(v string, lenSerializer binco.Serializer[int]) (size int) {
	length := len(v)
	return lenSerializer.Size(length) + length
}

// SkipString advances over an encoded string.
func SkipString(lenSerializer binco.Serializer[int], bs []byte) (n int, err error) {
	length, n, err := lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return n, err
	}
	return n + length, nil
}

// ByteSlice serializes a byte slice as a length-prefixed byte sequence.
var ByteSlice = NewByteSliceSerializer(nil)

// NewByteSliceSerializer returns a byte slice serializer configured by conf.
//
// A BytesConfig replaces the length codec and can bound a length before it is
// used; a nil field keeps the default.
func NewByteSliceSerializer(conf *BytesConfig) binco.Serializer[[]byte] {
	cfg := configOf(conf)
	s := newBlobCodec(cfg)
	if cfg.LenValidator != nil {
		return checkedBlobCodec{s, cfg.LenValidator}
	}
	return s
}

func newBlobCodec(cfg BytesConfig) blobCodec {
	var lenSerializer binco.Serializer[int] = varint.PositiveInt
	if cfg.LenSerializer != nil {
		lenSerializer = cfg.LenSerializer
	}
	return blobCodec{lenSerializer}
}

type blobCodec struct {
	lenSerializer binco.Serializer[int]
}

func (s blobCodec) Marshal(v []byte, bs []byte) (n int) {
	return MarshalByteSlice(v, s.lenSerializer, bs)
}

func (s blobCodec) Unmarshal(bs []byte) (v []byte, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	// CheckLength also caps what make below may allocate: a hostile length can
	// never exceed the bytes that were actually supplied.
	body, end, err := fixedBody(bs, n, length)
	if err != nil {
		return nil, n, err
	}
	if length == 0 {
		return []byte{}, end, nil
	}
	v = make([]byte, length)
	copy(v, body)
	return v, end, nil
}

func (s blobCodec) Size(v []byte) (size int) {
	return SizeByteSlice(v, s.lenSerializer)
}

func (s blobCodec) Skip(bs []byte) (n int, err error) {
	return SkipByteSlice(s.lenSerializer, bs)
}

type checkedBlobCodec struct {
	blobCodec
	lenVl binco.Validator[int]
}

func (s checkedBlobCodec) Unmarshal(bs []byte) (v []byte, n int, err error) {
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
	if length == 0 {
		return []byte{}, end, nil
	}
	v = make([]byte, length)
	copy(v, body)
	return v, end, nil
}

// MarshalByteSlice writes v, prefixed by its length, into bs.
func MarshalByteSlice(v []byte, lenSerializer binco.Serializer[int], bs []byte) (n int) {
	length := len(v)
	n = lenSerializer.Marshal(length, bs)
	if len(bs)-n < length {
		panic(binco.ErrBufferTooSmall)
	}
	return n + copy(bs[n:], v)
}

// SizeByteSlice reports the encoded size of v.
func SizeByteSlice(v []byte, lenSerializer binco.Serializer[int]) (size int) {
	length := len(v)
	return lenSerializer.Size(length) + length
}

// SkipByteSlice advances over an encoded byte slice.
func SkipByteSlice(lenSerializer binco.Serializer[int], bs []byte) (n int, err error) {
	length, n, err := lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return n, err
	}
	return n + length, nil
}

// UnmarshalBudget decodes a string, charging its body against budget.
func (s textCodec) UnmarshalBudget(bs []byte, budget *binco.Budget) (v string, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLengthBudget(bs, n, length, budget); err != nil {
		return "", n, err
	}
	return string(bs[n : n+length]), n + length, nil
}

// SkipBudget advances over a string, charging its body against budget.
func (s textCodec) SkipBudget(bs []byte, budget *binco.Budget) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLengthBudget(bs, n, length, budget); err != nil {
		return n, err
	}
	return n + length, nil
}

// UnmarshalBudget decodes a validated string, charging its body.
func (s checkedTextCodec) UnmarshalBudget(bs []byte, budget *binco.Budget) (v string, n int, err error) {
	v, n, err = s.textCodec.UnmarshalBudget(bs, budget)
	if err != nil {
		return
	}
	if s.lenVl != nil {
		err = s.lenVl.Validate(len(v))
	}
	return
}

// UnmarshalBudget decodes a byte slice, charging its body against budget.
func (s blobCodec) UnmarshalBudget(bs []byte, budget *binco.Budget) (v []byte, n int, err error) {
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
	v = make([]byte, length)
	copy(v, bs[n:n+length])
	return v, n + length, nil
}

// SkipBudget advances over a byte slice, charging its body against budget.
func (s blobCodec) SkipBudget(bs []byte, budget *binco.Budget) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(bs)
	if err != nil {
		return
	}
	if err = binco.CheckLengthBudget(bs, n, length, budget); err != nil {
		return n, err
	}
	return n + length, nil
}

// UnmarshalBudget decodes a validated byte slice, charging its body.
func (s checkedBlobCodec) UnmarshalBudget(bs []byte, budget *binco.Budget) (v []byte, n int, err error) {
	v, n, err = s.blobCodec.UnmarshalBudget(bs, budget)
	if err != nil {
		return
	}
	if s.lenVl != nil {
		err = s.lenVl.Validate(len(v))
	}
	return
}
