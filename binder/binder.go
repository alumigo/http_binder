package binder

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/number/number"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type PrimitiveType interface {
	number.Number | bool | string | rune
}

type Binder interface {
	OptionConvertible
	Setter
}

type Setter interface {
	OptionConvertible
	SetDefault(target any) (bool, error)
	Set(c any, v container.Getter) (bool, error)
	ForParameter(param parameter.Parameter) (Setter, bool)
}

type SetterT[Type any] interface {
	OptionConvertible
	SetDefaultT(*Type) (bool, error)
	SetT(*Type, container.Getter) (bool, error)
	ForParameter(param parameter.Parameter) (Setter, bool)
}

type BinderT[Type any] interface {
	Setter
	SetterT[Type]
	OptionConversion[Type]
	OptionValidator[Type]
	OptionDefault[Type]
	OptionKey
}

type OptionKey interface {
	SetKey(keys []key.Key)
	GetKey() []key.Key
	ModifyKey(modifier func([]key.Key) []key.Key)
	//ForParameter(parameter.Parameter) (ComposeKey, bool)
}

type OptionConvertible interface {
	GetConvertible() []conversion.Conversion
	ModifyConvertible(func([]conversion.Conversion) []conversion.Conversion)
	ModifyConvertibleRecursive(func([]conversion.Conversion) []conversion.Conversion)
}

type OptionConversion[Type any] interface {
	OptionConvertible
	GetConversion() []conversion.ConversionT[Type]
	ModifyConversion(func([]conversion.ConversionT[Type]) []conversion.ConversionT[Type])
}

type OptionValidator[Type any] interface {
	GetValidator() []validator.ValidatorT[Type]
	ModifyValidator(func([]validator.ValidatorT[Type]) []validator.ValidatorT[Type])
	Validate(validator Type) error
}
type OptionDefault[Type any] interface {
	GetDefault() container.TypedGetter[Type]
	ModifyDefault(func(container.TypedGetter[Type]) container.TypedGetter[Type])
}

type Addressable interface {
	Binder() Binder
	Address() unsafe.Pointer
	Type() reflect.Type
}
