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

func OptValidator[Type any](value ...validator.ValidatorT[Type]) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyValidator(func(v []validator.ValidatorT[Type]) []validator.ValidatorT[Type] {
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

func OptConvertible[Type any](conversions ...conversion.Conversion) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyConversion(func(v []conversion.ConversionT[Type]) []conversion.ConversionT[Type] {

			return conversion.ConversionsT[Type](v).AddConvertibles(conversions)
		})
	}
}

func OptConvertiblesRecursive[Type any](conversions ...conversion.Conversion) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyConvertibleRecursive(func(v []conversion.Conversion) []conversion.Conversion {

			return append(v, conversions...)
		})
	}
}

func OptConversion[Type any](conversions ...conversion.ConversionT[Type]) Option[Type] {

	return func(o BinderT[Type]) {

		o.ModifyConversion(func(v []conversion.ConversionT[Type]) []conversion.ConversionT[Type] {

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

func OptKey[Type any](keys any) func(BinderT[Type]) {

	return func(o BinderT[Type]) {

		o.ModifyKey(func(v []key.Key) []key.Key {

			return append(v, key.New(keys))
		})
	}
}
