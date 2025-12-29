package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/value/container"
)

type Field[Type any] interface {
	WithSchema(Setter, []key.Key) Field[Type]

	Type() reflect.Type
	Address(f reflect.Value) unsafe.Pointer
	Field(f reflect.Value) reflect.Value
	Set(c any, v container.Getter, suffix []any) (bool, error)
	TypedSet(c *Type, v container.Getter, suffix []any) (bool, error)
	OptionConvertible
}

type Setter interface {
	Set(c any, v container.Getter, suffix []any) (bool, error)
	OptionConvertible
}

type OptionConvertible interface {
	AddConvertibles(convertibles ...conversion.Convertible)
	AddConvertiblesRecursive(convertibles ...conversion.Convertible)
}
