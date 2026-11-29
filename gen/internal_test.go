package gen

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/gen/test"
	other "github.com/malivvan/binco/gen/test/other"
	"reflect"
	"strings"
	"sync"
	"testing"
	"text/template"
)

// conflictingAliasConfig maps two import paths to one alias, which the
// validation of the public options rejects but which makes the converter report
// a conflict.
func conflictingAliasConfig(t *testing.T) GeneratorConfig {
	t.Helper()
	return GeneratorConfig{
		PkgPath: "github.com/malivvan/binco/gen/test",
		Package: "test",
		importAliases: map[ImportPath]Alias{
			"github.com/malivvan/binco/gen/test":       "dup",
			"github.com/malivvan/binco/gen/test/other": "dup",
		},
	}
}

// brokenTemplates returns a template set in which one named template fails.
func brokenTemplates(t *testing.T, failName string) *template.Template {
	t.Helper()
	root := template.New("base").Funcs(template.FuncMap{
		"fail": func() (string, error) { return "", errors.New("template failure") },
	})
	for _, name := range []string{
		packageTmpl, importsTmpl, anonSerializersTmpl, typeIDsTmpl,
		structSerializerTmpl, definedSerializerTmpl, typedSerializerTmpl,
		interfaceSerializerTmpl, versionedSerializerTmpl,
	} {
		body := "ok"
		if name == failName {
			body = "{{fail}}"
		}
		template.Must(root.New(name).Parse(body))
	}
	return root
}

// TestRenderAllReportsTemplateErrors checks that a failing template is reported
// with the section it belongs to.
func TestRenderAllReportsTemplateErrors(t *testing.T) {
	cases := []struct{ name, want string }{
		{packageTmpl, "package"},
		{importsTmpl, "imports"},
		{typeIDsTmpl, "type identifiers"},
		{anonSerializersTmpl, "anonymous serializers"},
		{structSerializerTmpl, "serializers"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := NewGenerator(&GeneratorConfig{PkgPath: "github.com/malivvan/binco/gen/test"})
			if err != nil {
				t.Fatalf("NewGenerator: %v", err)
			}
			if err = g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), StructConfig{}); err != nil {
				t.Fatalf("AddStruct: %v", err)
			}
			g.addType([]typeEntry{{Name: "SimpleStruct", FullName: "testdata.SimpleStruct", Identity: "testdata.SimpleStruct"}})
			g.rootTmpl = brokenTemplates(t, tc.name)

			var buf bytes.Buffer
			if err = g.renderAll(&buf); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("renderAll with a failing %s template = %v", tc.name, err)
			}
		})
	}
}

// TestResolveTypesRejectsNonPositiveIDs checks the invariant that a stream
// identifier must be positive, which the public options already enforce.
func TestResolveTypesRejectsNonPositiveIDs(t *testing.T) {
	g, err := NewGenerator(&GeneratorConfig{PkgPath: "github.com/malivvan/binco/gen/test"})
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	g.typeGroups = [][]typeEntry{{{Name: "SimpleStruct", FullName: "testdata.SimpleStruct", Identity: "testdata.SimpleStruct"}}}
	g.typeIDs = map[string]binco.Type{"testdata.SimpleStruct": nil}
	if _, err := g.resolveTypes(); !errors.Is(err, binco.ErrDuplicateType) {
		t.Fatalf("resolveTypes with identifier 0 = %v, want ErrDuplicateType", err)
	}
}

// TestTypeTypeEntryRejectsUnnamedTypes checks the name conversion of a registered
// type: a type without a name cannot receive an identifier.
func TestTypeTypeEntryRejectsUnnamedTypes(t *testing.T) {
	g, err := NewGenerator(&GeneratorConfig{PkgPath: "github.com/malivvan/binco/gen/test"})
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	if _, err := g.entryFor(reflect.TypeFor[struct{ X int }]()); err == nil {
		t.Fatal("entryFor accepted an unnamed type")
	}
}

// TestTypeTypeEntryReportsConversionErrors checks the second conversion of an
// identifier: a name the converter cannot rewrite is reported.
func TestTypeTypeEntryReportsConversionErrors(t *testing.T) {
	g, err := NewGenerator(&GeneratorConfig{PkgPath: "github.com/malivvan/binco/gen/test"})
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	settings := conflictingAliasConfig(t)
	g.converter = NewTypeNameConverter(&settings)

	if _, err := g.entryFor(reflect.TypeFor[testdata.SameName]()); err != nil {
		t.Fatalf("first entryFor: %v", err)
	}
	if _, err := g.entryFor(reflect.TypeFor[other.SameName]()); err == nil {
		t.Fatal("entryFor ignored a failing conversion")
	}
}

// TestTypeIDsForReportsConversionErrors checks the pinned-identifier resolution.
func TestTypeIDsForReportsConversionErrors(t *testing.T) {
	settings := conflictingAliasConfig(t)
	settings.Types = map[reflect.Type]binco.Type{
		reflect.TypeFor[testdata.SameName](): {0x01},
		reflect.TypeFor[other.SameName]():    {0x02},
	}
	if _, err := typeIDsFor(settings, NewTypeNameConverter(&settings)); err == nil {
		t.Fatal("typeIDsFor ignored a failing conversion")
	}
}

// TestProcessTypeRejectsAnUnknownKind checks the internal guard in both rewriters:
// a type the scanner should never produce is reported instead of rendered.
func TestProcessTypeRejectsAnUnknownKind(t *testing.T) {
	unknown := TypeInfo[CompleteName]{Kind: KindUndefined}
	full := newFullNameOp(map[Package]PkgPath{}, new(sync.Mutex), NewGeneratorConfig())
	if err := full.ProcessType(unknown, TypeConfig{}); err == nil || !strings.Contains(err.Error(), "unexpected") {
		t.Fatalf("fullNameOp.ProcessType = %v, want an unexpected-kind error", err)
	}

	relative := newRelativeNameOp(NewGeneratorConfig())
	unknownRel := TypeInfo[FullName]{Kind: KindUndefined}
	if err := relative.ProcessType(unknownRel, TypeConfig{}); err == nil || !strings.Contains(err.Error(), "unexpected") {
		t.Fatalf("relativeNameOp.ProcessType = %v, want an unexpected-kind error", err)
	}
}
