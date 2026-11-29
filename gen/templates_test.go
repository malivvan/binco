package gen_test

import (
	"testing"

	"github.com/malivvan/binco/gen"
)

// TestSkipSignatureParameter checks the byte-slice spelling used by the
// non-wire templates.
func TestSkipSignatureParameter(t *testing.T) {
	if got := (gen.TemplateFns{}).SkipSignatureLastParam(gen.GeneratorOptions{}); got != "bs []byte" {
		t.Fatalf("SkipSignatureLastParam = %q, want %q", got, "bs []byte")
	}
	if got := (gen.TemplateFns{}).SkipSignatureLastParam(gen.GeneratorOptions{Wire: true}); got != "r wire.Reader" {
		t.Fatalf("SkipSignatureLastParam(wire) = %q", got)
	}
}

// TestNilInterfaceSize checks the one-byte encoding of a nil interface.
func TestNilInterfaceSize(t *testing.T) {
	if got := (gen.TemplateFns{}).NilInterfaceSize(); got != "1" {
		t.Fatalf("NilInterfaceSize = %q, want %q", got, "1")
	}
}
