package gen

import "strings"

const (
	defaultTimeSerializer = "TimeUnixUTC"
	timeSerializerRule    = "time_serializer"
)

// codecPackage returns the qualifier the generated code uses for one codec
// group: pkgbyte.Varint for the byte tree, wpkgcodec.Varint for the wire tree.
func codecPackage(group string, wire bool) string {
	ns := strings.ToUpper(group[:1]) + group[1:]
	if wire {
		return "wpkgcodec." + ns
	}
	return "pkgbyte." + ns
}

// codecRef names the codec of one Go type in one generator mode: the package
// the generated code refers to, and the codec's name when the mode picks one
// that the Go type does not spell. Only the zero-copy string and byte-slice
// codecs need a name, because their type is encoded by the plain one too.
type codecRef struct {
	pkg  string
	name string
}

// stdlibDefinedTypes maps a defined standard-library type to the underlying
// type whose codec is wire-compatible with it. The mapping is deliberately
// small: a user-defined type keeps the generated <Type>Codec convention, and a
// standard-library type that is not listed is rejected by SerializerFns.Validate
// instead of producing a dangling reference.
var stdlibDefinedTypes = map[string]string{
	"time.Duration": "int64",
	"time.Month":    "int",
	"time.Weekday":  "int",
	"os.FileMode":   "uint32",
	"fs.FileMode":   "uint32",
}

// crossRules maps a Go type to the package that encodes it in safe mode, the
// one that works on every host.
func crossRules(tops TypeConfig, wire bool) map[string]codecRef {
	var (
		m              = make(map[string]codecRef)
		numPkg         = codecPackage("varint", wire)
		scalarPkg      = codecPackage("scalar", wire)
		valuesPkg      = codecPackage("values", wire)
		timeSerializer = defaultTimeSerializer
	)
	if tops.NumEncoding != NumEncodingUndefined {
		numPkg = codecPackage(tops.NumEncoding.Package(), wire)
	}
	if tops.TimeUnit != TimeUnitUndefined {
		timeSerializer = tops.TimeUnit.Serializer()
	}
	m["int"] = codecRef{pkg: numPkg}
	m["int64"] = codecRef{pkg: numPkg}
	m["int32"] = codecRef{pkg: numPkg}
	m["int16"] = codecRef{pkg: numPkg}
	m["uint"] = codecRef{pkg: numPkg}
	m["uint64"] = codecRef{pkg: numPkg}
	m["uint32"] = codecRef{pkg: numPkg}
	m["uint16"] = codecRef{pkg: numPkg}

	m["int8"] = codecRef{pkg: scalarPkg}
	m["uint8"] = codecRef{pkg: scalarPkg}
	m["float64"] = codecRef{pkg: scalarPkg}
	m["float32"] = codecRef{pkg: scalarPkg}
	m["complex64"] = codecRef{pkg: scalarPkg}
	m["complex128"] = codecRef{pkg: scalarPkg}
	m["byte"] = codecRef{pkg: scalarPkg}
	m["time.Time"] = codecRef{pkg: scalarPkg, name: timeSerializer}

	m["bool"] = codecRef{pkg: valuesPkg}
	m["string"] = codecRef{pkg: valuesPkg}
	m["[]byte"] = codecRef{pkg: valuesPkg}
	m["[]uint8"] = codecRef{pkg: valuesPkg}

	m[timeSerializerRule] = codecRef{pkg: scalarPkg, name: timeSerializer}
	return m
}

// nativeRules maps a Go type to the codec that encodes it in unsafe mode.
//
// The buffer tree has a zero-copy codec for strings and byte slices, so the
// unsafe mode names StringView and ByteSliceView. A wire cannot hand out bytes
// it has not read yet, so the wire rules keep the copying codec of wire/values.
func nativeRules(tops TypeConfig, opts GeneratorConfig) map[string]codecRef {
	var (
		m              = make(map[string]codecRef)
		numPkg         = codecPackage("scalar", opts.Wire)
		scalarPkg      = codecPackage("scalar", opts.Wire)
		valuesPkg      = codecPackage("values", opts.Wire)
		timeSerializer = defaultTimeSerializer
		stringRef      = codecRef{pkg: valuesPkg, name: "StringView"}
		byteSliceRef   = codecRef{pkg: valuesPkg, name: "ByteSliceView"}
	)
	if tops.NumEncoding != NumEncodingUndefined {
		numPkg = codecPackage(tops.NumEncoding.Package(), opts.Wire)
	}
	if tops.TimeUnit != TimeUnitUndefined {
		timeSerializer = tops.TimeUnit.Serializer()
	}
	if opts.Wire {
		stringRef = codecRef{pkg: valuesPkg}
		byteSliceRef = codecRef{pkg: valuesPkg}
	}
	m["int"] = codecRef{pkg: numPkg}
	m["int64"] = codecRef{pkg: numPkg}
	m["int32"] = codecRef{pkg: numPkg}
	m["int16"] = codecRef{pkg: numPkg}
	m["uint"] = codecRef{pkg: numPkg}
	m["uint64"] = codecRef{pkg: numPkg}
	m["uint32"] = codecRef{pkg: numPkg}
	m["uint16"] = codecRef{pkg: numPkg}

	m["int8"] = codecRef{pkg: scalarPkg}
	m["uint8"] = codecRef{pkg: scalarPkg}
	m["float64"] = codecRef{pkg: scalarPkg}
	m["float32"] = codecRef{pkg: scalarPkg}
	m["complex64"] = codecRef{pkg: scalarPkg}
	m["complex128"] = codecRef{pkg: scalarPkg}
	m["time.Time"] = codecRef{pkg: scalarPkg, name: timeSerializer}
	m["byte"] = codecRef{pkg: scalarPkg}
	m["bool"] = codecRef{pkg: valuesPkg}
	m["string"] = stringRef

	m["[]byte"] = byteSliceRef
	m["[]uint8"] = byteSliceRef

	m[timeSerializerRule] = codecRef{pkg: scalarPkg, name: timeSerializer}
	return m
}

// hybridRules is nativeRules, except that strings keep the copying codec.
func hybridRules(tops TypeConfig, opts GeneratorConfig) map[string]codecRef {
	m := nativeRules(tops, opts)
	m["string"] = codecRef{pkg: codecPackage("values", opts.Wire)}
	return m
}
