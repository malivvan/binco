package emitter_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	genopts "github.com/malivvan/binco/emitter/config/gen"
	intropts "github.com/malivvan/binco/emitter/config/interface"
	stopts "github.com/malivvan/binco/emitter/config/struct"
	veropts "github.com/malivvan/binco/emitter/config/versioned"
	"github.com/malivvan/binco/internal/testdata"
)

// TestGeneratedCodeCompilesInEveryMode builds the generated fixture for every
// generator mode. The behavioural round trip lives in
// TestGeneratedCodeCompilesAndRuns; this test is the integration guard that
// every mode emits syntactically valid, import-clean code.
func TestGeneratedCodeCompilesInEveryMode(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping compilation test in short mode")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("the go tool is not available")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := os.ReadFile(filepath.Join(root, "internal", "testdata", "model.go"))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		opts []genopts.SetOption
	}{
		{"safe", nil},
		{"unsafe", []genopts.SetOption{genopts.WithUnsafe()}},
		{"notunsafe", []genopts.SetOption{genopts.WithNotUnsafe()}},
		{"stream", []genopts.SetOption{genopts.WithStream()}},
		{"stream-unsafe", []genopts.SetOption{genopts.WithStream(), genopts.WithUnsafe()}},
		{"stream-notunsafe", []genopts.SetOption{genopts.WithStream(), genopts.WithNotUnsafe()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			modelDir := filepath.Join(dir, "testdata")
			if err := os.MkdirAll(modelDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(modelDir, "model.go"), fixture, 0o644); err != nil {
				t.Fatal(err)
			}
			gomod := "module fixture\n\ngo 1.27.3\n\nrequire github.com/malivvan/binco v0.0.0\n\nreplace github.com/malivvan/binco => " + root + "\n"
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
				t.Fatal(err)
			}

			g := newGenerator(t, append([]genopts.SetOption{genopts.WithPackage("testdata")}, tc.opts...)...)
			adds := []func() error{
				func() error { return g.AddStruct(reflect.TypeFor[testdata.SimpleStruct]()) },
				func() error {
					return g.AddStruct(reflect.TypeFor[testdata.Time](),
						stopts.WithUnderlyingTime())
				},
				func() error {
					return g.RegisterInterface(reflect.TypeFor[testdata.Universal](),
						intropts.WithStructImpl(reflect.TypeFor[testdata.StructImpl]()),
						intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.DefinedImpl]()))
				},
				func() error {
					return g.RegisterVersioned(reflect.TypeFor[testdata.VerFoo](),
						veropts.WithVersion(reflect.TypeFor[testdata.VerFooVer1](), "MigrateVerFooVer1"),
						veropts.WithCurrentVersion(reflect.TypeFor[testdata.VerFooVer2]()))
				},
				func() error {
					return g.RegisterInterface(reflect.TypeFor[any](),
						intropts.WithStructImpl(reflect.TypeFor[testdata.AnyRecord]()),
						intropts.WithStructImpl(reflect.TypeFor[testdata.AnyNode]()),
						intropts.WithDefinedTypeImpl(reflect.TypeFor[testdata.AnyNumber]()))
				},
				func() error { return g.AddStruct(reflect.TypeFor[testdata.AnyEvent]()) },
				func() error { return g.AddStruct(reflect.TypeFor[testdata.ArrayWidths]()) },
			}
			for _, add := range adds {
				if err := add(); err != nil {
					t.Fatalf("generator: %v", err)
				}
			}
			src, err := g.Generate()
			if err != nil {
				t.Fatalf("Generate: %v\n%s", err, src)
			}
			if err := os.WriteFile(filepath.Join(modelDir, "binco.gen.go"), src, 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("go", "build", "./...")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOPROXY=off")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("build: %v\n%s\n%s", err, out, src)
			}
		})
	}
}
