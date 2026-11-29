package emitter_test

import (
	"github.com/malivvan/binco/emitter"
	"testing"
)

func TestStructTypeSerializedFields(t *testing.T) {
	fields := []emitter.FieldType{{FieldName: "A"}, {FieldName: "B"}, {FieldName: "C"}}

	t.Run("no options", func(t *testing.T) {
		got := emitter.StructType{Fields: fields}.SerializedFields()
		if len(got) != len(fields) {
			t.Fatalf("len = %d, want %d", len(got), len(fields))
		}
		for i := range fields {
			if got[i].FieldName != fields[i].FieldName {
				t.Fatalf("field %d = %q, want %q", i, got[i].FieldName, fields[i].FieldName)
			}
		}
	})

	t.Run("one ignored", func(t *testing.T) {
		st := emitter.StructType{
			Fields: fields,
			Sops: emitter.StructOptions{Fields: []emitter.FieldOptions{
				{}, {Ignore: true}, {},
			}},
		}
		got := st.SerializedFields()
		if len(got) != 2 || got[0].FieldName != "A" || got[1].FieldName != "C" {
			t.Fatalf("SerializedFields() = %+v, want A and C", got)
		}
	})

	t.Run("all ignored", func(t *testing.T) {
		st := emitter.StructType{
			Fields: fields,
			Sops: emitter.StructOptions{Fields: []emitter.FieldOptions{
				{Ignore: true}, {Ignore: true}, {Ignore: true},
			}},
		}
		if got := st.SerializedFields(); len(got) != 0 {
			t.Fatalf("SerializedFields() = %+v, want none", got)
		}
	})
}

func TestAnonKindString(t *testing.T) {
	tests := []struct {
		kind emitter.AnonKind
		want string
	}{
		{emitter.AnonKindString, "string"},
		{emitter.AnonKindArray, "array"},
		{emitter.AnonKindByteSlice, "byteSlice"},
		{emitter.AnonKindSlice, "slice"},
		{emitter.AnonKindMap, "map"},
		{emitter.AnonKindPtr, "ptr"},
	}
	for _, tc := range tests {
		if got := tc.kind.String(); got != tc.want {
			t.Fatalf("AnonKind(%d).String() = %q, want %q", int(tc.kind), got, tc.want)
		}
	}

	// An unknown kind used to panic inside a template execution, where the panic
	// surfaced as an opaque failure; it now renders a name that says so.
	if got, want := emitter.AnonKindUndefined.String(), "unknown(0)"; got != want {
		t.Fatalf("AnonKindUndefined.String() = %q, want %q", got, want)
	}
}
