package gen_test

import (
	"github.com/malivvan/binco/gen"
	"testing"
)

func TestFieldOptionsIgnore(t *testing.T) {
	o := gen.FieldOptions{}
	gen.ApplyFieldOptions(&o, gen.WithFieldIgnore(), nil)
	if !o.Ignore {
		t.Fatal("WithIgnore was not applied")
	}
	if o.Type != (gen.TypeOptions{}) {
		t.Fatalf("WithIgnore changed the type options: %+v", o.Type)
	}
}

func TestWithFieldType(t *testing.T) {
	o := gen.FieldOptions{}
	gen.ApplyFieldOptions(&o,
		gen.WithFieldType(
			gen.WithNumEncoding(gen.NumEncodingRaw),
			gen.WithLenValidator("ValidateLength"),
			gen.WithElemValidator("ValidateElem"),
		),
		nil,
	)
	if o.Type.NumEncoding != gen.NumEncodingRaw {
		t.Fatalf("NumEncoding = %v", o.Type.NumEncoding)
	}
	if o.Type.LenValidator != "ValidateLength" || o.Type.ElemValidator != "ValidateElem" {
		t.Fatalf("unexpected type options %+v", o.Type)
	}

	if o.Ignore {
		t.Fatal("WithType set Ignore")
	}
}

func TestApplyFieldOptionsEmpty(t *testing.T) {
	o := gen.FieldOptions{}
	gen.ApplyFieldOptions(&o)
	if o.Ignore || o.Type != (gen.TypeOptions{}) {
		t.Fatalf("empty Apply changed the options: %+v", o)
	}
}
