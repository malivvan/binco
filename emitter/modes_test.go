package emitter

import (
	"testing"

	genopts "github.com/malivvan/binco/emitter/config/gen"
	tpopts "github.com/malivvan/binco/emitter/config/type"
)

// TestNativeRulesHonoursPerTypeOptions checks the unsafe-mode table: a pinned
// number encoding, a pinned time unit, and the wire byte-slice codec.
func TestNativeRulesHonoursPerTypeOptions(t *testing.T) {
	tops := tpopts.Options{
		NumEncoding: tpopts.NumEncodingRaw,
		TimeUnit:    tpopts.TimeUnitNano,
	}
	rules := nativeRules(tops, genopts.Options{Wire: true})
	if got := rules["int64"].pkg; got != tpopts.NumEncodingRaw.Package() {
		t.Fatalf("int64 rule = %q, want %q", got, tpopts.NumEncodingRaw.Package())
	}
	if got := rules[TimeSerializerRule].name; got != tpopts.TimeUnitNano.Serializer() {
		t.Fatalf("time rule = %q, want %q", got, tpopts.TimeUnitNano.Serializer())
	}
	// A wire cannot hand out a view of bytes it has not read, so the unsafe
	// wire mode keeps the copying byte-slice codec.
	if got := rules["[]byte"]; got != (codecRef{pkg: ValuePkg}) {
		t.Fatalf("[]byte rule = %+v, want the copying codec of %q", got, ValuePkg)
	}
}
