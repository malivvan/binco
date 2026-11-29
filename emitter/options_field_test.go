package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"testing"
)

func TestFieldOptionsIgnore(t *testing.T) {
	o := emitter.FieldOptions{}
	emitter.ApplyFieldOptions(&o, emitter.WithFieldIgnore(), nil)
	if !o.Ignore {
		t.Fatal("WithIgnore was not applied")
	}
	if o.Type != (emitter.TypeOptions{}) {
		t.Fatalf("WithIgnore changed the type options: %+v", o.Type)
	}
}

func TestWithFieldType(t *testing.T) {
	o := emitter.FieldOptions{}
	emitter.ApplyFieldOptions(&o,
		emitter.WithFieldType(
			emitter.WithNumEncoding(emitter.NumEncodingRaw),
			emitter.WithLenValidator("ValidateLength"),
			emitter.WithElemValidator("ValidateElem"),
		),
		nil,
	)
	if o.Type.NumEncoding != emitter.NumEncodingRaw {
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
	o := emitter.FieldOptions{}
	emitter.ApplyFieldOptions(&o)
	if o.Ignore || o.Type != (emitter.TypeOptions{}) {
		t.Fatalf("empty Apply changed the options: %+v", o)
	}
}
