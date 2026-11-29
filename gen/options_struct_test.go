package gen_test

import (
	"github.com/malivvan/binco/gen"
	"testing"
)

func TestStructOptions(t *testing.T) {
	o := gen.StructOptions{}
	gen.ApplyStructOptions([]gen.StructOption{
		gen.WithStructValidator("Validate"),
		gen.WithField(),
		gen.WithField(gen.WithFieldIgnore()),
		gen.WithUnderlyingTime(
			gen.WithUnderlyingTimeUnit(gen.TimeUnitMilli)),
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
	uops := gen.UnderlyingTimeOptions{}
	gen.ApplyUnderlyingTimeOptions(o.UnderlyingTime, &uops)
	if uops.TimeUnit != gen.TimeUnitMilli {
		t.Fatalf("TimeUnit = %v", uops.TimeUnit)
	}

	timeOnly := gen.StructOptions{}
	gen.ApplyStructOptions([]gen.StructOption{gen.WithUnderlyingTime()}, &timeOnly)
	if timeOnly.UnderlyingTime == nil {
		t.Fatal("WithUnderlyingTime() did not enable the underlying time mode")
	}
	if len(timeOnly.UnderlyingTime) != 0 {
		t.Fatalf("UnderlyingTime = %d, want 0", len(timeOnly.UnderlyingTime))
	}
}
