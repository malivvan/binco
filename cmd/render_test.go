package main

import (
	"strings"
	"testing"

	"github.com/malivvan/binco/gen"
)

// renderString renders a package and fails the test on error.
func renderString(t *testing.T, pkg *Package) string {
	t.Helper()
	src, err := renderProgram(pkg, true)
	if err != nil {
		t.Fatalf("renderProgram: %v", err)
	}
	return string(src)
}

// wantFragments asserts that every fragment appears in src.
func wantFragments(t *testing.T, src string, fragments ...string) {
	t.Helper()
	for _, want := range fragments {
		if !strings.Contains(src, want) {
			t.Errorf("rendered program does not contain:\n%s\n--- program ---\n%s", want, src)
		}
	}
}

// wantAbsent asserts that no fragment appears in src.
func wantAbsent(t *testing.T, src string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if strings.Contains(src, fragment) {
			t.Errorf("rendered program unexpectedly contains %q", fragment)
		}
	}
}

func TestRenderProgramHeader(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app/people",
		Name:       "people",
		Types: []*Type{{
			Name: "Person",
			Kind: KindStruct,
			Ref:  TypeRef{Name: "Person"},
		}},
	})
	wantFragments(t, src,
		"package main",
		"gen.WithPath(\"example.com/app/people\")",
		"pkg \"example.com/app/people\"",
		"gen.NewGenerator(opts...)",
		"os.Stdout.Write(bs)",
		`if err = g.AddStruct(reflect.TypeFor[pkg.Person]()); err != nil {`,
	)
	wantAbsent(t, src, "gen/config/")
}

func TestRenderStructOptions(t *testing.T) {
	t.Parallel()
	unit := genTimeUnit(t, "milli")
	src := renderString(t, &Package{
		ImportPath: "example.com/app/people",
		Types: []*Type{{
			Name: "Person",
			Kind: KindStruct,
			Ref:  TypeRef{Name: "Person"},
			TypeOpts: TypeOptions{
				Validator: "validatePerson",
			},
			Fields: []*Field{
				{Name: "internalID", Ignore: true},
				{Name: "Born", TypeOpts: TypeOptions{
					Validator: "validateBorn",
					TimeUnit:  &unit,
				}},
				{Name: "Lastname"},
			},
		}},
	})
	wantFragments(t, src,
		`gen.WithStructValidator("validatePerson")`,
		`gen.WithField(gen.WithFieldIgnore())`,
		`gen.WithField(gen.WithFieldType(gen.WithTimeUnit(gen.TimeUnitMilli), gen.WithTypeValidator("validateBorn")))`,
		`gen.WithField(),`,
	)
}

func TestRenderStructUnderlyingTime(t *testing.T) {
	t.Parallel()
	unit := genTimeUnit(t, "secutc")
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Types: []*Type{{
			Name:               "Stamp",
			Kind:               KindStruct,
			Ref:                TypeRef{Name: "Stamp"},
			UnderlyingTime:     true,
			UnderlyingTimeUnit: &unit,
		}},
	})
	wantFragments(t, src,
		`gen.WithUnderlyingTime(gen.WithUnderlyingTimeUnit(gen.TimeUnitSecUTC))`,
	)
	wantAbsent(t, src, "gen.WithField")
}

func TestRenderStructFieldDefaults(t *testing.T) {
	t.Parallel()
	unit := genTimeUnit(t, "nano")
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Gen:        GenConfig{TypeOpts: TypeOptions{TimeUnit: &unit}},
		Types: []*Type{{
			Name: "S",
			Kind: KindStruct,
			Ref:  TypeRef{Name: "S"},
			Fields: []*Field{
				{Name: "At"},
				{Name: "Raw", TypeOpts: TypeOptions{}},
			},
		}},
	})
	wantFragments(t, src,
		`gen.WithField(gen.WithFieldType(gen.WithTimeUnit(gen.TimeUnitNano)))`,
	)
}

func TestRenderDefinedType(t *testing.T) {
	t.Parallel()
	fixed := genNumEncoding(t, "fixed")
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Types: []*Type{{
			Name: "Count",
			Kind: KindDefined,
			Ref:  TypeRef{Name: "Count"},
			TypeOpts: TypeOptions{
				NumEncoding: &fixed,
				Validator:   "validateCount",
			},
		}},
	})
	wantFragments(t, src,
		`if err = g.AddDefinedType(reflect.TypeFor[pkg.Count](),`,
		`gen.WithNumEncoding(gen.NumEncodingFixed)`,
		`gen.WithTypeValidator("validateCount")`,
	)
}

