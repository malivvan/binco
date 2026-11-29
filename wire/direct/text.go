package direct

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal"
	"github.com/malivvan/binco/wire"
	stropts "github.com/malivvan/binco/wire/config/string"
	"github.com/malivvan/binco/wire/values"
	"github.com/malivvan/binco/wire/varint"
)

// String serializes a string; decoding allocates a fresh one, because a wire cannot hand out a view of unread bytes.
var String = NewStringSerializer()

// NewStringSerializer returns a string serializer whose length codec can be replaced through opts.
//
// A WithLenValidator option is honoured.
func NewStringSerializer(opts ...stropts.SetOption) wire.Serializer[string] {
	o := stropts.Options{}
	stropts.Apply(opts, &o)

	s := newTextView(o)
	if o.LenVl != nil {
		return checkedText{s, o.LenVl}
	}
	return s
}

func newTextView(o stropts.Options) textView {
	var lenSerializer wire.Serializer[int] = varint.PositiveInt
	if o.LenSerializer != nil {
		lenSerializer = o.LenSerializer
	}
	return textView{lenSerializer}
}

type textView struct {
	lenSerializer wire.Serializer[int]
}

func (s textView) Marshal(v string, w wire.Writer) (n int, err error) {
	return values.MarshalString(v, s.lenSerializer, w)
}

func (s textView) Unmarshal(r wire.Reader) (v string, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return "", n, binco.ErrNegativeLength
	}
	var n1 int
	var body []byte
	body, n1, err = internal.ReadFixed(r, length)
	n += n1
	if err != nil {
		return
	}
	return string(body), n, nil
}

func (s textView) Size(v string) (n int) {
	return values.SizeString(v, s.lenSerializer)
}

func (s textView) Skip(r wire.Reader) (n int, err error) {
	return values.SkipString(r, s.lenSerializer)
}

type checkedText struct {
	textView
	lenVl binco.Validator[int]
}

func (s checkedText) Unmarshal(r wire.Reader) (v string, n int, err error) {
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
	body, n1, err = internal.ReadFixed(r, length)
	n += n1
	if err != nil {
		return
	}
	return string(body), n, nil
}

// UnmarshalBudget decodes a string, charging its body.
func (s textView) UnmarshalBudget(r wire.Reader, budget *binco.Budget) (v string, n int, err error) {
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
	body, n1, err = internal.ReadFixed(r, length)
	n += n1
	if err != nil {
		return
	}
	return string(body), n, nil
}

// SkipBudget advances over a string, charging its body.
func (s textView) SkipBudget(r wire.Reader, budget *binco.Budget) (n int, err error) {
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
	n1, err = internal.DiscardFixed(r, length)
	n += n1
	return
}

// UnmarshalBudget decodes a validated string, charging its body.
func (s checkedText) UnmarshalBudget(r wire.Reader, budget *binco.Budget) (v string, n int, err error) {
	v, n, err = s.textView.UnmarshalBudget(r, budget)
	if err != nil {
		return
	}
	if s.lenVl != nil {
		err = s.lenVl.Validate(len(v))
	}
	return
}
