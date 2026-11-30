package gen

import (
	"reflect"
	"strings"
	"testing"
)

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

func TestNilInterfaceTemplate(t *testing.T) {
	var f TemplateFns
	if got := f.NilInterfaceSize(); got != "1" {
		t.Fatalf("NilInterfaceSize = %q", got)
	}
	if got := f.NilInterfaceMarshal(GeneratorConfig{}); !strings.Contains(got, "pkgbyte.Values.OptionalType.Marshal") {
		t.Fatalf("NilInterfaceMarshal = %q", got)
	}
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
