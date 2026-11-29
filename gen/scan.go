package gen

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// The scanner decomposes Go type names.
//
// The generator never holds reflect values while rendering: it works on names
// such as "[]pkg.Foo" or "map[string][]*pkg.Bar" and asks the scanner to report
// the pieces. The operations of an Op are called in the order the pieces appear,
// which is how the templates learn about nesting.

// Config tunes the scanner; WithoutParams skips the type parameters of a name.
type ScanConfig struct {
	WithoutParams bool
}

// Scan walks name and reports every type it contains to op.
func Scan[T QualifiedName](cfg ScanConfig, name T, op Op[T], tops TypeConfig) (
	err error) {
	return NewScanner(&cfg, op, &tops).Scan(name)
}

// Scanner decomposes type names, outermost type first.
type Scanner[T QualifiedName] struct {
	cfg  ScanConfig
	op   Op[T]
	tops TypeConfig
}

func (s Scanner[T]) scanPrimitive(t TypeInfo[T], position Position) (err error) {
	t.Kind = KindPrim
	t.Position = position
	return s.op.ProcessType(t, s.tops)
}

func (s Scanner[T]) scanAny(t TypeInfo[T], position Position) (err error) {
	t.Position = position
	return s.op.ProcessType(t, s.tops)
}

func (s Scanner[T]) scanContainer(t TypeInfo[T], keyType, elemType T,
	kind Kind, position Position,
) (err error) {
	t.Kind = kind
	t.Position = position
	if err = s.op.ProcessType(t, s.tops); err != nil {
		return
	}
	if keyType != "" {
		s.op.ProcessLeftSquare()
		keyScanner := s
		keyScanner.tops = TypeConfig{}
		if err = keyScanner.scan(keyType, PositionKey); err != nil {
			return
		}
		s.op.ProcessRightSquare()
	}
	elemScanner := s
	elemScanner.tops = TypeConfig{}
	return elemScanner.scan(elemType, PositionElem)
}

func (s Scanner[T]) scanDefined(t TypeInfo[T], position Position) (err error) {
	t.Kind = KindDefined
	t.Position = position

	if t.Position == PositionParam {
		t = joinParamPath(t)
	}

	if err = s.op.ProcessType(t, s.tops); err != nil {
		return
	}
	pS := s
	if s.cfg.WithoutParams {
		pS.op = noopOp[T]{}
	}
	pS.tops = TypeConfig{}
	for i := range t.Params {
		if i == 0 {
			pS.op.ProcessLeftSquare()
		}
		if err = pS.scan(t.Params[i], PositionParam); err != nil {
			return
		}
		if i < len(t.Params)-1 {
			pS.op.ProcessComma()
		}
		if i == len(t.Params)-1 {
			pS.op.ProcessRightSquare()
		}
	}
	return
}

func (s Scanner[T]) scan(name T, position Position) (err error) {
	if t, ok := ParseDefinedType(name); ok {
		return s.scanDefined(t, position)
	}
	if t, keyType, elemType, kind, ok := ParseContainerType(name); ok {
		return s.scanContainer(t, keyType, elemType, kind, position)
	}
	if t, ok := ParseAnyType(name); ok {
		return s.scanAny(t, position)
	}
	if t, ok := ParsePrimitiveType(name); ok {
		return s.scanPrimitive(t, position)
	}
	return NewUnsupportedQualifiedNameError(name)
}

// Scan walks the name and reports every type it contains.
func (s Scanner[T]) Scan(name T) error {
	return s.scan(name, 0)
}

// NewScanner returns a Scanner for one call; a nil config selects every default.
func NewScanner[T QualifiedName](conf *ScanConfig, op Op[T], tconf *TypeConfig) Scanner[T] {
	return Scanner[T]{configOf(conf), op, configOf(tconf)}
}

// joinParamPath repairs the package path of a type parameter, which reflect reports without the package name.
func joinParamPath[T QualifiedName](t TypeInfo[T]) TypeInfo[T] {
	t.PkgPath = PkgPath(path.Join(string(t.PkgPath), string(t.Package)))
	return t
}

// Op receives the pieces of a scanned name: a type, a left square, a comma or a right square.
type Op[T QualifiedName] interface {
	ProcessType(t TypeInfo[T], tops TypeConfig) error
	ProcessLeftSquare()
	ProcessComma()
	ProcessRightSquare()
}

