package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
)

type Field[Type any] interface {
	Type() reflect.Type
	Address(reflect.Value) unsafe.Pointer
	Field(reflect.Value) reflect.Value
	Set(*Type, container.Getter, Bindable) (bool, error)
	SetDefault(*Type, Bindable) (bool, error)
}

type Bindable interface {
	Set(c any, v container.Getter) (bool, error)
	SetDefault(c any) (bool, error)
	OptionConvertible
	ForParameter(param parameter.Parameter) (Bindable, bool)
}

type OptionConvertible interface {
	GetConvertible() []conversion.Convertible
	ModifyConvertible(func([]conversion.Convertible) []conversion.Convertible)
	ModifyConvertibleRecursive(func([]conversion.Convertible) []conversion.Convertible)
}
