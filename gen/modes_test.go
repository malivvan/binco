package gen

import (
	"testing"
)

// TestNativeRulesHonoursPerTypeConfig checks the unsafe-mode table: a pinned
// number encoding, a pinned time unit, and the wire byte-slice codec.
func TestNativeRulesHonoursPerTypeConfig(t *testing.T) {
	tops := TypeConfig{
		NumEncoding: NumEncodingFixed,
		TimeUnit:    TimeUnitNano,
	}
	rules := nativeRules(tops, GeneratorConfig{Wire: true})
	if got, want := rules["int64"].pkg, codecPackage("scalar", true); got != want {
		t.Fatalf("int64 rule = %q, want %q", got, want)
	}
	if got := rules[timeSerializerRule].name; got != TimeUnitNano.Serializer() {
		t.Fatalf("time rule = %q, want %q", got, TimeUnitNano.Serializer())
	}
	// A wire cannot hand out a view of bytes it has not read, so the unsafe
	// wire mode keeps the copying byte-slice codec.
	if got, want := rules["[]byte"], (codecRef{pkg: codecPackage("values", true)}); got != want {
		t.Fatalf("[]byte rule = %+v, want the copying codec of %q", got, want.pkg)
	}
}
