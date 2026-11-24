package decoder

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/schema"
)

func BodyJson[T any](options ...schema.Traverser) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](
			parameter.Body,
			decoder.NewJsonSonicDefault(),
			append(options,
				binder.OptionConversion(conversion.Json()...),
			)...,
		),
	)

}

func BodyJsonEmbeddedParam[T any](embeddedParam any, options ...schema.Traverser) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefaultEmbeddedParam[T](
			parameter.Body,
			decoder.NewJsonSonicDefault(),
			embeddedParam,
			append(options,
				binder.OptionConversion(conversion.Json()...),
			)...,
		),
	)

}
