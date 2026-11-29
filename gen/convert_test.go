package gen_test

import (
	"errors"
	"github.com/malivvan/binco/gen"
	"strings"
	"testing"
)

func newConverter(t *testing.T, opts ...gen.GeneratorOption) gen.TypeNameConverter {
	t.Helper()
	o := gen.NewGeneratorOptions()
	if err := gen.ApplyGeneratorOptions(opts, &o); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return gen.NewTypeNameConverter(o)
}

// fullName converts and fails the test on error.
func fullName(t *testing.T, c gen.TypeNameConverter, name gen.CompleteName) gen.FullName {
	t.Helper()
	got, err := c.ConvertToFullName(name)
	if err != nil {
		t.Fatalf("ConvertToFullName(%q): %v", name, err)
	}
	return got
}

// relName converts and fails the test on error.
func relName(t *testing.T, c gen.TypeNameConverter, name gen.FullName) gen.RelativeName {
	t.Helper()
	got, err := c.ConvertToRelativeName(name)
	if err != nil {
		t.Fatalf("ConvertToRelativeName(%q): %v", name, err)
	}
	return got
}

func TestConvertToFullName(t *testing.T) {
	c := newConverter(t,
		gen.WithPath("github.com/user/project"),
		gen.WithPackage("project"),
	)
	tests := []struct {
		cname gen.CompleteName
		want  gen.FullName
	}{
		{"int", "int"},
		{"[]int", "[]int"},
		{"map[string]int", "map[string]int"},
		{"any", "any"},
		{"[]any", "[]any"},
		{"map[string]any", "map[string]any"},
		{"interface{}", "any"},
		{"github.com/user/project/types/types.Foo", "types.Foo"},
		{"*github.com/user/project/types/types.Foo", "*types.Foo"},
		{"github.com/other/pkg/pkg.Bar", "pkg.Bar"},

		{"github.com/user/project/types/types.Foo[github.com/other/pkg.Bar]",
			"types.Foo[pkg.Bar]"},
	}
	for _, tc := range tests {
		if got := fullName(t, c, tc.cname); got != tc.want {
			t.Fatalf("ConvertToFullName(%q) = %q, want %q", tc.cname, got, tc.want)
		}
	}
}

func TestConvertToFullNameWithAlias(t *testing.T) {
	c := newConverter(t,
		gen.WithPath("github.com/user/project"),
		gen.WithImportAlias("github.com/other/pkg", "other"),
	)

	if got := fullName(t, c, "github.com/other/pkg/pkg.Bar"); got != "other.Bar" {
		t.Fatalf("ConvertToFullName = %q, want other.Bar", got)
	}
}

