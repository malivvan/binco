package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"testing"
)

func TestStructOptions(t *testing.T) {
	o := emitter.StructOptions{}
	emitter.ApplyStructOptions([]emitter.StructOption{
		emitter.WithStructValidator("Validate"),
		emitter.WithField(),
		emitter.WithField(emitter.WithFieldIgnore()),
		emitter.WithUnderlyingTime(
			emitter.WithUnderlyingTimeUnit(emitter.TimeUnitMilli)),
		nil,
	}, &o)
	if o.Validator != "Validate" {
		t.Fatalf("Validator = %q", o.Validator)
	}
	if len(o.Fields) != 2 {
		t.Fatalf("Fields = %d, want 2", len(o.Fields))
	}
	if o.Fields[0].Ignore || !o.Fields[1].Ignore {
		t.Fatalf("unexpected fields %+v", o.Fields)
	}
	if len(o.UnderlyingTime) != 1 {
		t.Fatalf("UnderlyingTime = %d", len(o.UnderlyingTime))
	}
	uops := emitter.UnderlyingTimeOptions{}
	emitter.ApplyUnderlyingTimeOptions(o.UnderlyingTime, &uops)
	if uops.TimeUnit != emitter.TimeUnitMilli {
		t.Fatalf("TimeUnit = %v", uops.TimeUnit)
	}

	timeOnly := emitter.StructOptions{}
	emitter.ApplyStructOptions([]emitter.StructOption{emitter.WithUnderlyingTime()}, &timeOnly)
	if timeOnly.UnderlyingTime == nil {
		t.Fatal("WithUnderlyingTime() did not enable the underlying time mode")
	}
	if len(timeOnly.UnderlyingTime) != 0 {
		t.Fatalf("UnderlyingTime = %d, want 0", len(timeOnly.UnderlyingTime))
	}
}
