package emitter_test

import (
	"reflect"
	"strings"
	"testing"

	genopts "github.com/malivvan/binco/emitter/config/gen"
	"github.com/malivvan/binco/internal/testdata"
)

func TestGenerateComplexFields(t *testing.T) {
	g := newGenerator(t)
	if err := g.AddStruct(reflect.TypeFor[testdata.ComplexFields]()); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	for _, want := range []string{"scalar.Complex64", "scalar.Complex128"} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated code does not contain %q\n%s", want, src)
		}
	}

	u := newGenerator(t, genopts.WithUnsafe())
	if err := u.AddStruct(reflect.TypeFor[testdata.ComplexFields]()); err != nil {
		t.Fatalf("AddStruct unsafe: %v", err)
	}
	src = generate(t, u)
	for _, want := range []string{"direct.Complex64", "direct.Complex128"} {
		if !strings.Contains(src, want) {
			t.Fatalf("unsafe generated code does not contain %q\n%s", want, src)
		}
	}
}
