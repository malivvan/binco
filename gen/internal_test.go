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

type definedInt int

func TestTypeNameHelpers(t *testing.T) {
	if got := MakeFullName("pkg", "Type"); got != FullName("pkg.Type") {
		t.Fatalf("MakeFullName = %q", got)
	}
	if got := FullName("pkg.Type").Package(); got != Package("pkg") {
		t.Fatalf("Package = %q", got)
	}
	if got := FullName("pkg.Type").TypeName(); got != TypeName("Type") {
		t.Fatalf("TypeName = %q", got)
	}
	if got := FullName("Type").Package(); got != "" {
		t.Fatalf("Package without a package = %q", got)
	}
	if _, err := StrToPkgPath("example.com/x"); err != nil {
		t.Fatalf("StrToPkgPath(valid) = %v", err)
	}
	if _, err := StrToPkgPath("bad path"); err == nil {
		t.Fatal("StrToPkgPath(invalid) should fail")
	}
	if err := NewInvalidPackageError("x"); err == nil {
		t.Fatal("NewInvalidPackageError returned nil")
	}
	if err := NewMultiPointerError(reflect.TypeFor[**int]()); err == nil {
		t.Fatal("NewMultiPointerError returned nil")
	}
	if got := MustTypeCompleteName(reflect.TypeFor[int]()); got == "" {
		t.Fatal("MustTypeCompleteName(int) is empty")
	}
	if _, err := BaseTypeCompleteName(reflect.TypeFor[definedInt]()); err != nil {
		t.Fatalf("BaseTypeCompleteName(definedInt) = %v", err)
	}
	if _, err := BaseTypeCompleteName(reflect.TypeFor[int]()); err == nil {
		t.Fatal("BaseTypeCompleteName(int) should fail")
	}
}

func TestNoopOperations(t *testing.T) {
	var n noopOp[FullName]
	n.ProcessRightSquare()
	n.ProcessComma()
	n.ProcessLeftSquare()
	if err := n.ProcessType(TypeInfo[FullName]{}, TypeConfig{}); err != nil {
		t.Fatalf("noopOp.ProcessType = %v", err)
	}

	var c CollectAnonOp
	c.ProcessRightSquare()
	c.ProcessComma()
	c.ProcessLeftSquare()
}

func TestConfigOf(t *testing.T) {
	if got := configOf[TypeConfig](nil); got != (TypeConfig{}) {
		t.Fatalf("configOf(nil) = %+v", got)
	}
	conf := &TypeConfig{Validator: "check"}
	if got := configOf(conf); got.Validator != "check" {
		t.Fatalf("configOf(non-nil) = %+v", got)
	}
}

func TestFixtureValidators(t *testing.T) {
	if err := testdata.ValidateInt(1); err != nil {
		t.Fatalf("ValidateInt = %v", err)
	}
	if err := testdata.ValidateLength(2); err != nil {
		t.Fatalf("ValidateLength = %v", err)
	}
	if err := testdata.ValidateElem(3); err != nil {
		t.Fatalf("ValidateElem = %v", err)
	}
	if err := testdata.ValidateKey("k"); err != nil {
		t.Fatalf("ValidateKey = %v", err)
	}
}
