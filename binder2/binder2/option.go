package binder2

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

//func Key[Type any](keys ...any) binder2.OptT[Type] {
//
//	return func(o binder2.OptionT[Type]) {
//		o.Key([]key.Key{
//			key.New(keys...),
//		})
//	}
//}

type OptionT[Type any] interface {
	Option

	GetValidators() validator.Validator[Type]
	Validators(...validator.Validator[Type]) /*Schema[Type]*/

	//GetConvertibles() conversion.Convertibles
	GetConversion() conversion.Conversions[Type]
	AddConversion(...conversion.Conversion[Type]) /*Schema[Type]*/

	Validate(validator Type) error
	Convert(value any) (result Type, ok bool, err error)
}

type Option interface {
	GetConvertibles() conversion.Convertibles
	AddConvertibles(...conversion.Convertible)
	AddConvertiblesRecursive(...conversion.Convertible)

	//Key([]key.Key)
	//GetKey() []key.Key

	GetValue(v container.Getter, suffix []any) (data container.Getter, ok bool, err error)
}

type OptT[Type any] func(Schema[Type])

type OptsT[Type any] []OptT[Type]

func (receiver OptsT[Type]) Apply(opts Schema[Type]) {

	for _, option := range receiver {
		option(opts)
	}
}

type Opt func(Option)
type Opts []Opt

func (receiver Opts) Apply(opts Option) {

	for _, option := range receiver {
		option(opts)
	}
}

// func Conversion[Val any, Type OptionConversion[Val]](conversions ...conversion.Conversion[Val]) func(Type) {
//
//		return func(o Type) {
//			o.AddConversion(conversions...)
//		}
//	}
func Conversion[Type any](conversions ...conversion.Conversion[Type]) func(Schema[Type]) {

	return func(o Schema[Type]) {
		o.AddConversion(conversions...)
	}
}

//func ConversionX[Type any](conversions ...conversion.Conversion[Type]) func(OptionConversion[Type]) {
//
//	return func(o OptionConversion[Type]) {
//		o.AddConversion(conversions...)
//	}
//}
//func ConversionY[Type OptionConversion[V], V any](conversions ...conversion.Conversion[Type]) Type {
//
//	//return func(o OptionConversion[Type]) {
//	//	o.AddConversion(conversions...)
//	//}
//}

func Convertible[Type OptionConvertible](conversions ...conversion.Convertible) func(Type) {

	return func(o Type) {
		o.AddConvertibles(conversions...)
	}
}

func ConvertiblesRecursive[Type any](conversions ...conversion.Convertible) OptT[Type] {

	return func(o Schema[Type]) {
		o.AddConvertiblesRecursive(conversions...)
	}
}
