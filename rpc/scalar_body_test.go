package rpc

import (
	"reflect"
	"testing"
	"time"
)

// TestScalarRoundTrip covers every scalar body type through both the encode and
// the decode switch.
func TestScalarRoundTrip(t *testing.T) {
	stamp := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cases := []struct {
		name string
		v    interface{}
		dst  interface{}
	}{
		{"bool", true, new(bool)},
		{"int", -7, new(int)},
		{"int8", int8(-8), new(int8)},
		{"int16", int16(-16), new(int16)},
		{"int32", int32(-32), new(int32)},
		{"int64", int64(-64), new(int64)},
		{"uint", uint(7), new(uint)},
		{"uint8", uint8(8), new(uint8)},
		{"uint16", uint16(16), new(uint16)},
		{"uint32", uint32(32), new(uint32)},
		{"uint64", uint64(64), new(uint64)},
		{"float32", float32(1.5), new(float32)},
		{"float64", -2.25, new(float64)},
		{"complex64", complex64(1 + 2i), new(complex64)},
		{"complex128", complex128(3 - 4i), new(complex128)},
		{"time", stamp, new(time.Time)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := ValueToBytes(tc.v)
			if data == nil {
				t.Fatalf("ValueToBytes(%v) = nil", tc.v)
			}
			if err := BytesToValue(data, tc.dst); err != nil {
				t.Fatalf("BytesToValue(%v) = %v", tc.v, err)
			}
			got := reflect.ValueOf(tc.dst).Elem().Interface()
			if !reflect.DeepEqual(got, tc.v) {
				t.Fatalf("round trip = %#v, want %#v", got, tc.v)
			}
		})
	}
}
