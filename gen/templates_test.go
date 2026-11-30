package gen_test

import (
	"testing"

	"github.com/malivvan/binco/gen"
)

// TestSkipSignatureParameter checks the byte-slice spelling used by the
// non-wire templates.
func TestSkipSignatureParameter(t *testing.T) {
	if got := (gen.TemplateFns{}).SkipSignatureLastParam(gen.GeneratorConfig{}); got != "bs []byte" {
		t.Fatalf("SkipSignatureLastParam = %q, want %q", got, "bs []byte")
	}
	if got := (gen.TemplateFns{}).SkipSignatureLastParam(gen.GeneratorConfig{Wire: true}); got != "r wire.Reader" {
		t.Fatalf("SkipSignatureLastParam(wire) = %q", got)
	}
}
