package decoder

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/schema"
)

func BodyMultipart[T any](options ...schema.Traverser) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](

			parameter.Body,
			decoder.NewMultipart(),

			append(options,
				binder.OptionConversion(conversion.Http()...),
			)...,
		),
	)

}

func BodyMultipartEmbeddedParam[T any](embeddedParam any, options ...schema.Traverser) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefaultEmbeddedParam[T](

			parameter.Body,
			decoder.NewMultipart(),
			embeddedParam,
			append(options,
				binder.OptionConversion(conversion.Http()...),
			)...,
		),
	)

}
