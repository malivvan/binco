package emitter

import (
	"testing"
)

// TestNativeRulesHonoursPerTypeOptions checks the unsafe-mode table: a pinned
// number encoding, a pinned time unit, and the wire byte-slice codec.
func TestNativeRulesHonoursPerTypeOptions(t *testing.T) {
	tops := TypeOptions{
		NumEncoding: NumEncodingRaw,
		TimeUnit:    TimeUnitNano,
	}
	rules := nativeRules(tops, GeneratorOptions{Wire: true})
	if got := rules["int64"].pkg; got != NumEncodingRaw.Package() {
		t.Fatalf("int64 rule = %q, want %q", got, NumEncodingRaw.Package())
	}
	if got := rules[TimeSerializerRule].name; got != TimeUnitNano.Serializer() {
		t.Fatalf("time rule = %q, want %q", got, TimeUnitNano.Serializer())
	}
	// A wire cannot hand out a view of bytes it has not read, so the unsafe
	// wire mode keeps the copying byte-slice codec.
	if got := rules["[]byte"]; got != (codecRef{pkg: ValuePkg}) {
		t.Fatalf("[]byte rule = %+v, want the copying codec of %q", got, ValuePkg)
	}
}
