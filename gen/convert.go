package gen

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// The converter translates between the three ways this module names a type.
//
// A complete name is what reflect produces: the package path followed by the
// package name and the type ("example.com/p/types/types.Foo"). A full name is
// what the templates parse ("types.Foo"). A relative name is what the generated
// file uses ("Foo" inside the target package, "types.Foo" outside it).

// TypeNameConverter converts complete type names to full names, and full names to the names used in generated code.
//
// The converter records the package aliases it has seen, so it is stateful and
// serialises that state with a mutex. It returns errors instead of panicking: a
// name that cannot be parsed is a caller mistake that Generate can report.
type TypeNameConverter struct {
	knownPkgs map[Package]PkgPath
	mu        *sync.Mutex
	gopts     GeneratorConfig
}

// Import is a package the generated file has to import because a type it
// serializes comes from it.
type Import struct {
	// Alias is the name generated code uses for the package.
	Alias Package
	// Path is the import path of the package.
	Path PkgPath
}

// Imports returns the packages the converter has seen, excluding the package the
// generated file belongs to, sorted by path.
//
// The generator uses it to write the imports the generated code needs: every
// type name it resolved during the build came from one of these packages. Names
// that do not appear in the output are dropped by processImports.
func (c TypeNameConverter) Imports() []Import {
	c.mu.Lock()
	defer c.mu.Unlock()
	imports := make([]Import, 0, len(c.knownPkgs))
	for alias, path := range c.knownPkgs {
		if path == c.gopts.PkgPath {
			continue
		}
		imports = append(imports, Import{Alias: alias, Path: path})
	}
	sort.Slice(imports, func(i, j int) bool {
		return imports[i].Path < imports[j].Path
	})
	return imports
}

// ConvertToRelativeName returns the name the generated file uses for fname.
func (c TypeNameConverter) ConvertToRelativeName(fname FullName) (
	rname RelativeName, err error) {
	op := newRelativeNameOp(c.gopts)
	if err = Scan(ScanConfig{}, fname, op, TypeConfig{}); err != nil {
		return "", fmt.Errorf("cannot convert %v to a relative name: %w", fname, err)
	}
	return op.RelativeName(), nil
}

// ConvertToFullName returns the full name the templates parse for cname.
func (c TypeNameConverter) ConvertToFullName(cname CompleteName) (
	fname FullName, err error) {
	op := newFullNameOp(c.knownPkgs, c.mu, c.gopts)
	if err = Scan(ScanConfig{}, cname, op, TypeConfig{}); err != nil {
		return "", fmt.Errorf("cannot convert %v to a full name: %w", cname, err)
	}
	return op.FullName(), nil
}

// NewTypeNameConverter returns a converter that knows the package of the
// generated file; a nil conf selects every default.
func NewTypeNameConverter(conf *GeneratorConfig) TypeNameConverter {
	gopts := configOf(conf)
	if gopts.importAliases == nil {
		if normalized, err := gopts.normalize(); err == nil {
			gopts = normalized
		} else if gopts.Package == "" && gopts.PkgPath != "" {
			gopts.Package = Package(gopts.PkgPath.Base())
		}
	}
	return TypeNameConverter{
		knownPkgs: map[Package]PkgPath{gopts.Package: gopts.PkgPath},
		mu:        new(sync.Mutex),
		gopts:     gopts,
	}
}

// fullNameOp rewrites the packages of a complete name into their aliases.
type fullNameOp struct {
	b         *strings.Builder
	knownPkgs map[Package]PkgPath
	mu        *sync.Mutex
	gopts     GeneratorConfig
}

func (o *fullNameOp) checkPkg(pkg Package,
	t TypeInfo[CompleteName]) (err error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if pkgPath, pst := o.knownPkgs[pkg]; pst && pkgPath != t.PkgPath {
		err = NewTwoPathsSameAliasError(pkgPath, t.PkgPath, pkg)
	}
	return
}

