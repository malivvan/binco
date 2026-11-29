// Package gen writes serializer code for user types.
//
// The generator inspects types through reflect and emits the code a person would
// write by hand: one method each for Marshal, Unmarshal, Size and Skip, with the
// codecs of this module inlined. The output depends on the gen.GeneratorConfig
// given to NewGenerator: the codecs that work on every host by default, the
// zero-copy ones with ModeUnsafe or ModeHybrid, and the stream signatures with
// Stream.
//
// Add types with AddDefinedType, AddStruct, AddInterface, AddVersioned and their
// companions, then call Generate and write the returned bytes to a file.
//
// The generator reports problems instead of panicking: a malformed validator or
// migration expression, an unexported field of a foreign struct, two types that
// would receive the same name and two types that would receive the same stream
// identifier all fail the Add* call or Generate with an error that wraps
// ErrCodeGenFailed or ErrNameCollision. Every generated struct also carries a
// SchemaFingerprint constant, a hash of its field names and types that makes a
// positional schema change visible.
//
// The generated import block is derived from the packages of the types the
// generator resolved, then pruned of unused entries and gofmt-formatted. A
// package that only appears inside a validator or migration expression has no
// type to derive it from, so that one still has to be listed in
// gen.GeneratorConfig.Imports.
//
// NewGenerator takes a GeneratorConfig; AddDefinedType and AddTyped take a
// TypeConfig, AddStruct takes a StructConfig, AddInterface takes an
// InterfaceConfig, AddVersioned takes a VersionConfig and RegisterInterface
// takes an InterfaceRegisterConfig. Each call takes the config of its own
// kind, so the compiler rejects one passed to the wrong call.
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
	"io/fs"
	"reflect"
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
	queue        []queuedTemplate
	typeGroups   [][]typeEntry
	// typedTypes holds the identifier of every type AddTyped wrapped that no
	// registration group has claimed yet.
	typedTypes    map[string]typeEntry
	typedOrder    []string
	typeIDs       map[string]binco.Type
	resolvedTypes map[string]binco.Type
	opts          GeneratorConfig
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
// An explicit identifier in GeneratorConfig.Types is used as it is; every other
// type gets the digest of its canonical identity under GeneratorConfig.TypeHash.
// Two types that resolve to the same bytes fail with binco.ErrDuplicateType.
func (g *Generator) resolveTypes() ([][]typeValue, error) {
	seenNames := map[string]string{}
	type seenID struct{ name, identity string }
	seenIDs := map[string]seenID{}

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
				if e.Identity == "" {
					return nil, fmt.Errorf("%w: %s has no type identity", binco.ErrDuplicateType, e.FullName)
				}
				id = g.opts.TypeHash.Sum(e.Identity)
				if got, want := len(id), g.opts.TypeHash.Size(); got != want {
					return nil, fmt.Errorf("%w: %s hashed to %d bytes, want %d",
						binco.ErrDuplicateType, e.FullName, got, want)
				}
			}
			if len(id) == 0 {
				return nil, fmt.Errorf("%w: %s has an empty identifier", binco.ErrDuplicateType, e.FullName)
			}
			if len(id) > binco.MaxTypeIDSize {
				return nil, fmt.Errorf("%w: %s has a %d-byte identifier, maximum is %d",
					binco.ErrDuplicateType, e.FullName, len(id), binco.MaxTypeIDSize)
			}

			key := string(id)
			if other, dup := seenIDs[key]; dup {
				return nil, fmt.Errorf("%w: %s (%s) and %s (%s) share identifier %s",
					binco.ErrDuplicateType,
					other.name, other.identity,
					e.FullName, e.Identity,
					id.String())
			}
			seenIDs[key] = seenID{name: string(e.FullName), identity: e.Identity}

			id = id.Clone()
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
// Identifiers are deterministic: the same registration under the same
// GeneratorConfig.TypeHash produces the same mapping across builds, so it can be
// committed as a golden file and compared in CI.
func (g *Generator) TypeRegistry() (map[string]binco.Type, error) {
	if _, err := g.resolveTypes(); err != nil {
		return nil, err
	}
	out := make(map[string]binco.Type, len(g.resolvedTypes))
	for name, id := range g.resolvedTypes {
		out[name] = id.Clone()
	}
	return out, nil
}

