package emitter

// StructOptions holds the validator, the per-field options and the underlying
// time options of a struct.
type StructOptions struct {
	Validator      string
	Fields         []FieldOptions
	UnderlyingTime []UnderlyingTimeOption
}

// StructOption changes one field of StructOptions.
type StructOption func(o *StructOptions)

// WithStructValidator names a function called with the decoded struct.
func WithStructValidator(validator string) StructOption {
	return func(o *StructOptions) {
		o.Validator = validator
	}
}

// WithField appends the options of the next field; pass one call per field.
func WithField(opts ...FieldOption) StructOption {
	return func(o *StructOptions) {
		fopts := FieldOptions{}
		ApplyFieldOptions(&fopts, opts...)
		o.Fields = append(o.Fields, fopts)
	}
}

// WithUnderlyingTime treats the struct as a wrapper around time.Time.
func WithUnderlyingTime(opts ...UnderlyingTimeOption) StructOption {
	return func(o *StructOptions) {
		if o.UnderlyingTime == nil {
			o.UnderlyingTime = make([]UnderlyingTimeOption, 0)
		}
		o.UnderlyingTime = append(o.UnderlyingTime, opts...)
	}
}

// ApplyStructOptions runs opts in order, skipping nil entries.
func ApplyStructOptions(opts []StructOption, o *StructOptions) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}
