package gen_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/gen/testdata"
	"github.com/malivvan/binco/gen/testdata/other"
)

// TestAllFieldsIgnored covers a struct whose every field is left out: the
// generated serializer must still be valid Go and encode nothing.
func TestAllFieldsIgnored(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.AddStruct(reflect.TypeFor[testdata.IgnoredFieldStruct](), gen.StructConfig{Fields: []gen.FieldConfig{gen.FieldConfig{Ignore: true}, gen.FieldConfig{Ignore: true}}}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	mustContain(t, src,
		"func (s ignoredFieldStructByteCodec) Marshal(v IgnoredFieldStruct, bs []byte) (n int) {",
		"func (s ignoredFieldStructByteCodec) Unmarshal(bs []byte) (v IgnoredFieldStruct, n int, err error) {",
	)
}

// TestSameTypeNameInTwoPackages covers D7: two types with the same bare name
// used to collapse into one generated serializer. They are rejected unless one
// of them is given an explicit name.
func TestSameTypeNameInTwoPackages(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.AddStruct(reflect.TypeFor[testdata.SameName](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct(testdata.SameName, gen.StructConfig{}): %v", err)
	}
	if err := g.AddStruct(reflect.TypeFor[other.SameName](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct(other.SameName, gen.StructConfig{}): %v", err)
	}
	if _, err := g.Generate(); !errors.Is(err, gen.ErrNameCollision) {
		t.Fatalf("Generate returned %v, want ErrNameCollision", err)
	}

	// An explicit name resolves the collision.
	renamed := newGenerator(t, gen.GeneratorConfig{SerializerNames: map[reflect.Type]string{reflect.TypeFor[other.SameName](): "OtherSameName"}})
	if err := renamed.AddStruct(reflect.TypeFor[testdata.SameName](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	if err := renamed.AddStruct(reflect.TypeFor[other.SameName](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, renamed)
	mustContain(t, src, "OtherSameNameByteCodec", "SameNameByteCodec")
}
