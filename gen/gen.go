// Package gen writes serializer code for user types.
//
// The generator inspects types through reflect and emits the code a person would
// write by hand: one method each for Marshal, Unmarshal, Size and Skip, with the
// codecs of this module inlined. The output depends on the options given to
// NewGenerator: the portable codecs by default, the zero-copy ones with
// WithUnsafe or WithNotUnsafe, and the wire signatures with WithWire.
//
// Add types with AddDefinedType, AddStruct, AddInterface, AddVersioned and their
// companions, then call Generate and write the returned bytes to a file.
//
// The generator reports problems instead of panicking: a malformed validator or
// migration expression, an unexported field of a foreign struct, two types that
// would receive the same name and two types that would receive the same wire
// identifier all fail the Add* call or Generate with an error that wraps
// ErrCodeGenFailed or ErrNameCollision. Every generated struct also carries a
// SchemaFingerprint constant, a hash of its field names and types that makes a
// positional schema change visible.
//
// The generated import block is derived from the packages of the types the
// generator resolved, then pruned of unused entries and gofmt-formatted. A
// package that only appears inside a validator or migration expression has no
// type to derive it from, so that one still has to be named with
// gen.WithImport.
//
// Every option is a name of this package. NewGenerator takes GeneratorOptions;
// AddDefinedType and AddTyped take TypeOptions, AddStruct takes StructOptions,
// AddInterface takes InterfaceOptions and AddVersioned takes VersionOptions.
// Each group has its own option type, so the compiler rejects an option passed
// to the wrong call.
//
// The stages the generator runs are in this package too: the type predicates
// (IsStruct, IsDefined, ...), the name scanner, the name converter, the builder
// that turns reflect types into the specifications the templates render, and the
// templates themselves.
//
// A Generator is not safe for concurrent use.
package gen

import (
	"bytes"
	"embed"
	"fmt"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal"
	"io/fs"
	"path"
	"reflect"
	"strconv"
	"text/template"
)

// Generator collects the types to generate code for and renders the result.
//
// A Generator is not safe for concurrent use: it records the types it renders
// and the packages it has seen. Create one per generation run.
type Generator struct {
	rootTmpl     *template.Template
	builder      Builder
	converter    TypeNameConverter
	foreignTypes map[FullName]struct{}
	registered   map[FullName]struct{}
	autoDefined  map[FullName]struct{}
	serializers  SerializerFns
	anonTypes    map[AnonSerializerName]AnonType
	queue        []queued
	typeGroups   [][]typeEntry
	// typedTypes holds the identifier of every type AddTyped wrapped that no
	// registration group has claimed yet.
	typedTypes    map[string]typeEntry
	typedOrder    []string
	typeIDs       map[string]binco.Type
	resolvedTypes map[string]binco.Type
	opts          GeneratorOptions
	// anyRegistered is set once the empty interface has a generated serializer.
	// AddStruct and AddDefinedType refuse a type that holds any until then.
	anyRegistered bool
}

func (g *Generator) isForeign(t reflect.Type) bool {
	return t.PkgPath() != string(g.opts.PkgPath)
}

func (g *Generator) markForeign(t reflect.Type, fullName FullName) {
	if g.isForeign(t) {
		g.foreignTypes[fullName] = struct{}{}
	}
}

// markRegistered records that the generator emits a serializer for fullName.
func (g *Generator) markRegistered(fullName FullName) {
	if g.registered != nil {
		g.registered[fullName] = struct{}{}
	}
}