func TestRenderInterface(t *testing.T) {
	t.Parallel()
	pkg := &Package{
		ImportPath: "example.com/app",
		Types: []*Type{
			{
				Name:       "Shape",
				Kind:       KindInterface,
				Ref:        TypeRef{Name: "Shape"},
				Interface:  true,
				Marshaller: true,
				Impls:      []TypeRef{{Name: "Circle"}, {Name: "Square"}},
			},
			{Name: "Circle", Kind: KindStruct, Ref: TypeRef{Name: "Circle"}, Typed: true},
			{Name: "Square", Kind: KindStruct, Ref: TypeRef{Name: "Square"}},
		},
	}
	src := renderString(t, pkg)
	wantFragments(t, src,
		`if err = g.AddInterface(reflect.TypeFor[pkg.Shape](),`,
		`gen.WithInterfaceImpl(reflect.TypeFor[pkg.Circle]())`,
		`gen.WithInterfaceImpl(reflect.TypeFor[pkg.Square]())`,
		`gen.WithMarshaller()`,
		`g.AddTyped(reflect.TypeFor[pkg.Circle]())`,
	)
}

func TestRenderRegisterInterface(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Types: []*Type{{
			Name:         "Shape",
			Kind:         KindInterface,
			Ref:          TypeRef{Name: "Shape"},
			Interface:    true,
			Register:     true,
			Marshaller:   true,
			Impls:        []TypeRef{{Name: "Circle"}, {Name: "Square"}},
			DefinedImpls: []TypeRef{{Name: "Count"}},
		}},
	})
	wantFragments(t, src,
		`if err = g.RegisterInterface(reflect.TypeFor[pkg.Shape](),`,
		`gen.WithStructImpl(reflect.TypeFor[pkg.Circle]())`,
		`gen.WithStructImpl(reflect.TypeFor[pkg.Square]())`,
		`gen.WithDefinedTypeImpl(reflect.TypeFor[pkg.Count]())`,
		`gen.WithRegisterMarshaller()`,
	)
	wantAbsent(t, src, "g.AddInterface", "g.AddStruct")
}

func TestRenderVersioned(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Types: []*Type{{
			Name:      "Person",
			Kind:      KindDefined,
			Ref:       TypeRef{Name: "Person"},
			Versioned: true,
			Versions: []Version{
				{Type: TypeRef{Name: "PersonV1"}, Migration: "toV2"},
				{Type: TypeRef{Name: "PersonV2"}},
			},
		}},
	})
	wantFragments(t, src,
		`if err = g.RegisterVersioned(reflect.TypeFor[pkg.Person](),`,
		`gen.WithVersion(reflect.TypeFor[pkg.PersonV1](), "toV2")`,
		`gen.WithCurrentVersion(reflect.TypeFor[pkg.PersonV2]())`,
	)
}

func TestRenderAny(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Gen: GenConfig{
			Any:        []TypeRef{{Name: "Login"}},
			AnyDefined: []TypeRef{{Name: "Count"}},
		},
		Types: []*Type{{
			Name: "Login",
			Kind: KindStruct,
			Ref:  TypeRef{Name: "Login"},
		}},
	})
	wantFragments(t, src,
		`if err = g.RegisterInterface(reflect.TypeFor[any](),`,
		`gen.WithStructImpl(reflect.TypeFor[pkg.Login]())`,
		`gen.WithDefinedTypeImpl(reflect.TypeFor[pkg.Count]())`,
	)
	if strings.Index(src, "RegisterInterface(reflect.TypeFor[any]()") > strings.Index(src, "AddStruct(reflect.TypeFor[pkg.Login]()") {
		t.Error("the any registration must come before the type calls")
	}
}

