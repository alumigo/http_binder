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
}

type SetterT[Type any] interface {
	OptionConvertible
	SetDefaultT(*Type) (bool, error)
	SetT(*Type, container.Getter) (bool, error)
	ForParameterUT(param parameter.Parameter) (SetterT[Type], bool)
	//ForParameter(param parameter.Parameter) (SetterT[Type], bool)
}

type BinderT[Type any] interface {
	Setter
	Base[Type]
	OptionKey
	ForParameter(param parameter.Parameter) (BinderT[Type], bool)
}

type Base[Type any] interface {
	SetterT[Type]
	OptionConversion[Type]
	OptionValidator[Type]
	OptionDefault[Type]
}
type BaseForParameter[Type any] interface {
	Base[Type]
	ForParameter(param parameter.Parameter) (Base[Type], bool)
}

type OptionKey interface {
	SetKey(keys []key.Key)
	GetKey() []key.Key
	ModifyKey(modifier func([]key.Key) []key.Key)
	//ForParameter(parameter.Parameter) (ComposeKey, bool)
}

type OptionConvertible interface {
	GetConvertible() []conversion.Convertible
	ModifyConvertible(func([]conversion.Convertible) []conversion.Convertible)
	ModifyConvertibleRecursive(func([]conversion.Convertible) []conversion.Convertible)
}

type OptionConversion[Type any] interface {
	OptionConvertible
	GetConversion() []conversion.Conversion[Type]
	ModifyConversion(func([]conversion.Conversion[Type]) []conversion.Conversion[Type])
}

type OptionValidator[Type any] interface {
	GetValidator() []validator.Validator[Type]
	ModifyValidator(func([]validator.Validator[Type]) []validator.Validator[Type])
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
