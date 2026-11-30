package gen_test

import (
	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/gen/testdata"
	"reflect"
	"strings"
	"testing"
)

func TestGenerateComplexFields(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.AddStruct(reflect.TypeFor[testdata.ComplexFields](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	for _, want := range []string{"pkgbyte.Scalar.Complex64", "pkgbyte.Scalar.Complex128"} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated code does not contain %q\n%s", want, src)
		}
	}

	u := newGenerator(t, gen.GeneratorConfig{Mode: gen.ModeUnsafe})
	if err := u.AddStruct(reflect.TypeFor[testdata.ComplexFields](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct unsafe: %v", err)
	}
	src = generate(t, u)
	for _, want := range []string{"pkgbyte.Scalar.Complex64", "pkgbyte.Scalar.Complex128"} {
		if !strings.Contains(src, want) {
			t.Fatalf("unsafe generated code does not contain %q\n%s", want, src)
		}
	}
}
