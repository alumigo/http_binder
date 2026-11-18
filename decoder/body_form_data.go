package decoder

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/schema"
)

func BodyFormData[T any](options ...schema.Traverser) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](

			parameter.Body,
			decoder.NewUrlEncodedDefault(),

			append(options,
				binder.OptionConversion(conversion.Http()...),
			)...,
		),
	)

}

func BodyFormDataEmbeddedParam[T any](embeddedParam any, options ...schema.Traverser) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefaultEmbeddedParam[T](

			parameter.Body,
			decoder.NewUrlEncodedDefault(),
			embeddedParam,
			append(options,
				binder.OptionConversion(conversion.Http()...),
			)...,
		),
	)

}
