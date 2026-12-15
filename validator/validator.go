package validator

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/binder/validator"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/schema"
	validator2 "github.com/alumigo/validator"
)

func ValidatorAll[T any](options ...schema.Traverser) validator2.Validator[T] {

	return ValidatorTag[T](
		[]string{
			parameter.Method,
			parameter.Path,
			parameter.Header,
			parameter.Query,
			parameter.Body,
		},
		options...,
	)

}

func ValidatorEmbeddedParamAll[T any](embeddedParam any, options ...schema.Traverser) validator2.Validator[T] {

	return ValidatorEmbeddedParamTag[T](
		[]string{
			parameter.Method,
			parameter.Path,
			parameter.Header,
			parameter.Query,
			parameter.Body,
		},
		embeddedParam,
		options...,
	)
}

func ValidatorTag[T any](tags []string, options ...schema.Traverser) validator2.Validator[T] {

	return Validator[T](
		append([]schema.Traverser{binder.OptionTagKey(tags)}, options...)...,
	)

}

func ValidatorEmbeddedParamTag[T any](tags []string, embeddedParam any, options ...schema.Traverser) validator2.Validator[T] {

	return ValidatorEmbeddedParam[T](
		embeddedParam,
		append([]schema.Traverser{binder.OptionTagKey(tags)}, options...)...,
	)

}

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