func (o *fullNameOp) choosePkg(t TypeInfo[CompleteName]) (
	pkg Package, err error,
) {
	importPath := ImportPath(t.PkgPath)

	if alias, pst := o.gopts.ImportAliases()[importPath]; pst {
		pkg = Package(alias)
	} else {
		pkg = t.Package
		if t.Position == PositionParam {

			if o.gopts.Logger != nil {
				o.gopts.Logger.Printf("WARNING: no alias for '%v' in the generator options\n",
					t.PkgPath)
			}
		}
	}
	if err = o.checkPkg(pkg, t); err != nil {
		return
	}
	o.mu.Lock()
	o.knownPkgs[pkg] = t.PkgPath
	o.mu.Unlock()
	return
}

func (o *fullNameOp) FullName() FullName {
	return FullName(o.b.String())
}

func (o *fullNameOp) ProcessRightSquare() {
	o.b.WriteString("]")
}

func (o *fullNameOp) ProcessComma() {
	o.b.WriteString(",")
}

func (o *fullNameOp) ProcessLeftSquare() {
	o.b.WriteString("[")
}

func (o *fullNameOp) ProcessType(t TypeInfo[CompleteName],
	tops TypeConfig,
) (err error) {
	var pkg Package
	o.b.WriteString(t.Stars)
	switch t.Kind {
	case KindDefined:
		if pkg, err = o.choosePkg(t); err != nil {
			return
		}
		o.b.WriteString(string(pkg))
		o.b.WriteString(".")
		o.b.WriteString(string(t.Name))
	case KindArray:
		o.b.WriteString("[")
		o.b.WriteString(t.ArrLength)
		o.b.WriteString("]")
	case KindSlice:
		o.b.WriteString("[]")
	case KindMap:
		o.b.WriteString("map")
	case KindPrim:
		o.b.WriteString(string(t.Name))
	case KindAny:
		o.b.WriteString("any")
	default:
		return fmt.Errorf("unexpected %v kind", t.Kind)
	}
	return
}

// newFullNameOp returns a full-name rewriter.
func newFullNameOp(knownPkgs map[Package]PkgPath,
	mu *sync.Mutex, gopts GeneratorConfig) *fullNameOp {
	return &fullNameOp{&strings.Builder{}, knownPkgs, mu, gopts}
}

// relativeNameOp drops the package of the generated file from a full name.
type relativeNameOp struct {
	b     *strings.Builder
	gopts GeneratorConfig
}

func (o *relativeNameOp) choosePkg(t TypeInfo[FullName]) Package {
	if t.Package == o.gopts.Package {
		return ""
	}
	return t.Package
}

func (o *relativeNameOp) RelativeName() RelativeName {
	return RelativeName(o.b.String())
}

func (o *relativeNameOp) ProcessRightSquare() {
	o.b.WriteString("]")
}

func (o *relativeNameOp) ProcessComma() {
	o.b.WriteString(",")
}

func (o *relativeNameOp) ProcessLeftSquare() {
	o.b.WriteString("[")
}

func (o *relativeNameOp) ProcessType(t TypeInfo[FullName],
	tops TypeConfig,
) (err error) {
	var pkg Package
	o.b.WriteString(t.Stars)
	switch t.Kind {
	case KindDefined:
		pkg = o.choosePkg(t)
		if pkg != "" {
			o.b.WriteString(string(pkg))
			o.b.WriteString(".")
		}
		o.b.WriteString(string(t.Name))
	case KindArray:
		o.b.WriteString("[")
		o.b.WriteString(t.ArrLength)
		o.b.WriteString("]")
	case KindSlice:
		o.b.WriteString("[]")
	case KindMap:
		o.b.WriteString("map")
	case KindPrim:
		o.b.WriteString(string(t.Name))
	case KindAny:
		o.b.WriteString("any")
	default:
		return fmt.Errorf("unexpected %v kind", t.Kind)
	}
	return
}

// newRelativeNameOp returns a relative-name rewriter.
func newRelativeNameOp(gopts GeneratorConfig) *relativeNameOp {
	return &relativeNameOp{&strings.Builder{}, gopts}
}

// NewTwoPathsSameAliasError reports two import paths that would be referred to
// by the same package name, which makes the generated file ambiguous.
func NewTwoPathsSameAliasError(pkgPath1, pkgPath2 PkgPath,
	alias Package) error {
	return fmt.Errorf("two pkgPath '%v' and '%v' have the same alias '%v'",
		pkgPath1, pkgPath2, alias)
}
