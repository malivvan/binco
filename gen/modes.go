package gen

// The package names the generated code refers to.
const (
	varintPkg             = "varint"
	scalarPkg             = "scalar"
	valuesPkg             = "values"
	defaultTimeSerializer = "TimeUnixUTC"
	timeSerializerRule    = "time_serializer"
)

// codecRef names the codec of one Go type in one generator mode: the package
// the generated code refers to, and the codec's name when the mode picks one
// that the Go type does not spell. Only the zero-copy string and byte-slice
// codecs need a name, because their type is encoded by the plain one too.
type codecRef struct {
	pkg  string
	name string
}

// stdlibDefinedTypes maps a defined standard-library type to the underlying
// type whose codec is stream-compatible with it. The mapping is deliberately
// small: a user-defined type keeps the generated <Type>Binco convention, and a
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
func crossRules(tops TypeConfig) map[string]codecRef {
	var (
		m              = make(map[string]codecRef)
		numPkg         = varintPkg
		timeSerializer = defaultTimeSerializer
	)
	if tops.NumEncoding != NumEncodingUndefined {
		numPkg = tops.NumEncoding.Package()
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
// unsafe mode names StringView and ByteSliceView. A stream cannot hand out bytes
// it has not read yet, so the stream rules keep the copying codec of stream/values.
func nativeRules(tops TypeConfig, opts GeneratorConfig) map[string]codecRef {
	var (
		m              = make(map[string]codecRef)
		numPkg         = scalarPkg
		timeSerializer = defaultTimeSerializer
		stringRef      = codecRef{pkg: valuesPkg, name: "StringView"}
		byteSliceRef   = codecRef{pkg: valuesPkg, name: "ByteSliceView"}
	)
	if tops.NumEncoding != NumEncodingUndefined {
		numPkg = tops.NumEncoding.Package()
	}
	if tops.TimeUnit != TimeUnitUndefined {
		timeSerializer = tops.TimeUnit.Serializer()
	}
	if opts.Stream {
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
	m["string"] = codecRef{pkg: valuesPkg}
	return m
}
