package rpc

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
)

// Empty is a zero-size type, mainly used as a signal channel element.
type Empty struct{}

// Recover recovers from a panic and logs it with the stack trace. It must be
// called directly by defer.
func Recover() {
	if err := recover(); err != nil {
		const size = 64 << 10
		buf := make([]byte, size)
		buf = buf[:runtime.Stack(buf, false)]
		Error("runtime error: %v\ntraceback:\n%v\n", err, *(*string)(unsafe.Pointer(&buf)))
	}
}

// Safe calls call and recovers from any panic it raises.
func Safe(call func()) {
	defer Recover()
	call()
}

// StrToBytes converts s to []byte without copying. The result must not be
// modified.
func StrToBytes(s string) []byte {
	x := (*[2]uintptr)(unsafe.Pointer(&s))
	h := [3]uintptr{x[0], x[1], x[1]}
	return *(*[]byte)(unsafe.Pointer(&h))
}

// BytesToStr converts b to string without copying. b must not be modified
// while the result is in use.
func BytesToStr(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

// Unmarshaler decodes a message body written by a binco wire marshaller.
//
// A message body is one binco wire value: the encoder is any value that
// implements wire.Marshaller, and a struct or container that is not a scalar
// provides the decoder through UnmarshalBinco.
type Unmarshaler interface {
	UnmarshalBinco(r wire.Reader) (n int, err error)
}

// NewMarshaler adapts a binco wire serializer and a value into a message
// body. It is how a generated serializer such as UserCodec becomes the req or
// rsp of a call.
func NewMarshaler[T any](s wire.Serializer[T], v T) wire.Marshaller {
	return marshaler[T]{s: s, v: v}
}

type marshaler[T any] struct {
	s wire.Serializer[T]
	v T
}

func (m marshaler[T]) MarshalBinco(w wire.Writer) (int, error) {
	return m.s.Marshal(m.v, w)
}

func (m marshaler[T]) SizeBinco() int {
	return m.s.Size(m.v)
}

// NewUnmarshaler adapts a binco wire serializer and a destination into an
// Unmarshaler, so a generated serializer such as UserCodec can decode into v.
// A nil destination decodes the value and discards it.
func NewUnmarshaler[T any](s wire.Serializer[T], v *T) Unmarshaler {
	return unmarshaler[T]{s: s, v: v}
}

type unmarshaler[T any] struct {
	s wire.Serializer[T]
	v *T
}

func (u unmarshaler[T]) UnmarshalBinco(r wire.Reader) (int, error) {
	value, n, err := u.s.Unmarshal(r)
	if err == nil && u.v != nil {
		*u.v = value
	}
	return n, err
}

// ValueToBytes encodes v into a message body.
//
// []byte and string (or pointers to them) and error are used as-is without
// copying, as the raw body. Boolean, numeric, floating-point, time.Time and
// complex values are encoded with the matching binco wire codec of the
// A value without a matching scalar codec that does not implement
// wire.Marshaller is logged and encoded as an empty body; wrap it with
// NewMarshaler to make it encodable. It returns nil if v is nil or the
// encoding fails.
func ValueToBytes(v interface{}) []byte {
	data, _ := ValueToBytesOwned(v)
	return data
}

// ValueToBytesOwned is like ValueToBytes, and also reports whether the result
// is safe to keep after the call returns (e.g. queued for an async send)
// without copying.
//
// owned is false only for []byte and *[]byte inputs, whose content the caller
// may still modify; callers that keep such a slice must copy it. Strings,
// errors and encoded values cannot be modified by the caller, so owned is true.
func ValueToBytesOwned(v interface{}) (data []byte, owned bool) {
	if v == nil {
		return nil, true
	}
	switch vt := v.(type) {
	case []byte:
		return vt, false
	case *[]byte:
		return *vt, false
	case string:
		return StrToBytes(vt), true
	case *string:
		return StrToBytes(*vt), true
	case error:
		return StrToBytes(vt.Error()), true
	case *error:
		return StrToBytes((*vt).Error()), true
	}

	if data, ok := scalarToBytes(v); ok {
		return data, true
	}

	m, ok := v.(wire.Marshaller)
	if !ok {
		Error("ValueToBytes: %T is not a binco wire value", v)
		return nil, true
	}
	buf := bytes.NewBuffer(make([]byte, 0, m.SizeBinco()))
	if _, err := wire.Marshal(m, buf); err != nil {
		Error("ValueToBytes: %v", err)
		return nil, true
	}
	return buf.Bytes(), true
}

// BytesToValue decodes data into v, which should be a pointer. *[]byte gets a
// copy of data, *string gets string(data), *error gets errors.New(string(data)),
// pointers to scalars are decoded with the matching binco wire codec, and
// other types must implement Unmarshaler. It does nothing if v is nil.
func BytesToValue(data []byte, v interface{}) error {
	if v == nil {
		return nil
	}
	switch vt := v.(type) {
	case *[]byte:
		*vt = make([]byte, len(data))
		copy(*vt, data)
		return nil
	case *string:
		*vt = string(data)
		return nil
	case *error:
		*vt = errors.New(string(data))
		return nil
	}

	if ok, err := scalarFromBytes(data, v); ok {
		return err
	}

	u, ok := v.(Unmarshaler)
	if !ok {
		return fmt.Errorf("rpc: %T is not a binco wire value", v)
	}
	r := bytes.NewReader(data)
	n, err := u.UnmarshalBinco(r)
	if err != nil {
		return err
	}
	if n != len(data) {
		return fmt.Errorf("%w: decoded %d of %d bytes", binco.ErrTrailingBytes, n, len(data))
	}
	return nil
}

// scalarToBytes encodes the scalar v with the binco wire codec the generator
// picks for its Go type.
func scalarToBytes(v interface{}) (data []byte, ok bool) {
	switch vt := v.(type) {
	case bool:
		return marshalScalar(wpkgcodec.Values.Bool, vt), true
	case int:
		return marshalScalar(wpkgcodec.Varint.Int, vt), true
	case int8:
		return marshalScalar(wpkgcodec.Scalar.Int8, vt), true
	case int16:
		return marshalScalar(wpkgcodec.Varint.Int16, vt), true
	case int32:
		return marshalScalar(wpkgcodec.Varint.Int32, vt), true
	case int64:
		return marshalScalar(wpkgcodec.Varint.Int64, vt), true
	case uint:
		return marshalScalar(wpkgcodec.Varint.Uint, vt), true
	case uint8:
		return marshalScalar(wpkgcodec.Scalar.Uint8, vt), true
	case uint16:
		return marshalScalar(wpkgcodec.Varint.Uint16, vt), true
	case uint32:
		return marshalScalar(wpkgcodec.Varint.Uint32, vt), true
	case uint64:
		return marshalScalar(wpkgcodec.Varint.Uint64, vt), true
	case float32:
		return marshalScalar(wpkgcodec.Scalar.Float32, vt), true
	case float64:
		return marshalScalar(wpkgcodec.Scalar.Float64, vt), true
	case complex64:
		return marshalScalar(wpkgcodec.Scalar.Complex64, vt), true
	case complex128:
		return marshalScalar(wpkgcodec.Scalar.Complex128, vt), true
	case time.Time:
		return marshalScalar(wpkgcodec.Scalar.TimeUnixUTC, vt), true
	}
	return nil, false
}

// marshalScalar encodes v with s, logging and returning nil on error.
func marshalScalar[T any](s wire.Serializer[T], v T) []byte {
	buf := bytes.NewBuffer(make([]byte, 0, s.Size(v)))
	if _, err := s.Marshal(v, buf); err != nil {
		Error("ValueToBytes: %v", err)
		return nil
	}
	return buf.Bytes()
}

// scalarFromBytes decodes data into the scalar v points to. ok is false when v
// is not a pointer to a supported scalar.
func scalarFromBytes(data []byte, v interface{}) (ok bool, err error) {
	switch p := v.(type) {
	case *bool:
		return true, decodeScalar(data, wpkgcodec.Values.Bool, p)
	case *int:
		return true, decodeScalar(data, wpkgcodec.Varint.Int, p)
	case *int8:
		return true, decodeScalar(data, wpkgcodec.Scalar.Int8, p)
	case *int16:
		return true, decodeScalar(data, wpkgcodec.Varint.Int16, p)
	case *int32:
		return true, decodeScalar(data, wpkgcodec.Varint.Int32, p)
	case *int64:
		return true, decodeScalar(data, wpkgcodec.Varint.Int64, p)
	case *uint:
		return true, decodeScalar(data, wpkgcodec.Varint.Uint, p)
	case *uint8:
		return true, decodeScalar(data, wpkgcodec.Scalar.Uint8, p)
	case *uint16:
		return true, decodeScalar(data, wpkgcodec.Varint.Uint16, p)
	case *uint32:
		return true, decodeScalar(data, wpkgcodec.Varint.Uint32, p)
	case *uint64:
		return true, decodeScalar(data, wpkgcodec.Varint.Uint64, p)
	case *float32:
		return true, decodeScalar(data, wpkgcodec.Scalar.Float32, p)
	case *float64:
		return true, decodeScalar(data, wpkgcodec.Scalar.Float64, p)
	case *complex64:
		return true, decodeScalar(data, wpkgcodec.Scalar.Complex64, p)
	case *complex128:
		return true, decodeScalar(data, wpkgcodec.Scalar.Complex128, p)
	case *time.Time:
		return true, decodeScalar(data, wpkgcodec.Scalar.TimeUnixUTC, p)
	}
	return false, nil
}

// decodeScalar decodes one scalar value from data into dst, which must consume
// the whole body.
func decodeScalar[T any](data []byte, s wire.Serializer[T], dst *T) error {
	r := bytes.NewReader(data)
	value, n, err := s.Unmarshal(r)
	if err != nil {
		return err
	}
	if n != len(data) {
		return fmt.Errorf("%w: decoded %d of %d bytes", binco.ErrTrailingBytes, n, len(data))
	}
	*dst = value
	return nil
}
