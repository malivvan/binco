package gen_test

import (
	"github.com/malivvan/binco/gen"
	"testing"
)

func TestNumEncoding(t *testing.T) {
	tests := []struct {
		enc  gen.NumEncoding
		pkg  string
		lenS string
	}{
		{gen.NumEncodingUndefined, "varint", "varint.PositiveInt"},
		{gen.NumEncodingVarint, "varint", "varint.Int"},
		{gen.NumEncodingVarintPositive, "varint", "varint.PositiveInt"},
		{gen.NumEncodingRaw, "fixed", "fixed.Int"},
	}
	for _, tc := range tests {
		if got := tc.enc.Package(); got != tc.pkg {
			t.Fatalf("%v.Package() = %q, want %q", tc.enc, got, tc.pkg)
		}
		if got := tc.enc.LenSerializer(); got != tc.lenS {
			t.Fatalf("%v.LenSerializer() = %q, want %q", tc.enc, got, tc.lenS)
		}
	}
	checkPanics(t, func() { gen.NumEncoding(99).Package() })
	checkPanics(t, func() { gen.NumEncoding(99).LenSerializer() })
}

func TestTimeUnit(t *testing.T) {
	tests := []struct {
		unit       gen.TimeUnit
		serializer string
	}{
		{gen.TimeUnitSec, "TimeUnix"},
		{gen.TimeUnitMilli, "TimeUnixMilli"},
		{gen.TimeUnitMicro, "TimeUnixMicro"},
		{gen.TimeUnitNano, "TimeUnixNano"},
		{gen.TimeUnitSecUTC, "TimeUnixUTC"},
		{gen.TimeUnitMilliUTC, "TimeUnixMilliUTC"},
		{gen.TimeUnitMicroUTC, "TimeUnixMicroUTC"},
		{gen.TimeUnitNanoUTC, "TimeUnixNanoUTC"},
	}
	for _, tc := range tests {
		if got := tc.unit.Serializer(); got != tc.serializer {
			t.Fatalf("%v.Serializer() = %q, want %q", tc.unit, got, tc.serializer)
		}
	}
	checkPanics(t, func() { gen.TimeUnit(99).Serializer() })
}

func TestTypeOptions(t *testing.T) {
	o := gen.TypeOptions{}
	gen.ApplyTypeOptions(&o,
		gen.WithNumEncoding(gen.NumEncodingRaw),
		gen.WithTimeUnit(gen.TimeUnitNano),
		gen.WithTypeValidator("Validate"),
		gen.WithLenEncoding(gen.NumEncodingVarint),
		gen.WithLenValidator("ValidateLen"),
		gen.WithElemValidator("ValidateElem"),
		gen.WithKeyValidator("ValidateKey"),
		nil,
	)
	if o.NumEncoding != gen.NumEncodingRaw || o.TimeUnit != gen.TimeUnitNano ||
		o.Validator != "Validate" || o.LenEnc != gen.NumEncodingVarint ||
		o.LenValidator != "ValidateLen" || o.ElemValidator != "ValidateElem" ||
		o.KeyValidator != "ValidateKey" {
		t.Fatalf("unexpected options %+v", o)
	}
}

func checkPanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("no panic")
		}
	}()
	fn()
}