// QualifiedName is the set of name types the scanner accepts: complete and full names.
type QualifiedName interface {
	CompleteName | FullName
}

// noopOp ignores everything, which is how parameters are skipped.
type noopOp[T QualifiedName] struct{}

func (o noopOp[T]) ProcessRightSquare() {}

func (o noopOp[T]) ProcessComma() {}

func (o noopOp[T]) ProcessLeftSquare() {}

func (o noopOp[T]) ProcessType(t TypeInfo[T], tops TypeConfig) (err error) {
	return
}

// NewUnsupportedQualifiedNameError reports a name the scanner cannot parse.
func NewUnsupportedQualifiedNameError[T QualifiedName](name T) error {
	return fmt.Errorf("unsupported '%v' QualifiedTypeName", name)
}

// DefinedName parses "pkg.Type", "pkg.Type[params]" and the pointer forms of both.
type DefinedName[T QualifiedName] string

func (s DefinedName[T]) splitTypeParams(params string) (result []T) {
	var buf strings.Builder
	depth := 0
	for _, char := range params {
		switch char {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if depth == 0 {

				result = append(result, T(strings.TrimSpace(buf.String())))
				buf.Reset()
				continue
			}
		}
		buf.WriteRune(char)
	}

	if buf.Len() > 0 {
		result = append(result, T(strings.TrimSpace(buf.String())))
	}
	return
}

func (s DefinedName[T]) makeDefinedType(match []string) (t TypeInfo[T]) {
	t.PkgPath = PkgPath(match[2])
	t.Stars = match[1]
	t.Package = Package(match[3])
	t.Name = TypeName(match[4])
	t.Params = s.splitTypeParams(match[5])
	return
}

// Parse splits a name into its package, type and type parameters.
func (s DefinedName[T]) Parse() (t TypeInfo[T], ok bool) {
	match := FullNameRe.FindStringSubmatch(string(s))
	if len(match) != 6 {
		return
	}
	return s.makeDefinedType(match), true
}

// ParseDefinedType reports whether name is a defined type.
func ParseDefinedType[T QualifiedName](name T) (t TypeInfo[T], ok bool) {
	return DefinedName[T](name).Parse()
}

// FullNamePattern matches a defined type name.
const (
	// Works for strings like "*github.com/user-name/project/some/some.Type" and
	// "foo.Type" (when module name is just foo).
	FullNamePattern = `^(\**)(?:([.\w/-]+)/)*(?:([\w-]+)\.)([\w]+)(?:·\d+)*(?:\[(.+)\](?:·\d+)*)?$`
)

// FullNameRe matches a defined type name.
//
// It is compiled once: Parse runs for every type name the generator meets, and
// compiling the expression per call was measurable.
var FullNameRe = regexp.MustCompile(FullNamePattern)

// ContainerName parses array, slice and map names.
type ContainerName[T QualifiedName] string

// ParseMap splits a map name into its key and element types.
func (s ContainerName[T]) ParseMap() (t TypeInfo[T], keyType, elemType T, ok bool) {
	str := string(s)

	i := 0
	for i < len(str) && str[i] == '*' {
		i++
	}
	starsTmp := str[:i]
	str = str[i:]

	const prefix = "map["
	if !strings.HasPrefix(str, prefix) {
		ok = false
		return
	}
	stars := starsTmp

	start := len(prefix)
	depth := 1
	j := start

	for j < len(str) && depth > 0 {
		switch str[j] {
		case '[':
			depth++
		case ']':
			depth--
		}
		j++
	}

	if depth != 0 {
		ok = false
		return
	}

	t = TypeInfo[T]{
		Stars: stars,
	}
	t.KeyType = T(strings.TrimSpace(str[start : j-1]))
	t.ElemType = T(strings.TrimSpace(str[j:]))
	t.Name = TypeName("map[" + string(t.KeyType) + "]" + string(t.ElemType))

	keyType = t.KeyType
	elemType = t.ElemType
	ok = true
	return
}

// ParseSlice splits a slice name into its element type.
func (s ContainerName[T]) ParseSlice() (t TypeInfo[T], elemType T, ok bool) {
	match := SliceRe.FindStringSubmatch(string(s))
	if len(match) != 4 {
		return
	}
	t = TypeInfo[T]{
		Stars:    match[1],
		Name:     TypeName(match[2]),
		ElemType: T(match[3]),
	}
	elemType = t.ElemType
	ok = true
	return
}

