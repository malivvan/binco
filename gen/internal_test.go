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
		structStringTmpl, definedStringTmpl,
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

type ignoredMiddleField struct {
	A int
	B string
	C int
}

// TestIgnoredFieldKeepsConfigsAligned covers D1: SerializedFields drops ignored
// fields, so indexing the options with the position in the filtered list gave
// field C the options of field B.
func TestIgnoredFieldKeepsConfigsAligned(t *testing.T) {
	f := newTestSerializerFns(t, GeneratorConfig{})

	sops := StructConfig{Fields: []FieldConfig{
		{Validator: "ValidateA"},
		{Ignore: true, Validator: "ValidateB"},
		{Validator: "ValidateC"},
	}}

	builder := NewBuilder(f.converter, &f.gopts)
	structType, err := builder.BuildStructType(reflect.TypeFor[ignoredMiddleField](), sops)
	if err != nil {
		t.Fatalf("BuildStructType: %v", err)
	}

	serialized := structType.SerializedFields()
	if len(serialized) != 2 {
		t.Fatalf("SerializedFields returned %d fields, want 2", len(serialized))
	}
	if serialized[0].FieldName != "A" || serialized[1].FieldName != "C" {
		t.Fatalf("SerializedFields = %v, %v", serialized[0].FieldName, serialized[1].FieldName)
	}

	pipe := f.FieldData(structType, serialized[1], 1, f.gopts)
	if pipe.Tops.Validator != "ValidateC" {
		t.Fatalf("field C received validator %q, want ValidateC", pipe.Tops.Validator)
	}
	pipe = f.FieldData(structType, serialized[0], 0, f.gopts)
	if pipe.Tops.Validator != "ValidateA" {
		t.Fatalf("field A received validator %q, want ValidateA", pipe.Tops.Validator)
	}
}

// TestNativeRulesHonoursPerTypeConfig checks the unsafe-mode table: a pinned
// number encoding, a pinned time unit, and the wire byte-slice codec.
func TestNativeRulesHonoursPerTypeConfig(t *testing.T) {
	tops := TypeConfig{
		NumEncoding: NumEncodingFixed,
		TimeUnit:    TimeUnitNano,
	}
	rules := nativeRules(tops, GeneratorConfig{Wire: true})
	if got, want := rules["int64"].pkg, codecPackage("scalar", true); got != want {
		t.Fatalf("int64 rule = %q, want %q", got, want)
	}
	if got := rules[timeSerializerRule].name; got != TimeUnitNano.Serializer() {
		t.Fatalf("time rule = %q, want %q", got, TimeUnitNano.Serializer())
	}
	// A wire cannot hand out a view of bytes it has not read, so the unsafe
	// wire mode keeps the copying byte-slice codec.
	if got, want := rules["[]byte"], (codecRef{pkg: codecPackage("values", true)}); got != want {
		t.Fatalf("[]byte rule = %+v, want the copying codec of %q", got, want.pkg)
	}
}
