package gen_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/gen/testdata"
)

// simpleStructHash is the committed hash of testdata.SimpleStruct.
//
// The wire format is positional: the meaning of a payload is the declaration
// order of the fields. A CI test that compares the generated constant with this
// committed value fails as soon as a field is added, removed, renamed, retyped
// or reordered, which is exactly when previously stored payloads stop decoding
// as they used to.
const simpleStructHash = "03437121bdc167620d9f71555cda4157489041a513ae756be640d3851eaa580d"

// TestSchemaHashIsStable covers D4.
func TestSchemaHashIsStable(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{Hash: true})
	if err := g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	mustContain(t, src,
		"const SimpleStructHash = \""+simpleStructHash+"\"")
}

type orderAB struct {
	A int
	B string
}

type orderBA struct {
	B string
	A int
}

// TestSchemaHashDetectsReordering covers the point of D4: swapping two
// fields of different types changes the wire meaning and must change the hash.
func TestSchemaHashDetectsReordering(t *testing.T) {
	first := hashOf(t, reflect.TypeFor[orderAB]())
	second := hashOf(t, reflect.TypeFor[orderBA]())
	if first == second {
		t.Fatalf("reordering the fields produced the same hash %q", first)
	}
	if len(first) != 64 {
		t.Fatalf("hash %q is not a sha256 hex digest", first)
	}
}

func hashOf(t *testing.T, typ reflect.Type) string {
	t.Helper()
	g := newGenerator(t, gen.GeneratorConfig{Hash: true})
	if err := g.AddStruct(typ, gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct(%v, gen.StructConfig{}): %v", typ, err)
	}
	src := generate(t, g)
	const marker = "Hash = \""
	i := strings.Index(src, marker)
	if i < 0 {
		t.Fatalf("no hash in generated code")
	}
	rest := src[i+len(marker):]
	j := strings.Index(rest, "\"")
	if j < 0 {
		t.Fatalf("unterminated hash in generated code")
	}
	return rest[:j]
}

// hashNamed returns the 64-character hash of the named <Type>Hash constant.
func hashNamed(t *testing.T, src, name string) string {
	t.Helper()
	prefix := "const " + name + " = \""
	i := strings.Index(src, prefix)
	if i < 0 {
		t.Fatalf("no %s constant in generated code", name)
	}
	rest := src[i+len(prefix):]
	j := strings.Index(rest, "\"")
	if j < 0 {
		t.Fatalf("unterminated %s constant in generated code", name)
	}
	return rest[:j]
}

type siblingA struct {
	ID   int
	Name string
}

type siblingB struct {
	Weight float64
}

// TestSchemaHashIsTypeLocal proves the schema hash depends only on the type's
// own fields: adding an unrelated sibling type to the same generated set must
// leave the first type's hash unchanged.
func TestSchemaHashIsTypeLocal(t *testing.T) {
	alone := hashOf(t, reflect.TypeFor[siblingA]())

	g := newGenerator(t, gen.GeneratorConfig{Hash: true})
	if err := g.AddStruct(reflect.TypeFor[siblingA](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct(siblingA): %v", err)
	}
	if err := g.AddStruct(reflect.TypeFor[siblingB](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct(siblingB): %v", err)
	}
	src := generate(t, g)

	withSibling := hashNamed(t, src, "siblingAHash")
	if alone != withSibling {
		t.Fatalf("adding siblingB changed siblingAHash from %q to %q", alone, withSibling)
	}
	if other := hashNamed(t, src, "siblingBHash"); other == "" || other == withSibling {
		t.Fatalf("siblingBHash = %q, want a hash distinct from siblingAHash %q", other, withSibling)
	}
}

// TestForeignUnexportedFieldIsRejected covers the second half of D4: generated
// code cannot reach an unexported field of another package, so the failure has
// to be reported during generation. time.Time is a struct from another package
// whose fields are all unexported, which is the case a local fixture would have
// to imitate.
func TestForeignUnexportedFieldIsRejected(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{Hash: true})
	if err := g.AddStruct(reflect.TypeFor[time.Time](), gen.StructConfig{}); err == nil {
		t.Fatal("AddStruct accepted a foreign struct with an unexported field")
	}
}
