package optionalnullable

import (
	"bytes"
	"encoding/json"
	"reflect"
)

// OptionalNullable tells apart unset, null and set. It is a map[bool]*T whose nil map is
// unset; use it as the field type itself, never behind a pointer.
type OptionalNullable[T any] map[bool]*T

// From returns a value set to the pointed value; pass nil for an explicit null,
// as in From[string](nil).
func From[T any](value *T) OptionalNullable[T] {
	return map[bool]*T{
		true: value,
	}
}

// IsNull reports an explicit null. An unset field returns false;
// use IsSet to see whether it was provided.
func (n OptionalNullable[T]) IsNull() bool {
	v, ok := n[true]
	return ok && v == nil
}

// IsSet reports a field set to a value or to null. An unset field
// gives false from both IsSet and IsNull.
func (n OptionalNullable[T]) IsSet() bool {
	_, ok := n[true]
	return ok
}

// Get returns the stored pointer and whether the field was set;
// the pointer is nil for an explicit null.
func (n OptionalNullable[T]) Get() (*T, bool) {
	v, ok := n[true]
	return v, ok
}

// GetOrZero returns the value and whether the field was set. An explicit null gives the
// zero value and true; use IsNull to tell it from a real zero.
func (n OptionalNullable[T]) GetOrZero() (T, bool) {
	var zero T

	if v, ok := n[true]; ok {
		if v == nil {
			return zero, true
		}
		return *v, true
	}
	return zero, false
}

// GetUntyped is Get for reflection code that does not know T: it returns the value
// as any and whether the field was set.
func (n OptionalNullable[T]) GetUntyped() (interface{}, bool) {
	if v, ok := n[true]; ok {
		if v == nil {
			return nil, true
		}
		return *v, true
	}
	return nil, false
}

// Set stores the pointed value; pass nil to set an explicit null.
func (n *OptionalNullable[T]) Set(value *T) {
	*n = map[bool]*T{
		true: value,
	}
}

// Unset removes the value, so IsSet is false and omitempty leaves the field out.
func (n *OptionalNullable[T]) Unset() {
	*n = map[bool]*T{}
}

// MarshalJSON writes null for an explicit null and the value otherwise;
// an unset field is left out when its tag allows it.
func (n OptionalNullable[T]) MarshalJSON() ([]byte, error) {
	if n.IsNull() {
		return []byte("null"), nil
	}

	return json.Marshal(n[true])
}

// UnmarshalJSON records "null" as an explicit null and any other value as set;
// a field missing from the JSON stays unset.
func (n *OptionalNullable[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		n.Set(nil)
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	n.Set(&v)
	return nil
}

// NullableInterface defines the interface that all OptionalNullable[T] types implement.
// This interface provides untyped access to optional nullable values for reflection-based code.
type OptionalNullableInterface interface {
	GetUntyped() (interface{}, bool)
}

// AsOptionalNullable returns v as an OptionalNullableInterface when it implements it,
// for code that works by reflection.
func AsOptionalNullable(v reflect.Value) (OptionalNullableInterface, bool) {
	// Check if the value can be converted to an interface first
	if !v.CanInterface() {
		return nil, false
	}

	// Check if the underlying value is a nil map (unset nullable)
	if v.Kind() == reflect.Map && v.IsNil() {
		return nil, false
	}

	if nullable, ok := v.Interface().(OptionalNullableInterface); ok {
		return nullable, true
	}
	return nil, false
}

var optionalNullableInterfaceType = reflect.TypeOf((*OptionalNullableInterface)(nil)).Elem()

// IsOptionalNullableType reports whether typ is an OptionalNullable[T],
// the type-level counterpart of AsOptionalNullable.
func IsOptionalNullableType(typ reflect.Type) bool {
	return typ != nil &&
		typ.Kind() == reflect.Map &&
		typ.Key().Kind() == reflect.Bool &&
		typ.Elem().Kind() == reflect.Ptr &&
		typ.Implements(optionalNullableInterfaceType)
}

// FromReflect is From by reflection: typ must satisfy IsOptionalNullableType and innerPtr
// must be assignable to *T; a nil *T gives an explicit null.
func FromReflect(typ reflect.Type, innerPtr reflect.Value) reflect.Value {
	m := reflect.MakeMapWithSize(typ, 1)
	key := reflect.New(typ.Key()).Elem()
	key.SetBool(true)
	m.SetMapIndex(key, innerPtr)
	return m
}
