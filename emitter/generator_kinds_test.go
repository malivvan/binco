package emitter_test

import (
	"reflect"
	"testing"

	"github.com/malivvan/binco/emitter"
)

func TestGeneratorRejectsWrongKinds(t *testing.T) {
	tests := []struct {
		name string
		fn   func(g *emitter.Generator) error
	}{
		{"AddTyped of a primitive", func(g *emitter.Generator) error {
			return g.AddTyped(reflect.TypeFor[int]())
		}},
		{"AddInterface of a non-interface", func(g *emitter.Generator) error {
			return g.AddInterface(reflect.TypeFor[int]())
		}},
		{"AddVersioned of a non-defined type", func(g *emitter.Generator) error {
			return g.AddVersioned(reflect.TypeFor[int]())
		}},
		{"RegisterInterface of a non-interface", func(g *emitter.Generator) error {
			return g.RegisterInterface(reflect.TypeFor[int]())
		}},
		{"RegisterVersioned of a non-defined type", func(g *emitter.Generator) error {
			return g.RegisterVersioned(reflect.TypeFor[int]())
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newGenerator(t)
			if err := tc.fn(g); err == nil {
				t.Fatal("the generator accepted a type of the wrong kind")
			}
		})
	}
}
