package validator

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/binder/validator"
	"github.com/alumigo/function"
	"github.com/alumigo/schema"
	validator2 "github.com/alumigo/validator"
)

func Validator[T any](options ...schema.Traverser) validator2.Validator[T] {

	return function.ReturnOrPanic(
		validator.NewValidator[T](
			append(options,
				binder.OptionEmbeddedValidator,
				binder.OptionEmbeddedValidatorStructField,
			),
		),
	)

}

func ValidatorEmbeddedParam[T any](embeddedParam any, options ...schema.Traverser) validator2.Validator[T] {

	return function.ReturnOrPanic(
		validator.NewValidator[T](
			append(options,
				binder.OptionEmbeddedValidatorParam(embeddedParam),
				binder.OptionEmbeddedValidatorStructFieldParam(embeddedParam),
			),
		),
	)

}
