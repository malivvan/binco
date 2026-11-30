package main

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/malivvan/binco/gen"
)

// scanPackage parses the Go files in dir and returns the //binco: configuration
// they declare.
//
// Test files and generated files are ignored, so a previous binco.gen.go never
// feeds back into the next run. The returned Package has Dir set; the caller
// fills ImportPath and Name from `go list`.
func scanPackage(dir string) (*Package, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	pkg := &Package{Dir: dir}
	mode := modeSelection{}
	formats := formatSelection{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		filename := filepath.Join(dir, entry.Name())
		match, err := build.Default.MatchFile(dir, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		if !match {
			continue
		}
		src, err := os.ReadFile(filename)
		if err != nil {
			return nil, err
		}
		if isGeneratedSource(src) {
			continue
		}
		file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		if pkg.Name == "" {
			pkg.Name = file.Name.Name
		}
		if err := scanFile(fset, file, pkg, &mode, &formats); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
	}
	mode.apply(pkg)
	formats.apply(pkg)
	return pkg, nil
}

// formatSelection tracks the byte/wire/hash flags. They are generator-wide:
// a flag on one type applies to the whole package.
type formatSelection struct {
	set  bool
	byte bool
	wire bool
	hash bool
}

// add records the format flags found in one directive group. Byte and wire are
// independent and may both be set; hash adds the schema constant.
func (f *formatSelection) add(byteFmt, wire, hash bool) {
	if !byteFmt && !wire && !hash {
		return
	}
	f.set = true
	f.byte = f.byte || byteFmt
	f.wire = f.wire || wire
	f.hash = f.hash || hash
}

// apply copies the selected formats into the package configuration. With no
// format selected, byte is the default.
func (f *formatSelection) apply(pkg *Package) {
	if !f.set || (!f.byte && !f.wire) {
		pkg.Gen.Byte = true
	} else {
		pkg.Gen.Byte = f.byte
		pkg.Gen.Wire = f.wire
	}
	pkg.Gen.Hash = f.hash
}

// modeSelection tracks the unsafe/hybrid flags, which are generator-wide even
// when they appear on a type.
type modeSelection struct {
	set       bool
	unsafe    bool
	notUnsafe bool
	where     string
}

// add records the mode flags found in one directive group.
func (m *modeSelection) add(unsafe, notUnsafe bool, where string) error {
	if !unsafe && !notUnsafe {
		return nil
	}
	if !m.set {
		*m = modeSelection{set: true, unsafe: unsafe, notUnsafe: notUnsafe, where: where}
		return nil
	}
	if m.unsafe != unsafe || m.notUnsafe != notUnsafe {
		return fmt.Errorf("conflicting mode flags: %s and %s", m.where, where)
	}
	return nil
}

// apply copies the selected mode into the package configuration.
func (m *modeSelection) apply(pkg *Package) {
	if !m.set {
		return
	}
	if m.unsafe {
		pkg.Gen.Mode = gen.ModeUnsafe
	} else {
		pkg.Gen.Mode = gen.ModeHybrid
	}
}

// scanFile walks one parsed file and appends its configuration.
func scanFile(fset *token.FileSet, file *ast.File, pkg *Package, mode *modeSelection, formats *formatSelection) error {
	if ps, ok, err := directiveFromGroup(fset, file.Doc, file.Package); err != nil {
		return err
	} else if ok {
		validated, err := validateParams(scopePackage, ps)
		if err != nil {
			return err
		}
		if err = applyGenParams(&pkg.Gen, validated); err != nil {
			return err
		}
		formats.add(validated.has("byte"), validated.has("wire"), validated.has("hash"))
		if err = mode.add(validated.has("unsafe"), validated.has("hybrid"),
			"the package directive"); err != nil {
			return err
		}
	}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			if err := scanType(fset, gd, ts, pkg, mode, formats); err != nil {
				return err
			}
		}
	}
	return nil
}