func TestRenderGeneratorOptions(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Gen: GenConfig{
			Stream:  true,
			Package: "appcodec",
			Imports: []Import{{Path: "example.com/x"}, {Path: "example.com/y", Alias: "y"}},
		},
		Types: []*Type{{
			Name:       "Person",
			Kind:       KindStruct,
			Ref:        TypeRef{Name: "Person"},
			Serializer: "PersonCodec",
			Type:       3,
		}},
	})
	wantFragments(t, src,
		"gen.WithStream()",
		`gen.WithPackage("appcodec")`,
		`gen.WithImport("example.com/x")`,
		`gen.WithImportAlias("example.com/y", "y")`,
		`gen.WithSerializer(reflect.TypeFor[pkg.Person](), "PersonCodec")`,
		`gen.WithType(reflect.TypeFor[pkg.Person](), 3)`,
	)
}

func TestRenderModes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		mode gen.Mode
		want string
	}{
		{gen.ModeUnsafe, "gen.WithUnsafe()"},
		{gen.ModeHybrid, "gen.WithHybrid()"},
	}
	for _, tt := range tests {
		src := renderString(t, &Package{
			ImportPath: "example.com/app",
			Gen:        GenConfig{Mode: tt.mode},
			Types:      []*Type{{Name: "S", Kind: KindStruct, Ref: TypeRef{Name: "S"}}},
		})
		wantFragments(t, src, tt.want)
	}
}

func TestRenderForeignImports(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Types: []*Type{
			{
				Name:      "Shape",
				Kind:      KindInterface,
				Ref:       TypeRef{Name: "Shape"},
				Interface: true,
				Impls: []TypeRef{
					{ImportPath: "example.com/impl", Name: "Envelope"},
					{Name: "Circle"},
				},
			},
			{Name: "Circle", Kind: KindStruct, Ref: TypeRef{Name: "Circle"}},
			{
				Name:      "Other",
				Kind:      KindInterface,
				Ref:       TypeRef{Name: "Other"},
				Interface: true,
				Impls:     []TypeRef{{ImportPath: "example.com/pair", Name: "Pair", Args: []TypeRef{{Name: "A"}, {Name: "B"}}}},
			},
		},
	})
	wantFragments(t, src,
		`implpkg1 "example.com/impl"`,
		`implpkg2 "example.com/pair"`,
		`gen.WithInterfaceImpl(reflect.TypeFor[implpkg1.Envelope]())`,
		`gen.WithInterfaceImpl(reflect.TypeFor[implpkg2.Pair[pkg.A, pkg.B]]())`,
	)
}

func TestRenderNoPackageImport(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Gen: GenConfig{
			Any: []TypeRef{{ImportPath: "example.com/impl", Name: "Envelope"}},
		},
	})
	wantFragments(t, src, `gen.WithStructImpl(reflect.TypeFor[implpkg1.Envelope]())`)
	wantAbsent(t, src, `pkg "example.com/app"`)
}

func TestRenderSelfReferenceIsLocal(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app",
		Types: []*Type{{
			Name:      "Shape",
			Kind:      KindInterface,
			Ref:       TypeRef{Name: "Shape"},
			Interface: true,
			Impls:     []TypeRef{{ImportPath: "example.com/app", Name: "Circle"}},
		}},
	})
	wantFragments(t, src, `gen.WithInterfaceImpl(reflect.TypeFor[pkg.Circle]())`)
	wantAbsent(t, src, "implpkg1")
}

func TestRenderGenPathOverride(t *testing.T) {
	t.Parallel()
	src := renderString(t, &Package{
		ImportPath: "example.com/app/internal/people",
		Gen:        GenConfig{Path: "example.com/app/people"},
		Types:      []*Type{{Name: "S", Kind: KindStruct, Ref: TypeRef{Name: "S"}}},
	})
	wantFragments(t, src,
		`gen.WithPath("example.com/app/people")`,
		`pkg "example.com/app/people"`,
	)
}

// genTimeUnit parses a time unit and fails the test on an unknown spelling.
func genTimeUnit(t *testing.T, s string) (u gen.TimeUnit) {
	t.Helper()
	unit, err := parseTimeUnit(s)
	if err != nil {
		t.Fatal(err)
	}
	return unit
}

// genNumEncoding parses a number encoding and fails the test on an unknown
// spelling.
func genNumEncoding(t *testing.T, s string) (e gen.NumEncoding) {
	t.Helper()
	enc, err := parseNumEncoding(s)
	if err != nil {
		t.Fatal(err)
	}
	return enc
}