// renderAll writes the whole file into one buffer.
func (g *Generator) renderAll(buf *bytes.Buffer) (err error) {
	if err = g.rootTmpl.ExecuteTemplate(buf, packageTmpl, g.opts); err != nil {
		return fmt.Errorf("package: %w", err)
	}
	// The import block starts as the caller's imports plus everything the
	// templates can name; processImports drops what the output does not use.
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
		Ops GeneratorConfig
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

func (g *Generator) addStructUnderlyingTime(t reflect.Type, sops StructConfig) (
	err error,
) {
	definedType, err := g.builder.BuildTimeType(t, sops)
	if err != nil {
		return
	}
	g.markForeign(t, definedType.FullName)
	g.markRegistered(definedType.FullName)
	g.queue = append(g.queue, queuedTemplate{definedSerializerTmpl, definedType})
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
	scratch, err = processImports(tmp)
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
func (g *Generator) templateImports() []Import {
	imports := append([]Import(nil), g.opts.Imports...)
	return append(imports, g.converter.Imports()...)
}

// addType records the stream identifiers of one registration group.
//
// A type that AddTyped already wrapped had its identifier recorded in
// typedTypes; the group now declares it, so the pending declaration is dropped.
func (g *Generator) addType(entries []typeEntry) {
	for _, e := range entries {
		delete(g.typedTypes, string(e.FullName))
	}
	g.typeGroups = append(g.typeGroups, entries)
}

// entryFor names one type that receives a stream identifier.
func (g *Generator) entryFor(t reflect.Type) (entry typeEntry, err error) {
	identity, err := TypeIdentity(t)
	if err != nil {
		return typeEntry{}, err
	}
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
		Identity: identity,
	}, nil
}

// RegisterVersioned registers every version of t and generates the versioned
// serializer: it adds the serializer for each version, gives each one a stream
// identifier, adds the typed serializers and then builds the dispatcher.
//
// It is the convenient form of AddStruct/AddDefinedType, AddTyped and
// AddVersioned together. Pin the identifiers in GeneratorConfig.Types when
// payloads have to outlive a build.
func (g *Generator) RegisterVersioned(t reflect.Type, vops VersionConfig) (err error) {
	if err = ValidateVersionConfig(&vops); err != nil {
		return
	}
	entries := make([]typeEntry, 0, len(vops.Versions))
	for _, version := range vops.Versions {
		if IsDefinedStruct(version.Type) {
			err = g.AddStruct(version.Type, StructConfig{})
		} else {
			err = g.AddDefinedType(version.Type, TypeConfig{})
		}
		if err != nil {
			return
		}
		if err = g.AddTyped(version.Type); err != nil {
			return
		}
		entry, err := g.entryFor(version.Type)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	g.addType(entries)
	return g.AddVersioned(t, vops)
}

// RegisterInterface registers the implementations of an interface and generates
// its serializer: it adds the serializer for every implementation, gives each
// one a stream identifier, adds the typed serializers and then builds the
// dispatcher.
//
// It is the convenient form of AddStruct/AddDefinedType, AddTyped and
// AddInterface together.
func (g *Generator) RegisterInterface(t reflect.Type, rops InterfaceRegisterConfig) (err error) {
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
		implCount = len(rops.StructImpls) + len(rops.DefinedTypeImpls)
		iops      = InterfaceConfig{Impls: make([]reflect.Type, 0, implCount), Marshaller: rops.Marshaller}
		entries   = make([]typeEntry, 0, implCount)
	)
	for _, impl := range rops.StructImpls {
		if err = g.AddStruct(impl.Type, impl.Config); err != nil {
			return
		}
		if err = g.AddTyped(impl.Type); err != nil {
			return
		}
		iops.Impls = append(iops.Impls, impl.Type)
		entry, err := g.entryFor(impl.Type)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	for _, impl := range rops.DefinedTypeImpls {
		if err = g.AddDefinedType(impl.Type, impl.Config); err != nil {
			return
		}
		if err = g.AddTyped(impl.Type); err != nil {
			return
		}
		iops.Impls = append(iops.Impls, impl.Type)
		entry, err := g.entryFor(impl.Type)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	g.addType(entries)
	return g.AddInterface(t, iops)
}

// AddVersioned generates the versioned serializer for t without registering the
// versions themselves.
//
// The versions must already have their serializers and identifiers; use
// RegisterVersioned to do both in one call.
func (g *Generator) AddVersioned(t reflect.Type, vops VersionConfig) (err error) {
	if err = ValidateVersionConfig(&vops); err != nil {
		return
	}
	versionedType, err := g.builder.BuildVersionedType(t, vops)
	if err != nil {
		return
	}
	g.markForeign(t, versionedType.FullName)
	g.markRegistered(versionedType.FullName)
	g.queue = append(g.queue, queuedTemplate{versionedSerializerTmpl, versionedType})
	return nil
}

// AddInterface generates the serializer for the interface t without registering
// its implementations.
//
// Every implementation must already have a typed serializer; use
// RegisterInterface to do both in one call.
func (g *Generator) AddInterface(t reflect.Type, iops InterfaceConfig) (err error) {
	interfaceType, err := g.builder.BuildInterfaceType(t, iops)
	if err != nil {
		return
	}
	if IsAny(t) {
		g.anyRegistered = true
	}
	g.markForeign(t, interfaceType.FullName)
	g.markRegistered(interfaceType.FullName)
	g.queue = append(g.queue, queuedTemplate{interfaceSerializerTmpl, interfaceType})
	return
}

// AddTyped generates the typed serializer for t: the stream identifier followed by
// the payload, and declares the identifier constant it refers to.
//
// The serializer for the type itself must already be registered.
func (g *Generator) AddTyped(t reflect.Type) (err error) {
	tp, err := g.builder.BuildTyped(t)
	if err != nil {
		return
	}
	entry, err := g.entryFor(t)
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
	g.queue = append(g.queue, queuedTemplate{typedSerializerTmpl, tp})
	return
}

// AddStruct generates the serializer for the struct t.
//
// Field options are positional: StructConfig.Fields holds one entry per field,
// including the ignored ones. Set StructConfig.UnderlyingTime for a type that
// wraps time.Time.
func (g *Generator) AddStruct(t reflect.Type, sops StructConfig) (err error) {
	if sops.UnderlyingTime != nil {
		return g.addStructUnderlyingTime(t, sops)
	}
	structType, err := g.builder.BuildStructType(t, sops)
	if err != nil {
		return
	}
	for _, fd := range structType.SerializedFields() {
		var tops TypeConfig
		if len(sops.Fields) > 0 && fd.Index < len(sops.Fields) {
			tops = sops.Fields[fd.Index].typeConfig()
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
	g.queue = append(g.queue, queuedTemplate{structSerializerTmpl, structType})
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
	return g.AddDefinedType(ft, TypeConfig{})
}

// AddDefinedType generates the serializer for a defined type whose underlying
// type is a number, string, array, slice, map or pointer.
func (g *Generator) AddDefinedType(t reflect.Type, tops TypeConfig) (err error) {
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
	g.queue = append(g.queue, queuedTemplate{definedSerializerTmpl, definedType})
	return
}

// NewGenerator returns a Generator configured by conf. Only GeneratorConfig.PkgPath
// is required; the package name is derived from it when it is empty, and a nil
// conf selects every default.
func NewGenerator(conf *GeneratorConfig) (g *Generator, err error) {
	cfg, err := configOf(conf).normalize()
	if err != nil {
		return nil, err
	}
	var (
		foreignTypes = map[FullName]struct{}{}
		registered   = map[FullName]struct{}{}
		converter    = NewTypeNameConverter(&cfg)
		builder      = NewBuilder(converter, &cfg)
	)
	typeIDs, err := typeIDsFor(cfg, converter)
	if err != nil {
		return nil, err
	}
	rootTmpl := template.New("base")
	serializerFns, err := registerFns(builder, converter, foreignTypes, registered, rootTmpl, cfg)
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
		queue:        []queuedTemplate{},
		typedTypes:   map[string]typeEntry{},
		typeIDs:      typeIDs,
		opts:         cfg,
	}
	return
}

// typeIDsFor resolves the explicit identifiers to the full names the templates use.
func typeIDsFor(settings GeneratorConfig, converter TypeNameConverter) (
	typeIDs map[string]binco.Type, err error,
) {
	typeIDs = make(map[string]binco.Type, len(settings.Types))
	for t, id := range settings.Types {
		if len(id) == 0 {
			return nil, binco.ErrOverflow
		}
		if len(id) > binco.MaxTypeIDSize {
			return nil, fmt.Errorf("%w: identifier of %v is %d bytes, maximum is %d",
				binco.ErrTooLargeLength, t, len(id), binco.MaxTypeIDSize)
		}
		cname, cerr := TypeCompleteName(t)
		if cerr != nil {
			return nil, cerr
		}
		fullName, ferr := converter.ConvertToFullName(cname)
		if ferr != nil {
			return nil, ferr
		}
		typeIDs[string(fullName)] = id.Clone()
	}
	return typeIDs, nil
}

// queuedTemplate is one planned template execution: a template name and its data.
type queuedTemplate struct {
	fileName string
	typeData any
}

// typeEntry is one type that receives a stream identifier.
type typeEntry struct {
	Name     string
	FullName FullName
	Identity string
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
	gopts GeneratorConfig,
) (SerializerFns, error) {
	tmplFns := TemplateFns{tmpl: tmpl}
	serializerFns, err := newSerializerFns(converter, builder, foreignTypes, registered, tmplFns, gopts)
	if err != nil {
		return SerializerFns{}, err
	}
	m := map[string]any{}
	m["Tmpl"] = func() TemplateFns {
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
