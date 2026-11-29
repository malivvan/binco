package main

import (
	"strings"
	"testing"
)

func TestParseInstance(t *testing.T) {
	inst, err := parseInstance("Pair[int,string]:PairIntString")
	if err != nil {
		t.Fatal(err)
	}
	if inst.Ref.Name != "Pair" || len(inst.Ref.Args) != 2 || inst.Serializer != "PairIntString" {
		t.Fatalf("instance = %+v", inst)
	}
	if inst.Ref.Args[0].Name != "int" || inst.Ref.Args[1].Name != "string" {
		t.Fatalf("args = %+v", inst.Ref.Args)
	}
	if _, err := parseInstance("Pair[int]:"); err == nil {
		t.Fatal("empty serializer name accepted")
	}
}

func TestScanGenericInstances(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"types.go": `package p

//binco:instances=Pair[int,string]:PairIntString
//binco:instances=Pair[float64,bool]:PairFloatBool
type Pair[A, B any] struct {
	First  A
	Second B
}
`,
	})
	pkg, err := scanPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Types) != 1 || len(pkg.Types[0].Instances) != 2 {
		t.Fatalf("types = %+v", pkg.Types)
	}
	if pkg.Types[0].Instances[1].Serializer != "PairFloatBool" {
		t.Fatalf("instances = %+v", pkg.Types[0].Instances)
	}
}

func TestRenderGenericInstances(t *testing.T) {
	pkg := &Package{
		ImportPath: "example.com/app",
		Name:       "app",
		Types: []*Type{{
			Name: "Pair", Kind: KindStruct, Ref: TypeRef{Name: "Pair"},
			Instances: []Instance{
				{Ref: TypeRef{Name: "Pair", Args: []TypeRef{{Name: "int"}, {Name: "string"}}}, Serializer: "PairIntString"},
				{Ref: TypeRef{Name: "Pair", Args: []TypeRef{{Name: "float64"}, {Name: "bool"}}}, Serializer: "PairFloatBool"},
			},
		}},
	}
	src := renderString(t, pkg)
	for _, want := range []string{
		"reflect.TypeFor[pkg.Pair[int, string]]()",
		"reflect.TypeFor[pkg.Pair[float64, bool]]()",
		`genopts.WithSerializer(reflect.TypeFor[pkg.Pair[int, string]](), "PairIntString")`,
		`genopts.WithSerializer(reflect.TypeFor[pkg.Pair[float64, bool]](), "PairFloatBool")`,
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("rendered program missing %q\n%s", want, src)
		}
	}
}
