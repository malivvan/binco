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

// conflictingAliasOptions maps two import paths to one alias, which the
// validation of the public options rejects but which makes the converter report
// a conflict.
func conflictingAliasOptions(t *testing.T) GeneratorOptions {
	t.Helper()
	settings := NewGeneratorOptions()
	if err := WithPath("github.com/malivvan/binco/gen/test")(&settings); err != nil {
		t.Fatalf("WithPath: %v", err)
	}
	for _, path := range []string{
		"github.com/malivvan/binco/gen/test",
		"github.com/malivvan/binco/gen/test/other",
	} {
		if err := WithImportAlias(path, "dup")(&settings); err != nil {
			t.Fatalf("WithImportAlias(%q): %v", path, err)
		}
	}
	return settings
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
			g, err := NewGenerator(WithPath("github.com/malivvan/binco/gen/test"))
			if err != nil {
				t.Fatalf("NewGenerator: %v", err)
			}
			if err = g.AddStruct(reflect.TypeFor[testdata.SimpleStruct]()); err != nil {
				t.Fatalf("AddStruct: %v", err)
			}
			g.addType([]typeEntry{{Name: "SimpleStruct", FullName: "testdata.SimpleStruct"}})
			g.rootTmpl = brokenTemplates(t, tc.name)

			var buf bytes.Buffer
			if err = g.renderAll(&buf); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("renderAll with a failing %s template = %v", tc.name, err)
			}
		})
	}
}

// TestResolveTypesRejectsNonPositiveIDs checks the invariant that a wire
// identifier must be positive, which the public options already enforce.
func TestResolveTypesRejectsNonPositiveIDs(t *testing.T) {
	g, err := NewGenerator(WithPath("github.com/malivvan/binco/gen/test"))
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	g.typeGroups = [][]typeEntry{{{Name: "SimpleStruct", FullName: "testdata.SimpleStruct"}}}
	g.typeIDs = map[string]binco.Type{"testdata.SimpleStruct": 0}
	if _, err := g.resolveTypes(); !errors.Is(err, binco.ErrDuplicateType) {
		t.Fatalf("resolveTypes with identifier 0 = %v, want ErrDuplicateType", err)
	}
}

// TestTypeTypeEntryRejectsUnnamedTypes checks the name conversion of a registered
// type: a type without a name cannot receive an identifier.
func TestTypeTypeEntryRejectsUnnamedTypes(t *testing.T) {
	g, err := NewGenerator(WithPath("github.com/malivvan/binco/gen/test"))
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	if _, err := g.typeTypeEntry(reflect.TypeFor[struct{ X int }]()); err == nil {
		t.Fatal("typeTypeEntry accepted an unnamed type")
	}
}

// TestTypeTypeEntryReportsConversionErrors checks the second conversion of an
// identifier: a name the converter cannot rewrite is reported.
func TestTypeTypeEntryReportsConversionErrors(t *testing.T) {
	g, err := NewGenerator(WithPath("github.com/malivvan/binco/gen/test"))
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	settings := conflictingAliasOptions(t)
	g.converter = NewTypeNameConverter(settings)

	if _, err := g.typeTypeEntry(reflect.TypeFor[testdata.SameName]()); err != nil {
		t.Fatalf("first typeTypeEntry: %v", err)
	}
	if _, err := g.typeTypeEntry(reflect.TypeFor[other.SameName]()); err == nil {
		t.Fatal("typeTypeEntry ignored a failing conversion")
	}
}

// TestTypeIDsForReportsConversionErrors checks the pinned-identifier resolution.
func TestTypeIDsForReportsConversionErrors(t *testing.T) {
	settings := conflictingAliasOptions(t)
	settings.Types = map[reflect.Type]binco.Type{
		reflect.TypeFor[testdata.SameName](): 1,
		reflect.TypeFor[other.SameName]():    2,
	}
	if _, err := typeIDsFor(settings, NewTypeNameConverter(settings)); err == nil {
		t.Fatal("typeIDsFor ignored a failing conversion")
	}
}

// TestProcessTypeRejectsAnUnknownKind checks the internal guard in both rewriters:
// a type the scanner should never produce is reported instead of rendered.
func TestProcessTypeRejectsAnUnknownKind(t *testing.T) {
	unknown := TypeInfo[CompleteName]{Kind: KindUndefined}
	full := newFullNameOp(map[Package]PkgPath{}, new(sync.Mutex), NewGeneratorOptions())
	if err := full.ProcessType(unknown, TypeOptions{}); err == nil || !strings.Contains(err.Error(), "unexpected") {
		t.Fatalf("fullNameOp.ProcessType = %v, want an unexpected-kind error", err)
	}

	relative := newRelativeNameOp(NewGeneratorOptions())
	unknownRel := TypeInfo[FullName]{Kind: KindUndefined}
	if err := relative.ProcessType(unknownRel, TypeOptions{}); err == nil || !strings.Contains(err.Error(), "unexpected") {
		t.Fatalf("relativeNameOp.ProcessType = %v, want an unexpected-kind error", err)
	}
}