// resolveTypes assigns an identifier to every registered type.
//
// Pinned identifiers (WithType) are used as they are. When none is
// pinned the types are numbered in registration order, which keeps the previous
// behaviour but renumbers payloads when a type is added or removed; pin the ids
// in any format that has to outlive a build. Mixing pinned and automatic ids is
// rejected, because it makes the numbering depend on both.
func (g *Generator) resolveTypes() ([][]typeValue, error) {
	explicit := len(g.typeIDs) > 0
	next := 1
	seenIDs := map[binco.Type]string{}
	seenNames := map[string]string{}
	allGroups := g.typeGroups
	if len(g.typedTypes) > 0 {
		// Types with a typed serializer but no interface or versioned
		// registration still need their identifier declared.
		allGroups = make([][]typeEntry, 0, len(g.typeGroups)+len(g.typedOrder))
		allGroups = append(allGroups, g.typeGroups...)
		for _, name := range g.typedOrder {
			if entry, ok := g.typedTypes[name]; ok {
				allGroups = append(allGroups, []typeEntry{entry})
			}
		}
	}
	groups := make([][]typeValue, 0, len(allGroups))
	resolved := make(map[string]binco.Type, len(g.typeIDs))
	for _, group := range allGroups {
		values := make([]typeValue, 0, len(group))
		for _, e := range group {
			if other, dup := seenNames[e.Name]; dup {
				return nil, fmt.Errorf("%w: %s and %s would both declare %sType",
					binco.ErrDuplicateType, other, e.FullName, e.Name)
			}
			seenNames[e.Name] = string(e.FullName)
			id, pinned := g.typeIDs[string(e.FullName)]
			if !pinned {
				if explicit {
					return nil, fmt.Errorf("%w: no identifier for %s; pin every registered type with WithType, or none",
						binco.ErrDuplicateType, e.FullName)
				}
				id = binco.Type(next)
				next++
			}
			if id == 0 {
				return nil, fmt.Errorf("%w: %s has a non-positive identifier %d",
					binco.ErrDuplicateType, e.FullName, id)
			}
			if other, dup := seenIDs[id]; dup {
				return nil, fmt.Errorf("%w: %s and %s share identifier %d",
					binco.ErrDuplicateType, other, e.FullName, id)
			}
			seenIDs[id] = string(e.FullName)
			resolved[string(e.FullName)] = id
			values = append(values, typeValue{Name: e.Name, ID: id})
		}
		groups = append(groups, values)
	}
	g.resolvedTypes = resolved
	return groups, nil
}

// TypeRegistry returns the identifier assigned to every registered type, keyed by
// full type name.
//
// With pinned identifiers the result is stable across builds, so it can be
// committed as a golden file and compared in CI.
func (g *Generator) TypeRegistry() (map[string]binco.Type, error) {
	if _, err := g.resolveTypes(); err != nil {
		return nil, err
	}
	out := make(map[string]binco.Type, len(g.resolvedTypes))
	for name, id := range g.resolvedTypes {
		out[name] = id
	}
	return out, nil
}

// renderAll writes the whole file into one buffer.
//
// It used to render every section into its own buffer and append the results,
// which copied the output once per section.
func (g *Generator) renderAll(buf *bytes.Buffer) (err error) {
	if err = g.rootTmpl.ExecuteTemplate(buf, packageTmpl, g.opts); err != nil {
		return fmt.Errorf("package: %w", err)
	}
	// The import block starts as the caller's imports plus everything the
	// templates can name; internal/importfix drops what the output does not use.
	importOpts := g.opts
	importOpts.Imports = g.templateImports()
	if err = g.rootTmpl.ExecuteTemplate(buf, importsTmpl, importOpts); err != nil {
		return fmt.Errorf("imports: %w", err)
	}
	groups, err := g.resolveTypes()
	if err != nil {
		return fmt.Errorf("type identifiers: %w", err)
	}
	for _, values := range groups {
		if err = g.rootTmpl.ExecuteTemplate(buf, typeIDsTmpl, values); err != nil {
			return fmt.Errorf("type identifiers: %w", err)
		}
	}
	if err = g.rootTmpl.ExecuteTemplate(buf, anonSerializersTmpl, struct {
		Map map[AnonSerializerName]AnonType
		Ops GeneratorOptions
	}{
		Map: g.anonTypes,
		Ops: g.opts,
	}); err != nil {
		return fmt.Errorf("anonymous serializers: %w", err)
	}
	for _, item := range g.queue {
		if err = g.rootTmpl.ExecuteTemplate(buf, item.fileName, item.typeData); err != nil {
			return fmt.Errorf("serializers: %w", err)
		}
	}
	return nil
}