// scanType handles one type declaration.
func scanType(fset *token.FileSet, gd *ast.GenDecl, ts *ast.TypeSpec,
	pkg *Package, mode *modeSelection, formats *formatSelection,
) error {
	group, anchor := ts.Doc, ts.Pos()
	if group == nil && gd.Lparen == token.NoPos {
		// A single `type X ...` declaration carries its doc on the GenDecl.
		group, anchor = gd.Doc, gd.Pos()
	}
	ps, ok, err := directiveFromGroup(fset, group, anchor)
	if err != nil {
		return err
	}
	if !ok {
		if hasFieldDirectives(ts) {
			return fmt.Errorf("%s has a field directive but the type has no //binco: directive", ts.Name.Name)
		}
		return nil
	}
	validated, err := validateParams(scopeType, ps)
	if err != nil {
		return fmt.Errorf("%s: %w", ts.Name.Name, err)
	}

	ty := &Type{Name: ts.Name.Name, Ref: TypeRef{Name: ts.Name.Name}, Kind: KindDefined}
	switch ts.Type.(type) {
	case *ast.StructType:
		ty.Kind = KindStruct
	case *ast.InterfaceType:
		return fmt.Errorf("%s: interface declarations are not supported", ts.Name.Name)
	}
	tyFormats, unsafe, notUnsafe, err := applyTypeParams(ty, validated)
	if err != nil {
		return fmt.Errorf("%s: %w", ts.Name.Name, err)
	}
	if err = validateGenericDecl(ts, ty); err != nil {
		return err
	}
	formats.add(tyFormats.byte, tyFormats.wire, tyFormats.hash)
	if err = mode.add(unsafe, notUnsafe, "the directive of "+ts.Name.Name); err != nil {
		return err
	}
	if ty.Kind == KindStruct {
		if err = scanFields(fset, ts.Type.(*ast.StructType), ty); err != nil {
			return fmt.Errorf("%s: %w", ts.Name.Name, err)
		}
	}
	pkg.Types = append(pkg.Types, ty)
	return nil
}

// scanFields records every field in declaration order together with its
// directive. Undirected fields stay in the list: the generated WithField calls
// are positional.
func scanFields(fset *token.FileSet, st *ast.StructType, ty *Type) error {
	for _, field := range st.Fields.List {
		ps, ok, err := fieldDirective(fset, field)
		if err != nil {
			return fmt.Errorf("field %s: %w", fieldName(field), err)
		}
		var opts Field
		if ok {
			validated, err := validateParams(scopeField, ps)
			if err != nil {
				return fmt.Errorf("field %s: %w", fieldName(field), err)
			}
			if err = applyFieldParams(&opts, validated); err != nil {
				return fmt.Errorf("field %s: %w", fieldName(field), err)
			}
		}
		if len(field.Names) == 0 {
			ty.Fields = append(ty.Fields, &Field{Name: fieldName(field), TypeOpts: opts.TypeOpts, Ignore: opts.Ignore})
			continue
		}
		for _, name := range field.Names {
			ty.Fields = append(ty.Fields, &Field{Name: name.Name, TypeOpts: opts.TypeOpts, Ignore: opts.Ignore})
		}
	}
	return nil
}

// fieldName names a field for error messages, including an embedded one.
func fieldName(field *ast.Field) string {
	if len(field.Names) > 0 {
		return field.Names[0].Name
	}
	return "embedded field"
}

// hasFieldDirectives reports whether a struct declaration holds any field
// directive.
func hasFieldDirectives(ts *ast.TypeSpec) bool {
	st, ok := ts.Type.(*ast.StructType)
	if !ok {
		return false
	}
	for _, field := range st.Fields.List {
		if (field.Comment != nil && hasBincoLine(field.Comment)) ||
			(field.Doc != nil && hasBincoLine(field.Doc)) {
			return true
		}
	}
	return false
}

// hasBincoLine reports whether a comment group holds a binco directive.
func hasBincoLine(group *ast.CommentGroup) bool {
	for _, c := range group.List {
		if _, ok := bincoPayload(c.Text); ok {
			return true
		}
	}
	return false
}

