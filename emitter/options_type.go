package emitter

// TypeOptions holds the codec choices of one type.
//
// Every option is ignored by the types it does not apply to, so a value can be
// passed to any Add* method.
type TypeOptions struct {
	TimeUnit TimeUnit

	NumEncoding   NumEncoding
	Validator     string
	LenEnc        NumEncoding
	LenValidator  string
	ElemValidator string
	KeyValidator  string
}

// TypeOption changes one field of TypeOptions.
type TypeOption func(o *TypeOptions)

// WithNumEncoding chooses the encoding of a number.
func WithNumEncoding(numEnc NumEncoding) TypeOption {
	return func(o *TypeOptions) {
		o.NumEncoding = numEnc
	}
}

// WithTimeUnit chooses the unit a time.Time is stored in.
func WithTimeUnit(timeUnit TimeUnit) TypeOption {
	return func(o *TypeOptions) {
		o.TimeUnit = timeUnit
	}
}

// WithTypeValidator names a function called with the decoded values.
func WithTypeValidator(vl string) TypeOption {
	return func(o *TypeOptions) {
		o.Validator = vl
	}
}

// WithLenEncoding chooses the encoding of a length.
func WithLenEncoding(lenEnc NumEncoding) TypeOption {
	return func(o *TypeOptions) {
		o.LenEnc = lenEnc
	}
}

// WithLenValidator names a function called with the decoded length.
func WithLenValidator(vl string) TypeOption {
	return func(o *TypeOptions) {
		o.LenValidator = vl
	}
}

// WithElemValidator names a function called with every decoded element.
func WithElemValidator(vl string) TypeOption {
	return func(o *TypeOptions) {
		o.ElemValidator = vl
	}
}

// WithKeyValidator names a function called with every decoded key.
func WithKeyValidator(v string) TypeOption {
	return func(o *TypeOptions) {
		o.KeyValidator = v
	}
}

// ApplyTypeOptions runs opts in order, skipping nil entries.
func ApplyTypeOptions(o *TypeOptions, opts ...TypeOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}
