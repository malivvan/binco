package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"testing"
)

func TestNumEncoding(t *testing.T) {
	tests := []struct {
		enc  emitter.NumEncoding
		pkg  string
		lenS string
	}{
		{emitter.NumEncodingUndefined, "varint", "varint.PositiveInt"},
		{emitter.NumEncodingVarint, "varint", "varint.Int"},
		{emitter.NumEncodingVarintPositive, "varint", "varint.PositiveInt"},
		{emitter.NumEncodingRaw, "scalar", "scalar.Int"},
	}
	for _, tc := range tests {
		if got := tc.enc.Package(); got != tc.pkg {
			t.Fatalf("%v.Package() = %q, want %q", tc.enc, got, tc.pkg)
		}
		if got := tc.enc.LenSerializer(); got != tc.lenS {
			t.Fatalf("%v.LenSerializer() = %q, want %q", tc.enc, got, tc.lenS)
		}
	}
	checkPanics(t, func() { emitter.NumEncoding(99).Package() })
	checkPanics(t, func() { emitter.NumEncoding(99).LenSerializer() })
}

func TestTimeUnit(t *testing.T) {
	tests := []struct {
		unit       emitter.TimeUnit
		serializer string
	}{
		{emitter.TimeUnitSec, "TimeUnix"},
		{emitter.TimeUnitMilli, "TimeUnixMilli"},
		{emitter.TimeUnitMicro, "TimeUnixMicro"},
		{emitter.TimeUnitNano, "TimeUnixNano"},
		{emitter.TimeUnitSecUTC, "TimeUnixUTC"},
		{emitter.TimeUnitMilliUTC, "TimeUnixMilliUTC"},
		{emitter.TimeUnitMicroUTC, "TimeUnixMicroUTC"},
		{emitter.TimeUnitNanoUTC, "TimeUnixNanoUTC"},
	}
	for _, tc := range tests {
		if got := tc.unit.Serializer(); got != tc.serializer {
			t.Fatalf("%v.Serializer() = %q, want %q", tc.unit, got, tc.serializer)
		}
	}
	checkPanics(t, func() { emitter.TimeUnit(99).Serializer() })
}

func TestTypeOptions(t *testing.T) {
	o := emitter.TypeOptions{}
	emitter.ApplyTypeOptions(&o,
		emitter.WithNumEncoding(emitter.NumEncodingRaw),
		emitter.WithTimeUnit(emitter.TimeUnitNano),
		emitter.WithTypeValidator("Validate"),
		emitter.WithLenEncoding(emitter.NumEncodingVarint),
		emitter.WithLenValidator("ValidateLen"),
		emitter.WithElemValidator("ValidateElem"),
		emitter.WithKeyValidator("ValidateKey"),
		nil,
	)
	if o.NumEncoding != emitter.NumEncodingRaw || o.TimeUnit != emitter.TimeUnitNano ||
		o.Validator != "Validate" || o.LenEnc != emitter.NumEncodingVarint ||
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