func (g *Generator) addStructUnderlyingTime(t reflect.Type, sops StructOptions) (
	err error,
) {
	uops := UnderlyingTimeOptions{}
	ApplyUnderlyingTimeOptions(sops.UnderlyingTime, &uops)
	definedType, err := g.builder.BuildTimeType(t, uops, sops.Validator)
	if err != nil {
		return
	}
	g.markForeign(t, definedType.FullName)
	g.markRegistered(definedType.FullName)
	g.queue = append(g.queue, queued{definedSerializerTmpl, definedType})
	return
}

// Generate renders the collected types and returns the formatted source.
//
// Errors from the templates, from imports.Process and from the syntax check are
// wrapped with %w around ErrCodeGenFailed, so the cause survives; the previous
// implementation replaced it with the generic sentinel.
func (g *Generator) Generate() (scratch []byte, err error) {
	var buf bytes.Buffer
	if err = g.renderAll(&buf); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCodeGenFailed, err)
	}
	tmp := buf.Bytes()
	scratch, err = internal.Process(tmp)
	if err != nil {
		return tmp, fmt.Errorf("%w: %v", ErrCodeGenFailed, err)
	}
	return scratch, nil
}

// templateImports returns the import lines for the imports template: the ones
// the caller configured plus the packages of every type the generator resolved.
//
// A package whose name differs from the last element of its path, as with the
// /vN suffix of a major version, is imported under its package name explicitly.
func (g *Generator) templateImports() []string {
	imports := append([]string(nil), g.opts.Imports...)
	for _, imp := range g.converter.Imports() {
		quoted := strconv.Quote(string(imp.Path))
		if imp.Alias == "" || string(imp.Alias) == path.Base(string(imp.Path)) {
			imports = append(imports, quoted)
			continue
		}
		imports = append(imports, string(imp.Alias)+" "+quoted)
	}
	return imports
}

// addType records the wire identifiers of one registration group.
//
// A type that AddTyped already wrapped had its identifier recorded in
// typedTypes; the group now declares it, so the pending declaration is dropped.
func (g *Generator) addType(entries []typeEntry) {
	for _, e := range entries {
		delete(g.typedTypes, string(e.FullName))
	}
	g.typeGroups = append(g.typeGroups, entries)
}

// typeTypeEntry names one type that receives a wire identifier.
func (g *Generator) typeTypeEntry(t reflect.Type) (entry typeEntry, err error) {
	cname, err := TypeCompleteName(t)
	if err != nil {
		return typeEntry{}, err
	}
	fullName, err := g.converter.ConvertToFullName(cname)
	if err != nil {
		return typeEntry{}, err
	}
	return typeEntry{
		Name:     t.Name(),
		FullName: fullName,
	}, nil
}

