package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Option[Type any] func(BinderT[Type])

type Options[Type any] []Option[Type]

func (receiver Options[Type]) Apply(opts BinderT[Type]) {

	for _, option := range receiver {
		option(opts)
	}
}

func OptValidator[Type any](value ...validator.Validator[Type]) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyValidator(func(v []validator.Validator[Type]) []validator.Validator[Type] {
			return append(v, value...)
		})
	}
}

func OptDefault[Type any](value Type) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyDefault(func(c container.TypedGetter[Type]) container.TypedGetter[Type] {
			return container.NewValue(value)
		})
	}
}

func OptConvertible[Type any](conversions ...conversion.Convertible) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyConversion(func(v []conversion.Conversion[Type]) []conversion.Conversion[Type] {

			return conversion.Conversions[Type](v).AddConvertibles(conversions)
		})
	}
}

func OptConvertiblesRecursive[Type any](conversions ...conversion.Convertible) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyConvertibleRecursive(func(v []conversion.Convertible) []conversion.Convertible {

			return append(v, conversions...)
		})
	}
}

func OptConversion[Type any](conversions ...conversion.Conversion[Type]) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyConversion(func(v []conversion.Conversion[Type]) []conversion.Conversion[Type] {

			return append(v, conversions...)
		})
	}
}

func OptParameter[Type any](keys ...key.Key) func(BinderT[Type]) {

	return func(o BinderT[Type]) {

		o.ModifyKey(func(v []key.Key) []key.Key {

			return append(v, keys...)
		})
	}
}

func OptParam[Type any](param parameter.Parameter, keys ...any) func(BinderT[Type]) {

	return func(o BinderT[Type]) {

		o.ModifyKey(func(v []key.Key) []key.Key {

			return append(v, key.NewParameter(param, keys...))
		})
	}
}
