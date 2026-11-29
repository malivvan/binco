package gen_test

import (
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/internal/test"
	"reflect"
	"strings"
	"testing"
)

func TestGenerateComplexFields(t *testing.T) {
	g := newGenerator(t)
	if err := g.AddStruct(reflect.TypeFor[testdata.ComplexFields]()); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	for _, want := range []string{"fixed.Complex64", "fixed.Complex128"} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated code does not contain %q\n%s", want, src)
		}
	}

	u := newGenerator(t, gen.WithUnsafe())
	if err := u.AddStruct(reflect.TypeFor[testdata.ComplexFields]()); err != nil {
		t.Fatalf("AddStruct unsafe: %v", err)
	}
	src = generate(t, u)
	for _, want := range []string{"fixed.Complex64", "fixed.Complex128"} {
		if !strings.Contains(src, want) {
			t.Fatalf("unsafe generated code does not contain %q\n%s", want, src)
		}
	}
}
