package gen

import (
	"bytes"
	"errors"
	"github.com/malivvan/binco/gen/testdata"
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
		PkgPath: "github.com/malivvan/binco/gen/testdata",
		Package: "test",
		importAliases: map[ImportPath]Alias{
			"github.com/malivvan/binco/gen/testdata":       "dup",
			"github.com/malivvan/binco/gen/testdata/other": "dup",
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
		packageTmpl, importsTmpl, anonSerializersTmpl,
		structSerializerTmpl, definedSerializerTmpl,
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
		{anonSerializersTmpl, "anonymous serializers"},
		{structSerializerTmpl, "serializers"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := NewGenerator(&GeneratorConfig{PkgPath: "github.com/malivvan/binco/gen/testdata"})
			if err != nil {
				t.Fatalf("NewGenerator: %v", err)
			}
			if err = g.AddStruct(reflect.TypeFor[testdata.SimpleStruct](), StructConfig{}); err != nil {
				t.Fatalf("AddStruct: %v", err)
			}
			g.rootTmpl = brokenTemplates(t, tc.name)

			var buf bytes.Buffer
			if err = g.renderAll(&buf); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("renderAll with a failing %s template = %v", tc.name, err)
			}
		})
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
