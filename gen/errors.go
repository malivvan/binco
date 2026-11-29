package gen

import (
	"errors"
	"fmt"
)

// ErrCodeGenFailed is returned by Generate when the produced source does not compile.
var ErrCodeGenFailed = fmt.Errorf("code generation failed: ensure all gen.Generator " +
	"config fields are set correctly; see the generated code for details")

// ErrNameCollision reports two types that would be generated under the same
// name. The second type needs an entry in gen.GeneratorConfig.SerializerNames.
var ErrNameCollision = errors.New("generated name collision")

// ErrNoSerializer reports a field type for which no serializer will exist.
//
// Add the type with AddStruct/AddDefinedType, or name an existing codec in
// gen.GeneratorConfig.SerializerNames, before adding a type that refers to it.
var ErrNoSerializer = errors.New("no serializer for type")

// ErrNoAnySerializer reports a type that holds the empty interface before the
// interface serializer was registered.
//
// Register the implementations with RegisterInterface(reflect.TypeFor[any](),
// ...) before adding the types that hold them.
var ErrNoAnySerializer = errors.New("no serializer for the empty interface")

// ErrInvalidTypeHash reports a TypeHash value the generator does not define.
var ErrInvalidTypeHash = errors.New("gen: invalid type hash")

// NewInvalidTypeHashError reports an undefined TypeHash.
func NewInvalidTypeHashError(v TypeHash) error {
	return fmt.Errorf("%w: %d; use gen.TypeHash32, TypeHash64, TypeHash128 or TypeHash256",
		ErrInvalidTypeHash, int(v))
}
