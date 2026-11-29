package gen

import (
	"testing"
)

// TestNativeRulesHonoursPerTypeConfig checks the unsafe-mode table: a pinned
// number encoding, a pinned time unit, and the stream byte-slice codec.
func TestNativeRulesHonoursPerTypeConfig(t *testing.T) {
	tops := TypeConfig{
		NumEncoding: NumEncodingFixed,
		TimeUnit:    TimeUnitNano,
	}
	rules := nativeRules(tops, GeneratorConfig{Stream: true})
	if got := rules["int64"].pkg; got != NumEncodingFixed.Package() {
		t.Fatalf("int64 rule = %q, want %q", got, NumEncodingFixed.Package())
	}
	if got := rules[timeSerializerRule].name; got != TimeUnitNano.Serializer() {
		t.Fatalf("time rule = %q, want %q", got, TimeUnitNano.Serializer())
	}
	// A stream cannot hand out a view of bytes it has not read, so the unsafe
	// stream mode keeps the copying byte-slice codec.
	if got := rules["[]byte"]; got != (codecRef{pkg: valuesPkg}) {
		t.Fatalf("[]byte rule = %+v, want the copying codec of %q", got, valuesPkg)
	}
}
