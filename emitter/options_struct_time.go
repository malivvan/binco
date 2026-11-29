package emitter

// UnderlyingTimeOptions holds the unit used by a time.Time wrapper.
type UnderlyingTimeOptions struct {
	TimeUnit TimeUnit
}

// UnderlyingTimeOption changes one field of UnderlyingTimeOptions.
type UnderlyingTimeOption func(o *UnderlyingTimeOptions)

// WithUnderlyingTimeUnit chooses the unit of a time.Time wrapper.
func WithUnderlyingTimeUnit(timeUnit TimeUnit) UnderlyingTimeOption {
	return func(o *UnderlyingTimeOptions) {
		o.TimeUnit = timeUnit
	}
}

// ApplyUnderlyingTimeOptions runs opts in order, skipping nil entries.
func ApplyUnderlyingTimeOptions(opts []UnderlyingTimeOption, o *UnderlyingTimeOptions) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}