// fieldDirective returns the directive of a struct field.
//
// A field directive is a trailing comment on the field's line; a directive in
// the comment group above the field is still accepted for compatibility.
func fieldDirective(fset *token.FileSet, field *ast.Field) (params, bool, error) {
	if ps, ok, err := directiveFromComments(field.Comment); err != nil || ok {
		return ps, ok, err
	}
	return directiveFromGroup(fset, field.Doc, field.Pos())
}

// directiveFromGroup extracts the binco parameters of a comment group and
// checks that it ends on the line immediately above the declaration.
func directiveFromGroup(fset *token.FileSet, group *ast.CommentGroup, pos token.Pos) (params, bool, error) {
	if group == nil {
		return nil, false, nil
	}
	if fset.Position(group.End()).Line+1 != fset.Position(pos).Line {
		return nil, false, nil
	}
	return directiveFromComments(group)
}

// directiveFromComments extracts the binco parameters of a comment group
// without a position check.
func directiveFromComments(group *ast.CommentGroup) (params, bool, error) {
	if group == nil {
		return nil, false, nil
	}
	var payloads []string
	for _, c := range group.List {
		if payload, ok := bincoPayload(c.Text); ok {
			payloads = append(payloads, payload)
		}
	}
	if len(payloads) == 0 {
		return nil, false, nil
	}
	ps, err := parseDirective(strings.Join(payloads, ";"))
	if err != nil {
		return nil, false, err
	}
	return ps, true, nil
}

// isGeneratedSource reports whether src starts with the standard generated-code
// marker.
func isGeneratedSource(src []byte) bool {
	for _, line := range strings.Split(string(src), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		return strings.HasPrefix(line, "// Code generated ") && strings.HasSuffix(line, " DO NOT EDIT.")
	}
	return false
}

// genericParamNames returns the names declared in a type parameter list.
func genericParamNames(ts *ast.TypeSpec) []string {
	var names []string
	if ts.TypeParams == nil {
		return names
	}
	for _, field := range ts.TypeParams.List {
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
	}
	return names
}

// usesTypeParam reports whether ref mentions one of the declaration's type
// parameters anywhere in its argument list.
func usesTypeParam(ref TypeRef, params map[string]bool) bool {
	if params[ref.Name] {
		return true
	}
	for _, arg := range ref.Args {
		if usesTypeParam(arg, params) {
			return true
		}
	}
	return false
}

// validateGenericDecl checks the instances of a generic declaration.
func validateGenericDecl(ts *ast.TypeSpec, ty *Type) error {
	params := genericParamNames(ts)
	if len(params) == 0 {
		if len(ty.Instances) > 0 {
			return fmt.Errorf("%s: instances= requires a generic type declaration", ts.Name.Name)
		}
		return nil
	}
	if len(ty.Instances) == 0 {
		return fmt.Errorf("%s: a generic declaration needs at least one instances=Pair[int,string] entry", ts.Name.Name)
	}
	if ty.Serializer != "" && len(ty.Instances) > 1 {
		return fmt.Errorf("%s: serializer= is ambiguous with several instances; use instances=Pair[int,string]:Name", ts.Name.Name)
	}
	set := make(map[string]bool, len(params))
	for _, p := range params {
		set[p] = true
	}
	for _, inst := range ty.Instances {
		if inst.Ref.ImportPath != "" || inst.Ref.Name != ts.Name.Name {
			return fmt.Errorf("%s: instance %s must name the declared type", ts.Name.Name, inst.Ref)
		}
		if len(inst.Ref.Args) != len(params) {
			return fmt.Errorf("%s: instance %s has %d type argument(s), want %d", ts.Name.Name, inst.Ref, len(inst.Ref.Args), len(params))
		}
		for _, arg := range inst.Ref.Args {
			if usesTypeParam(arg, set) {
				return fmt.Errorf("%s: instance %s uses a type parameter; use concrete arguments", ts.Name.Name, inst.Ref)
			}
		}
	}
	return nil
}
