package binder2

import (
	"unsafe"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Setter interface {
	//OptionApplier
	//option.Option

	//Option(options ...option.Opt)
	OptionConvertible
	//In()
	//Out()
	//FilterAddress(unsafe.Pointer) (Setter, bool)
	Set(c any, v container.Getter, suffix []any) (bool, error)
	//ForParameter(parameter.Parameter) (Setter, bool)
	//Option(options ...Option)
}

type Schema[Type any] interface {
	Setter
	OptionConversion[Type]
	OptionValidator[Type]
	//OptionApplierT[Type]
	//option.OptionT[Type]
	//OptionT(options ...option.OptT[Type])
	GetValidators() validator.Validator[Type]
	TypedSet(c *Type, v container.Getter, suffix []any) (bool, error)
	//TypedForParameter(parameter.Parameter) (Schema[Type], bool)
}

type OptionKey interface {
	AddKey(keys ...key.Key)
	GetKey() []key.Key
}

type OptionConvertible interface {
	AddConvertibles(convertibles ...conversion.Convertible)
	AddConvertiblesRecursive(convertibles ...conversion.Convertible)
}
type OptionConversion[Type any] interface {
	OptionConvertible
	AddConversion(convertibles ...conversion.Conversion[Type])
}

type OptionValidator[Type any] interface {
	GetValidators() validator.Validator[Type]
	AddValidators(...validator.Validator[Type]) /*Schema[Type]*/

	Validate(validator Type) error
}

//type Option interface {
//	GetConvertibles() conversion.GetConvertibles
//	GetConvertibles(convertibles ...conversion.Convertible) Setter
//	GetKey(keys ...key.GetKey) Setter
//	//GetKey() []key.GetKey
//	//GetValue(v container.Getter, suffix []any) (data container.Getter, ok bool, err error)
//}

//type OptionApplierT[Type any] interface {
//
//}
//
//type OptionApplier interface {
//
//}

//type Setter interface {
//	Setter
//	//In()
//	//Out()
//	//FilterAddress(unsafe.Pointer) (Setter, bool)
//	//Set(c any, v container.Getter, suffix []any) (bool, error)
//	//GetKey(convertibles ...key.GetKey) Setter
//}

type Schemas []Setter

//func (s Schemas) FilterAddress(unsafe.Pointer) {
//	//TODO implement me
//	panic("implement me")
//}

type Addressable interface {
	//Setter
	//In()
	//Out()
	Schema() Setter
	GetKey() []key.Key
	Address() unsafe.Pointer
}

//func (s Schemas) Out() {
//	//TODO implement me
//	panic("implement me")
//}