// TestConvertToFullNameTwoPathsSameAlias covers D5: the converter used to panic
// on a name it could not rewrite; it now returns an error that Generate wraps.
func TestConvertToFullNameTwoPathsSameAlias(t *testing.T) {
	c := newConverter(t, gen.WithPath("github.com/user/project"))
	if _, err := c.ConvertToFullName("a.com/x.T1"); err != nil {
		t.Fatalf("first conversion: %v", err)
	}
	_, err := c.ConvertToFullName("b.com/x.T2")
	if err == nil {
		t.Fatal("conversion of two paths with the same package name returned no error")
	}
	if !strings.Contains(err.Error(), "same alias") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestConvertToRelativeName(t *testing.T) {
	c := newConverter(t,
		gen.WithPath("github.com/user/project"),
		gen.WithPackage("project"),
	)
	tests := []struct {
		fname gen.FullName
		want  gen.RelativeName
	}{
		{"int", "int"},
		{"project.Foo", "Foo"},
		{"types.Foo", "types.Foo"},
		{"*[]project.Foo", "*[]Foo"},
		{"map[string]types.Foo", "map[string]types.Foo"},
		{"any", "any"},
		{"map[string]any", "map[string]any"},
	}
	for _, tc := range tests {
		if got := relName(t, c, tc.fname); got != tc.want {
			t.Fatalf("ConvertToRelativeName(%q) = %q, want %q", tc.fname, got, tc.want)
		}
	}
}

func TestConvertGenericsAndContainers(t *testing.T) {
	c := newConverter(t,
		gen.WithPath("github.com/user/project"),
		gen.WithPackage("project"),
	)

	full := fullName(t, c,
		"github.com/user/project/types/types.Pair[github.com/other/pkg.A, github.com/other/pkg.B]")
	if want := gen.FullName("types.Pair[pkg.A,pkg.B]"); full != want {
		t.Fatalf("ConvertToFullName = %q, want %q", full, want)
	}

	for _, tc := range []struct {
		cname gen.CompleteName
		want  gen.FullName
	}{
		{"map[string]github.com/user/project/types/types.Foo", "map[string]types.Foo"},
		{"[3]github.com/user/project/types/types.Foo", "[3]types.Foo"},
		{"[]github.com/user/project/types/types.Foo", "[]types.Foo"},
	} {
		if got := fullName(t, c, tc.cname); got != tc.want {
			t.Fatalf("ConvertToFullName(%q) = %q, want %q", tc.cname, got, tc.want)
		}
	}

	if got := relName(t, c, "types.Pair[other.A, other.B]"); got !=
		"types.Pair[other.A,other.B]" {
		t.Fatalf("ConvertToRelativeName = %q", got)
	}
	if got := relName(t, c, "map[string]types.Foo"); got != "map[string]types.Foo" {
		t.Fatalf("ConvertToRelativeName = %q", got)
	}
	if got := relName(t, c, "[3]types.Foo"); got != "[3]types.Foo" {
		t.Fatalf("ConvertToRelativeName = %q", got)
	}
}

// TestConvertToRelativeNameReturnsError covers the other half of D5.
func TestConvertToRelativeNameReturnsError(t *testing.T) {
	c := newConverter(t, gen.WithPath("github.com/user/project"))
	if _, err := c.ConvertToRelativeName("struct{}"); err == nil {
		t.Fatal("conversion of an invalid name returned no error")
	} else if !errors.Is(err, err) {
		t.Fatalf("unexpected error %v", err)
	}
}

// TestTwoPathsSameAliasError pins the message for the one error the converter
// raises itself; the generator's other type errors are in build.go.
func TestTwoPathsSameAliasError(t *testing.T) {
	err := gen.NewTwoPathsSameAliasError(
		gen.PkgPath("example.com/a"), gen.PkgPath("example.com/b"),
		gen.Package("pkg"))
	if got, want := err.Error(),
		"two pkgPath 'example.com/a' and 'example.com/b' have the same alias 'pkg'"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

// typenameComplete widens a literal to a complete name.
func typenameComplete(s string) gen.CompleteName { return gen.CompleteName(s) }

// TestImports checks the packages the converter reports: foreign ones only, in
// path order, with their aliases.
func TestImports(t *testing.T) {
	c := newConverter(t, gen.WithPath("example.com/target"))
	// A defined type is "<import path>/<package>.<Type>", the convention Go
	// itself uses.
	for _, name := range []string{
		"example.com/zeta/zeta.Zeta",
		"example.com/target/target.Local",
		"example.com/alpha/alpha.Alpha",
	} {
		if _, err := c.ConvertToFullName(typenameComplete(name)); err != nil {
			t.Fatalf("ConvertToFullName(%q): %v", name, err)
		}
	}

	imports := c.Imports()
	if len(imports) != 2 {
		t.Fatalf("Imports = %v, want two foreign packages", imports)
	}
	if imports[0].Path != "example.com/alpha" || imports[1].Path != "example.com/zeta" {
		t.Fatalf("Imports are not sorted: %v", imports)
	}
	if imports[0].Alias != "alpha" {
		t.Fatalf("Imports[0].Alias = %q", imports[0].Alias)
	}
}
