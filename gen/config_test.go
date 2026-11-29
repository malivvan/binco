package gen_test

import (
	"errors"
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/gen"
	"reflect"
	"testing"
)

func TestNewGeneratorConfig(t *testing.T) {
	cfg := gen.NewGeneratorConfig()
	if cfg.SerializerNames == nil || cfg.Types == nil || cfg.ImportAliases() == nil {
		t.Fatal("NewGeneratorConfig did not initialize the maps")
	}
	if cfg.Logger == nil {
		t.Fatal("NewGeneratorConfig left the logger nil")
	}
}

func TestGeneratorConfigValidate(t *testing.T) {
	intType := reflect.TypeFor[int]()

	tests := []struct {
		name string
		cfg  gen.GeneratorConfig
		want error
	}{
		{"empty path", gen.GeneratorConfig{}, gen.ErrEmptyPkgPath},
		{"invalid path", gen.GeneratorConfig{PkgPath: "not a path"}, nil},
		{"invalid package", gen.GeneratorConfig{PkgPath: "example.com/app", Package: "not a package"}, nil},
		{"invalid import path", gen.GeneratorConfig{
			PkgPath: "example.com/app",
			Imports: []gen.Import{{Path: "a b"}},
		}, nil},
		{"invalid alias", gen.GeneratorConfig{
			PkgPath: "example.com/app",
			Imports: []gen.Import{{Path: "io", Alias: "not an alias"}},
		}, nil},
		{"duplicate alias", gen.GeneratorConfig{
			PkgPath: "example.com/app",
			Imports: []gen.Import{{Path: "fmt", Alias: "dup"}, {Path: "io", Alias: "dup"}},
		}, nil},
		{"zero type id", gen.GeneratorConfig{
			PkgPath: "example.com/app",
			Types:   map[reflect.Type]binco.Type{intType: nil},
		}, nil},
		{"any type id", gen.GeneratorConfig{
			PkgPath: "example.com/app",
			Types:   map[reflect.Type]binco.Type{reflect.TypeFor[any](): {0x01}},
		}, nil},
		{"invalid type hash", gen.GeneratorConfig{
			PkgPath:  "example.com/app",
			TypeHash: gen.TypeHash(99),
		}, gen.ErrInvalidTypeHash},
		{"oversized type id", gen.GeneratorConfig{
			PkgPath: "example.com/app",
			Types:   map[reflect.Type]binco.Type{intType: make(binco.Type, binco.MaxTypeIDSize+1)},
		}, binco.ErrTooLargeLength},
		{"valid", gen.GeneratorConfig{
			PkgPath:         "example.com/app",
			Package:         "app",
			Imports:         []gen.Import{{Path: "time"}, {Path: "io", Alias: "i"}},
			SerializerNames: map[reflect.Type]string{intType: "IntCodec"},
			Types:           map[reflect.Type]binco.Type{intType: {0x03}},
			TypeHash:        gen.TypeHash128,
		}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Fatalf("Validate() = %v, want %v", err, tc.want)
				}
				return
			}
			if tc.name == "valid" {
				if err != nil {
					t.Fatalf("Validate() = %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() accepted %+v", tc.cfg)
			}
		})
	}
}

func TestNewGeneratorNormalizesTheConfig(t *testing.T) {
	g, err := gen.NewGenerator(&gen.GeneratorConfig{PkgPath: "example.com/app"})
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	if g == nil {
		t.Fatal("NewGenerator returned no generator")
	}
	if _, err = gen.NewGenerator(&gen.GeneratorConfig{PkgPath: "not a path"}); err == nil {
		t.Fatal("NewGenerator accepted an invalid path")
	}
}

func TestValidateVersionConfig(t *testing.T) {
	intType := reflect.TypeFor[int]()
	older := gen.VersionConfig{Versions: []gen.Version{{Type: intType, Migration: "Migrate"}}}
	if err := gen.ValidateVersionConfig(&older); err == nil {
		t.Fatal("a config without a current version was accepted")
	}
	currentTwice := gen.VersionConfig{Versions: []gen.Version{{Type: intType}, {Type: intType}}}
	if err := gen.ValidateVersionConfig(&currentTwice); err == nil {
		t.Fatal("two current versions were accepted")
	}
	ok := gen.VersionConfig{Versions: []gen.Version{{Type: intType, Migration: "Migrate"}, {Type: intType}}}
	if err := gen.ValidateVersionConfig(&ok); err != nil {
		t.Fatalf("ValidateVersionConfig: %v", err)
	}
}

func TestNewInterfaceRegisterConfig(t *testing.T) {
	cfg := gen.NewInterfaceRegisterConfig()
	if cfg.StructImpls != nil || cfg.DefinedTypeImpls != nil {
		t.Fatalf("NewInterfaceRegisterConfig = %+v", cfg)
	}
}

func TestNumEncodingNames(t *testing.T) {
	tests := []struct {
		enc  gen.NumEncoding
		pkg  string
		len_ string
	}{
		{gen.NumEncodingUndefined, "varint", "varint.PositiveInt"},
		{gen.NumEncodingVarint, "varint", "varint.Int"},
		{gen.NumEncodingVarintPositive, "varint", "varint.PositiveInt"},
		{gen.NumEncodingFixed, "scalar", "scalar.Int"},
	}
	for _, tc := range tests {
		if got := tc.enc.Package(); got != tc.pkg {
			t.Fatalf("%v.Package() = %q, want %q", tc.enc, got, tc.pkg)
		}
		if got := tc.enc.LenSerializer(); got != tc.len_ {
			t.Fatalf("%v.LenSerializer() = %q, want %q", tc.enc, got, tc.len_)
		}
	}
}

func TestTimeUnitNames(t *testing.T) {
	tests := []struct {
		unit gen.TimeUnit
		want string
	}{
		{gen.TimeUnitSec, "TimeUnix"},
		{gen.TimeUnitMilli, "TimeUnixMilli"},
		{gen.TimeUnitMicro, "TimeUnixMicro"},
		{gen.TimeUnitNano, "TimeUnixNano"},
		{gen.TimeUnitSecUTC, "TimeUnixUTC"},
		{gen.TimeUnitMilliUTC, "TimeUnixMilliUTC"},
		{gen.TimeUnitMicroUTC, "TimeUnixMicroUTC"},
		{gen.TimeUnitNanoUTC, "TimeUnixNanoUTC"},
	}
	for _, tc := range tests {
		if got := tc.unit.Serializer(); got != tc.want {
			t.Fatalf("%v.Serializer() = %q, want %q", tc.unit, got, tc.want)
		}
	}
}

func TestImportAliases(t *testing.T) {
	cfg := gen.NewGeneratorConfig()
	cfg.PkgPath = "example.com/app"
	cfg.Package = "app"
	cfg.Imports = []gen.Import{{Path: "io", Alias: "i"}}
	normalized, err := cfg.Normalized()
	if err != nil {
		t.Fatalf("Normalized: %v", err)
	}
	if got := normalized.ImportAliases()["io"]; got != "i" {
		t.Fatalf("ImportAliases[io] = %q", got)
	}
	if got := normalized.ImportAliases()["example.com/app"]; got != "app" {
		t.Fatalf("ImportAliases[target] = %q", got)
	}
}