// RegisterVersioned registers every version of t and generates the versioned
// serializer: it adds the serializer for each version, gives each one a wire
// identifier, adds the typed serializers and then builds the dispatcher.
//
// It is the convenient form of AddStruct/AddDefinedType, AddTyped and
// AddVersioned together. Pin the identifiers with WithType when payloads
// have to outlive a build.
func (g *Generator) RegisterVersioned(t reflect.Type,
	opts ...VersionOption,
) (err error) {
	vops := VersionOptions{}
	if err = ApplyVersionOptions(&vops, opts...); err != nil {
		return
	}
	var (
		entries = make([]typeEntry, 0, len(vops.Versions))
	)
	for _, version := range vops.Versions {
		if IsDefinedStruct(version.Type) {
			err = g.AddStruct(version.Type)
		} else {
			err = g.AddDefinedType(version.Type)
		}
		if err != nil {
			return
		}
		err = g.AddTyped(version.Type)
		if err != nil {
			return
		}
		entry, err := g.typeTypeEntry(version.Type)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	g.addType(entries)
	return g.AddVersioned(t, opts...)
}

// RegisterInterface registers the implementations of an interface and generates
// its serializer: it adds the serializer for every implementation, gives each
// one a wire identifier, adds the typed serializers and then builds the
// dispatcher.
//
// It is the convenient form of AddStruct/AddDefinedType, AddTyped and
// AddInterface together.
func (g *Generator) RegisterInterface(t reflect.Type,
	opts ...InterfaceRegisterOption,
) (err error) {
	rops := InterfaceRegisterOptions{}
	if opts != nil {
		ApplyInterfaceRegisterOptions(&rops, opts...)
	}
	if IsAny(t) {
		if len(rops.StructImpls)+len(rops.DefinedTypeImpls) == 0 {
			return NewAnyWithoutImplsError()
		}
		// The flag is set before the implementations are added: one of them may
		// itself hold an empty interface.
		g.anyRegistered = true
		g.markRegistered("any")
	}
	var (
		l       = len(rops.StructImpls) + len(rops.DefinedTypeImpls)
		iops    = make([]InterfaceOption, 0, l)
		entries = make([]typeEntry, 0, l)
	)
	for _, impl := range rops.StructImpls {
		err = g.AddStruct(impl.Type, impl.Opts...)
		if err != nil {
			return
		}
		err = g.AddTyped(impl.Type)
		if err != nil {
			return
		}
		iops = append(iops, WithInterfaceImpl(impl.Type))
		entry, err := g.typeTypeEntry(impl.Type)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	for _, impl := range rops.DefinedTypeImpls {
		err = g.AddDefinedType(impl.Type, impl.Opts...)
		if err != nil {
			return
		}
		err = g.AddTyped(impl.Type)
		if err != nil {
			return
		}
		iops = append(iops, WithInterfaceImpl(impl.Type))
		entry, err := g.typeTypeEntry(impl.Type)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	if rops.Marshaller {
		iops = append(iops, WithMarshaller())
	}
	g.addType(entries)
	return g.AddInterface(t, iops...)
}

// AddVersioned generates the versioned serializer for t without registering the
// versions themselves.
//
// The versions must already have their serializers and identifiers; use
// RegisterVersioned to do both in one call.
func (g *Generator) AddVersioned(t reflect.Type, opts ...VersionOption) (
	err error,
) {
	vops := VersionOptions{}
	if err = ApplyVersionOptions(&vops, opts...); err != nil {
		return
	}
	versionedType, err := g.builder.BuildVersionedType(t, vops)
	if err != nil {
		return
	}
	g.markForeign(t, versionedType.FullName)
	g.markRegistered(versionedType.FullName)
	g.queue = append(g.queue, queued{versionedSerializerTmpl, versionedType})
	return nil
}

// AddInterface generates the serializer for the interface t without registering
// its implementations.
//
// Every implementation must already have a typed serializer; use
// RegisterInterface to do both in one call.
func (g *Generator) AddInterface(t reflect.Type, opts ...InterfaceOption) (
	err error,
) {
	iops := InterfaceOptions{}
	ApplyInterfaceOptions(&iops, opts...)
	interfaceType, err := g.builder.BuildInterfaceType(t, iops)
	if err != nil {
		return
	}
	if IsAny(t) {
		g.anyRegistered = true
	}
	g.markForeign(t, interfaceType.FullName)
	g.markRegistered(interfaceType.FullName)
	g.queue = append(g.queue, queued{interfaceSerializerTmpl, interfaceType})
	return
}

// AddTyped generates the typed serializer for t: the wire identifier followed by
// the payload, and declares the identifier constant it refers to.
//
// The serializer for the type itself must already be registered.
func (g *Generator) AddTyped(t reflect.Type, opts ...TypeOption) (
	err error,
) {
	tops := TypeOptions{}
	ApplyTypeOptions(&tops, opts...)
	tp, err := g.builder.BuildTyped(t)
	if err != nil {
		return
	}
	entry, err := g.typeTypeEntry(t)
	if err != nil {
		return
	}
	// The typed serializer reads the identifier constant. Record it as pending:
	// an interface or versioned registration that adds t declares it as part of
	// its group, and whatever is left over becomes its own group when the file
	// is resolved.
	if _, ok := g.typedTypes[string(entry.FullName)]; !ok {
		g.typedTypes[string(entry.FullName)] = entry
		g.typedOrder = append(g.typedOrder, string(entry.FullName))
	}
	g.queue = append(g.queue, queued{typedSerializerTmpl, tp})
	return
}

// AddStruct generates the serializer for the struct t.
//
// Field options are positional: pass one WithField per field, including
// the ignored ones. Use WithUnderlyingTime for a type that wraps
// time.Time.
func (g *Generator) AddStruct(t reflect.Type, opts ...StructOption) (
	err error,
) {
	sops := StructOptions{}
	ApplyStructOptions(opts, &sops)
	if sops.UnderlyingTime != nil {
		return g.addStructUnderlyingTime(t, sops)
	}
	structType, err := g.builder.BuildStructType(t, sops)
	if err != nil {
		return
	}
	for _, fd := range structType.SerializedFields() {
		var tops TypeOptions
		if len(sops.Fields) > 0 && fd.Index < len(sops.Fields) {
			tops = sops.Fields[fd.Index].Type
		}
		if err = g.ensureStdlibDefined(fd.FullName, t.Field(fd.Index).Type); err != nil {
			return
		}
		if !g.anyRegistered && g.builder.UsesAny(fd.FullName) {
			return fmt.Errorf("%w: field %s of %s; call RegisterInterface(reflect.TypeFor[any](), ...) first",
				ErrNoAnySerializer, fd.FieldName, structType.FullName)
		}
		if t.Field(fd.Index).Type.Kind() != reflect.Interface {
			if err = g.serializers.Validate(fd.FullName, tops); err != nil {
				return fmt.Errorf("field %s of %s: %w", fd.FieldName, structType.FullName, err)
			}
		}
		if err = g.builder.CollectAnonTypes(fd.FullName, g.anonTypes, tops); err != nil {
			return
		}
	}
	g.markForeign(t, structType.FullName)
	g.markRegistered(structType.FullName)
	g.queue = append(g.queue, queued{structSerializerTmpl, structType})
	return
}

// ensureStdlibDefined adds a serializer for a standard-library defined type
// the first time a field refers to it. The generated serializer converts the
// defined value to its underlying type, which a raw field expression cannot do.
func (g *Generator) ensureStdlibDefined(name FullName, ft reflect.Type) error {
	if _, ok := stdlibDefinedTypes[string(name)]; !ok {
		return nil
	}
	if _, ok := g.autoDefined[name]; ok {
		return nil
	}
	g.autoDefined[name] = struct{}{}
	return g.AddDefinedType(ft)
}

// AddDefinedType generates the serializer for a defined type whose underlying
// type is a number, string, array, slice, map or pointer.
func (g *Generator) AddDefinedType(t reflect.Type, opts ...TypeOption) (
	err error,
) {
	tops := TypeOptions{}
	ApplyTypeOptions(&tops, opts...)
	definedType, err := g.builder.BuildDefinedType(t, tops)
	if err != nil {
		return
	}
	g.markForeign(t, definedType.FullName)
	g.markRegistered(definedType.FullName)
	if err = g.serializers.Validate(definedType.UnderlyingTypeName, tops); err != nil {
		return fmt.Errorf("underlying type of %s: %w", definedType.FullName, err)
	}
	if err = g.builder.CollectAnonTypes(definedType.UnderlyingTypeName,
		g.anonTypes, tops); err != nil {
		return
	}
	if !g.anyRegistered && g.builder.UsesAny(definedType.UnderlyingTypeName) {
		return fmt.Errorf("%w: the underlying type of %s is %s; call RegisterInterface(reflect.TypeFor[any](), ...) first",
			ErrNoAnySerializer, definedType.FullName, definedType.UnderlyingTypeName)
	}
	g.queue = append(g.queue, queued{definedSerializerTmpl, definedType})
	return
}

// NewGenerator returns a Generator configured by opts. Only WithPath is required.
func NewGenerator(opts ...GeneratorOption) (g *Generator, err error) {
	settings := NewGeneratorOptions()
	if err = ApplyGeneratorOptions(opts, &settings); err != nil {
		return
	}
	var (
		foreignTypes = map[FullName]struct{}{}
		registered   = map[FullName]struct{}{}
		converter    = NewTypeNameConverter(settings)
		builder      = NewBuilder(converter, settings)
	)
	typeIDs, err := typeIDsFor(settings, converter)
	if err != nil {
		return nil, err
	}
	rootTmpl := template.New("base")
	serializerFns, err := registerFns(builder, converter, foreignTypes, registered, rootTmpl, settings)
	if err != nil {
		return nil, err
	}
	if err = registerTemplates(rootTmpl); err != nil {
		return nil, err
	}
	g = &Generator{
		rootTmpl:     rootTmpl,
		builder:      builder,
		converter:    converter,
		foreignTypes: foreignTypes,
		registered:   registered,
		autoDefined:  map[FullName]struct{}{},
		serializers:  serializerFns,
		anonTypes:    map[AnonSerializerName]AnonType{},
		queue:        []queued{},
		typedTypes:   map[string]typeEntry{},
		typeIDs:      typeIDs,
		opts:         settings,
	}
	return
}

// typeIDsFor resolves the pinned identifiers to the full names the templates use.
func typeIDsFor(settings GeneratorOptions, converter TypeNameConverter) (
	typeIDs map[string]binco.Type, err error,
) {
	typeIDs = make(map[string]binco.Type, len(settings.Types))
	for t, id := range settings.Types {
		cname, cerr := TypeCompleteName(t)
		if cerr != nil {
			return nil, cerr
		}
		fullName, ferr := converter.ConvertToFullName(cname)
		if ferr != nil {
			return nil, ferr
		}
		typeIDs[string(fullName)] = id
	}
	return typeIDs, nil
}

// queued is one planned template execution: a template name and its data.
type queued struct {
	fileName string
	typeData any
}

// typeEntry is one type that receives a wire identifier.
type typeEntry struct {
	Name     string
	FullName FullName
}

// typeValue is one rendered identifier: the constant name and its literal value.
type typeValue struct {
	Name string
	ID   binco.Type
}

// templatesFS holds the template files compiled into the binary.
//
//go:embed res/*.tmpl
var templatesFS embed.FS

// registerFns installs the template helper functions.
func registerFns(builder Builder, converter TypeNameConverter,
	foreignTypes map[FullName]struct{},
	registered map[FullName]struct{},
	tmpl *template.Template,
	gopts GeneratorOptions,
) (SerializerFns, error) {
	tmplFns := TmplFns{tmpl: tmpl}
	serializerFns, err := newSerializerFns(converter, builder, foreignTypes, registered, tmplFns, gopts)
	if err != nil {
		return SerializerFns{}, err
	}
	m := map[string]any{}
	m["Tmpl"] = func() TmplFns {
		return tmplFns
	}
	m["Serializer"] = func() SerializerFns {
		return serializerFns
	}
	tmpl.Funcs(m)
	return serializerFns, nil
}

// registerTemplates parses the embedded templates.
func registerTemplates(tmpl *template.Template) (err error) {
	subFS, _ := fs.Sub(templatesFS, "res")
	_, err = tmpl.ParseFS(subFS, "*.tmpl")
	return
}
