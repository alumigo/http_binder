package decoder

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/schema"
)

func Path[T any](options ...schema.Traverser) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](

			parameter.Path,
			decoder.NewPath(),

			append(options,
				binder.OptionConversion(conversion.Http()...),
			)...,
		),
	)

}

func PathEmbeddedParam[T any](embeddedParam any, options ...schema.Traverser) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefaultEmbeddedParam[T](

			parameter.Path,
			decoder.NewPath(),
			embeddedParam,
			append(options,
				binder.OptionConversion(conversion.Http()...),
			)...,
		),
	)

}