// ParseArray splits an array name into its length and element type.
func (s ContainerName[T]) ParseArray() (t TypeInfo[T], elemType T, ok bool) {
	match := ArrayRe.FindStringSubmatch(string(s))
	if len(match) != 5 {
		return
	}
	t = TypeInfo[T]{
		Stars:     match[1],
		Name:      TypeName(match[2]),
		ArrLength: match[3],
		ElemType:  T(match[4]),
	}
	elemType = t.ElemType
	ok = true
	return
}

// ParseContainerType reports whether name is a container, and of which kind.
func ParseContainerType[T QualifiedName](name T) (t TypeInfo[T], keyType, elemStr T,
	kind Kind, ok bool) {
	if t, elemStr, ok = ContainerName[T](name).ParseArray(); ok {
		kind = KindArray
		return
	}
	if t, elemStr, ok = ContainerName[T](name).ParseSlice(); ok {
		kind = KindSlice
		return
	}
	if t, keyType, elemStr, ok = ContainerName[T](name).ParseMap(); ok {
		kind = KindMap
		return
	}
	return
}

// The patterns that match an array, a slice and a primitive name.
const (
	ArrayPattern = `^(\**)(\[(\d+)\](.+$))`
	SlicePattern = `^(\**)(\[\](.+$))`
)

// ArrayRe matches an array name.
var (
	ArrayRe = regexp.MustCompile(ArrayPattern)
	SliceRe = regexp.MustCompile(SlicePattern)
)

// ParseAnyType parses the predeclared empty interface: any, interface{} or
// interface {} (the spelling reflect uses), with optional leading stars.
//
// The canonical spelling this module emits is "any".
func ParseAnyType[T QualifiedName](name T) (t TypeInfo[T], ok bool) {
	str := string(name)
	stars := str[:len(str)-len(strings.TrimLeft(str, "*"))]
	switch str[len(stars):] {
	case "any", "interface{}", "interface {}":
		return TypeInfo[T]{
			Stars: stars,
			Name:  TypeName("any"),
			Kind:  KindAny,
		}, true
	default:
		return TypeInfo[T]{}, false
	}
}

// PrimitiveName parses the built-in scalar names.
type PrimitiveName[T QualifiedName] string

// Parse splits a built-in scalar name into its optional pointer and type name.
func (s PrimitiveName[T]) Parse() (t TypeInfo[T], ok bool) {
	match := PrimitiveRe.FindStringSubmatch(string(s))
	if len(match) != 3 {
		return
	}
	t = TypeInfo[T]{
		Stars: match[1],
		Name:  TypeName(match[2]),
	}
	ok = true
	return
}

// ParsePrimitiveType reports whether name is a built-in scalar.
func ParsePrimitiveType[T QualifiedName](name T) (t TypeInfo[T], ok bool) {
	return PrimitiveName[T](name).Parse()
}

// PrimitivePattern matches a built-in scalar name.
const PrimitivePattern = `^(\**)(uint8|uint16|uint32|uint64|int8|int16|int32|` +
	`int64|uint|int|byte|bool|string|float32|float64|complex64|complex128)`

// PrimitiveRe matches a built-in scalar name.
var PrimitiveRe = regexp.MustCompile(PrimitivePattern)

// TypeInfo describes one type found in a name: its kind, package, parameters and position.
type TypeInfo[T QualifiedName] struct {
	PkgPath PkgPath // always in the format "PkgPath/Pkg.Type", thanks
	// to the scanner
	Stars     string
	Package   Package
	Name      TypeName
	Params    []T
	ArrLength string

	KeyType  T
	ElemType T

	Kind     Kind
	Position Position
}

// Kind tells how a type is written: a defined name, a container or a primitive.
type Kind int

// The kinds a scanned type can have.
const (
	KindUndefined Kind = iota
	KindDefined
	KindArray
	KindSlice
	KindMap
	KindPrim
	KindAny
)

// Position tells where in the name a type appears.
type Position int

// The positions a type can appear in.
const (
	PositionUndefined Position = iota
	PositionKey
	PositionElem
	PositionParam
)
